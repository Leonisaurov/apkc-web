package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Ejecuta las goroutines reales del relay con un WebSocket real y controla
// el orden de productor y escritor sin añadir ganchos al código de producción.
func relayDirecto(t *testing.T) (*conexion, *clientePrueba) {
	t.Helper()
	ready := make(chan *websocket.Conn, 1)
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up := websocket.Upgrader{}
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		ready <- ws
	}))
	t.Cleanup(hs.Close)
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(hs.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	var ws *websocket.Conn
	select {
	case ws = <-ready:
	case <-time.After(time.Second):
		t.Fatal("upgrade timeout")
	}
	c := &conexion{srv: nuevoServidor(nil, 64, 8), ws: ws, done: make(chan struct{}), flujos: make(map[uint32]*flujo), privados: make(chan struct{}, cupoPrivadoSesion)}
	t.Cleanup(c.terminar)
	return c, &clientePrueba{t: t, ws: client}
}

func flujoDirecto(t *testing.T, c *conexion, conn net.Conn) *flujo {
	t.Helper()
	f := nuevoFlujo(1, tipoFlujoTCP)
	f.conn = conn
	c.flujos[f.id] = f
	t.Cleanup(func() { _ = conn.Close() })
	return f
}

func esperarFin(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("goroutine blocked")
	}
}

func lanzar(fn func()) <-chan struct{} {
	done := make(chan struct{})
	go func() { defer close(done); fn() }()
	return done
}

type ultimoConEOF struct {
	net.Conn
	datos     []byte
	entregado bool
}

func (s *ultimoConEOF) Read(dst []byte) (int, error) {
	if s.entregado {
		return 0, io.EOF
	}
	s.entregado = true
	return copy(dst, s.datos), io.EOF
}

func TestEOFOrdenadoEscritorDemorado(t *testing.T) {
	for _, juntos := range []bool{false, true} {
		name := "n-luego-EOF"
		if juntos {
			name = "n-y-EOF"
		}
		t.Run(name, func(t *testing.T) {
			c, cl := relayDirecto(t)
			local, remote := net.Pipe()
			defer remote.Close()
			final := bytes.Repeat([]byte{0x16, 0x03, 0x03, 0x00, 0x05}, 100)
			var conn net.Conn = local
			if juntos {
				conn = &ultimoConEOF{Conn: local, datos: final}
			} else {
				go func() { _, _ = remote.Write(final); _ = remote.Close() }()
			}
			f := flujoDirecto(t, c, conn)
			// El lector termina antes de que el escritor pueda ejecutarse.
			c.leerRed(f)
			writer := lanzar(func() { c.escribirRed(f) })
			p := cl.leer()
			if p.tipo != tipoData || p.streamID != 1 || !bytes.Equal(p.carga, final) {
				t.Fatalf("expected %d DATA bytes before CLOSE; first packet type=%02x payload=%x", len(final), p.tipo, p.carga)
			}
			p = cl.leer()
			if p.tipo != tipoClose || p.streamID != 1 || motivoDe(p) != motivoCierreVoluntario {
				t.Fatalf("expected CLOSE/02, got %+v", p)
			}
			esperarFin(t, writer)
			if len(c.srv.tokens) != 0 {
				t.Fatalf("global tokens left=%d", len(c.srv.tokens))
			}
			c.mu.Lock()
			_, exists := c.flujos[1]
			c.mu.Unlock()
			if exists {
				t.Fatal("stream not removed")
			}
			// Al terminar el escritor no debe quedar un segundo CLOSE.
			_ = cl.ws.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
			if _, extra, err := cl.ws.ReadMessage(); err == nil {
				t.Fatalf("unexpected extra packet: %x", extra)
			}
			t.Logf("DATA=%d first, CLOSE/02 exactly once, tokens=%d", len(final), len(c.srv.tokens))
		})
	}
}
