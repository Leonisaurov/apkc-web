//go:build js && wasm

package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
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
	t.Log(fmt.Sprintf("WebSocket real, TLS verificado, HTTP de longitud y chunked, truncamiento y nombre rechazados"))
}
