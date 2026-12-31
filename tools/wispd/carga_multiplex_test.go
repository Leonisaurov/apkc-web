package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// 8 sesiones y ocho flujos por sesión, cada flujo tiene bytes distintos.
// Se ejercitan los sockets TCP y WS reales de loopback, sin configurar
// acceso externo ni abusar de los endpoints públicos.
func TestCargaMultiplexadaRecuperaCotas(t *testing.T) {
	host, port := ecoTCP(t)
	a, _ := nuevaAllowlist(false, nil, nil)
	srv := nuevoServidor(a, 64, 8)
	srv.destinos = politicaPrueba
	site := httptest.NewServer(srv)
	defer site.Close()
	const sesiones = 8
	const flujos = 8
	const paquetesPorFlujo = 8
	const bytesPorFlujo = paquetesPorFlujo * tamMaxDatos
	const rondas = 3
	var errores []error
	var emu sync.Mutex
	antes := runtime.NumGoroutine()
	var memAntes runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memAntes)
	comienzo := time.Now()
	for ronda := 0; ronda < rondas; ronda++ {
		inicio := make(chan struct{})
		var wg sync.WaitGroup
		for sesion := 0; sesion < sesiones; sesion++ {
			wg.Add(1)
			go func(sesion int) {
				defer wg.Done()
				<-inicio
				if err := cargaSesion(urlWS(site.URL)+"/wisp/", host, port, sesion, flujos, paquetesPorFlujo); err != nil {
					emu.Lock()
					errores = append(errores, fmt.Errorf("sesión %d: %w", sesion, err))
					emu.Unlock()
				}
			}(sesion)
		}
		close(inicio)
		wg.Wait()
		if len(errores) > 0 {
			t.Fatalf("ronda %d: %v", ronda, errores)
		}
		esperarCondicion(t, func() bool {
			m := srv.resumen()
			return m.SesionesActivas == 0 && m.FlujosAdmitidos == m.FlujosTerminados && m.EntradaBytes == 0 && m.SalidaPaquetes == 0
		})
	}
	runtime.GC()
	var memDespues runtime.MemStats
	runtime.ReadMemStats(&memDespues)
	m := srv.resumen()
	esperado := uint64(rondas * sesiones * flujos * bytesPorFlujo)
	if m.FlujosAdmitidos != rondas*sesiones*flujos || m.BytesTramasCompletasAred != esperado || m.BytesDATAAwebsocket != esperado {
		t.Fatalf("datos o flujos perdidos: %+v esperado bytes=%d", m, esperado)
	}
	if m.PicoEntradaBytes > topeEntradaGlobal || m.PicoObservadoSalidaPaquetes > cupoGlobal {
		t.Fatalf("cota excedida: %+v", m)
	}
	t.Logf("sesiones=%d flujos=%d bytes por dirección=%d duración=%s pico entrada=%d bytes pico salida observado=%d paquetes goroutines antes/después=%d/%d heap antes/después=%d/%d total alloc delta=%d", rondas*sesiones, m.FlujosTerminados, esperado, time.Since(comienzo), m.PicoEntradaBytes, m.PicoObservadoSalidaPaquetes, antes, runtime.NumGoroutine(), memAntes.HeapAlloc, memDespues.HeapAlloc, memDespues.TotalAlloc-memAntes.TotalAlloc)
}

func cargaSesion(url, host string, port uint16, sesion, flujos, paquetes int) error {
	h := http.Header{"Origin": {origenProduccion}}
	ws, _, err := (&websocket.Dialer{HandshakeTimeout: 3 * time.Second}).Dial(url, h)
	if err != nil {
		return err
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(15 * time.Second))
	_ = ws.SetWriteDeadline(time.Now().Add(15 * time.Second))
	_, msg, err := ws.ReadMessage()
	if err != nil {
		return err
	}
	p, _, err := decodificarPaquete(msg)
	if err != nil || p.tipo != tipoContinue || p.streamID != 0 {
		return fmt.Errorf("falta crédito inicial")
	}
	want := make([][32]byte, flujos)
	datos := make([][]byte, flujos)
	for i := range flujos {
		cargar := append([]byte{tipoFlujoTCP, byte(port), byte(port >> 8)}, []byte(host)...)
		if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoConnect, uint32(i+1), cargar)); err != nil {
			return err
		}
		datos[i] = make([]byte, paquetes*tamMaxDatos)
		for j := range datos[i] {
			datos[i][j] = byte((j*17 + j/251 + sesion*31 + i*43) % 251)
		}
		want[i] = sha256.Sum256(datos[i])
	}
	lectura := make(chan error, 1)
	go func() {
		acumulados := make([]bytes.Buffer, flujos)
		faltan := flujos * paquetes * tamMaxDatos
		for faltan > 0 {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				lectura <- err
				return
			}
			p, _, err := decodificarPaquete(msg)
			if err != nil || p.tipo != tipoData || p.streamID < 1 || p.streamID > uint32(flujos) {
				lectura <- fmt.Errorf("trama inesperada tipo=%d id=%d error=%v", p.tipo, p.streamID, err)
				return
			}
			b := &acumulados[p.streamID-1]
			if len(p.carga) == 0 || b.Len()+len(p.carga) > paquetes*tamMaxDatos {
				lectura <- fmt.Errorf("longitud inesperada")
				return
			}
			b.Write(p.carga)
			faltan -= len(p.carga)
		}
		for i := range acumulados {
			if sum := sha256.Sum256(acumulados[i].Bytes()); sum != want[i] {
				lectura <- fmt.Errorf("hash distinto en flujo %d", i+1)
				return
			}
		}
		lectura <- nil
	}()
	for j := range paquetes {
		for i := range flujos {
			if err := ws.WriteMessage(websocket.BinaryMessage, codificarPaquete(tipoData, uint32(i+1), datos[i][j*tamMaxDatos:(j+1)*tamMaxDatos])); err != nil {
				_ = ws.Close()
				<-lectura
				return err
			}
		}
	}
	if e := <-lectura; e != nil {
		return e
	}
	// Los cierres de la sesión también se verifican por los contadores del relay.
	return nil
}
