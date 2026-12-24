package main

// Falsificación del nivel general sin red: el transporte se sirve sobre net.Pipe.
// Ningún caso abre un socket ni habla con el relay.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	inicioPEMCas = "export const CAS_WISP_PEM = `"
	inicioHashJS = "export const CAS_WISP_SHA256 = \""
)

// bundleOficialDePrueba lee el bundle incrustado en studio/cas-wisp.js, comprueba
// que las tres huellas coinciden (la calculada, la del módulo y la del código)
// y lo escribe en un fichero temporal: es el mismo contrato que la página entrega
// por OPFS, sin red y sin meter el PEM en el entorno.
func bundleOficialDePrueba(t *testing.T) (string, []byte) {
	t.Helper()
	crudo, err := os.ReadFile("../studio/cas-wisp.js")
	if err != nil {
		t.Fatalf("no se pudo leer studio/cas-wisp.js: %v", err)
	}
	texto := string(crudo)
	ini := strings.Index(texto, inicioPEMCas)
	if ini < 0 {
		t.Fatal("studio/cas-wisp.js no declara CAS_WISP_PEM")
	}
	ini += len(inicioPEMCas)
	fin := strings.Index(texto[ini:], "`;")
	if fin < 0 {
		t.Fatal("el template literal de CAS_WISP_PEM no está cerrado")
	}
	bundle := []byte(texto[ini : ini+fin])
	suma := sha256.Sum256(bundle)
	calculada := hex.EncodeToString(suma[:])

	marca := strings.Index(texto, inicioHashJS)
	if marca < 0 {
		t.Fatal("studio/cas-wisp.js no declara CAS_WISP_SHA256")
	}
	marca += len(inicioHashJS)
	cierre := strings.Index(texto[marca:], "\"")
	if cierre < 0 {
		t.Fatal("CAS_WISP_SHA256 no está cerrado")
	}
	declarada := texto[marca : marca+cierre]

	if calculada != declarada {
		t.Errorf("sha256 del PEM extraído %q no coincide con CAS_WISP_SHA256 %q", calculada, declarada)
	}
	if declarada != huellaOficialCASWisp {
		t.Errorf("CAS_WISP_SHA256 %q no coincide con la constante Go %q", declarada, huellaOficialCASWisp)
	}
	if calculada != huellaOficialCASWisp {
		t.Errorf("sha256 del PEM extraído %q no coincide con la constante Go %q", calculada, huellaOficialCASWisp)
	}

	ruta := filepath.Join(t.TempDir(), "cas-wisp.pem")
	if err := os.WriteFile(ruta, bundle, 0o600); err != nil {
		t.Fatalf("no se pudo escribir el bundle en el temporal: %v", err)
	}
	return ruta, bundle
}

