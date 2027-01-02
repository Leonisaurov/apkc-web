package main

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

// Modelo de sockets todavía sin resolver: el lector WS no puede esperar
// a que DNS/Write libere las colas de otra conexión.
func TestEntradaReservaEntreSesiones(t *testing.T) {
	bloqueada, _ := relayDirecto(t)
	sana, _ := relayDirecto(t)
	sana.srv = bloqueada.srv
	datos := make([]byte, tamMaxDatos)
	var flujos []*flujo
	crear := func(c *conexion, id uint32) *flujo {
		f := nuevoFlujo(id, tipoFlujoTCP)
		f.creditoEntrada = 64
		f.entrada = make(chan paqueteEntrada, 64)
		f.redLista = make(chan struct{})
		c.flujos[id] = f
		return f
	}
	for id := uint32(1); id <= 16; id++ {
		f := crear(bloqueada, id)
		flujos = append(flujos, f)
		for i := 0; i < 64; i++ {
			bloqueada.datosAlSocket(id, datos)
		}
	}
	f := crear(sana, 99)
	t.Cleanup(func() {
		for _, f := range flujos {
			f.cerrarRed(motivoCierreVoluntario, false)
			bloqueada.escribirColaEntrada(f)
		}
		f.cerrarRed(motivoCierreVoluntario, false)
		sana.escribirColaEntrada(f)
		if n, comun, p1, p2 := sana.srv.bytesEntrada.Load(), sana.srv.bytesEntradaComun.Load(), bloqueada.entradaPrivada.Load(), sana.entradaPrivada.Load(); n != 0 || comun != 0 || p1 != 0 || p2 != 0 {
			t.Errorf("reserva pendiente global=%d comun=%d privadas=%d/%d", n, comun, p1, p2)
		}
	})
	ocupados := sana.srv.bytesEntrada.Load()
	if ocupados != topeEntradaComun+topeEntradaPrivada {
		t.Fatalf("no saturó banco: %d", ocupados)
	}
	sana.datosAlSocket(f.id, []byte("sano"))
	if !f.admiteEntrada() || len(f.entrada) != 1 {
		t.Fatalf("otra sesión rechazó DATA: retenidos=%d/%d, cola=%d", ocupados, topeEntradaGlobal, len(f.entrada))
	}
	// El socket de la sesión sana recibe bytes reales sin esperar al DNS de otra sesión.
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	f.conn = a
	close(f.redLista)
	writer := lanzar(func() { sana.escribirColaEntrada(f) })
	defer func() { f.cerrarRed(motivoCierreVoluntario, false); esperarFin(t, writer) }()
	_ = b.SetReadDeadline(time.Now().Add(time.Second))
	got := make([]byte, 4)
	if _, err := io.ReadFull(b, got); err != nil || !bytes.Equal(got, []byte("sano")) {
		t.Fatalf("socket sano: %q %v", got, err)
	}
	esperarCondicion(t, func() bool { return sana.entradaPrivada.Load() == 0 })
	t.Logf("sesión sana admitió DATA con %d/%d bytes retenidos", ocupados, topeEntradaGlobal)
}

func TestEntradaReservaParcialYRechazoAtomico(t *testing.T) {
	c, _ := relayDirecto(t)
	n := topeEntradaPrivada - 1
	a, ok := c.reservarEntrada(n)
	if !ok || a != 0 {
		t.Fatal("reserva privada inicial")
	}
	b, ok := c.reservarEntrada(2)
	if !ok || b != 1 || c.entradaPrivada.Load() != topeEntradaPrivada || c.srv.bytesEntradaComun.Load() != 1 {
		t.Fatal("una trama debe poder dividirse entre cuotas")
	}
	c.liberarEntrada(paqueteEntrada{datos: make([]byte, 2), comun: b})
	c.liberarEntrada(paqueteEntrada{datos: make([]byte, n), comun: a})
	if c.srv.bytesEntrada.Load() != 0 || c.srv.bytesEntradaComun.Load() != 0 || c.entradaPrivada.Load() != 0 {
		t.Fatal("reserva parcial no liberada")
	}
	// Estado de una bolsa común ocupada por otras sesiones.
	c.srv.bytesEntradaComun.Store(topeEntradaComun)
	c.srv.bytesEntrada.Store(topeEntradaComun)
	if _, ok := c.reservarEntrada(topeEntradaPrivada + 1); ok || c.entradaPrivada.Load() != 0 || c.srv.bytesEntrada.Load() != topeEntradaComun {
		t.Fatal("rechazo no atómico")
	}
	p, ok := c.reservarEntrada(topeEntradaPrivada)
	if !ok || p != 0 {
		t.Fatal("perdió cuota privada tras rechazo")
	}
	c.liberarEntrada(paqueteEntrada{datos: make([]byte, topeEntradaPrivada), comun: p})
	if c.entradaPrivada.Load() != 0 || c.srv.bytesEntradaComun.Load() != topeEntradaComun || c.srv.bytesEntrada.Load() != topeEntradaComun {
		t.Fatal("alteró reserva de otras sesiones")
	}
	c.srv.bytesEntradaComun.Store(0)
	c.srv.bytesEntrada.Store(0)
}
