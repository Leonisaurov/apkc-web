package main

import (
	"context"
	"net"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestDireccionesIPv6EspecialesDenegadas(t *testing.T) {
	for _, literal := range []string{"64:ff9b::c0a8:101", "64:ff9b:1::1", "2002:c0a8:101::1", "2001:0::1", "2001:2::1", "3fff::1", "fec0::1", "100::1", "::192.168.1.1"} {
		t.Run(literal, func(t *testing.T) {
			if !direccionReservada(net.ParseIP(literal)) {
				t.Fatalf("IPv6 especial permitida: %s", literal)
			}
		})
	}
	for _, literal := range []string{"2606:4700:4700::1111", "2001:4860:4860::8888", "::ffff:8.8.8.8"} {
		if direccionReservada(net.ParseIP(literal)) {
			t.Fatalf("IP pública bloqueada: %s", literal)
		}
	}
}

func TestRechazaMensajesNoBinariosYVacios(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tipo  int
		datos []byte
	}{
		{"texto", websocket.TextMessage, codificarPaquete(tipoConnect, 1, append([]byte{tipoFlujoTCP, 0xbb, 0x01}, []byte("repo1.maven.org")...))},
		{"vacio", websocket.BinaryMessage, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allow, _ := nuevaAllowlist(false, nil, nil)
			srv := nuevoServidor(allow, 64, 8)
			var llamadas atomic.Int64
			srv.resolver = func(context.Context, string) ([]net.IPAddr, error) { llamadas.Add(1); return nil, net.ErrClosed }
			s := httptest.NewServer(srv)
			defer s.Close()
			cl := abrirCliente(t, s.URL, origenProduccion)
			cl.leer()
			if err := cl.ws.WriteMessage(tc.tipo, tc.datos); err != nil {
				t.Fatal(err)
			}
			_ = cl.ws.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			_, _, err := cl.ws.ReadMessage()
			if err == nil || llamadas.Load() != 0 {
				t.Fatalf("mensaje inválido procesado: err=%v resolver=%d", err, llamadas.Load())
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				t.Fatalf("no se cerró el WebSocket inválido: %v", err)
			}
		})
	}
}

func TestNoRetieneTokenGlobalSinCredito(t *testing.T) {
	c, _ := relayDirecto(t)
	r := guion(t, lecturaGuion{[]byte("primero"), nil}, lecturaGuion{[]byte("segundo"), nil})
	f := flujoDirecto(t, c, r)
	f.recargarSalida(1)
	reader := lanzar(func() { c.leerRed(f) })
	defer func() { c.terminar(); esperarFin(t, reader); esperarFin(t, lanzar(func() { c.escribirRed(f) })) }()
	esperarCondicion(t, func() bool { return r.leidas.Load() == 2 && len(f.salida) == 1 })
	// El segundo Read está estacionado por crédito, no debe reservar memoria global.
	time.Sleep(20 * time.Millisecond)
	if n := len(c.srv.tokens); n != 1 {
		t.Fatalf("tokens=%d; solo hay un paquete en cola", n)
	}
}

type escrituraCorta struct {
	net.Conn
	datos []byte
	plazo time.Time
}

func (r *escrituraCorta) SetWriteDeadline(t time.Time) error { r.plazo = t; return nil }
func (r *escrituraCorta) Write(p []byte) (int, error) {
	n := min(len(p), 3)
	r.datos = append(r.datos, p[:n]...)
	return n, nil
}

func TestEscrituraParcialTCPConPlazo(t *testing.T) {
	c, _ := relayDirecto(t)
	a, b := net.Pipe()
	defer b.Close()
	r := &escrituraCorta{Conn: a}
	f := flujoDirecto(t, c, r)
	f.creditoEntrada = c.srv.credito
	datos := []byte("abcdefghijk")
	c.datosAlSocket(f.id, datos)
	if string(r.datos) != string(datos) {
		t.Fatalf("escritura truncada: %q de %q", r.datos, datos)
	}
	if !r.plazo.After(time.Now()) {
		t.Fatal("socket sin plazo de escritura")
	}
	select {
	case <-f.done:
		t.Fatal("flujo cerrado después de una escritura parcial recuperable")
	default:
	}
}
