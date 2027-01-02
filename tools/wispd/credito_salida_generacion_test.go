package main

import (
	"bytes"
	"io"
	"testing"
	"time"
)

// El relay también admite una ventana absoluta del cliente. Una
// reserva de salida anterior a CONTINUE/0 no autoriza una trama que
// todavía espera el mutex WebSocket; su hermano sí debe progresar.
func TestCreditoSalidaRenovadoAntesDeWS(t *testing.T) {
	c, cl := relayDirecto(t)
	ch := lectorFondo(cl.ws)
	r := guion(t, lecturaGuion{[]byte("primero"), nil}, lecturaGuion{[]byte("segundo"), nil}, lecturaGuion{[]byte("final"), io.EOF})
	f := flujoDirecto(t, c, r)
	f.recargarSalida(1)
	reader := lanzar(func() { c.leerRed(f) })
	esperarCondicion(t, func() bool { return len(f.salida) == 1 && r.leidas.Load() == 2 && len(c.srv.tokens) == 1 })
	c.escribe.Lock()
	writer := lanzar(func() { c.escribirRed(f) })
	esperarCondicion(t, func() bool { return len(f.salida) == 0 })
	f.recargarSalida(0)
	c.escribe.Unlock()
	select {
	case lleg := <-ch:
		t.Fatalf("DATA sin crédito de salida vigente: type=%x stream=%d carga=%q err=%v", lleg.p.tipo, lleg.p.streamID, lleg.p.carga, lleg.err)
	case <-time.After(80 * time.Millisecond):
	}
	hermano := nuevoFlujo(2, tipoFlujoTCP)
	hermano.conn = guion(t, lecturaGuion{[]byte("sano"), io.EOF})
	c.mu.Lock()
	c.flujos[hermano.id] = hermano
	c.mu.Unlock()
	c.leerRed(hermano)
	otro := lanzar(func() { c.escribirRed(hermano) })
	p := esperarPaquete(t, ch)
	if p.tipo != tipoData || p.streamID != 2 || !bytes.Equal(p.carga, []byte("sano")) {
		t.Fatalf("hermano bloqueado/mezclado: %+v", p)
	}
	p = esperarPaquete(t, ch)
	if p.tipo != tipoClose || p.streamID != 2 {
		t.Fatalf("cierre hermano: %+v", p)
	}
	esperarFin(t, otro)
	// Tres renovaciones de exactamente un paquete deben ir al orden
	// pendiente; el productor nuevo no puede robar la del escritor FIFO.
	for _, want := range []string{"primero", "segundo", "final"} {
		f.recargarSalida(1)
		p = esperarPaquete(t, ch)
		if p.tipo != tipoData || p.streamID != 1 || string(p.carga) != want {
			t.Fatalf("FIFO tras renovar: %+v want %q", p, want)
		}
	}
	p = esperarPaquete(t, ch)
	if p.tipo != tipoClose || p.streamID != 1 || motivoDe(p) != motivoCierreVoluntario {
		t.Fatalf("EOF final: %+v", p)
	}
	esperarFin(t, reader)
	esperarFin(t, writer)
	if len(c.srv.tokens) != 0 {
		t.Fatalf("tokens pendientes: %d", len(c.srv.tokens))
	}
	f.mu.Lock()
	pendientes := f.pendientesSalida
	f.mu.Unlock()
	if pendientes != 0 {
		t.Fatalf("reservas de crédito pendientes: %d", pendientes)
	}
}

func TestCreditoSalidaRevocadoAbortarDrenaReservas(t *testing.T) {
	c, cl := relayDirecto(t)
	r := guion(t, lecturaGuion{[]byte("a"), nil}, lecturaGuion{[]byte("b"), nil}, lecturaGuion{[]byte("c"), nil})
	f := flujoDirecto(t, c, r)
	f.recargarSalida(2)
	reader := lanzar(func() { c.leerRed(f) })
	esperarCondicion(t, func() bool { return len(f.salida) == 2 && r.leidas.Load() == 3 && len(c.srv.tokens) == 2 })
	f.recargarSalida(0)
	writer := lanzar(func() { c.escribirRed(f) })
	esperarCondicion(t, func() bool { return len(f.salida) == 1 })
	// Cerrar mientras el consumidor espera el nuevo crédito y el
	// productor espera presupuesto, sin entregar ninguna trama.
	c.cerrarFlujo(f.id, motivoCierreVoluntario, true)
	comprobarCierre(t, cl, motivoCierreVoluntario)
	esperarFin(t, reader)
	esperarFin(t, writer)
	f.mu.Lock()
	pendientes := f.pendientesSalida
	f.mu.Unlock()
	if len(c.srv.tokens) != 0 || pendientes != 0 {
		t.Fatalf("retuvo tokens=%d reservas=%d", len(c.srv.tokens), pendientes)
	}
}
