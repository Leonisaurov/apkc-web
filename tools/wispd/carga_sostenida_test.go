package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Banco opt-in, sin tráfico exterior. TLS real del WebSocket, TCP real al
// destino local y retraso de aplicación controlado en un destino, no netem.
func TestCargaSostenidaWISP(t *testing.T) {
	raw := os.Getenv("APKC_WISP_CARGA_RONDAS")
	if raw == "" {
		t.Skip("banco opt-in: APKC_WISP_CARGA_RONDAS=128..4096")
	}
	rondas, err := strconv.Atoi(raw)
	if err != nil || rondas < 128 || rondas > 4096 {
		t.Fatal("APKC_WISP_CARGA_RONDAS fuera de 128..4096")
	}
	const flujos = 8
	sesiones := 8
	if raw := os.Getenv("APKC_WISP_CARGA_SESIONES"); raw != "" {
		var err error
		sesiones, err = strconv.Atoi(raw)
		if err != nil || sesiones < 1 || sesiones > maxConexiones {
			t.Fatal("APKC_WISP_CARGA_SESIONES fuera del cupo")
		}
	}
	var demora atomic.Int64
	eco := func(retraso *atomic.Int64) uint16 {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func() {
					defer c.Close()
					if retraso == nil {
						_, _ = io.Copy(c, c)
						return
					}
					buf := make([]byte, tamMaxDatos)
					for {
						n, err := c.Read(buf)
						if n > 0 {
							time.Sleep(time.Duration(retraso.Load()))
							if _, e := c.Write(buf[:n]); e != nil {
								return
							}
						}
						if err != nil {
							return
						}
					}
				}()
			}
		}()
		return uint16(ln.Addr().(*net.TCPAddr).Port)
	}
	normal, lento := eco(nil), eco(&demora)
	a, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(a, 64, flujos)
	srv.destinos = politicaPrueba
	site := httptest.NewTLSServer(srv)
	defer site.Close()
	pool := x509.NewCertPool()
	pool.AddCert(site.Certificate())
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second, TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	url := "wss" + strings.TrimPrefix(site.URL, "https") + "/wisp/"
	type cliente struct {
		ws       *websocket.Conn
		creditos [flujos]uint32
		datos    [flujos][]byte
	}
	clients := make([]cliente, sesiones)
	runtime.GC()
	var antes runtime.MemStats
	runtime.ReadMemStats(&antes)
	gAntes := runtime.NumGoroutine()
	rssAntes := cargaRSSProceso()
	// RSS y HeapAlloc incluyen cliente de carga, TLS y destinos en proceso.
	for i := range clients {
		cl := &clients[i]
		ws, _, err := dialer.Dial(url, http.Header{"Origin": {origenProduccion}})
		if err != nil {
			t.Fatal(err)
		}
		cl.ws = ws
		t.Cleanup(func() { _ = ws.Close() })
		_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, msg, err := ws.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		p, resto, err := decodificarPaquete(msg)
		if err != nil || len(resto) != 0 || p.tipo != tipoContinue || p.streamID != 0 || creditoDe(p) == 0 {
			t.Fatal("crédito inicial inválido")
		}
		for j := range flujos {
			cl.creditos[j] = creditoDe(p)
			port := normal
			if j == 1 {
				port = lento
			}
			carga := append([]byte{tipoFlujoTCP, byte(port), byte(port >> 8)}, []byte("127.0.0.1")...)
			if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoConnect, uint32(j+1), carga)); err != nil {
				t.Fatal(err)
			}
			n := tamMaxDatos
			if j < 2 {
				n = 64
			}
			cl.datos[j] = make([]byte, n)
			for k := range cl.datos[j] {
				cl.datos[j][k] = byte((i*31 + j*17 + k*11) % 251)
			}
		}
	}

	type muestras struct{ pequena, lenta, bulk []time.Duration }
	ejecutar := func(i, n, fase int) (m muestras, err error) {
		cl := &clients[i]
		var inicio [flujos]time.Time
		var pos [flujos]int
		for r := range n {
			// Limitar un mensaje en vuelo por flujo para medir RTT; la
			// renovación absoluta CONTINUE solo se consume al recibirla.
			_ = cl.ws.SetReadDeadline(time.Now().Add(5 * time.Second))
			_ = cl.ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
			pendientes := flujos
			pos = [flujos]int{}
			for j := range flujos {
				if cl.creditos[j] == 0 {
					return m, fmt.Errorf("crédito agotado antes de enviar flujo %d", j)
				}
				cl.creditos[j]--
				binary.LittleEndian.PutUint64(cl.datos[j], uint64(fase)<<48|uint64(r)<<16|uint64(i)<<8|uint64(j))
				inicio[j] = time.Now()
				if e := cl.ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoData, uint32(j+1), cl.datos[j])); e != nil {
					return m, e
				}
			}
			for {
				sinCredito := false
				for _, c := range cl.creditos {
					sinCredito = sinCredito || c == 0
				}
				if pendientes == 0 && !sinCredito {
					break
				}
				_, msg, e := cl.ws.ReadMessage()
				if e != nil {
					return m, e
				}
				for len(msg) > 0 {
					p, resto, e := decodificarPaquete(msg)
					if e != nil || p.streamID < 1 || p.streamID > flujos {
						return m, fmt.Errorf("trama inesperada: %v id=%d", e, p.streamID)
					}
					msg = resto
					j := int(p.streamID - 1)
					switch p.tipo {
					case tipoContinue:
						if cl.creditos[j] != 0 || creditoDe(p) == 0 {
							return m, fmt.Errorf("renovación de crédito inválida")
						}
						cl.creditos[j] = creditoDe(p)
					case tipoData:
						fin := pos[j] + len(p.carga)
						if len(p.carga) == 0 || fin > len(cl.datos[j]) || !bytes.Equal(p.carga, cl.datos[j][pos[j]:fin]) {
							return m, fmt.Errorf("eco incorrecto sesión=%d flujo=%d ronda=%d", i, j, r)
						}
						pos[j] = fin
						if fin == len(cl.datos[j]) {
							d := time.Since(inicio[j])
							pendientes--
							switch j {
							case 0:
								m.pequena = append(m.pequena, d)
							case 1:
								m.lenta = append(m.lenta, d)
							default:
								m.bulk = append(m.bulk, d)
							}
						}
					default:
						return m, fmt.Errorf("trama tipo=%d flujo=%d carga=%x", p.tipo, j, p.carga)
					}
				}
			}
		}
		return m, nil
	}
	var picoHeap, picoRSS atomic.Uint64
	var picoG atomic.Int64
	terminar := make(chan struct{})
	terminado := make(chan struct{})
	go func() {
		defer close(terminado)
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-terminar:
				return
			case <-tick.C:
				var ms runtime.MemStats
				runtime.ReadMemStats(&ms)
				if ms.HeapAlloc > picoHeap.Load() {
					picoHeap.Store(ms.HeapAlloc)
				}
				if rss := cargaRSSProceso(); rss > picoRSS.Load() {
					picoRSS.Store(rss)
				}
				if g := int64(runtime.NumGoroutine()); g > picoG.Load() {
					picoG.Store(g)
				}
			}
		}
	}()
	defer func() { close(terminar); <-terminado }()
	totalBytes := uint64(0)
	medir := func(nombre string, n, fase int, delay time.Duration) {
		demora.Store(int64(delay))
		var wg sync.WaitGroup
		muestrasPorSesion := make([]muestras, sesiones)
		errores := make([]error, sesiones)
		start := time.Now()
		for i := range clients {
			wg.Add(1)
			go func() { defer wg.Done(); muestrasPorSesion[i], errores[i] = ejecutar(i, n, fase) }()
		}
		wg.Wait()
		elapsed := time.Since(start)
		var all muestras
		for i, err := range errores {
			if err != nil {
				t.Fatalf("%s sesión %d: %v", nombre, i, err)
			}
			all.pequena = append(all.pequena, muestrasPorSesion[i].pequena...)
			all.lenta = append(all.lenta, muestrasPorSesion[i].lenta...)
			all.bulk = append(all.bulk, muestrasPorSesion[i].bulk...)
		}
		if len(all.pequena) != n*sesiones || len(all.lenta) != n*sesiones || len(all.bulk) != n*sesiones*6 {
			t.Fatal("muestras incompletas")
		}
		stats := func(v []time.Duration) string {
			sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
			q := func(p int) time.Duration { return v[(len(v)*p+99)/100-1] }
			return fmt.Sprintf("n=%d p50=%s p95=%s p99=%s max=%s", len(v), q(50), q(95), q(99), v[len(v)-1])
		}
		direccion := uint64(n * sesiones * (2*64 + 6*tamMaxDatos))
		totalBytes += direccion
		t.Logf("fase=%s rondas=%d duración=%s bytes/dirección=%d MiB/s ambas direcciones=%.2f demora=%s; pequeño %s; lento %s; bulk %s", nombre, n, elapsed, direccion, float64(direccion*2)/(1<<20)/elapsed.Seconds(), delay, stats(all.pequena), stats(all.lenta), stats(all.bulk))
	}
	medir("calentamiento", 8, 0, 0)
	medir("sostenida", rondas, 1, 0)
	medir("degradada", 64, 2, 15*time.Millisecond)
	medir("recuperada", 128, 3, 0)
	for i := range clients {
		_ = clients[i].ws.Close()
	}
	esperarCondicion(t, func() bool {
		m := srv.resumen()
		return m.SesionesActivas == 0 && m.FlujosAdmitidos == m.FlujosTerminados && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
	})
	runtime.GC()
	var despues runtime.MemStats
	runtime.ReadMemStats(&despues)
	m := srv.resumen()
	if m.FlujosAdmitidos != uint64(sesiones*flujos) || m.BytesTramasCompletasAred != totalBytes || m.BytesDATAAwebsocket != totalBytes || m.PicoEntradaBytes > topeEntradaGlobal || m.PicoObservadoSalidaPaquetes > cupoGlobal {
		t.Fatalf("pérdida/cotas: %+v bytes esperados=%d", m, totalBytes)
	}
	t.Logf("TOTAL sesiones=%d flujos=%d bytes/dirección=%d pico entrada=%d pico salida=%d heap antes/pico/después=%d/%d/%d total alloc delta=%d goroutines antes/pico/después=%d/%d/%d RSS antes/pico/después=%d/%d/%d", m.SesionesAdmitidas, m.FlujosTerminados, totalBytes, m.PicoEntradaBytes, m.PicoObservadoSalidaPaquetes, antes.HeapAlloc, picoHeap.Load(), despues.HeapAlloc, despues.TotalAlloc-antes.TotalAlloc, gAntes, picoG.Load(), runtime.NumGoroutine(), rssAntes, picoRSS.Load(), cargaRSSProceso())
}

// Linux: RSS del proceso completo, no del relay aislado. Cero si no disponible.
func cargaRSSProceso() uint64 {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, linea := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(linea, "VmRSS:") {
			campos := strings.Fields(linea)
			if len(campos) == 3 && campos[2] == "kB" {
				n, _ := strconv.ParseUint(campos[1], 10, 64)
				return n * 1024
			}
		}
	}
	return 0
}
