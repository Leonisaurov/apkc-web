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
	c.escribirEntrada(f, datos)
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

func TestMultiplexNoBloqueaPorDNS(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	entro := make(chan struct{})
	liberar := make(chan struct{})
	defer close(liberar)
	srv.resolver = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		if host == "repo1.maven.org" {
			close(entro)
			select {
			case <-liberar:
			case <-ctx.Done():
			}
			return nil, net.ErrClosed
		}
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	srv.dialer = func(context.Context, string, string) (net.Conn, error) {
		a, b := net.Pipe()
		go func() {
			defer b.Close()
			buf := make([]byte, 128)
			for {
				n, e := b.Read(buf)
				if n > 0 {
					_, _ = b.Write(buf[:n])
				}
				if e != nil {
					return
				}
			}
		}()
		return a, nil
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	client := abrirCliente(t, s.URL, origenProduccion)
	client.leer()
	client.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	esperarFin(t, entro)
	client.connect(2, tipoFlujoTCP, "repo.maven.apache.org", 443)
	client.enviar(tipoData, 2, []byte("independiente"))
	_ = client.ws.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, raw, err := client.ws.ReadMessage()
	if err != nil {
		t.Fatalf("un DNS bloqueó otro flujo: %v", err)
	}
	p, _, err := decodificarPaquete(raw)
	if err != nil || p.tipo != tipoData || p.streamID != 2 || string(p.carga) != "independiente" {
		t.Fatalf("eco independiente: %+v %v", p, err)
	}
}

func TestMultiplexNoBloqueaPorEscrituraTCP(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	srv.resolver = resolverFijo("93.184.216.34")
	var num atomic.Int64
	srv.dialer = func(context.Context, string, string) (net.Conn, error) {
		a, b := net.Pipe()
		if num.Add(1) == 1 {
			t.Cleanup(func() { _ = b.Close() })
			return a, nil
		}
		go func() {
			defer b.Close()
			buf := make([]byte, 128)
			for {
				n, e := b.Read(buf)
				if n > 0 {
					_, _ = b.Write(buf[:n])
				}
				if e != nil {
					return
				}
			}
		}()
		return a, nil
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	client := abrirCliente(t, s.URL, origenProduccion)
	client.leer()
	client.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	esperarCondicion(t, func() bool { return num.Load() == 1 })
	client.enviar(tipoData, 1, []byte("sin lector"))
	client.connect(2, tipoFlujoTCP, "repo.maven.apache.org", 443)
	client.enviar(tipoData, 2, []byte("independiente"))
	_ = client.ws.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, raw, err := client.ws.ReadMessage()
	if err != nil {
		t.Fatalf("una escritura bloqueó otro flujo: %v", err)
	}
	p, _, err := decodificarPaquete(raw)
	if err != nil || p.tipo != tipoData || p.streamID != 2 || string(p.carga) != "independiente" {
		t.Fatalf("eco independiente: %+v %v", p, err)
	}
}

func TestCreditoEntradaExcedidoCancelaDialYLimpia(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 2, 8)
	entro, salio := make(chan struct{}), make(chan struct{})
	srv.resolver = func(ctx context.Context, _ string) ([]net.IPAddr, error) {
		close(entro)
		<-ctx.Done()
		close(salio)
		return nil, ctx.Err()
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	client := abrirCliente(t, s.URL, origenProduccion)
	if p := client.leer(); creditoDe(p) != 2 {
		t.Fatal("ventana incorrecta")
	}
	client.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	esperarFin(t, entro)
	client.enviar(tipoData, 1, []byte("uno"))
	client.enviar(tipoData, 1, []byte("dos"))
	esperarCondicion(t, func() bool { return srv.bytesEntrada.Load() == 6 })
	client.enviar(tipoData, 1, []byte("exceso"))
	comprobarCierre(t, client, motivoLimitado)
	esperarFin(t, salio)
	esperarCondicion(t, func() bool { return srv.bytesEntrada.Load() == 0 })
}

func TestCierreWebSocketDrenaEntradaDuranteDNS(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 2, 8)
	entro, salio := make(chan struct{}), make(chan struct{})
	srv.resolver = func(ctx context.Context, _ string) ([]net.IPAddr, error) {
		close(entro)
		<-ctx.Done()
		close(salio)
		return nil, ctx.Err()
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	client := abrirCliente(t, s.URL, origenProduccion)
	client.leer()
	client.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	esperarFin(t, entro)
	client.enviar(tipoData, 1, []byte("pendiente"))
	esperarCondicion(t, func() bool { return srv.bytesEntrada.Load() == 9 })
	_ = client.ws.Close()
	esperarFin(t, salio)
	esperarCondicion(t, func() bool { return srv.bytesEntrada.Load() == 0 && len(srv.conexiones) == 0 && len(srv.tokens) == 0 })
}

func TestDialPruebaSiguienteDireccionValidada(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	srv.resolver = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("2606:4700:4700::1111")}, {IP: net.ParseIP("93.184.216.34")}}, nil
	}
	var diales atomic.Int64
	srv.dialer = func(_ context.Context, _ string, addr string) (net.Conn, error) {
		diales.Add(1)
		if addr == "[2606:4700:4700::1111]:443" {
			return nil, net.ErrClosed
		}
		if addr != "93.184.216.34:443" {
			return nil, net.ErrClosed
		}
		a, b := net.Pipe()
		go func() {
			defer b.Close()
			buf := make([]byte, 16)
			n, e := b.Read(buf)
			if e == nil {
				_, _ = b.Write(buf[:n])
			}
		}()
		return a, nil
	}
	s := httptest.NewServer(srv)
	defer s.Close()
	cl := abrirCliente(t, s.URL, origenProduccion)
	cl.leer()
	cl.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	cl.enviar(tipoData, 1, []byte("eco"))
	p := cl.leer()
	if p.tipo != tipoData || string(p.carga) != "eco" || diales.Load() != 2 {
		t.Fatalf("no probó segundo destino: %+v diales=%d", p, diales.Load())
	}
}

func TestRutaWISPCanonicaSinEscapeNiQuery(t *testing.T) {
	s, url := servidorPruebaProduccion(t)
	defer s.Close()
	for _, ruta := range []string{"/%77isp/", "/wisp%2F", "/wisp/?x=1", "/wisp/?"} {
		t.Run(ruta, func(t *testing.T) {
			resp, e := intentarHandshakeRuta(t, url, origenProduccion, ruta)
			if e == nil || resp == nil || resp.StatusCode != 404 {
				t.Fatalf("ruta no canónica aceptada: %s resp=%v err=%v", ruta, resp, e)
			}
		})
	}
}
