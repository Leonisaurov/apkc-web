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
				go abrirMockWISPUnaVezInstalado(ws)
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

// La trama del WebSocket es una unidad de admisión: si sólo cabe uno
// de sus dos eventos, no se entrega el CONTINUE sin el fallo de DATA.
func TestWISPTransportePrefijoGrandeAdmisionAtomica(t *testing.T) {
	for _, libres := range []int{1, 2} {
		t.Run(fmt.Sprint(libres), func(t *testing.T) {
			global := js.Global()
			original := global.Get("WebSocket")
			ws := global.Get("Object").New()
			cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
			defer cerrar.Release()
			ws.Set("close", cerrar)
			fabrica := js.FuncOf(func(js.Value, []js.Value) any {
				go abrirMockWISPUnaVezInstalado(ws)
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
			tr := tp.(*transporteWebSocket)
			antes := paqueteContinue(1, 1)
			n := topeEventosTransporteWISP - libres
			for i := 0; i < n; i++ {
				tr.encolar(antes)
			}
			control := paqueteContinue(7, 5)
			prefijo := append(append([]byte(nil), control...), paqueteData(9, nil)...)
			arr := global.Get("Uint8Array").New(topeMensajeWISP + 1)
			js.CopyBytesToJS(arr, prefijo)
			evento := global.Get("Object").New()
			evento.Set("data", arr.Get("buffer"))
			ws.Get("onmessage").Invoke(evento)
			if libres == 1 {
				select {
				case <-tr.cerrada:
					if !errors.Is(tr.error(), ErrColaDesbordada) {
						t.Fatal(tr.error())
					}
				default:
					t.Fatal("sesión no cerrada ante falta de cupo")
				}
				if len(tr.cola) != n || tr.bytesCola != n*len(antes) {
					t.Fatalf("admisión parcial: quedan %d eventos, %d bytes; antes %d, %d", len(tr.cola), tr.bytesCola, n, n*len(antes))
				}
			} else {
				if len(tr.cola) != topeEventosTransporteWISP || tr.bytesCola != n*len(antes)+len(control) {
					t.Fatal("cupo exacto no admitió el par")
				}
				select {
				case <-tr.cerrada:
					t.Fatal("sesión cerrada con cupo exacto")
				default:
				}
			}
			for i := 0; i < n; i++ {
				b, e := tp.Recibir()
				if e != nil || !bytes.Equal(b, antes) {
					t.Fatalf("evento previo %d: %x %v", i, b, e)
				}
			}
			b, e := tp.Recibir()
			if libres == 1 {
				var fallo *errorFlujoWISP
				if b != nil || !errors.Is(e, ErrColaDesbordada) || errors.As(e, &fallo) {
					t.Fatalf("cierre debía ser general: %x %v", b, e)
				}
			} else {
				if e != nil || !bytes.Equal(b, control) {
					t.Fatalf("control: %x %v", b, e)
				}
				b, e = tp.Recibir()
				var fallo *errorFlujoWISP
				if b != nil || !errors.As(e, &fallo) || fallo.flujo != 9 {
					t.Fatalf("fallo: %x %v", b, e)
				}
			}
		})
	}
}

// Un ArrayBuffer grande con un solo CONTINUE no debe retener el
// backing completo del prefijo de 36 KiB por cada evento pendiente.
func TestWISPTransportePrefijoGrandeMemoriaRetenida(t *testing.T) {
	global := js.Global()
	original := global.Get("WebSocket")
	ws := global.Get("Object").New()
	cerrar := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer cerrar.Release()
	ws.Set("close", cerrar)
	fabrica := js.FuncOf(func(js.Value, []js.Value) any {
		go abrirMockWISPUnaVezInstalado(ws)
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
	tr := tp.(*transporteWebSocket)
	control := paqueteContinue(7, 5)
	prefijo := append(append([]byte(nil), control...), paqueteData(9, nil)...)
	arr := global.Get("Uint8Array").New(topeMensajeWISP + 1)
	js.CopyBytesToJS(arr, prefijo)
	evento := global.Get("Object").New()
	evento.Set("data", arr.Get("buffer"))
	const cantidad = 128
	var antes, despues runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	for i := 0; i < cantidad; i++ {
		ws.Get("onmessage").Invoke(evento)
	}
	runtime.GC()
	runtime.ReadMemStats(&despues)
	// El delta es del heap Go después de GC, no del ArrayBuffer JS,
	// reutilizado en todos los eventos. Dejar margen amplio a metadatos.
	delta := int64(despues.HeapAlloc) - int64(antes.HeapAlloc)
	t.Logf("prefijos=%d bytes contabilizados=%d heap Go retenido tras GC delta=%d", cantidad, tr.bytesCola, delta)
	if len(tr.cola) != cantidad*2 || tr.bytesCola != cantidad*len(control) {
		t.Fatal("contabilidad de eventos inesperada")
	}
	if delta > 2<<20 {
		t.Fatalf("prefijos cortos retienen backing excesivo: %d B", delta)
	}
	for i := 0; i < cantidad; i++ {
		b, e := tp.Recibir()
		if e != nil || !bytes.Equal(b, control) {
			t.Fatalf("prefijo %d: %x %v", i, b, e)
		}
		b, e = tp.Recibir()
		var fallo *errorFlujoWISP
		if b != nil || !errors.As(e, &fallo) || fallo.flujo != 9 {
			t.Fatalf("fallo %d: %x %v", i, b, e)
		}
	}
	if tr.bytesCola != 0 || len(tr.cola) != 0 {
		t.Fatal("cola no drenada")
	}
}