// peticionGeneralDePrueba apunta al bundle oficial escrito en un temporal, con
// la huella fijada en el código: el PEM viaja en el fichero, no en el payload.
func peticionGeneralDePrueba(t *testing.T, direccion string) peticionRedGeneral {
	t.Helper()
	ruta, _ := bundleOficialDePrueba(t)
	return peticionRedGeneral{
		Nivel:   "general",
		Relay:   relayPropioGeneralWISP,
		URL:     direccion,
		RutaCAS: ruta,
		Huella:  huellaOficialCASWisp,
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

// transporteMarcoFalso sirve por net.Pipe la respuesta HTTP con las cabeceras y
// el cuerpo crudo que se le den. El marco se escribe tal cual, sin componerlo
// en el cliente: es exactamente lo que pondría un servidor en el hilo.
func transporteMarcoFalso(cabeceras, cuerpoCrudo string) obtenerRedGeneral {
	return func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
		cliente, servidor := net.Pipe()
		defer cliente.Close()
		go func() {
			defer servidor.Close()
			lector := bufio.NewReader(servidor)
			for {
				linea, err := lector.ReadString('\n')
				if err != nil || linea == "\r\n" || linea == "\n" {
					break
				}
			}
			_, _ = io.WriteString(servidor, "HTTP/1.1 200 OK\r\n"+cabeceras+"\r\n"+cuerpoCrudo)
		}()
		return getHTTPGeneral(cliente, host, ruta)
	}
}

const cabecerasChunkedDePrueba = "Content-Type: text/plain\r\nTransfer-Encoding: chunked\r\nConnection: close\r\n"

// TestWispGeneralChunkedEntregaCuerpoReal comprueba que el cuerpo de una
// respuesta chunked se lee de la conexión y se entrega sin inventarlo.
func TestWispGeneralChunkedEntregaCuerpoReal(t *testing.T) {
	const marco = "5\r\nhello\r\n6\r\n mundo\r\n0\r\n\r\n"
	peticion := peticionGeneralDePrueba(t, "https://ejemplo.invalid/datos")
	salida, err := resolverRedGeneral(peticion, transporteMarcoFalso(cabecerasChunkedDePrueba, marco))
	if err != nil {
		t.Fatalf("la respuesta chunked válida fue rechazada: %v", err)
	}
	if salida.Cuerpo != "hello mundo" {
		t.Errorf("cuerpo=%q; se esperaba %q leído de la conexión", salida.Cuerpo, "hello mundo")
	}
	if salida.Codigo != 200 {
		t.Errorf("codigo=%d; se esperaba 200", salida.Codigo)
	}
	if salida.Cabeceras["Transfer-Encoding"] != "chunked" {
		t.Errorf("cabeceras=%v; se esperaba Transfer-Encoding chunked", salida.Cabeceras)
	}
}

// TestWispGeneralChunkedRechazaMarcoNoValido mantiene la frontera cerrada:
// extensiones, chunks por encima del tope, trailer no vacío, bytes después del
// trailer, saltos sin CRLF y la ausencia de longitud o chunked se rechazan con
// salida vacía y sin entregar cuerpo.
func TestWispGeneralChunkedRechazaMarcoNoValido(t *testing.T) {
	casos := []struct {
		nombre    string
		cabeceras string
		marco     string
		motivo    string
	}{
		{"extensión de chunk", cabecerasChunkedDePrueba, "5;nombre=valor\r\nhello\r\n0\r\n\r\n", "extensiones de chunk no admitidas"},
		{"chunk por encima del tope", cabecerasChunkedDePrueba, "100001\r\n", "supera el tope de 1048576"},
		{"trailer no vacío", cabecerasChunkedDePrueba, "5\r\nhello\r\n0\r\nX-Marca: sí\r\n\r\n", "trailer no vacío"},
		{"bytes tras el trailer", cabecerasChunkedDePrueba, "5\r\nhello\r\n0\r\n\r\nEXTRA", "bytes después del trailer final"},
		{"salto sin CRLF", cabecerasChunkedDePrueba, "5\nhello\n0\n\n", "exige CRLF"},
		{"chunked con Content-Length", cabecerasChunkedDePrueba+"Content-Length: 5\r\n", "5\r\nhello\r\n0\r\n\r\n", "junto a Transfer-Encoding"},
		{"codificación ajena", "Transfer-Encoding: gzip\r\nConnection: close\r\n", "cuerpo comprimido", "no admitido; solo"},
		{"sin longitud ni chunked", "Content-Type: text/plain\r\nConnection: close\r\n", "cuerpo sin longitud", "no trae Content-Length ni Transfer-Encoding: chunked"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := peticionGeneralDePrueba(t, "https://ejemplo.invalid/datos")
			salida, err := resolverRedGeneral(peticion, transporteMarcoFalso(caso.cabeceras, caso.marco))
			if err == nil {
				t.Fatalf("se aceptó el marco %q, que debía rechazarse", caso.marco)
			}
			if !strings.Contains(err.Error(), caso.motivo) {
				t.Errorf("error=%q; se esperaba que mencionara %q", err, caso.motivo)
			}
			if salida.URL != "" || salida.Estado != "" || salida.Codigo != 0 || salida.Cuerpo != "" || len(salida.Cabeceras) != 0 {
				t.Errorf("salida=%+v; un rechazo debe dejar la salida vacía", salida)
			}
		})
	}
}

// TestWispGeneralChunkedRechazaTopeAcumulado ejerce el límite total de 8 MiB
// con nueve chunks válidos de 1 MiB: ninguno rebasa el tope por chunk, pero el
// acumulado sí el del cuerpo. El rechazo debe llegar por motivo de tope, con
// la salida vacía y sin que el transporte entregue un cuerpo inventado.
func TestWispGeneralChunkedRechazaTopeAcumulado(t *testing.T) {
	const tamChunk = 1 << 20 // 1 MiB, dentro del tope por chunk
	datos := strings.Repeat("a", tamChunk)
	var marco strings.Builder
	for i := 0; i < 9; i++ { // 9 MiB en total: por encima de los 8 MiB
		_, _ = fmt.Fprintf(&marco, "%x\r\n%s\r\n", tamChunk, datos)
	}
	_, _ = io.WriteString(&marco, "0\r\n\r\n")

	peticion := peticionGeneralDePrueba(t, "https://ejemplo.invalid/datos")
	salida, err := resolverRedGeneral(peticion, transporteMarcoFalso(cabecerasChunkedDePrueba, marco.String()))
	if err == nil {
		t.Fatal("se aceptó un cuerpo chunked por encima del tope acumulado de 8 MiB")
	}
	if !strings.Contains(err.Error(), "cuerpo chunked supera el tope de 8388608 bytes") {
		t.Errorf("error=%q; se esperaba que mencionara el tope acumulado de 8 MiB", err)
	}
	if salida.URL != "" || salida.Estado != "" || salida.Codigo != 0 || salida.Cuerpo != "" || len(salida.Cabeceras) != 0 {
		t.Errorf("salida=%+v; un rechazo debe dejar la salida vacía y sin cuerpo inventado", salida)
	}
}

