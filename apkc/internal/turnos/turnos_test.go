package turnos

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

type marco struct {
	metodo    string
	registros []int
	pasos     int
}

func TestRetomaMarcosYUIEntreLecturas(t *testing.T) {
	activo := marco{"UI", []int{10}, 0}
	intercambiar := func(nuevo marco) marco { viejo := activo; activo = nuevo; return viejo }
	p := Nuevo(2, intercambiar)
	var trazas []string
	var bytes []byte
	// Nested function local remains live across each yield.
	leer := func(turno *Turno) (byte, error) {
		for len(bytes) == 0 {
			activo.pasos++
			if err := turno.Ceder(); err != nil {
				return 0, err
			}
		}
		b := bytes[0]
		bytes = bytes[1:]
		return b, nil
	}
	e, err := p.Iniciar(marco{"RFCOMM", []int{20}, 0}, func(turno *Turno) error {
		local := 0
		for {
			b, err := leer(turno)
			if err != nil {
				return err
			}
			if activo.metodo != "RFCOMM" || activo.registros[0] != 20 {
				return fmt.Errorf("marco cambiado")
			}
			local += int(b)
			trazas = append(trazas, fmt.Sprintf("rx:%d:%d", b, local))
		}
	})
	if err != nil || !e.Suspendida || activo.metodo != "UI" {
		t.Fatal(e, err, activo)
	}
	id := e.ID
	for i, b := range []byte{0, 65, 255} {
		activo.registros[0]++
		activo.pasos++
		trazas = append(trazas, fmt.Sprintf("ui:%d", i))
		// No data poll keeps waiting, without a fake success or EOF.
		e, err = p.Reanudar(id)
		if err != nil || !e.Suspendida {
			t.Fatal(e, err)
		}
		bytes = append(bytes, b)
		e, err = p.Reanudar(id)
		if err != nil || !e.Suspendida {
			t.Fatal(e, err)
		}
		if activo.registros[0] != 11+i || activo.metodo != "UI" {
			t.Fatal(activo)
		}
	}
	e, err = p.Cancelar(id)
	if err != nil || e.Suspendida || !errors.Is(e.Err, context.Canceled) || p.Pendientes() != 0 {
		t.Fatal(e, err, p.Pendientes())
	}
	if want := []string{"ui:0", "rx:0:0", "ui:1", "rx:65:65", "ui:2", "rx:255:320"}; !reflect.DeepEqual(trazas, want) {
		t.Fatalf("%v != %v", trazas, want)
	}
	if activo.pasos != 3 || activo.registros[0] != 13 {
		t.Fatal(activo)
	}
	t.Logf("actual sequence %v; cancellation distinct from EOF", trazas)
}

func TestLimiteCancelacionYCierreSinEjecutores(t *testing.T) {
	activo := 0
	p := Nuevo(2, func(n int) int { old := activo; activo = n; return old })
	limpios := []int{}
	cuerpo := func(t *Turno) error {
		propietario := activo
		defer func() { limpios = append(limpios, propietario) }()
		err := t.Ceder()
		if !errors.Is(err, context.Canceled) {
			return fmt.Errorf("unexpected resume: %v", err)
		}
		// Cancellation remains sticky even if the guest catches the first error.
		if !errors.Is(t.Ceder(), context.Canceled) {
			return errors.New("cancelación perdida")
		}
		if activo != propietario {
			return errors.New("marco incorrecto")
		}
		return err
	}
	a, err := p.Iniciar(1, cuerpo)
	if err != nil || !a.Suspendida {
		t.Fatal(a, err)
	}
	b, err := p.Iniciar(2, cuerpo)
	if err != nil || !b.Suspendida {
		t.Fatal(b, err)
	}
	if _, err = p.Iniciar(3, cuerpo); !errors.Is(err, ErrLimite) {
		t.Fatal(err)
	}
	evs := p.Cerrar()
	if len(evs) != 2 || evs[0].ID != a.ID || evs[1].ID != b.ID || p.Pendientes() != 0 || activo != 0 {
		t.Fatal(evs, activo)
	}
	for _, ev := range evs {
		if ev.Suspendida || !errors.Is(ev.Err, context.Canceled) {
			t.Fatal(ev)
		}
	}
	if !reflect.DeepEqual(limpios, []int{1, 2}) {
		t.Fatal(limpios)
	}
	if _, err := p.Reanudar(a.ID); !errors.Is(err, ErrCerrado) {
		t.Fatal(err)
	}
	if _, err := p.Iniciar(9, cuerpo); !errors.Is(err, ErrCerrado) {
		t.Fatal(err)
	}
	if len(p.Cerrar()) != 0 {
		t.Fatal("double close")
	}
	t.Logf("two parked tasks cancel and unwind before close returns")
}

func TestFalloNoPierdeContexto(t *testing.T) {
	activo := "ui"
	p := Nuevo(1, func(n string) string { old := activo; activo = n; return old })
	e, err := p.Iniciar("worker", func(t *Turno) error { panic("test") })
	if err != nil || e.Suspendida || e.Err == nil || activo != "ui" || p.Pendientes() != 0 {
		t.Fatal(e, err, activo)
	}
	e, err = p.Iniciar("worker2", func(t *Turno) error { return nil })
	if err != nil || e.Suspendida || e.Err != nil || activo != "ui" {
		t.Fatal(e, err, activo)
	}
}
