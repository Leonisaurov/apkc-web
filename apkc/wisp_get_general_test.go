package main

// Falsificación del nivel general sin red: el transporte se sirve sobre net.Pipe.
// Ningún caso abre un socket ni habla con el relay.

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

// peticionGeneralDePrueba genera un bundle PEM válido y su huella exacta, para
// que el caso positivo pase la frontera de CAs sin depender de ficheros ni de red.
func peticionGeneralDePrueba(t *testing.T, direccion string) peticionRedGeneral {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("no se pudo generar la clave de prueba: %v", err)
	}
	plantilla := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "CA de prueba"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatalf("no se pudo crear el certificado de prueba: %v", err)
	}
	bundle := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	suma := sha256.Sum256(bundle)
	return peticionRedGeneral{
		Nivel:  "general",
		Relay:  relayPropioGeneralWISP,
		URL:    direccion,
		PEM:    string(bundle),
		Huella: hex.EncodeToString(suma[:]),
	}
}

// transporteGeneralFalso sirve una respuesta HTTP real por net.Pipe y deja la
// primera línea del GET en un canal, para comprobar qué se pidió.
func transporteGeneralFalso(cuerpo string, codigo int, razon string, primeraLinea chan<- string) obtenerRedGeneral {
	return func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
		cliente, servidor := net.Pipe()
		defer cliente.Close()
		go func() {
			defer servidor.Close()
			lector := bufio.NewReader(servidor)
			linea, err := lector.ReadString('\n')
			if err != nil {
				return
			}
			if primeraLinea != nil {
				primeraLinea <- linea
			}
			for {
				linea, err = lector.ReadString('\n')
				if err != nil || linea == "\r\n" || linea == "\n" {
					break
				}
			}
			_, _ = fmt.Fprintf(servidor,
				"HTTP/1.1 %d %s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
				codigo, razon, len(cuerpo), cuerpo)
		}()
		return getHTTPGeneral(cliente, host, ruta)
	}
}

// TestWispGeneralEntregaCuerpoRealDelTransporte comprueba que el cuerpo, el
// código y las cabeceras vienen de la respuesta leída, no de un valor inventado.
func TestWispGeneralEntregaCuerpoRealDelTransporte(t *testing.T) {
	const direccion = "https://ejemplo.invalid/datos"
	const cuerpo = "cuerpo real entregado por el transporte"
	peticion := peticionGeneralDePrueba(t, direccion)
	primeraLinea := make(chan string, 1)
	obtener := transporteGeneralFalso(cuerpo, 200, "OK", primeraLinea)

	salida, err := resolverRedGeneral(peticion, obtener)
	if err != nil {
		t.Fatalf("la petición válida fue rechazada: %v", err)
	}
	if salida.URL != direccion {
		t.Errorf("url=%q; se esperaba %q", salida.URL, direccion)
	}
	if salida.Estado != "entregada" {
		t.Errorf("estado=%q; se esperaba %q", salida.Estado, "entregada")
	}
	if salida.Codigo != 200 {
		t.Errorf("codigo=%d; se esperaba 200", salida.Codigo)
	}
	if salida.Cuerpo != cuerpo {
		t.Errorf("cuerpo=%q; se esperaba %q", salida.Cuerpo, cuerpo)
	}
	if salida.Cabeceras["Content-Type"] != "text/plain" {
		t.Errorf("cabeceras=%v; se esperaba Content-Type text/plain", salida.Cabeceras)
	}
	select {
	case linea := <-primeraLinea:
		if linea != "GET /datos HTTP/1.1\r\n" {
			t.Errorf("primera línea del GET=%q; se esperaba %q", linea, "GET /datos HTTP/1.1\r\n")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("el transporte no recibió la petición")
	}
}

// TestWispGeneralRechazaSinEntregarCuerpo pasa los cinco rechazos de política:
// relay ajeno, IP literal, puerto 80 y huella incorrecta, más un nivel ajeno.
// En todos, error, salida vacía y el transporte permanece intacto.
func TestWispGeneralRechazaSinEntregarCuerpo(t *testing.T) {
	casos := []struct {
		nombre  string
		cambiar func(*peticionRedGeneral)
	}{
		{"nivel ajeno", func(p *peticionRedGeneral) { p.Nivel = "maven" }},
		{"relay ajeno", func(p *peticionRedGeneral) { p.Relay = "wss://wisp.mercurywork.shop/wisp/" }},
		{"IP literal", func(p *peticionRedGeneral) { p.URL = "https://127.0.0.1/datos" }},
		{"puerto 80", func(p *peticionRedGeneral) { p.URL = "https://ejemplo.invalid:80/datos" }},
		{"huella incorrecta", func(p *peticionRedGeneral) { p.Huella = strings.Repeat("0", 64) }},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := peticionGeneralDePrueba(t, "https://ejemplo.invalid/datos")
			caso.cambiar(&peticion)
			llamado := false
			obtener := func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
				llamado = true
				return respuestaHTTPGeneral{Cuerpo: []byte("cuerpo inventado")}, nil
			}
			salida, err := resolverRedGeneral(peticion, obtener)
			if err == nil {
				t.Fatal("se aceptó una petición que debía rechazarse")
			}
			if salida.Cuerpo != "" {
				t.Errorf("cuerpo=%q; un rechazo no debe entregar cuerpo", salida.Cuerpo)
			}
			if salida.URL != "" || salida.Estado != "" || salida.Codigo != 0 || salida.Cuerpo != "" || len(salida.Cabeceras) != 0 {
				t.Errorf("salida=%+v; un rechazo debe dejar la salida vacía", salida)
			}
			if llamado {
				t.Error("se llamó al transporte con una petición rechazada")
			}
		})
	}
}

// TestWispGeneralLineaDesdeEnv comprueba que la línea de stdout tiene la marca
// y exactamente los campos que el intérprete lee de APKC_RED_RESPUESTAS.
func TestWispGeneralLineaDesdeEnv(t *testing.T) {
	const direccion = "https://ejemplo.invalid/datos"
	const cuerpo = "respuesta de la página"
	peticion := peticionGeneralDePrueba(t, direccion)
	crudo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatalf("no se pudo serializar la petición: %v", err)
	}
	t.Setenv("APKC_WISP_REQ", string(crudo))
	linea, err := redGeneralDesdeEnv(transporteGeneralFalso(cuerpo, 201, "Created", nil))
	if err != nil {
		t.Fatalf("redGeneralDesdeEnv falló: %v", err)
	}
	if !strings.HasPrefix(linea, marcaWispGet) {
		t.Fatalf("la línea %q no empieza por %q", linea, marcaWispGet)
	}
	var salida salidaRedGeneral
	if err := json.Unmarshal([]byte(strings.TrimPrefix(linea, marcaWispGet)), &salida); err != nil {
		t.Fatalf("el JSON de salida no es válido: %v", err)
	}
	if salida.Cuerpo != cuerpo || salida.Codigo != 201 || salida.URL != direccion {
		t.Errorf("salida=%+v; se esperaban url %q, código 201 y cuerpo %q", salida, direccion, cuerpo)
	}
}
