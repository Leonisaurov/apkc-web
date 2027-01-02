package main

import (
	"testing"
	"time"
)

// Una sesión con muchos flujos cuyos créditos se revocaron no debe
// retener todos los paquetes del relay y bloquear otra sesión.
func TestSalidaReservaEntreSesiones(t *testing.T) {
	bloqueada, _ := relayDirecto(t)
	sana, cl := relayDirecto(t)
	sana.srv = bloqueada.srv
	flujos := make([]*flujo, 0, cupoGlobal/cupoPorFlujo)
	for i := 0; i < cupoGlobal/cupoPorFlujo; i++ {
		f := nuevoFlujo(uint32(i+1), tipoFlujoTCP)
		f.recargarSalida(cupoPorFlujo)
		bloqueada.flujos[f.id] = f
		flujos = append(flujos, f)
	}
	fin := lanzar(func() {
		for _, f := range flujos {
			for i := 0; i < cupoPorFlujo; i++ {
				if !bloqueada.colaDatos(f, []byte{byte(i)}) {
					return
				}
			}
			f.recargarSalida(0)
		}
	})
	t.Cleanup(func() {
		for _, f := range flujos {
			f.cerrarRed(motivoCierreVoluntario, false)
		}
		esperarFin(t, fin)
		for _, f := range flujos {
			close(f.salida)
			bloqueada.escribirRed(f)
		}
		if total, compartidos, p1, p2 := len(bloqueada.srv.tokens), len(bloqueada.srv.compartidos), len(bloqueada.privados), len(sana.privados); total != 0 || compartidos != 0 || p1 != 0 || p2 != 0 {
			t.Errorf("reservas retenidas tras cerrar: global=%d compartido=%d privadas=%d/%d", total, compartidos, p1, p2)
		}
	})
	// Si se llena el global, el productor termina. Si hay una reserva
	// para otras sesiones, queda bloqueado tras consumir su porción.
	select {
	case <-fin:
	case <-time.After(150 * time.Millisecond):
	}
	esperarCondicion(t, func() bool { return len(bloqueada.srv.tokens) >= cupoCompartido+cupoPrivadoSesion })
	ocupados := len(bloqueada.srv.tokens)
	if ocupados != cupoCompartido+cupoPrivadoSesion {
		t.Fatalf("una sesión excedió su parte privada+común: %d", ocupados)
	}
	f := nuevoFlujo(77, tipoFlujoTCP)
	sana.flujos[f.id] = f
	enviado := lanzar(func() {
		defer close(f.salida)
		sana.colaDatos(f, []byte("sano"))
	})
	writer := lanzar(func() { sana.escribirRed(f) })
	defer func() { f.cerrarRed(motivoCierreVoluntario, false); esperarFin(t, enviado); esperarFin(t, writer) }()
	ch := lectorFondo(cl.ws)
	select {
	case l := <-ch:
		if l.err != nil || l.p.tipo != tipoData || l.p.streamID != 77 || string(l.p.carga) != "sano" {
			t.Fatalf("sesión saludable: %+v", l)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("sesión sana sin DATA: tokens retenidos por una sesión=%d/%d", ocupados, cupoGlobal)
	}
	t.Logf("sesión sana avanzó con %d/%d tokens retenidos por sesión pausada", ocupados, cupoGlobal)
}
