// Package turnos is a bounded, cooperative stack-parking experiment.
// The driving session and every task share exactly one execution token.
// It is not an Android scheduler: the driver chooses explicit safe points and
// supplies the execution-local context exchange. Never park while holding a
// host lock, running JNI, or inside an unsupported/reentrant framework call.
package turnos

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

var (
	ErrCerrado = errors.New("planificador cerrado")
	ErrLimite  = errors.New("límite de tareas suspendidas")
	ErrTarea   = errors.New("tarea desconocida")
)

// Evento describes one actual yield or completion, not a fabricated IO result.
type Evento struct {
	ID         uint64
	Suspendida bool
	Err        error
}

type Turno struct {
	permiso   chan error
	evento    chan Evento
	id        uint64
	cancelado error
}

// Ceder parks the current Go stack. The caller resumes at this exact call
// rather than replaying instructions. Cancellation is sticky and returned as a
// distinct error, never as EOF or a successful zero-byte read.
func (t *Turno) Ceder() error {
	if t.cancelado != nil {
		return t.cancelado
	}
	t.evento <- Evento{ID: t.id, Suspendida: true}
	t.cancelado = <-t.permiso
	return t.cancelado
}

type tarea[E any] struct {
	turno  *Turno
	estado E
	done   chan struct{}
}

// Planificador is confined to its driving session goroutine. It is not safe
// to call from the task or from a second driver. intercambio replaces ONLY
// execution-local state, returning what was replaced; heap and app model state
// are shared but may be accessed solely while holding the token.
type Planificador[E any] struct {
	intercambio func(E) E
	tareas      map[uint64]*tarea[E]
	siguiente   uint64
	maximo      int
	cerrado     bool
}

func Nuevo[E any](maximo int, intercambio func(E) E) *Planificador[E] {
	if maximo < 1 || maximo > 64 || intercambio == nil {
		panic("planificador inválido")
	}
	return &Planificador[E]{intercambio: intercambio, tareas: make(map[uint64]*tarea[E]), maximo: maximo}
}

func (p *Planificador[E]) Pendientes() int { return len(p.tareas) }

// IDs returns a deterministic snapshot, so a pump resumes each parked task
// at most once, even if a callback schedules another task.
func (p *Planificador[E]) IDs() []uint64 {
	ids := make([]uint64, 0, len(p.tareas))
	for id := range p.tareas {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (p *Planificador[E]) Iniciar(estado E, cuerpo func(*Turno) error) (Evento, error) {
	if p.cerrado {
		return Evento{}, ErrCerrado
	}
	if len(p.tareas) >= p.maximo || p.siguiente == ^uint64(0) {
		return Evento{}, ErrLimite
	}
	if cuerpo == nil {
		return Evento{}, ErrTarea
	}
	p.siguiente++
	id := p.siguiente
	t := &Turno{permiso: make(chan error), evento: make(chan Evento), id: id}
	f := &tarea[E]{turno: t, estado: estado, done: make(chan struct{})}
	p.tareas[id] = f
	go func() {
		defer close(f.done)
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("fallo en turno cooperativo: %v", r)
			}
			t.evento <- Evento{ID: id, Err: err}
		}()
		if err = <-t.permiso; err != nil {
			return
		}
		err = cuerpo(t)
	}()
	return p.entregar(f, nil), nil
}

func (p *Planificador[E]) entregar(f *tarea[E], motivo error) Evento {
	// Driver is the sole owner until the worker receives its permission.
	anterior := p.intercambio(f.estado)
	f.turno.permiso <- motivo
	ev := <-f.turno.evento
	// Channel synchronization ensures that the worker is now parked or done;
	// no task accesses execution state during either exchange.
	f.estado = p.intercambio(anterior)
	if !ev.Suspendida {
		<-f.done
		delete(p.tareas, ev.ID)
	}
	return ev
}

func (p *Planificador[E]) Reanudar(id uint64) (Evento, error) {
	if p.cerrado {
		return Evento{}, ErrCerrado
	}
	f := p.tareas[id]
	if f == nil {
		return Evento{}, ErrTarea
	}
	return p.entregar(f, nil), nil
}

func (p *Planificador[E]) Cancelar(id uint64) (Evento, error) {
	f := p.tareas[id]
	if f == nil {
		return Evento{}, ErrTarea
	}
	// Ceder will continue to return cancellation without parking again.
	return p.entregar(f, context.Canceled), nil
}

func (p *Planificador[E]) Cerrar() []Evento {
	p.cerrado = true
	ids := make([]uint64, 0, len(p.tareas))
	for id := range p.tareas {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	resultados := make([]Evento, 0, len(ids))
	for _, id := range ids {
		ev, err := p.Cancelar(id)
		if err != nil {
			ev = Evento{ID: id, Err: err}
		}
		resultados = append(resultados, ev)
	}
	return resultados
}
