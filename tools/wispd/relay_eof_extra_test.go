package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type lecturaGuion struct {
	carga []byte
	err   error
}
type redGuion struct {
	net.Conn
	lecturas       []lecturaGuion
	posicion       int
	escrituras     atomic.Int64
	leidas         atomic.Int64
	errorEscritura error
}

func (r *redGuion) Read(dst []byte) (int, error) {
	if r.posicion >= len(r.lecturas) {
		return 0, io.EOF
	}
	p := r.lecturas[r.posicion]
	r.posicion++
	r.leidas.Add(1)
	return copy(dst, p.carga), p.err
}
func (r *redGuion) Write(src []byte) (int, error) {
	r.escrituras.Add(1)
	if r.errorEscritura != nil {
		return 0, r.errorEscritura
	}
	return len(src), nil
}
func guion(t *testing.T, lecturas ...lecturaGuion) *redGuion {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
	return &redGuion{Conn: a, lecturas: lecturas}
}
func esperarCondicion(t *testing.T, cond func() bool) {
	t.Helper()
	until := time.Now().Add(3 * time.Second)
	for time.Now().Before(until) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition not reached")
}
func comprobarCierre(t *testing.T, cl *clientePrueba, motivo byte) {
	t.Helper()
	p := cl.leer()
	if p.tipo != tipoClose || p.streamID != 1 || motivoDe(p) != motivo {
		t.Fatalf("expected CLOSE/%02x, got type=%02x stream=%d payload=%x", motivo, p.tipo, p.streamID, p.carga)
	}
}
func comprobarDatos(t *testing.T, cl *clientePrueba, datos []byte) {
	t.Helper()
	p := cl.leer()
	if p.tipo != tipoData || p.streamID != 1 || !bytes.Equal(p.carga, datos) {
		t.Fatalf("expected DATA len=%d, got type=%02x stream=%d len=%d", len(datos), p.tipo, p.streamID, len(p.carga))
	}
}

func TestEOFFIFOYCredito(t *testing.T) {
	c, cl := relayDirecto(t)
	uno := bytes.Repeat([]byte("A"), tamMaxDatos)
	dos := bytes.Repeat([]byte("B"), tamMaxDatos)
	tres := bytes.Repeat([]byte("C"), 501)
	r := guion(t, lecturaGuion{uno, nil}, lecturaGuion{dos, nil}, lecturaGuion{tres, io.EOF})
	f := flujoDirecto(t, c, r)
	f.recargarSalida(1)
	reader := lanzar(func() { c.leerRed(f) })
	// Primera trama en cola; la segunda espera crédito sin token global.
	esperarCondicion(t, func() bool { return len(f.salida) == 1 && r.leidas.Load() == 2 && len(c.srv.tokens) == 1 })
	writer := lanzar(func() { c.escribirRed(f) })
	comprobarDatos(t, cl, uno)
	esperarCondicion(t, func() bool { return len(c.srv.tokens) == 0 })
	select {
	case <-reader:
		t.Fatal("reader advanced without credit")
	default:
	}
	f.recargarSalida(1)
	comprobarDatos(t, cl, dos)
	esperarCondicion(t, func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.finLectura && f.creditoSalida == 0 })
	// El final n>0/EOF espera crédito; no admitir más escrituras al socket.
	c.escribirEntrada(f, []byte("after-EOF"))
	if r.escrituras.Load() != 0 {
		t.Fatal("accepted DATA after orderly EOF")
	}
	select {
	case <-reader:
		t.Fatal("EOF final bytes did not wait for credit")
	default:
	}
	f.recargarSalida(1)
	comprobarDatos(t, cl, tres)
	comprobarCierre(t, cl, motivoCierreVoluntario)
	esperarFin(t, reader)
	esperarFin(t, writer)
	if len(c.srv.tokens) != 0 {
		t.Fatal("token leak")
	}
	t.Logf("FIFO %d + %d + %d bytes with one credit at a time; no post-EOF input", len(uno), len(dos), len(tres))
}

