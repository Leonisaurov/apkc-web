//go:build js && wasm

package main

import (
	"errors"
	"os"
	"runtime"
	"syscall/js"
	"testing"
	"time"
)

// El escritor que sí adquirió la puerta puede seguir esperando que el
// propio WebSocket drene. También ahí debe evitar copiar DATA hasta que
// el plazo, generación y presupuesto permitan intentarlo.
func TestWISPTransporteDrenaAntesDeCopiarDATA(t *testing.T) {
	ws := js.Global().Get("Object").New()
	ws.Set("readyState", 1)
	pendiente := 0
	entro := make(chan struct{}, 1)
	getter := js.FuncOf(func(js.Value, []js.Value) any {
		if pendiente > 0 {
			select {
			case entro <- struct{}{}:
			default:
			}
		}
		return pendiente
	})
	defer getter.Release()
	enviados := 0
	correcto := false
	send := js.FuncOf(func(_ js.Value, args []js.Value) any {
		a := args[0]
		if a.Index(0).Int() == int(tipoWISPData) {
			enviados++
			correcto = a.Get("length").Int() == tamMaxDatosWISP+cabeceraWISP && a.Index(cabeceraWISP).Int() == 0x5a && a.Index(tamMaxDatosWISP+cabeceraWISP-1).Int() == 0xa5
		}
		return nil
	})
	defer send.Release()
	closeJS := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer closeJS.Release()
	js.Global().Get("Object").Call("defineProperty", ws, "bufferedAmount", map[string]any{"get": getter})
	ws.Set("send", send)
	ws.Set("close", closeJS)
	tr := &transporteWebSocket{ws: ws, cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	c := NuevoClienteWISP(tr)
	defer c.Cerrar()
	tr.encolar(paqueteContinue(0, 1))
	conn, e := c.abrirTCPCrudo("fixture.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	f := conn.(*flujoWISP)
	bloque := make([]byte, tamMaxDatosWISP)
	bloque[0] = 0x5a
	bloque[len(bloque)-1] = 0xa5
	const vueltas = 64
	type resultado struct {
		n int
		e error
	}
	fin := make(chan resultado, 1)
	pendiente = umbralBufferWISP + 1
	runtime.GC()
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	for i := 0; i < vueltas; i++ {
		select {
		case <-entro:
		default:
		} // limpiar un aviso anterior
		_ = f.SetWriteDeadline(time.Time{})
		go func() { n, e := f.Write(bloque); fin <- resultado{n, e} }()
		select {
		case <-entro:
		case <-time.After(time.Second):
			t.Fatal("Write no entró a drenaje")
		}
		_ = f.SetWriteDeadline(time.Now().Add(-time.Second))
		select {
		case r := <-fin:
			if r.n != 0 || !errors.Is(r.e, os.ErrDeadlineExceeded) {
				t.Fatalf("Write %d %v", r.n, r.e)
			}
		case <-time.After(time.Second):
			t.Fatal("Write no canceló")
		}
		esperarCreditoPruebaWISP(t, f, 1, 0)
	}
	runtime.ReadMemStats(&despues)
	delta := despues.TotalAlloc - antes.TotalAlloc
	t.Logf("drenaje: %d DATA de %d B cancelados, Go TotalAlloc delta=%d B", vueltas, len(bloque), delta)
	if enviados != 0 {
		t.Fatal("DATA cancelado llegó a send")
	}
	pendiente = 0
	_ = f.SetWriteDeadline(time.Now().Add(time.Second))
	if n, e := f.Write(bloque); n != len(bloque) || e != nil || enviados != 1 || !correcto {
		t.Fatalf("recuperación n=%d e=%v enviados=%d correcto=%v", n, e, enviados, correcto)
	}
	if delta >= 512<<10 {
		t.Fatalf("copias antes del drenaje: %d B", delta)
	}
}
