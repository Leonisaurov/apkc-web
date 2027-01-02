//go:build js && wasm

package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"
)

// El servidor de pruebas de tools/wispd suministra esta configuración por
// go.env únicamente al navegador aislado. No se habilitan relays externos.
func TestWISPNavegadorRelayReal(t *testing.T) {
	relay := os.Getenv("APKC_WISP_BROWSER_FIXTURE")
	if relay == "" {
		t.Skip("requiere el relay local de la prueba de navegador")
	}
	u, err := url.Parse(relay)
	if err != nil || u.Scheme != "ws" || u.Hostname() != "127.0.0.1" || u.Path != "/wisp-general/" {
		t.Fatal("fixture no local")
	}
	root, err := base64.StdEncoding.DecodeString(os.Getenv("APKC_WISP_BROWSER_CA"))
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(root)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	cfg := NuevaConfigWISP()
	cfg.Habilitado = true
	cfg.Relay = relay
	cfg.PermitirRelaysPersonalizados = true
	cfg.PermitirDestinosPersonalizados = true
	cfg.DestinosExtra = []string{"example.com:443"}
	cfg.RootCAs = pool
	cfg.Plazo = 10 * time.Second
	c, err := ConectarWISP(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	want := make([]byte, 96*1024+713)
	for i := range want {
		want[i] = byte((i*19 + i/17) % 251)
	}
	for _, path := range []string{"/largo", "/chunked", "/truncado"} {
		t.Run(path, func(t *testing.T) {
			conn, e := AbrirTLSWISP(c, "example.com", 443, cfg)
			if e != nil {
				t.Fatal(e)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
			got, e := getHTTPGeneral(conn, "example.com", path)
			if path == "/truncado" {
				if e == nil || len(got.Cuerpo) != 0 {
					t.Fatalf("se aceptó el cuerpo truncado: %d bytes, %v", len(got.Cuerpo), e)
				}
				return
			}
			if e != nil || got.Codigo != 200 || !bytes.Equal(got.Cuerpo, want) {
				t.Fatalf("HTTP %s: status=%d bytes=%d err=%v", path, got.Codigo, len(got.Cuerpo), e)
			}
			t.Logf("HTTP %s: %d bytes, SHA-256 %x", path, len(got.Cuerpo), sha256.Sum256(got.Cuerpo))
		})
	}
	if conn, e := AbrirTLSWISP(c, "repo.maven.apache.org", 443, cfg); e == nil {
		_ = conn.Close()
		t.Fatal("certificado de nombre distinto aceptado")
	}
	sinConfianza := cfg
	sinConfianza.RootCAs = x509.NewCertPool()
	if conn, e := AbrirTLSWISP(c, "example.com", 443, sinConfianza); e == nil {
		_ = conn.Close()
		t.Fatal("certificado sin CA confiable aceptado")
	}
	if os.Getenv("APKC_WISP_BROWSER_MAVEN") == "true" {
		mavenCfg := cfg
		mavenCfg.Relay = strings.TrimSuffix(relay, "wisp-general/") + "wisp/"
		mavenCfg.PermitirDestinosPersonalizados = false
		mavenCfg.DestinosExtra = nil
		mc, e := ConectarWISP(mavenCfg)
		if e != nil {
			t.Fatal(e)
		}
		defer mc.Cerrar()
		artefacto, e := obtenerConConn(func() (net.Conn, error) {
			conn, e := AbrirTLSWISP(mc, "repo1.maven.org", 443, mavenCfg)
			if e == nil {
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
			}
			return conn, e
		}, "org.jetbrains.kotlin:kotlin-stdlib:1.9.0")
		if e != nil || artefacto.SHA256 != "35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e" || len(artefacto.Bytes) != 1708006 {
			t.Fatalf("Maven real en fixture: bytes=%d hash=%s err=%v", len(artefacto.Bytes), artefacto.SHA256, e)
		}
		t.Logf("Maven fixture auténtica: %d bytes SHA-256 %s", len(artefacto.Bytes), artefacto.SHA256)
	}
	for _, atasco := range []bool{false, true} {
		t.Run(fmt.Sprintf("carga-multiplexada/atasco=%t", atasco), func(t *testing.T) {
			// Una sesión fresca por variante: el relay limita también
			// el número acumulado de CONNECT, no solo los flujos activos.
			c, e := ConectarWISP(cfg)
			if e != nil {
				t.Fatal(e)
			}
			defer c.Cerrar()
			var lento net.Conn
			var f *flujoWISP
			if atasco {
				lento, e = AbrirTLSWISP(c, "example.com", 443, cfg)
				if e != nil {
					t.Fatal(e)
				}
				defer lento.Close()
				f = lento.(*tls.Conn).NetConn().(*flujoWISP)
				if _, e := fmt.Fprint(lento, "GET /atascado HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n"); e != nil {
					t.Fatal(e)
				}
			}
			const sanos = 4
			type resultado struct {
				bytes int
				err   error
			}
			resultados := make(chan resultado, sanos)
			carga := bytes.Repeat(want, (2<<20)/len(want)+1)[:2<<20]
			inicio := time.Now()
			var antes, despues runtime.MemStats
			runtime.ReadMemStats(&antes)
			for i := 0; i < sanos; i++ {
				go func() {
					conn, e := AbrirTLSWISP(c, "example.com", 443, cfg)
					if e != nil {
						resultados <- resultado{err: e}
						return
					}
					_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
					got, e := getHTTPGeneral(conn, "example.com", "/carga")
					if e == nil && (got.Codigo != 200 || !bytes.Equal(got.Cuerpo, carga)) {
						e = fmt.Errorf("cuerpo incorrecto")
					}
					_ = conn.Close()
					resultados <- resultado{len(got.Cuerpo), e}
				}()
			}
			if atasco {
				select {
				case <-f.cerrada:
				case <-time.After(30 * time.Second):
					t.Fatal("el flujo sin lector no se cerró")
				}
				if !errors.Is(f.comprobarAbierta(), ErrColaDesbordada) {
					t.Fatalf("flujo lento: %v", f.comprobarAbierta())
				}
				if n := bytesEnCola(f.cola); n > topeBytesFlujoWISP || n == 0 {
					t.Fatalf("cola lenta: %d", n)
				} else {
					t.Logf("cola lenta: %d B (tope %d)", n, topeBytesFlujoWISP)
				}
			}
			for i := 0; i < sanos; i++ {
				select {
				case r := <-resultados:
					if r.err != nil || r.bytes != len(carga) {
						t.Fatalf("flujo sano: %d B, %v", r.bytes, r.err)
					}
				case <-time.After(30 * time.Second):
					t.Fatal("flujo sano bloqueado")
				}
			}
			if atasco {
				if e := lento.Close(); e != nil {
					t.Logf("cierre TLS lento: %v", e)
				}
			}
			if n := c.topeGlobal.enUso(); n != 0 {
				t.Fatalf("reservas tras cierre: %d", n)
			}
			conn, e := AbrirTLSWISP(c, "example.com", 443, cfg)
			if e != nil {
				t.Fatal(e)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
			got, e := getHTTPGeneral(conn, "example.com", "/largo")
			if e != nil || got.Codigo != 200 || !bytes.Equal(got.Cuerpo, want) {
				t.Fatalf("recuperación: %d %v", len(got.Cuerpo), e)
			}
			_ = conn.Close()
			if n := c.topeGlobal.enUso(); n != 0 {
				t.Fatalf("reservas tras recuperación: %d", n)
			}
			runtime.ReadMemStats(&despues)
			t.Logf("atasco=%t, %d flujos sanos, %d B exactos y recuperación en la misma sesión; tiempo=%s TotalAlloc=%d B", atasco, sanos, sanos*len(carga), time.Since(inicio), despues.TotalAlloc-antes.TotalAlloc)
		})
	}
	t.Run("subida-contrapresion", func(t *testing.T) {
		cfgSubida := cfg
		cfgSubida.DestinosExtra = append([]string(nil), cfg.DestinosExtra...)
		cfgSubida.DestinosExtra = append(cfgSubida.DestinosExtra, "subida.fixture.test:443")
		c, e := ConectarWISP(cfgSubida)
		if e != nil {
			t.Fatal(e)
		}
		defer c.Cerrar()
		lento, e := c.AbrirTCPAutorizado(cfgSubida, "subida.fixture.test", 443)
		if e != nil {
			t.Fatal(e)
		}
		defer lento.Close()
		datos := bytes.Repeat(want, (8<<20)/len(want)+1)[:8<<20]
		_ = lento.SetWriteDeadline(time.Now().Add(3 * time.Second))
		type escrito struct {
			n int
			e error
		}
		fin := make(chan escrito, 1)
		go func() { n, e := lento.Write(datos); fin <- escrito{n, e} }()
		f := lento.(*flujoWISP)
		comienzo := time.Now()
		for {
			f.mu.Lock()
			sinCredito := f.credito == 0
			f.mu.Unlock()
			if sinCredito {
				break
			}
			if time.Since(comienzo) > 2*time.Second {
				t.Fatal("el escritor no agotó su ventana de crédito")
			}
			time.Sleep(2 * time.Millisecond)
		}
		select {
		case r := <-fin:
			t.Fatalf("escritor terminó antes del hermano: %d %v", r.n, r.e)
		default:
		}
		inicioHermano := time.Now()

		// El otro flujo HTTPS debe progresar mientras el escritor está
		// limitado por el destino; el receptor no se libera aún.
		sano, e := AbrirTLSWISP(c, "example.com", 443, cfgSubida)
		if e != nil {
			t.Fatal(e)
		}
		_ = sano.SetDeadline(time.Now().Add(5 * time.Second))
		got, e := getHTTPGeneral(sano, "example.com", "/largo")
		_ = sano.Close()
		if e != nil || got.Codigo != 200 || !bytes.Equal(got.Cuerpo, want) {
			t.Fatalf("hermano bloqueado/corrupto: %d %v", len(got.Cuerpo), e)
		}
		t.Logf("hermano TLS terminó durante crédito agotado en %s", time.Since(inicioHermano))
		select {
		case r := <-fin:
			t.Fatalf("hermano no progresó antes del plazo del escritor: %d %v", r.n, r.e)
		default:
		}
		var parcial escrito
		select {
		case parcial = <-fin:
		case <-time.After(5 * time.Second):
			t.Fatal("Write no respetó plazo")
		}
		if parcial.n <= 0 || parcial.n >= len(datos) || !errors.Is(parcial.e, os.ErrDeadlineExceeded) {
			t.Fatalf("escritura con atasco: %d/%d %v", parcial.n, len(datos), parcial.e)
		}
		// Señal de recuperación via otra petición HTTPS en la misma sesión.
		sano, e = AbrirTLSWISP(c, "example.com", 443, cfgSubida)
		if e != nil {
			t.Fatal(e)
		}
		_ = sano.SetDeadline(time.Now().Add(5 * time.Second))
		got, e = getHTTPGeneral(sano, "example.com", "/reanudar-subida")
		_ = sano.Close()
		if e != nil || got.Codigo != 200 || !bytes.Equal(got.Cuerpo, want) {
			t.Fatalf("no se reanudó destino: %v", e)
		}
		_ = lento.SetDeadline(time.Now().Add(20 * time.Second))
		n, e := lento.Write(datos[parcial.n:])
		if e != nil || n+parcial.n != len(datos) {
			t.Fatalf("reanudación: %d+%d %v", parcial.n, n, e)
		}
		h := sha256.Sum256(datos)
		respuesta := make([]byte, len(h))
		if _, e := io.ReadFull(lento, respuesta); e != nil || !bytes.Equal(respuesta, h[:]) {
			t.Fatalf("SHA256 subida: %x %v", respuesta, e)
		}
		_ = lento.Close()
		if n := c.topeGlobal.enUso(); n != 0 {
			t.Fatalf("reservas de subida: %d", n)
		}
		t.Logf("subida íntegra %d B SHA-256 %x; plazo parcial %d B; hermano TLS %d B y mismo flujo recuperado", len(datos), h, parcial.n, len(want))
	})

	t.Run("bufferedAmount-real", func(t *testing.T) {
		cfgPausa := cfg
		cfgPausa.Relay = strings.TrimSuffix(relay, "wisp-general/") + "transporte-pausado/"
		tp, e := AbrirWebSocketWISP(cfgPausa)
		if e != nil {
			t.Fatal(e)
		}
		defer tp.Cerrar()
		tr := tp.(*transporteWebSocket)
		trama := make([]byte, tamMaxDatosWISP+cabeceraWISP)
		copy(trama, want)
		h := sha256.New()
		pico := 0
		inicio := time.Now()
		for i := 0; i < 512; i++ {
			binary.LittleEndian.PutUint32(trama, uint32(i))
			h.Write(trama)
			if e := tp.Enviar(trama); e != nil {
				t.Fatalf("envío %d: %v", i, e)
			}
			pico = max(pico, tr.ws.Get("bufferedAmount").Int())
		}
		got, e := tp.Recibir()
		if e != nil || !bytes.Equal(got, h.Sum(nil)) {
			t.Fatalf("integridad de transporte: %x %v", got, e)
		}
		t.Logf("bufferedAmount real pico=%d B umbral=%d B; %d B exactos SHA-256 %x en %s", pico, umbralBufferWISP, 512*len(trama), got, time.Since(inicio))
		if pico < umbralBufferWISP/2 {
			t.Fatalf("no se ejercitó la contrapresión real: %d B", pico)
		}
		if pico > umbralBufferWISP {
			t.Fatalf("bufferedAmount sobrepasa cota: %d > %d", pico, umbralBufferWISP)
		}
	})

	t.Run("ciclo-vida", func(t *testing.T) {
		runtime.GC()
		var antes, despues runtime.MemStats
		runtime.ReadMemStats(&antes)
		goroutines := runtime.NumGoroutine()
		for ronda := 0; ronda < 12; ronda++ {
			func() {
				c, e := ConectarWISP(cfg)
				if e != nil {
					t.Fatal(e)
				}
				defer c.Cerrar()
				// Presupuesto deliberadamente pequeño para que una sola
				// reserva huérfana afecte a otra descarga de esta sesión.
				c.topeGlobal = nuevoTopeBytes(3 << 20)
				p := abandonarDescargaWISPNavegador(t, c, cfg)
				esperarReservaWISPRecogida(t, c.topeGlobal, p)
				conn, e := AbrirTLSWISP(c, "example.com", 443, cfg)
				if e != nil {
					t.Fatal(e)
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				got, e := getHTTPGeneral(conn, "example.com", "/carga")
				carga := bytes.Repeat(want, (2<<20)/len(want)+1)[:2<<20]
				if e != nil || got.Codigo != 200 || !bytes.Equal(got.Cuerpo, carga) {
					t.Fatalf("flujo nuevo ronda %d: %d %v", ronda, len(got.Cuerpo), e)
				}
				_ = conn.Close()
				if u, r, n := estadoReservaWISP(c.topeGlobal); u != 0 || r != 0 || n != 0 {
					t.Fatalf("reserva final de ronda %d: %d/%d/%d", ronda, u, r, n)
				}
				tr := c.transporte.(*transporteWebSocket)
				_ = c.Cerrar()
				_ = c.Cerrar()
				if len(tr.manejadores) != 0 {
					t.Fatal("manejadores retenidos")
				}
				for _, nombre := range []string{"onopen", "onmessage", "onclose", "onerror"} {
					if !tr.ws.Get(nombre).IsNull() {
						t.Fatalf("manejador %s vivo al cerrar", nombre)
					}
				}
				tr.colaMu.Lock()
				pendientes := tr.bytesCola != 0 || len(tr.cola) != 0
				tr.colaMu.Unlock()
				if pendientes {
					t.Fatal("recepción pendiente tras cerrar")
				}
				limite := time.Now().Add(3 * time.Second)
				for tr.ws.Get("readyState").Int() != 3 {
					if time.Now().After(limite) {
						t.Fatal("WebSocket no cerrado")
					}
					time.Sleep(5 * time.Millisecond)
				}
			}()
		}
		runtime.GC()
		runtime.ReadMemStats(&despues)
		t.Logf("ciclo-vida 12 sesiones, 12 descargas abandonadas recogidas y 12 íntegras de 2097152 B; manejadores/colas/sockets cerrados; heap Go antes/después=%d/%d B, goroutines antes/después=%d/%d", antes.HeapAlloc, despues.HeapAlloc, goroutines, runtime.NumGoroutine())
	})

	t.Run("connect-ambiguo", func(t *testing.T) {
		// Se usa el WebSocket del motor y el relay reales, inyectando
		// únicamente el resultado ambiguo de Enviar tras el primer CONNECT.
		ambigua := cfg
		ambigua.DestinosExtra = []string{"example.com:443", "connect.fixture.test:443"}
		ws, e := AbrirWebSocketWISP(ambigua)
		if e != nil {
			t.Fatal(e)
		}
		tr := &transporteWISPConnectAmbiguo{TransporteWISP: ws, entrado: make(chan uint32, 1), resolver: make(chan error, 1)}
		ac := NuevoClienteWISP(&transporteWISPConnectAmbiguoPropio{tr})
		defer ac.Cerrar()
		fallo := errors.New("resultado ambiguo tras CONNECT real")
		defer func() {
			select {
			case tr.resolver <- fallo:
			default:
			}
		}()
		fin := make(chan error, 1)
		go func() {
			conn, e := ac.AbrirTCPAutorizado(ambigua, "connect.fixture.test", 443)
			if conn != nil {
				_ = conn.Close()
			}
			fin <- e
		}()
		var id uint32
		select {
		case id = <-tr.entrado:
		case <-time.After(5 * time.Second):
			t.Fatal("CONNECT no salió al relay")
		}
		flujo := ac.flujo(id)
		if flujo == nil {
			t.Fatal("CONNECT sin flujo local")
		}
		limite := time.Now().Add(5 * time.Second)
		for ac.topeGlobal.enUso() != 64<<10 && time.Now().Before(limite) {
			time.Sleep(time.Millisecond)
		}
		if n := ac.topeGlobal.enUso(); n != 64<<10 {
			t.Fatalf("saludo TCP incompleto: %d", n)
		}
		tr.resolver <- fallo
		select {
		case e := <-fin:
			if !errors.Is(e, fallo) {
				t.Fatalf("error de apertura: %v", e)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("apertura no terminó")
		}
		verificarPresupuestoConnect(t, ac)
		runtime.KeepAlive(flujo)
		conn, e := AbrirTLSWISP(ac, "example.com", 443, ambigua)
		if e != nil {
			t.Fatal(e)
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		got, e := getHTTPGeneral(conn, "example.com", "/connect-sano")
		if e != nil || got.Codigo != 200 || string(got.Cuerpo) != "sano" {
			t.Fatalf("no se confirmó EOF TCP y hermano TLS sano: %d %q %v", got.Codigo, got.Cuerpo, e)
		}
		t.Log("CONNECT ambiguo real: 65536 B liberados sin GC, EOF TCP confirmado mientras hermano TLS sano sigue en la misma sesión")
	})
	t.Run("rechazo-sesion", func(t *testing.T) {
		rechazo := cfg
		rechazo.Relay = os.Getenv("APKC_WISP_BROWSER_RECHAZO")
		u, e := url.Parse(rechazo.Relay)
		if e != nil || u.Scheme != "ws" || u.Hostname() != "127.0.0.1" || u.Path != "/wisp-general/" {
			t.Fatal("fixture de rechazo no local")
		}
		rc, e := ConectarWISP(rechazo)
		if e != nil {
			t.Fatalf("no se recibió el WebSocket de rechazo: %v", e)
		}
		defer rc.Cerrar()
		conn, e := rc.AbrirTCPAutorizado(rechazo, "example.com", 443)
		if conn != nil {
			_ = conn.Close()
		}
		var cierre *errorCierreWISP
		if !errors.As(e, &cierre) || cierre.flujo != 0 || cierre.motivo != 0x49 {
			t.Fatalf("CLOSE/49 de sesión perdido: %v", e)
		}
		t.Log("CLOSE/49 del stream 0 conservado tras rechazo real")
	})
	t.Log("WebSocket real, TLS verificado, HTTP de longitud y chunked, truncamiento, nombre y CA incorrectos rechazados")
}

// Retorna solo una referencia débil, sin Close de la conexión TLS: después
// del EOF remoto la aplicación pierde el último propietario del flujo.
func abandonarDescargaWISPNavegador(t *testing.T, c *ClienteWISP, cfg ConfigWISP) weak.Pointer[colaBytes] {
	t.Helper()
	conn, e := AbrirTLSWISP(c, "example.com", 443, cfg)
	if e != nil {
		t.Fatal(e)
	}
	f := conn.(*tls.Conn).NetConn().(*flujoWISP)
	if _, e = fmt.Fprint(conn, "GET /carga HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n"); e != nil {
		t.Fatal(e)
	}
	limite := time.Now().Add(5 * time.Second)
	select {
	case <-f.cola.cerrada:
	case <-time.After(time.Until(limite)):
		t.Fatal("no llegó cierre remoto")
	}
	if !errors.Is(f.comprobarAbierta(), io.EOF) {
		t.Fatalf("cierre inesperado: %v", f.comprobarAbierta())
	}
	if u := c.topeGlobal.enUso(); u < 2<<20 {
		t.Fatalf("fixture no tiene carga pendiente: %d", u)
	}
	runtime.GC()
	if u := c.topeGlobal.enUso(); u < 2<<20 {
		t.Fatalf("GC liberó cola todavía alcanzable: %d", u)
	}
	p := weak.Make(f.cola)
	runtime.KeepAlive(conn)
	return p
}

// En esta prueba el WebSocket real entrega arrays nuevos, por lo que se
// conserva la ruta de adopción usada en producción, sin una segunda copia.
type transporteWISPConnectAmbiguoPropio struct{ *transporteWISPConnectAmbiguo }

func (*transporteWISPConnectAmbiguoPropio) mensajesPropiosWISP() {}