func TestAbortoConContrapresion(t *testing.T) {
	for _, caso := range []string{"credito", "global", "cola", "EOF-con-DATA"} {
		t.Run(caso, func(t *testing.T) {
			c, cl := relayDirecto(t)
			frames := make([]lecturaGuion, cupoPorFlujo+3)
			for i := range frames {
				frames[i] = lecturaGuion{[]byte{byte(i + 1)}, nil}
			}
			if caso == "EOF-con-DATA" {
				frames = []lecturaGuion{{[]byte("first"), nil}, {[]byte("final"), io.EOF}}
			}
			r := guion(t, frames...)
			f := flujoDirecto(t, c, r)
			esperado := 0
			switch caso {
			case "credito", "EOF-con-DATA":
				f.recargarSalida(1)
			case "global":
				c.srv.tokens = make(chan struct{}, 1)
				c.srv.tokens <- struct{}{} // token de otro flujo, no se debe robar
				esperado = 1
			}
			reader := lanzar(func() { c.leerRed(f) })
			switch caso {
			case "credito", "EOF-con-DATA":
				esperarCondicion(t, func() bool { return len(f.salida) == 1 && r.leidas.Load() == 2 && len(c.srv.tokens) == 1 })
				if caso == "EOF-con-DATA" {
					esperarCondicion(t, func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.finLectura })
				}
			case "global":
				// El primer Read ocurrió, pero el semáforo global está saturado.
				esperarCondicion(t, func() bool { return r.leidas.Load() == 1 })
				if len(f.salida) != 0 {
					t.Fatal("queued without global token")
				}
			case "cola":
				esperarCondicion(t, func() bool { return len(f.salida) == cupoPorFlujo && len(c.srv.tokens) == cupoPorFlujo+1 })
			}
			c.cerrarFlujo(1, motivoCierreVoluntario, true)
			esperarFin(t, reader)
			writer := lanzar(func() { c.escribirRed(f) })
			comprobarCierre(t, cl, motivoCierreVoluntario) // no hay DATA encolados tras abortar
			esperarFin(t, writer)
			if len(c.srv.tokens) != esperado {
				t.Fatalf("tokens=%d want=%d", len(c.srv.tokens), esperado)
			}
			if esperado == 1 {
				<-c.srv.tokens
			}
		})
	}
}

func TestAbortoErrorRedYEscritura(t *testing.T) {
	t.Run("read-error", func(t *testing.T) {
		c, cl := relayDirecto(t)
		r := guion(t, lecturaGuion{[]byte("queued"), nil}, lecturaGuion{[]byte("partial"), errors.New("connection reset")})
		f := flujoDirecto(t, c, r)
		c.leerRed(f)
		writer := lanzar(func() { c.escribirRed(f) })
		comprobarCierre(t, cl, motivoErrorRed)
		esperarFin(t, writer)
		if len(c.srv.tokens) != 0 {
			t.Fatal("token leak")
		}
	})
	t.Run("write-error", func(t *testing.T) {
		c, cl := relayDirecto(t)
		r := guion(t)
		r.errorEscritura = errors.New("broken pipe")
		f := flujoDirecto(t, c, r)
		c.escribirEntrada(f, []byte("request"))
		c.leerRed(f)
		writer := lanzar(func() { c.escribirRed(f) })
		comprobarCierre(t, cl, motivoErrorRed)
		esperarFin(t, writer)
		if len(c.srv.tokens) != 0 {
			t.Fatal("token leak")
		}
	})
}
func TestAbortoDesconexionYEscrituraWS(t *testing.T) {
	for _, fallo := range []bool{false, true} {
		t.Run(fmt.Sprintf("write_failure=%v", fallo), func(t *testing.T) {
			c, _ := relayDirecto(t)
			r := guion(t, lecturaGuion{[]byte("one"), nil}, lecturaGuion{[]byte("two"), io.EOF})
			f := flujoDirecto(t, c, r)
			c.leerRed(f)
			if len(c.srv.tokens) != 2 {
				t.Fatal("expected two queued tokens")
			}
			if fallo { // fallo del socket real, no una devolución simulada de WriteMessage
				_ = c.ws.UnderlyingConn().Close()
			} else {
				c.terminar()
			}
			writer := lanzar(func() { c.escribirRed(f) })
			esperarFin(t, writer)
			select {
			case <-c.done:
			default:
				t.Fatal("connection not terminated")
			}
			if len(c.srv.tokens) != 0 {
				t.Fatal("token leak on disconnect")
			}
		})
	}
}

// Adaptador net.Conn de prueba que habla DATA WISP real sobre WebSocket.
// crypto/tls valida el certificado del servidor de prueba. El relay transporta
// bytes opacos, como ocurre en el navegador.
type clienteTunel struct {
	net.Conn
	cl       *clientePrueba
	restante []byte
	cerrados int
	datos    int
}

