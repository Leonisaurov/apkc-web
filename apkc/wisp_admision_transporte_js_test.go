//go:build js && wasm

package main

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"syscall/js"
	"testing"
)

// La cola del transporte debe rechazar un ArrayBuffer válido que no cabe
// antes de copiar su carga completa al heap Go. Las tramas previas siguen
// disponibles en orden incluso si el rechazo provoca el cierre de sesión.
func TestWISPTransporteRechazaAntesDeCopiar(t *testing.T) {
	for _, caso := range []string{"bytes", "eventos"} {
		t.Run(caso, func(t *testing.T) {
			global := js.Global()
			original := global.Get("WebSocket")
			ws := global.Get("Object").New()
			cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
			defer cerrar.Release()
			ws.Set("close", cerrar)
			fabrica := js.FuncOf(func(js.Value, []js.Value) any { go abrirMockWISPUnaVezInstalado(ws); return ws })
			global.Set("WebSocket", fabrica)
			defer func() { global.Set("WebSocket", original); fabrica.Release() }()
			cfg := NuevaConfigWISP()
			cfg.Habilitado = true
			cfg.Relay = RelaysWISP()[0]
			tp, e := AbrirWebSocketWISP(cfg)
			if e != nil {
				t.Fatal(e)
			}
			defer tp.Cerrar()
			tr := tp.(*transporteWebSocket)
			const tam = 16 << 20
			arr := global.Get("Uint8Array").New(tam)
			arr.SetIndex(0, int(tipoWISPData))
			arr.SetIndex(1, 7)
			arr.SetIndex(tam-1, 0xa5)
			evt := global.Get("Object").New()
			evt.Set("data", arr.Get("buffer"))
			previos := 2
			if caso == "bytes" {
				for i := 0; i < previos; i++ {
					ws.Get("onmessage").Invoke(evt)
				}
				if tr.bytesCola != topeColaTransporteWISP || len(tr.cola) != previos {
					t.Fatalf("cupo no llenado: %d/%d", tr.bytesCola, len(tr.cola))
				}
			} else {
				previos = topeEventosTransporteWISP
				for i := 0; i < previos; i++ {
					tr.encolar(paqueteContinue(7, uint32(i)))
				}
			}
			bytesAntes := tr.bytesCola
			runtime.GC()
			var antes, despues runtime.MemStats
			runtime.ReadMemStats(&antes)
			ws.Get("onmessage").Invoke(evt)
			runtime.ReadMemStats(&despues)
			delta := despues.TotalAlloc - antes.TotalAlloc
			t.Logf("%s: cola=%d B/%d eventos, rechazo de %d B, Go TotalAlloc delta=%d B", caso, tr.bytesCola, len(tr.cola), tam, delta)
			if !errors.Is(tr.error(), ErrColaDesbordada) {
				t.Fatalf("rechazo=%v", tr.error())
			}
			if tr.bytesCola != bytesAntes || len(tr.cola) != previos {
				t.Fatal("rechazo alteró eventos previos")
			}
			for i := 0; i < previos; i++ {
				b, e := tp.Recibir()
				if e != nil {
					t.Fatal(e)
				}
				if caso == "bytes" {
					if len(b) != tam || b[0] != tipoWISPData || b[1] != 7 || b[tam-1] != 0xa5 {
						t.Fatal("DATA previo alterado")
					}
				} else if !bytes.Equal(b, paqueteContinue(7, uint32(i))) {
					t.Fatal("orden de controles alterado")
				}
			}
			if b, e := tp.Recibir(); b != nil || !errors.Is(e, ErrColaDesbordada) {
				t.Fatalf("fin=%d %v", len(b), e)
			}
			if tr.bytesCola != 0 || len(tr.cola) != 0 {
				t.Fatal("reserva no recuperada")
			}
			if delta >= 1<<20 {
				t.Fatal(fmt.Sprintf("se copió una carga rechazada: %d B", delta))
			}
		})
	}
}
