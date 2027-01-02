//go:build js && wasm

package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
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
