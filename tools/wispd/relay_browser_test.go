package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestNavegadorWISPReal(t *testing.T) {
	wasm, js, chrome := os.Getenv("APKC_WISP_BROWSER_WASM"), os.Getenv("APKC_WISP_BROWSER_EXEC_JS"), os.Getenv("CHROME_BIN")
	if wasm == "" || js == "" || chrome == "" {
		t.Skip("requiere WASM de pruebas, wasm_exec.js fijado y Chromium")
	}
	body := make([]byte, 96*1024+713)
	for i := range body {
		body[i] = byte((i*19 + i/17) % 251)
	}
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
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
	defer upstream.Close()
	allow, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(allow, 64, 8)
	srv.generalHabilitado = true
	srv.resolver = resolverFijo("93.184.216.34")
	srv.dialer = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", upstream.Listener.Addr().String())
	}
	resultado := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.Handle("/wisp-general/", srv)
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
(async()=>{const go=new Go();go.env=%s;go.argv=["test.wasm","-test.run=^TestWISPNavegadorRelayReal$","-test.v","-test.count=1"];go.exit=code=>{void fin(code)};const {instance}=await WebAssembly.instantiateStreaming(fetch("/test.wasm"),go.importObject);await go.run(instance)})().catch(e=>fin(99,String(e)));
</script>`, env)
	})
	site := httptest.NewServer(mux)
	defer site.Close()
	allow.permitidosGeneral[site.URL] = struct{}{}
	env, _ = json.Marshal(map[string]string{"APKC_WISP_BROWSER_FIXTURE": "ws" + site.URL[len("http"):] + "/wisp-general/", "APKC_WISP_BROWSER_CA": base64.StdEncoding.EncodeToString(upstream.Certificate().Raw)})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless", "--no-sandbox", "--disable-dev-shm-usage", "--disable-background-networking", "--no-proxy-server", "--no-first-run", "--user-data-dir="+t.TempDir(), site.URL)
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
		var got struct {
			Code  int
			Error string
			Logs  []string
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		t.Logf("Chromium Go/WASM:\n%s", bytes.Join(func() [][]byte {
			var p [][]byte
			for _, line := range got.Logs {
				p = append(p, []byte(line))
			}
			return p
		}(), []byte("\n")))
		if got.Code != 0 || got.Error != "" {
			t.Fatalf("WASM code=%d err=%s", got.Code, got.Error)
		}
	case err := <-wait:
		t.Fatalf("Chromium terminó antes del resultado: %v %s", err, stderr.String())
	case <-ctx.Done():
		cancel()
		<-wait
		t.Fatalf("Chromium sin resultado: %s", stderr.String())
	}
}