func (x *clienteTunel) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(x.restante) == 0 {
		if x.cerrados > 0 {
			return 0, io.EOF
		}
		_, msg, err := x.cl.ws.ReadMessage()
		if err != nil {
			return 0, err
		}
		for len(msg) > 0 {
			pa, rest, err := decodificarPaquete(msg)
			if err != nil {
				return 0, err
			}
			msg = rest
			if pa.streamID != 1 {
				return 0, fmt.Errorf("unexpected stream %d", pa.streamID)
			}
			switch pa.tipo {
			case tipoData:
				x.datos++
				x.restante = pa.carga
			case tipoContinue:
			case tipoClose:
				if motivoDe(pa) != motivoCierreVoluntario {
					return 0, fmt.Errorf("CLOSE/%02x", motivoDe(pa))
				}
				x.cerrados++
			default:
				return 0, fmt.Errorf("unexpected packet %02x", pa.tipo)
			}
		}
	}
	n := copy(p, x.restante)
	x.restante = x.restante[n:]
	return n, nil
}
func (x *clienteTunel) Write(p []byte) (int, error) {
	sent := 0
	for len(p) > 0 {
		n := min(len(p), tamMaxDatos)
		if err := x.cl.ws.WriteMessage(2, codificarPaquete(tipoData, 1, p[:n])); err != nil {
			return sent, err
		}
		sent += n
		p = p[n:]
	}
	return sent, nil
}
func (x *clienteTunel) Close() error { return x.cl.ws.Close() }
func (x *clienteTunel) SetDeadline(d time.Time) error {
	if err := x.cl.ws.SetReadDeadline(d); err != nil {
		return err
	}
	return x.cl.ws.SetWriteDeadline(d)
}
func (x *clienteTunel) SetReadDeadline(d time.Time) error  { return x.cl.ws.SetReadDeadline(d) }
func (x *clienteTunel) SetWriteDeadline(d time.Time) error { return x.cl.ws.SetWriteDeadline(d) }

func TestEOFRespuestaHTTPSMultiRegistro(t *testing.T) {
	body := make([]byte, 96*1024+713)
	for i := range body {
		body[i] = byte((i*19 + i/17) % 251)
	}
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/actual" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		w.Header().Set("Connection", "close")
		// Fuerza múltiples registros TLS, con un último registro de tamaño irregular.
		for off := 0; off < len(body); {
			n := min(8192, len(body)-off)
			_, _ = w.Write(body[off : off+n])
			off += n
			w.(http.Flusher).Flush()
		}
	}))
	defer upstream.Close()
	_, url := servidorPruebaInyectado(t, resolverFijo("93.184.216.34"),
		func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", upstream.Listener.Addr().String())
		})
	cl := abrirCliente(t, url, origenProduccion)
	if p := cl.leer(); p.tipo != tipoContinue || p.streamID != 0 {
		t.Fatal("initial CONTINUE missing")
	}
	cl.connect(1, tipoFlujoTCP, "repo1.maven.org", 443)
	wrapper := &clienteTunel{Conn: cl.ws.UnderlyingConn(), cl: cl}
	roots := x509.NewCertPool()
	roots.AddCert(upstream.Certificate())
	tlsConn := tls.Client(wrapper, &tls.Config{RootCAs: roots, ServerName: "example.com", MinVersion: tls.VersionTLS12})
	_ = wrapper.SetDeadline(time.Now().Add(8 * time.Second))
	if err := tlsConn.Handshake(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(tlsConn, "GET /actual HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(tlsConn)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || resp.ContentLength != int64(len(body)) || !bytes.Equal(got, body) {
		t.Fatalf("HTTPS mismatch status=%d length=%d received=%d sha=%x want=%x", resp.StatusCode, resp.ContentLength, len(got), sha256.Sum256(got), sha256.Sum256(body))
	}
	// Lee el close_notify autenticado de TLS y después el CLOSE WISP.
	if b, err := io.ReadAll(br); err != nil || len(b) != 0 {
		t.Fatalf("TLS termination payload=%d error=%v", len(b), err)
	}
	if _, err := io.ReadAll(wrapper); err != nil {
		t.Fatalf("WISP termination: %v", err)
	}
	if wrapper.cerrados != 1 || wrapper.datos < 3 {
		t.Fatalf("close=%d DATA frames=%d", wrapper.cerrados, wrapper.datos)
	}
	t.Logf("HTTPS 200 byte-exact body=%d sha256=%x WISP DATA frames=%d CLOSE/02=%d; cert verified", len(got), sha256.Sum256(got), wrapper.datos, wrapper.cerrados)
}

