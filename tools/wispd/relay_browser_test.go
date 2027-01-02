package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNavegadorWISPReal(t *testing.T) {
	wasm, js, chrome := os.Getenv("APKC_WISP_BROWSER_WASM"), os.Getenv("APKC_WISP_BROWSER_EXEC_JS"), os.Getenv("CHROME_BIN")
	driver := os.Getenv("APKC_WISP_BROWSER_DRIVER")
	if wasm == "" || js == "" || (chrome == "" && driver == "") {
		t.Skip("requiere WASM de pruebas, wasm_exec.js fijado y Chromium")
	}
	body := make([]byte, 96*1024+713)
	for i := range body {
		body[i] = byte((i*19 + i/17) % 251)
	}
	var maven []byte
	const mavenSHA = "35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e"
	if path := os.Getenv("APKC_WISP_MAVEN_FIXTURE"); path != "" {
		var err error
		maven, err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(maven)); sum != mavenSHA {
			t.Fatalf("fixture Maven no coincide con SHA fijado: %s", sum)
		}
	}
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"example.com", "repo1.maven.org"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	// Socket TCP local real: el receptor de subida no lee hasta que
	// el navegador complete una petición HTTPS independiente.
	receptor, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer receptor.Close()
	reanudar := make(chan struct{})
	var unaVez sync.Once
	liberar := func() { unaVez.Do(func() { close(reanudar) }) }
	defer liberar()
	subidaFin := make(chan error, 1)
	go func() {
		conn, e := receptor.AcceptTCP()
		if e != nil {
			subidaFin <- e
			return
		}
		defer conn.Close()
		_ = conn.SetReadBuffer(32 << 10)
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
		<-reanudar
		h := sha256.New()
		if n, e := io.CopyN(h, conn, 8<<20); e != nil || n != 8<<20 {
			subidaFin <- fmt.Errorf("subida incompleta %d: %v", n, e)
			return
		}
		_, e = conn.Write(h.Sum(nil))
		subidaFin <- e
	}()
	// Peer real para un CONNECT cuya entrega al transporte se simula
	// ambigua. Envía datos antes de recibir nada y exige EOF mientras
	// la sesión WISP sigue viva (el GET hermano confirma el orden).
	saludo, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer saludo.Close()
	cierreAmbiguo := make(chan error, 1)
	go func() {
		conn, e := saludo.AcceptTCP()
		if e != nil {
			cierreAmbiguo <- e
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
		if n, e := conn.Write(bytes.Repeat([]byte{0x5a}, 64<<10)); e != nil || n != 64<<10 {
			cierreAmbiguo <- fmt.Errorf("saludo incompleto %d: %v", n, e)
			return
		}
		var b [1]byte
		if n, e := conn.Read(b[:]); n != 0 || e != io.EOF {
			cierreAmbiguo <- fmt.Errorf("sin EOF del relay: %d %v", n, e)
			return
		}
		cierreAmbiguo <- nil
	}()
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/connect-sano":
			select {
			case e := <-cierreAmbiguo:
				if e != nil {
					http.Error(w, e.Error(), http.StatusBadGateway)
					return
				}
			case <-time.After(3 * time.Second):
				http.Error(w, "sin cierre del CONNECT ambiguo", http.StatusGatewayTimeout)
				return
			}
			w.Header().Set("Content-Length", "4")
			w.Header().Set("Connection", "close")
			_, _ = io.WriteString(w, "sano")
			return
		case "/carga", "/atascado":
			// Mismo patrón verificable, repetido sin reservar un cuerpo enorme.
			n := 2 << 20
			if r.URL.Path == "/atascado" {
				n = 24 << 20
			}
			w.Header().Set("Content-Length", fmt.Sprint(n))
			w.Header().Set("Connection", "close")
			for off := 0; off < n; {
				m := min(len(body), n-off)
				if _, e := w.Write(body[:m]); e != nil {
					return
				}
				off += m
			}
			return
		case "/maven2/org/jetbrains/kotlin/kotlin-stdlib/1.9.0/kotlin-stdlib-1.9.0.jar":
			if len(maven) == 0 {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Length", fmt.Sprint(len(maven)))
			w.Header().Set("Connection", "close")
			_, _ = w.Write(maven)
			return
		case "/reanudar-subida":
			liberar()
			fallthrough
		case "/largo", "/truncado":
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		case "/chunked":
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Connection", "close")
		enviar := body
		if r.URL.Path == "/truncado" {
			enviar = body[:len(body)/2]
		}
		for off := 0; off < len(enviar); {
			n := min(8192, len(enviar)-off)
			if _, err := w.Write(enviar[off : off+n]); err != nil {
				return
			}
			off += n
			w.(http.Flusher).Flush()
		}
	}))
	upstream.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: clave}}, MinVersion: tls.VersionTLS12}
	upstream.StartTLS()
	defer upstream.Close()
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	srv.generalHabilitado = true
	srv.resolver = func(ctx context.Context, host string) ([]net.IPAddr, error) {
		if host == "connect.fixture.test" {
			return resolverFijo("8.8.8.8")(ctx, host)
		}
		if host == "subida.fixture.test" {
			return resolverFijo("1.1.1.1")(ctx, host)
		}
		return resolverFijo("93.184.216.34")(ctx, host)
	}
	srv.dialer = func(ctx context.Context, network, addr string) (net.Conn, error) {
		destino := upstream.Listener.Addr().String()
		if addr == "1.1.1.1:443" {
			destino = receptor.Addr().String()
		}
		if addr == "8.8.8.8:443" {
			destino = saludo.Addr().String()
		}
		conn, e := (&net.Dialer{}).DialContext(ctx, "tcp", destino)
		if e == nil && addr == "1.1.1.1:443" {
			_ = conn.(*net.TCPConn).SetWriteBuffer(32 << 10)
		}
		return conn, e
	}
	resultado := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.Handle("/wisp-general/", srv)
	mux.Handle("/wisp/", srv)
	// Fixture de transporte, no relay WISP: se detiene la lectura del
	// WebSocket completo para ejercitar bufferedAmount del motor real.
	mux.HandleFunc("/transporte-pausado/", func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		ws, e := upgrader.Upgrade(w, r, nil)
		if e != nil {
			return
		}
		defer ws.Close()
		ws.SetReadLimit(tamMaxDatos + 5)
		_ = ws.SetReadDeadline(time.Now().Add(25 * time.Second))
		time.Sleep(time.Second)
		h := sha256.New()
		for i := 0; i < 512; i++ {
			tipo, b, e := ws.ReadMessage()
			if e != nil || tipo != websocket.BinaryMessage || len(b) != tamMaxDatos+5 {
				return
			}
			h.Write(b)
		}
		_ = ws.SetWriteDeadline(time.Now().Add(time.Second))
		_ = ws.WriteMessage(websocket.BinaryMessage, h.Sum(nil))
	})

	mux.HandleFunc("/test.wasm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/wasm")
		http.ServeFile(w, r, wasm)
	})
	mux.HandleFunc("/wasm_exec.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		http.ServeFile(w, r, js)
	})
	mux.HandleFunc("/resultado", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "método", 405)
			return
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if e != nil {
			http.Error(w, "resultado excesivo", 400)
			return
		}
		select {
		case resultado <- b:
		default:
		}
		w.WriteHeader(204)
	})
	var env []byte
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset=utf-8><title>APKC WISP gate</title><script src="/wasm_exec.js"></script><script>
const logs=[];const log=console.log;console.log=(...args)=>{logs.push(args.join(" "));log(...args)};
async function fin(code,error=""){await fetch("/resultado",{method:"POST",body:JSON.stringify({code,error,logs})})}
(async()=>{const go=new Go();go.env=%s;go.argv=["test.wasm","-test.run=^(TestWISPNavegadorRelayReal|TestWISPTransportePrefijoGrande(ControlCompleto|AdmisionAtomica|MemoriaRetenida)|TestWISPTransporteCreditoRenovadoDuranteDrenaje|TestWISPTransporteRechazaAntesDeCopiar|TestWISPEnvioAdmiteAntesDeCopiar|TestWISPTransporteDrenaAntesDeCopiarDATA|TestWISPColasDespuesDeRafagaNoRetienenMetadatos)$","-test.v","-test.count=1"];go.exit=code=>{void fin(code)};const {instance}=await WebAssembly.instantiateStreaming(fetch("/test.wasm"),go.importObject);await go.run(instance)})().catch(e=>fin(99,String(e)));
</script>`, env)
	})
	// Configurar por completo la fixture antes de publicar el listener:
	// el servidor HTTP no debe leer los mapas ni env durante su escritura.
	site := httptest.NewUnstartedServer(mux)
	defer site.Close()
	siteURL := "http://" + site.Listener.Addr().String()
	allow.permitidosGeneral[siteURL] = struct{}{}
	allow.permitidos[siteURL] = struct{}{}
	// Fixture separada: las plazas normales están reservadas de forma
	// determinista. El Upgrade, el CLOSE/49 y el cierre WS son reales.
	rechazo := nuevoServidor(allow, 64, 8)
	rechazo.generalHabilitado = true
	for i := 0; i < maxConexiones; i++ {
		rechazo.conexiones <- struct{}{}
	}
	siteRechazo := httptest.NewUnstartedServer(rechazo)
	defer siteRechazo.Close()
	env, _ = json.Marshal(map[string]string{
		"APKC_WISP_BROWSER_FIXTURE": "ws://" + site.Listener.Addr().String() + "/wisp-general/",
		"APKC_WISP_BROWSER_RECHAZO": "ws://" + siteRechazo.Listener.Addr().String() + "/wisp-general/",
		"APKC_WISP_BROWSER_CA":      base64.StdEncoding.EncodeToString(upstream.Certificate().Raw),
		"APKC_WISP_BROWSER_MAVEN":   fmt.Sprint(len(maven) > 0),
	})
	site.Start()
	siteRechazo.Start()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless", "--no-sandbox", "--disable-dev-shm-usage", "--disable-background-networking", "--no-proxy-server", "--no-first-run", "--user-data-dir="+t.TempDir(), site.URL)
	if driver != "" {
		cmd = exec.CommandContext(ctx, "node", driver, site.URL)
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
		cmd.WaitDelay = 3 * time.Second
	}
	var stderr bytes.Buffer
	cmd.Stdout = &stderr
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	wait := make(chan error, 1)
	go func() { wait <- cmd.Wait() }()
	select {
	case raw := <-resultado:
		cancel()
		<-wait
		if driver != "" {
			t.Logf("Motor: %s", stderr.String())
		}
		var got struct {
			Code  int
			Error string
			Logs  []string
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		t.Logf("Navegador Go/WASM:\n%s", bytes.Join(func() [][]byte {
			var p [][]byte
			for _, line := range got.Logs {
				p = append(p, []byte(line))
			}
			return p
		}(), []byte("\n")))
		if got.Code != 0 || got.Error != "" {
			t.Fatalf("WASM code=%d err=%s", got.Code, got.Error)
		}
		select {
		case e := <-subidaFin:
			if e != nil {
				t.Fatal(e)
			}
		case <-time.After(time.Second):
			t.Fatal("el receptor TCP de subida no terminó")
		}
		esperarCondicion(t, func() bool {
			m := srv.resumen()
			return m.SesionesActivas == 0 && m.FlujosAdmitidos == m.FlujosTerminados && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
		})
		m := srv.resumen()
		t.Logf("relay navegador: sesiones=%d flujos admitidos/terminados=%d/%d reservas entrada/salida=%d/%d", m.SesionesActivas, m.FlujosAdmitidos, m.FlujosTerminados, m.EntradaBytes, m.SalidaPaquetes)
		if m := rechazo.resumen(); m.CupoSesionesDenegado != 1 || m.SesionesAdmitidas != 0 || m.FlujosAdmitidos != 0 {
			t.Fatalf("fixture de rechazo no ejercitada: %+v", m)
		}
	case err := <-wait:
		t.Fatalf("Navegador terminó antes del resultado: %v %s", err, stderr.String())
	case <-ctx.Done():
		cancel()
		<-wait
		t.Fatalf("Navegador sin resultado: %s", stderr.String())
	}
}
