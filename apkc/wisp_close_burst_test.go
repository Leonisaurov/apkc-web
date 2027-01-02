package main

import (
	"io"
	"sync"
	"testing"
	"time"
)

func TestWISPRafagaDeCierresLegitimos(t *testing.T) {
	relay, extremo := nuevoRelayPrueba(t, 64, true, nil)
	tr := &transporteWISPConPausa{TransporteWISP: extremo, entro: make(chan struct{}), liberar: make(chan struct{})}
	c := NuevoClienteWISP(tr)
	defer c.Cerrar()
	var liberar sync.Once
	defer liberar.Do(func() { close(tr.liberar) })
	flujos := make([]*flujoWISP, 0, 128)
	for i := 0; i < 128; i++ {
		f, e := c.abrirTCPCrudo("destino.test", 443)
		if e != nil {
			t.Fatal(e)
		}
		flujos = append(flujos, f.(*flujoWISP))
	}
	hermano := flujos[0]
	fin := make(chan error, 1)
	go func() { _, e := hermano.Write([]byte("sano")); fin <- e }()
	select {
	case <-tr.entro:
	case <-time.After(2 * time.Second):
		t.Fatal("no empezó DATA hermano")
	}
	// El DATA ocupa la puerta de envío. Cerrar los otros 127 flujos no
	// debe bloquear al lector ni tumbar una sesión que sigue recuperable.
	var wg sync.WaitGroup
	for _, f := range flujos[1:] {
		wg.Add(1)
		go func() { defer wg.Done(); _ = f.Close() }()
	}
	cierres := make(chan struct{})
	go func() { wg.Wait(); close(cierres) }()
	select {
	case <-cierres:
	case <-time.After(2 * time.Second):
		t.Fatal("Close bloqueó detrás del DATA")
	}
	if err := c.Err(); err != nil {
		t.Fatalf("127 cierres legítimos tumbaron flujo hermano: %v (cola=%d/%d)", err, len(c.avisos), cap(c.avisos))
	}
	liberar.Do(func() { close(tr.liberar) })
	select {
	case e := <-fin:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("write hermano no se reanudó")
	}
	_ = hermano.SetDeadline(time.Now().Add(2 * time.Second))
	var eco [4]byte
	if _, e := io.ReadFull(hermano, eco[:]); e != nil || string(eco[:]) != "sano" {
		t.Fatalf("hermano: %q %v", eco, e)
	}
	for _, f := range flujos[1:] {
		if motivo := esperarCierre(t, relay, f.id); motivo != motivoCierreVoluntario {
			t.Fatalf("CLOSE flujo %d = %x", f.id, motivo)
		}
	}
	if err := c.Err(); err != nil {
		t.Fatal(err)
	}
	if c.topeGlobal.enUso() != 0 {
		t.Fatalf("presupuesto residual=%d", c.topeGlobal.enUso())
	}
}