func TestAbortoWSMientrasProductorEsperaCredito(t *testing.T) {
	c, _ := relayDirecto(t)
	r := guion(t, lecturaGuion{[]byte("first"), nil}, lecturaGuion{[]byte("final"), io.EOF})
	f := flujoDirecto(t, c, r)
	f.recargarSalida(1)
	reader := lanzar(func() { c.leerRed(f) })
	esperarCondicion(t, func() bool { return len(f.salida) == 1 && r.leidas.Load() == 2 && len(c.srv.tokens) == 1 })
	_ = c.ws.UnderlyingConn().Close()
	writer := lanzar(func() { c.escribirRed(f) })
	esperarFin(t, reader)
	esperarFin(t, writer)
	if len(c.srv.tokens) != 0 {
		t.Fatal("token leak while producer waits")
	}
	select {
	case <-c.done:
	default:
		t.Fatal("connection not aborted")
	}
}

func TestAbortoAntesDeEscribirEnWS(t *testing.T) {
	c, cl := relayDirecto(t)
	r := guion(t, lecturaGuion{[]byte("first"), nil}, lecturaGuion{[]byte("final"), io.EOF})
	f := flujoDirecto(t, c, r)
	c.leerRed(f)
	c.escribe.Lock()
	writer := lanzar(func() { c.escribirRed(f) })
	// El escritor sacó un paquete pero aún no puede empezar a escribir.
	esperarCondicion(t, func() bool { return len(f.salida) == 1 })
	c.cerrarFlujo(f.id, motivoCierreVoluntario, true)
	c.escribe.Unlock()
	comprobarCierre(t, cl, motivoCierreVoluntario)
	esperarFin(t, writer)
	if len(c.srv.tokens) != 0 {
		t.Fatal("reserved token leaked")
	}
}

func TestDesconexionDuranteDial(t *testing.T) {
	c, _ := relayDirecto(t)
	c.srv.resolver = resolverFijo("93.184.216.34")
	a, b := net.Pipe()
	defer b.Close()
	entered, release := make(chan struct{}), make(chan struct{})
	c.srv.dialer = func(context.Context, string, string) (net.Conn, error) {
		close(entered)
		<-release
		return a, nil
	}
	carga := append([]byte{tipoFlujoTCP, 0xbb, 0x01}, []byte("repo1.maven.org")...)
	opening := lanzar(func() { c.abrirFlujo(1, carga) })
	esperarFin(t, entered)
	c.terminar()
	close(release)
	esperarFin(t, opening)
	esperarFin(t, lanzar(c.escritores.Wait))
	_ = b.SetWriteDeadline(time.Now().Add(time.Second))
	if _, err := b.Write([]byte("late-connection")); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("late dial not closed: %v", err)
	}
	c.mu.Lock()
	remaining := len(c.flujos)
	c.mu.Unlock()
	if remaining != 0 || len(c.srv.tokens) != 0 {
		t.Fatal("flow or token left on late dial")
	}
}

func TestEOFMultiplexadoNoLiberaTokensAjenos(t *testing.T) {
	c, cl := relayDirecto(t)
	r1 := guion(t, lecturaGuion{[]byte("cancelled"), io.EOF})
	f1 := flujoDirecto(t, c, r1)
	r2 := guion(t, lecturaGuion{[]byte("kept"), io.EOF})
	f2 := nuevoFlujo(2, tipoFlujoTCP)
	f2.conn = r2
	c.flujos[2] = f2
	c.leerRed(f1)
	c.leerRed(f2)
	if len(c.srv.tokens) != 2 {
		t.Fatal("expected both queued")
	}
	c.cerrarFlujo(1, motivoCierreVoluntario, true)
	writer1 := lanzar(func() { c.escribirRed(f1) })
	comprobarCierre(t, cl, motivoCierreVoluntario)
	esperarFin(t, writer1)
	if len(c.srv.tokens) != 1 {
		t.Fatalf("other stream token lost: %d", len(c.srv.tokens))
	}
	writer2 := lanzar(func() { c.escribirRed(f2) })
	p := cl.leer()
	if p.streamID != 2 || p.tipo != tipoData || string(p.carga) != "kept" {
		t.Fatalf("second stream DATA: %+v", p)
	}
	p = cl.leer()
	if p.streamID != 2 || p.tipo != tipoClose || motivoDe(p) != motivoCierreVoluntario {
		t.Fatalf("second stream CLOSE: %+v", p)
	}
	esperarFin(t, writer2)
	if len(c.srv.tokens) != 0 {
		t.Fatal("second stream token leaked")
	}
}
