package main

import (
	"errors"
	"os"
	"testing"
	"time"
)

func esperarCreditoPruebaWISP(t *testing.T, f *flujoWISP, esperado int64, generacion uint64) {
	t.Helper()
	hasta := time.Now().Add(time.Second)
	for time.Now().Before(hasta) {
		f.mu.Lock()
		credito, gen := f.credito, f.generacionCredito
		f.mu.Unlock()
		if credito == esperado && gen == generacion {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no llegó crédito=%d generación=%d", esperado, generacion)
}

// El CONTINUE es absoluto. Si una escritura aún no ha entrado al
// transporte, no puede gastar una concesión de una generación anterior.
func TestWISPCreditoRenovadoAntesDeEnviar(t *testing.T) {
	relay, extremo := nuevoRelayPrueba(t, 1, true, nil)
	c := NuevoClienteWISP(extremo)
	defer c.Cerrar()
	conn, e := c.abrirTCPCrudo("credito.test", 80)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	f := conn.(*flujoWISP)
	f.mu.Lock()
	gen := f.generacionCredito
	f.mu.Unlock()
	// Modelo exacto del otro flujo que ocupa la puerta de envío.
	if err := c.adquirirEnvio(nil); err != nil {
		t.Fatal(err)
	}
	ocupada := true
	defer func() {
		if ocupada {
			c.liberarEnvio()
		}
	}()
	if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	type resultado struct {
		n int
		e error
	}
	fin := make(chan resultado, 1)
	go func() { n, e := conn.Write([]byte("x")); fin <- resultado{n, e} }()
	esperarCreditoPruebaWISP(t, f, 0, gen)
	relay.enviar(paqueteContinue(f.id, 0))
	esperarCreditoPruebaWISP(t, f, 0, gen+1)
	// Se libera la puerta, pero ya no hay crédito de la generación actual.
	conn.SetWriteDeadline(time.Now().Add(80 * time.Millisecond))
	c.liberarEnvio()
	ocupada = false
	select {
	case r := <-fin:
		if r.n != 0 || !errors.Is(r.e, os.ErrDeadlineExceeded) {
			t.Fatalf("DATA con crédito revocado: %d, %v", r.n, r.e)
		}
	case <-time.After(time.Second):
		t.Fatal("Write no respetó plazo")
	}
	if got := relay.datosRecibidos(); got != 0 {
		t.Fatalf("se enviaron %d DATA sin crédito actual", got)
	}
	// La sesión sigue viva; una nueva ventana permite un envío íntegro.
	conn.SetWriteDeadline(time.Now().Add(time.Second))
	relay.enviar(paqueteContinue(f.id, 1))
	esperarCreditoPruebaWISP(t, f, 1, gen+2)
	if n, e := conn.Write([]byte("y")); n != 1 || e != nil {
		t.Fatalf("recuperación %d %v", n, e)
	}
	conn.SetReadDeadline(time.Now().Add(time.Second))
	b := make([]byte, 1)
	if n, e := conn.Read(b); n != 1 || e != nil || string(b) != "y" {
		t.Fatalf("eco %d %v %q", n, e, b)
	}
}
