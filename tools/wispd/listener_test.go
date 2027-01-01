package main

import (
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestListenerAcotaSocketsAntesDeHTTP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := limitarListener(ln, 2)
	defer l.Close()
	var pares []net.Conn
	for i := 0; i < 3; i++ {
		c, err := net.DialTimeout("tcp", l.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		pares = append(pares, c)
		defer c.Close()
	}
	a, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	type resultado struct {
		c   net.Conn
		err error
	}
	tercero := make(chan resultado, 1)
	go func() { c, err := l.Accept(); tercero <- resultado{c, err} }()
	select {
	case r := <-tercero:
		if r.c != nil {
			r.c.Close()
		}
		t.Fatal("se admitió un tercer socket sin liberar los primeros")
	case <-time.After(50 * time.Millisecond):
	}
	_ = a.Close()
	_ = a.Close() // no devuelve una segunda plaza
	var c net.Conn
	select {
	case r := <-tercero:
		if r.err != nil {
			t.Fatal(r.err)
		}
		c = r.c
		defer c.Close()
	case <-time.After(time.Second):
		t.Fatal("no se recuperó el cupo al cerrar")
	}
	if len(l.huecos) != 2 {
		t.Fatalf("huecos reservados = %d", len(l.huecos))
	}
	// Accept ahora espera una plaza. Cerrar el listener debe desbloquearlo.
	cuarto := make(chan resultado, 1)
	go func() { c, err := l.Accept(); cuarto <- resultado{c, err} }()
	_ = l.Close()
	select {
	case r := <-cuarto:
		if r.c != nil {
			r.c.Close()
		}
		if !errors.Is(r.err, net.ErrClosed) {
			t.Fatalf("error de cierre: %v", r.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Accept bloqueado después de cerrar el listener")
	}
	_ = b.Close()
	_ = c.Close()
	if len(l.huecos) != 0 {
		t.Fatalf("plazas sin liberar = %d", len(l.huecos))
	}
}

// Camino HTTP/TLS/Upgrade real, con la CA de la fixture y sin InsecureSkipVerify.
func TestListenerWSSVerificado(t *testing.T) {
	allow, _ := nuevaAllowlist(false, nil, nil)
	s := nuevoServidor(allow, 64, 8)
	s.destinos = politicaPrueba // solo la fixture local, nunca en producción
	site := httptest.NewUnstartedServer(s)
	l := limitarListener(site.Listener, 4)
	site.Listener = l
	site.StartTLS()
	defer site.Close()
	d := websocket.Dialer{
		HandshakeTimeout: time.Second,
		TLSClientConfig:  site.Client().Transport.(*http.Transport).TLSClientConfig.Clone(),
	}
	if d.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("la CA de prueba no se verifica")
	}
	ws, _, err := d.Dial(urlWS(site.URL)+"/wisp/", http.Header{"Origin": {origenProduccion}})
	if err != nil {
		t.Fatalf("WSS: %v", err)
	}
	defer ws.Close()
	tlsConn, ok := ws.UnderlyingConn().(*tls.Conn)
	if !ok || len(tlsConn.ConnectionState().VerifiedChains) == 0 {
		t.Fatal("WSS sin cadena TLS verificada")
	}
	cl := &clientePrueba{t: t, ws: ws}
	p := cl.leer()
	if p.tipo != tipoContinue || p.streamID != 0 || creditoDe(p) != s.credito {
		t.Fatalf("crédito inicial WSS: %+v", p)
	}
	host, port := ecoTCP(t)
	cl.connect(1, tipoFlujoTCP, host, port)
	cl.enviar(tipoData, 1, []byte("wss"))
	p = cl.leer()
	if p.tipo != tipoData || p.streamID != 1 || string(p.carga) != "wss" {
		t.Fatalf("eco WSS: %+v", p)
	}
	_ = ws.Close()
	esperarCondicion(t, func() bool { return len(s.conexiones) == 0 })
}