// TestWispGeneralCasDesdeArchivoSinEnv comprueba el contrato nuevo de punta a
// punta: el payload que llega en APKC_WISP_REQ es pequeño y no contiene ningún
// certificado, el bundle se lee de OPFS, y un solo byte cambiado en el fichero
// (con la huella del wire intacta) cierra la puerta sin llamar al transporte.
func TestWispGeneralCasDesdeArchivoSinEnv(t *testing.T) {
	const direccion = "https://ejemplo.invalid/datos"
	const cuerpo = "cuerpo real entregado por el transporte"
	ruta, bundle := bundleOficialDePrueba(t)
	peticion := peticionRedGeneral{
		Nivel:   "general",
		Relay:   relayPropioGeneralWISP,
		URL:     direccion,
		RutaCAS: ruta,
		Huella:  huellaOficialCASWisp,
	}
	crudo, err := json.Marshal(peticion)
	if err != nil {
		t.Fatalf("no se pudo serializar la petición: %v", err)
	}
	if len(crudo) >= 4096 {
		t.Errorf("el JSON de la petición ocupa %d bytes; se esperaban menos de 4096", len(crudo))
	}
	if bytes.Contains(crudo, []byte("BEGIN CERTIFICATE")) {
		t.Errorf("el JSON de la petición lleva el PEM: %q", crudo)
	}

	// Camino positivo, entrando por el entorno como lo hace el hospedador.
	t.Setenv("APKC_WISP_REQ", string(crudo))
	linea, err := redGeneralDesdeEnv(transporteGeneralFalso(cuerpo, 200, "OK", nil))
	if err != nil {
		t.Fatalf("la petición con el bundle en OPFS fue rechazada: %v", err)
	}
	if !strings.HasPrefix(linea, marcaWispGet) {
		t.Errorf("la línea %q no empieza por %q", linea, marcaWispGet)
	}
	var entregada salidaRedGeneral
	if err := json.Unmarshal([]byte(strings.TrimPrefix(linea, marcaWispGet)), &entregada); err != nil {
		t.Fatalf("la salida no es JSON válido: %v", err)
	}
	if entregada.Cuerpo != cuerpo || entregada.Codigo != 200 || entregada.URL != direccion {
		t.Errorf("salida=%+v; se esperaban url %q, código 200 y cuerpo %q", entregada, direccion, cuerpo)
	}

	// Un byte alterado en el fichero, con la huella del wire intacta: la
	// comprobación con la huella oficial debe cerrar la puerta antes del GET.
	alterado := append([]byte(nil), bundle...)
	alterado[len(alterado)/2] ^= 0x20
	if err := os.WriteFile(ruta, alterado, 0o600); err != nil {
		t.Fatalf("no se pudo alterar el bundle temporal: %v", err)
	}
	if bytes.Equal(alterado, bundle) {
		t.Fatal("la alteración no cambió el bundle; la prueba no probaría nada")
	}
	llamado := false
	obtener := func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
		llamado = true
		return respuestaHTTPGeneral{Cuerpo: []byte("cuerpo inventado")}, nil
	}
	salida, err := resolverRedGeneral(peticion, obtener)
	if err == nil {
		t.Fatal("se aceptó un bundle alterado con la huella del wire intacta")
	}
	if !strings.Contains(err.Error(), "huella") {
		t.Errorf("error=%q; se esperaba un rechazo por huella", err)
	}
	if salida.URL != "" || salida.Estado != "" || salida.Codigo != 0 || salida.Cuerpo != "" || len(salida.Cabeceras) != 0 {
		t.Errorf("salida=%+v; un rechazo debe dejar la salida vacía", salida)
	}
	if llamado {
		t.Error("se llamó al transporte con el bundle alterado")
	}
}

// TestWispGeneralRutaHostil pasa tres valores hostiles de RutaCAS conservando
// la huella del wire y el resto de la petición: la única variable es la ruta.
// En los tres, error, salida vacía (sin marcas de cabecera ni cuerpo) y el
// transporte permanece intacto.
func TestWispGeneralRutaHostil(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   func(t *testing.T) string
	}{
		{"ruta relativa que sube de directorio", func(t *testing.T) string { return "../cas-wisp.pem" }},
		{"ruta vacía", func(t *testing.T) string { return "" }},
		{"fichero inexistente en el temporal", func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "no-existe.pem")
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			peticion := peticionGeneralDePrueba(t, "https://ejemplo.invalid/datos")
			peticion.RutaCAS = caso.ruta(t)
			if peticion.Huella != huellaOficialCASWisp {
				t.Fatal("la huella del wire dejó de ser la oficial; la prueba no aislaría la ruta")
			}
			llamado := false
			obtener := func(cfg ConfigWISP, pool *x509.CertPool, host string, puerto uint16, ruta string) (respuestaHTTPGeneral, error) {
				llamado = true
				return respuestaHTTPGeneral{Cuerpo: []byte("cuerpo inventado")}, nil
			}
			salida, err := resolverRedGeneral(peticion, obtener)
			if err == nil {
				t.Fatal("se aceptó una ruta de CAs hostil")
			}
			if salida.URL != "" || salida.Estado != "" || salida.Codigo != 0 || salida.Cuerpo != "" || len(salida.Cabeceras) != 0 {
				t.Errorf("salida=%+v; un rechazo debe dejar la salida vacía, sin marcas de cabecera ni cuerpo", salida)
			}
			if llamado {
				t.Error("se llamó al transporte con una ruta de CAs hostil")
			}
		})
	}
}
