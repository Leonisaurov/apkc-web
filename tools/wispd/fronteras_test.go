package main

// Falsaciones permanentes de las dos fronteras del relay que faltaban: la
// resolución DNS no debe preceder al límite de flujos, y el bloque 0.0.0.0/8
// del registro IANA no debe dejar pasar 0.1.2.3. Sin red: resolver y dialer son
// dobles inyectados por los campos de prueba del servidor.

import (
	"context"
	"net"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Equivale a la falsificación del auditor: 40 CONNECT con maxFlujos=8 antes
// resolvían 40 veces. Ahora el hueco se reserva antes de resolver y el contador
// de CONNECTs de la conexión no se devuelve aunque el dial falle enseguida.
func TestResolucionDentroDelTopeDeFlujos(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	var llamadas atomic.Int64
	srv.resolver = func(context.Context, string) ([]net.IPAddr, error) {
		llamadas.Add(1)
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	srv.dialer = func(context.Context, string, string) (net.Conn, error) {
		return nil, net.ErrClosed
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	cl := abrirCliente(t, s.URL, origenProduccion)
	if inicial := cl.leer(); inicial.tipo != tipoContinue {
		t.Fatalf("el primer paquete fue 0x%02x, esperaba CONTINUE", inicial.tipo)
	}

	const conectos = 40
	for id := uint32(1); id <= conectos; id++ {
		cl.connect(id, tipoFlujoTCP, "repo1.maven.org", puertoDestino)
	}
	limitados := 0
	for id := uint32(1); id <= conectos; id++ {
		p := cl.leer()
		if p.tipo != tipoClose {
			t.Fatalf("el CONNECT %d recibió 0x%02x, esperaba CLOSE", id, p.tipo)
		}
		if motivoDe(p) == motivoLimitado {
			limitados++
		}
	}

	vistas := llamadas.Load()
	if vistas != int64(srv.maxFlujos) {
		t.Fatalf("resoluciones=%d, esperaba %d (una por hueco reservado, no una por CONNECT)", vistas, srv.maxFlujos)
	}
	if limitados != conectos-srv.maxFlujos {
		t.Fatalf("CLOSE por límite=%d, esperaba %d de %d CONNECT", limitados, conectos-srv.maxFlujos, conectos)
	}
	t.Logf("%d CONNECT => %d resoluciones DNS y %d rechazos por límite (maxFlujos=%d)",
		conectos, vistas, limitados, srv.maxFlujos)
}

func TestDireccionesReservadasDelRegistroIANA(t *testing.T) {
	casos := []struct {
		direccion string
		reservada bool
	}{
		{"0.0.0.0", true},
		{"0.1.2.3", true},
		{"0.255.255.255", true},
		{"1.1.1.1", false},
		{"8.8.8.8", false},
		{"93.184.216.34", false},
		{"100.64.0.1", true},
		{"127.0.0.1", true},
		{"169.254.1.1", true},
		{"192.0.2.1", true},
		{"192.31.196.1", true},
		{"192.52.193.1", true},
		{"192.88.99.1", true},
		{"192.175.48.1", true},
		{"198.18.0.1", true},
		{"198.51.100.1", true},
		{"203.0.113.1", true},
		{"240.0.0.1", true},
		{"::1", true},
		{"2001:db8::1", true},
	}
	for _, caso := range casos {
		t.Run(caso.direccion, func(t *testing.T) {
			if got := direccionReservada(net.ParseIP(caso.direccion)); got != caso.reservada {
				t.Fatalf("direccionReservada(%s)=%v, esperaba %v", caso.direccion, got, caso.reservada)
			}
		})
	}
}
