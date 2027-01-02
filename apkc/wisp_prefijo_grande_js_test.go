//go:build js && wasm

package main

import (
	"bytes"
	"errors"
	"fmt"
	"syscall/js"
	"testing"
	"time"
)

func TestWISPTransportePrefijoGrandeControlCompleto(t *testing.T) {
	for _, n := range []int{115, topePaquetesMensajeWISP - 1, topePaquetesMensajeWISP} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			global := js.Global()
			original := global.Get("WebSocket")
			ws := global.Get("Object").New()
			cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
			defer cerrar.Release()
			ws.Set("close", cerrar)
			fabrica := js.FuncOf(func(js.Value, []js.Value) any {
				go func() { time.Sleep(time.Millisecond); ws.Get("onopen").Invoke() }()
				return ws
			})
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
			controles := make([]byte, 0, n*9)
			for i := 0; i < n; i++ {
				controles = append(controles, paqueteContinue(7, uint32(i))...)
			}
			prefijo := append(append([]byte(nil), controles...), paqueteData(9, nil)...)
			arr := global.Get("Uint8Array").New(topeMensajeWISP + 1)
			js.CopyBytesToJS(arr, prefijo)
			evento := global.Get("Object").New()
			evento.Set("data", arr.Get("buffer"))
			ws.Get("onmessage").Invoke(evento)
			tr := tp.(*transporteWebSocket)
			if n == topePaquetesMensajeWISP {
				if len(tr.cola) != 0 || tr.bytesCola != 0 {
					t.Fatal("prefijo sobre cota aplicado parcialmente")
				}
				select {
				case <-tr.cerrada:
				default:
					t.Fatal("sesión no cerrada ante exceso de paquetes")
				}
				return
			}
			if tr.bytesCola != len(controles) || len(tr.cola) != 2 {
				t.Fatalf("prefijo %d: sesión perdió control o retuvo DATA (%d B, %d eventos)", len(controles), tr.bytesCola, len(tr.cola))
			}
			b, e := tp.Recibir()
			if e != nil || !bytes.Equal(b, controles) {
				t.Fatalf("control previo incompleto: %d B %v", len(b), e)
			}
			b, e = tp.Recibir()
			var fallo *errorFlujoWISP
			if b != nil || !errors.As(e, &fallo) || fallo.flujo != 9 || !errors.Is(e, ErrColaDesbordada) {
				t.Fatalf("DATA no aislado: %d B %v", len(b), e)
			}
			tr.encolar(paqueteData(7, []byte("sano")))
			b, e = tp.Recibir()
			if e != nil || !bytes.Equal(b, paqueteData(7, []byte("sano"))) {
				t.Fatal("sesión hermana no se recuperó")
			}
		})
	}
}
