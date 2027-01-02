//go:build go1.27

package main

import (
	"errors"
	"io"
	"testing"
	"testing/cryptotest"
	"time"
)

func TestWISPNoReutilizaIDDeFlujoCerrado(t *testing.T) {
	relay, tr := nuevoRelayPrueba(t, 64, true, nil)
	c := NuevoClienteWISP(tr)
	defer c.Cerrar()
	cryptotest.SetGlobalRandom(t, 20270102)
	anterior, e := c.abrirTCPCrudo("destino.test", 443)
	if e != nil {
		t.Fatal(e)
	}
	id := anterior.(*flujoWISP).id
	if e = anterior.Close(); e != nil {
		t.Fatal(e)
	}
	esperarCierre(t, relay, id)
	cryptotest.SetGlobalRandom(t, 20270102)
	nuevo, e := c.abrirTCPCrudo("destino.test", 443)
	if e != nil {
		t.Fatal(e)
	}
	defer nuevo.Close()
	if nuevo.(*flujoWISP).id == id {
		t.Fatalf("stream ID %d reutilizado dentro de una sesión: una trama tardía puede afectar al nuevo flujo", id)
	}
	relay.enviar(paqueteClose(id, motivoCierreVoluntario))
	_ = nuevo.SetDeadline(time.Now().Add(2 * time.Second))
	if _, e = nuevo.Write([]byte("sano")); e != nil {
		t.Fatal(e)
	}
	var b [4]byte
	if _, e = io.ReadFull(nuevo, b[:]); e != nil || string(b[:]) != "sano" {
		t.Fatalf("flujo nuevo tras CLOSE tardío: %q %v", b, e)
	}
}

func TestWISPIDLimitesSinReutilizar(t *testing.T) {
	relay, tr := nuevoRelayPrueba(t, 64, true, nil)
	c := NuevoClienteWISP(tr)
	defer c.Cerrar()
	// Simular el extremo aritmético sin emitir miles de millones de CONNECT.
	c.mu.Lock()
	c.idsAsignados = uint64(^uint32(0)) - 2
	c.siguienteID = ^uint32(0) - 1
	c.mu.Unlock()
	a, e := c.abrirTCPCrudo("destino.test", 443)
	if e != nil || a.(*flujoWISP).id != ^uint32(0) {
		t.Fatalf("ID máximo: %v %v", a, e)
	}
	b, e := c.abrirTCPCrudo("destino.test", 443)
	if e != nil || b.(*flujoWISP).id != 1 {
		t.Fatalf("saltó cero: %v %v", b, e)
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	esperarCierre(t, relay, a.(*flujoWISP).id)
	n, e := c.abrirTCPCrudo("destino.test", 443)
	if n != nil || !errors.Is(e, ErrIDsWISPAgotados) {
		t.Fatalf("agotamiento: %v %v", n, e)
	}
	_ = b.SetDeadline(time.Now().Add(2 * time.Second))
	if _, e = b.Write([]byte("ok")); e != nil {
		t.Fatal(e)
	}
	var got [2]byte
	if _, e = io.ReadFull(b, got[:]); e != nil || string(got[:]) != "ok" {
		t.Fatalf("sesión afectada: %q %v", got, e)
	}
}
