package main

import (
	"errors"
	"net"
	"runtime"
	"testing"
	"time"
)

// Fuerza el interleaving real de DATA desbordado y Close sin dormir para
// adivinar el planificador: el presupuesto bloqueado garantiza que DATA
// ya tiene la referencia al flujo y su mutex de cola.
func TestWISPDesbordeYCloseUnSoloAviso(t *testing.T) {
	c := &ClienteWISP{
		flujos:     make(map[uint32]*flujoWISP),
		topeFlujo:  64,
		topeGlobal: nuevoTopeBytes(1),
		avisos:     make(chan []byte, topeFlujosActivosWISP),
		cerrado:    make(chan struct{}),
	}
	f := nuevoFlujoWISP(c, 1, "destino.test", 443, 1)
	hermano := nuevoFlujoWISP(c, 2, "hermano.test", 443, 1)
	c.flujos[f.id], c.flujos[hermano.id] = f, hermano
	c.topeGlobal.mu.Lock()
	bloqueado := true
	defer func() {
		if bloqueado {
			c.topeGlobal.mu.Unlock()
		}
	}()
	dataFin := make(chan struct{})
	go func() { defer close(dataFin); c.despacharData(f.id, []byte{1, 2}, 0) }()
	hasta := time.Now().Add(2 * time.Second)
	for f.cola.mu.TryLock() {
		f.cola.mu.Unlock()
		if time.Now().After(hasta) {
			t.Fatal("DATA no alcanzó la reserva global")
		}
		runtime.Gosched()
	}
	// Close gana el bit de cierre del flujo, pero aún no puede cerrar
	// la cola ni olvidarlo: DATA conserva q.mu mientras espera global.
	closeFin := make(chan error, 1)
	go func() { closeFin <- f.Close() }()
	select {
	case <-f.cerrada:
	case <-time.After(2 * time.Second):
		t.Fatal("Close no ganó el cierre")
	}
	c.topeGlobal.mu.Unlock()
	bloqueado = false
	select {
	case <-dataFin:
	case <-time.After(2 * time.Second):
		t.Fatal("DATA no terminó")
	}
	select {
	case err := <-closeFin:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close no terminó")
	}
	var avisos [][]byte
	for len(c.avisos) > 0 {
		avisos = append(avisos, <-c.avisos)
	}
	if len(avisos) != 1 {
		t.Fatalf("un flujo cerrado emitió %d avisos CLOSE, esperado uno: %x", len(avisos), avisos)
	}
	p, err := decodificarPaquetes(avisos[0])
	if err != nil || len(p) != 1 || p[0].tipo != tipoWISPClose || p[0].flujo != f.id || p[0].carga[0] != motivoCierreVoluntario {
		t.Fatalf("CLOSE ganador: %x %v", avisos[0], err)
	}
	if !errors.Is(f.comprobarAbierta(), net.ErrClosed) || c.flujo(f.id) != nil {
		t.Fatal("flujo no quedó cerrado/olvidado")
	}
	if c.flujo(hermano.id) != hermano || hermano.comprobarAbierta() != nil || c.Err() != nil {
		t.Fatal("hermano o sesión cerrados")
	}
	c.topeGlobal.mu.Lock()
	usado, reservado, trozos := c.topeGlobal.usado, c.topeGlobal.reservado, c.topeGlobal.trozos
	c.topeGlobal.mu.Unlock()
	if usado != 0 || reservado != 0 || trozos != 0 {
		t.Fatalf("presupuesto residual usado=%d reservado=%d trozos=%d", usado, reservado, trozos)
	}
}
