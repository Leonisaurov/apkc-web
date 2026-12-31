//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"
	"testing"
	"time"
)

func TestWISPTransporteConservaOrdenDeFallos(t *testing.T) {
	tr := &transporteWebSocket{cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	fallo := &errorFlujoWISP{flujo: 1, err: ErrColaDesbordada}
	tr.encolar([]byte("antes"))
	tr.entregarFallo(fallo)
	tr.encolar([]byte("despues"))
	b, e := tr.Recibir()
	if string(b) != "antes" || e != nil {
		t.Fatalf("primer mensaje=%q, %v", b, e)
	}
	b, e = tr.Recibir()
	if b != nil || !errors.Is(e, ErrColaDesbordada) {
		t.Fatalf("se alteró el orden del fallo: %q, %v", b, e)
	}
	b, e = tr.Recibir()
	if string(b) != "despues" || e != nil {
		t.Fatalf("último mensaje=%q, %v", b, e)
	}
}

func TestWISPTransporteAcotaColaPendiente(t *testing.T) {
	tr := &transporteWebSocket{cerrada: make(chan struct{}), aviso: make(chan struct{}, 1)}
	bloque := make([]byte, 16<<20)
	for i := 0; i < 5; i++ {
		tr.encolar(bloque)
	}
	select {
	case <-tr.cerrada:
		if !errors.Is(tr.error(), ErrColaDesbordada) {
			t.Fatalf("cierre inesperado: %v", tr.error())
		}
	default:
		t.Fatal("la cola general del transporte admite 80 MiB sin contrapresión")
	}
}

func TestWISPTransporteRetiraEventosAlCerrar(t *testing.T) {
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
	tr, e := AbrirWebSocketWISP(cfg)
	if e != nil {
		t.Fatal(e)
	}
	if e = tr.Cerrar(); e != nil {
		t.Fatal(e)
	}
	for _, nombre := range []string{"onopen", "onmessage", "onclose", "onerror"} {
		if !ws.Get(nombre).IsNull() {
			t.Fatalf("evento todavía conectado: %s", nombre)
		}
	}
}
