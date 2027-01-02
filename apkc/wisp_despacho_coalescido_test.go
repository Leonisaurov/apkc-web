package main

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"testing"
)

// Transporte determinista que devuelve exactamente el mismo array inmutable.
// No genera gorutinas ni incluye la asignación del mensaje en la medición.
type transporteCoalescidoWISP struct {
	mensaje   []byte
	restantes int
}

func (t *transporteCoalescidoWISP) Enviar([]byte) error { return nil }
func (t *transporteCoalescidoWISP) Cerrar() error       { return nil }
func (t *transporteCoalescidoWISP) Recibir() ([]byte, error) {
	if t.restantes == 0 {
		return nil, io.EOF
	}
	t.restantes--
	return t.mensaje, nil
}

func clienteCoalescidoWISP(msg []byte, n int) *ClienteWISP {
	return &ClienteWISP{
		transporte: &transporteCoalescidoWISP{msg, n},
		flujos:     make(map[uint32]*flujoWISP),
		inicial:    make(chan struct{}),
		cerrado:    make(chan struct{}),
	}
}

func TestWISPDespachoCoalescidoSinAmplificacion(t *testing.T) {
	msg := bytes.Repeat(paqueteClose(77, motivoCierreVoluntario), topePaquetesMensajeWISP)
	const rondas = 64
	c := clienteCoalescidoWISP(msg, rondas)
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	c.bucleLectura()
	runtime.ReadMemStats(&despues)
	if !errors.Is(c.Err(), io.EOF) {
		t.Fatalf("mensaje válido rechazado: %v", c.Err())
	}
	delta := despues.TotalAlloc - antes.TotalAlloc
	t.Logf("%d mensajes de %d B, asignación total %d B, promedio %d B/mensaje", rondas, len(msg), delta, delta/rondas)
	if delta/rondas > 2048 {
		t.Fatalf("amplificación de heap en el despacho: %d B/mensaje", delta/rondas)
	}
}

func TestWISPDespachoCoalescidoAtomico(t *testing.T) {
	// El CONTINUE inicial válido no debe tener efecto si el último
	// control está truncado o excede la cota.
	for _, m := range [][]byte{
		append(paqueteContinue(0, 3), tipoWISPContinue, 1, 0, 0, 0, 1),
		append(paqueteContinue(0, 3), bytes.Repeat(paqueteClose(77, motivoCierreVoluntario), topePaquetesMensajeWISP)...),
	} {
		c := clienteCoalescidoWISP(m, 1)
		c.bucleLectura()
		if c.inicialListo || c.buffer != 0 || c.Err() == nil || errors.Is(c.Err(), io.EOF) {
			t.Fatalf("control parcial o rechazo perdido: inicial=%v crédito=%d err=%v", c.inicialListo, c.buffer, c.Err())
		}
	}
	// Mensaje válido: aplicar control antes de CLOSE de sesión, y
	// no aplicar el CONTINUE posterior al cierre.
	m := append(paqueteContinue(0, 3), paqueteClose(0, 0x49)...)
	m = append(m, paqueteContinue(0, 8)...)
	c := clienteCoalescidoWISP(m, 1)
	c.bucleLectura()
	var cierre *errorCierreWISP
	if !c.inicialListo || c.buffer != 3 || !errors.As(c.Err(), &cierre) || cierre.motivo != 0x49 {
		t.Fatalf("orden de control: inicial=%v crédito=%d err=%v", c.inicialListo, c.buffer, c.Err())
	}
}

func BenchmarkWISPDespachoCoalescido(b *testing.B) {
	for _, tc := range []struct {
		nombre string
		n      int
	}{{"uno", 1}, {"64", 64}, {"4096", 4096}} {
		b.Run(tc.nombre, func(b *testing.B) {
			msg := bytes.Repeat(paqueteClose(77, motivoCierreVoluntario), tc.n)
			c := clienteCoalescidoWISP(msg, b.N)
			b.ReportAllocs()
			b.SetBytes(int64(len(msg)))
			b.ResetTimer()
			c.bucleLectura()
			b.StopTimer()
			if !errors.Is(c.Err(), io.EOF) {
				b.Fatal(c.Err())
			}
		})
	}
}
