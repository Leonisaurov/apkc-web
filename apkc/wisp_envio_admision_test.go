package main

import (
	"bytes"
	"errors"
	"os"
	"runtime"
	"testing"
	"time"
)

// Cada Write ya tiene crédito, pero otro flujo ocupa la puerta. Ni el
// deadline ni una revocación anterior a Send deben obligar a copiar los
// DATA que nunca llegan al transporte. La carga de todos es inmutable y
// se comparte sólo en esta fixture para distinguir asignaciones propias.
func TestWISPEnvioAdmiteAntesDeCopiar(t *testing.T) {
	for _, caso := range []string{"deadline", "credito"} {
		t.Run(caso, func(t *testing.T) {
			relay, extremo := nuevoRelayPrueba(t, 1, true, nil)
			c := NuevoClienteWISP(extremo)
			defer c.Cerrar()
			const cantidad = 64
			fs := make([]*flujoWISP, cantidad)
			for i := range fs {
				conn, e := c.abrirTCPCrudo("fixture.test", 80)
				if e != nil {
					t.Fatal(e)
				}
				fs[i] = conn.(*flujoWISP)
			}
			if err := c.adquirirEnvio(nil); err != nil {
				t.Fatal(err)
			}
			puerta := true
			defer func() {
				if puerta {
					c.liberarEnvio()
				}
			}()
			bloque := bytes.Repeat([]byte{0x5a}, tamMaxDatosWISP)
			type resultado struct {
				n int
				e error
			}
			fin := make(chan resultado, cantidad)
			runtime.GC()
			var antes, despues runtime.MemStats
			runtime.ReadMemStats(&antes)
			for _, f := range fs {
				go func(f *flujoWISP) { n, e := f.Write(bloque); fin <- resultado{n, e} }(f)
			}
			for _, f := range fs {
				esperarCreditoPruebaWISP(t, f, 0, 0)
			}
			if caso == "credito" {
				for _, f := range fs {
					relay.enviar(paqueteContinue(f.id, 0))
				}
				for _, f := range fs {
					esperarCreditoPruebaWISP(t, f, 0, 1)
				}
				c.liberarEnvio()
				puerta = false
			}
			for _, f := range fs {
				_ = f.SetWriteDeadline(time.Now().Add(-time.Second))
			}
			for i := 0; i < cantidad; i++ {
				select {
				case r := <-fin:
					if r.n != 0 || !errors.Is(r.e, os.ErrDeadlineExceeded) {
						t.Fatalf("Write cancelado: %d %v", r.n, r.e)
					}
				case <-time.After(3 * time.Second):
					t.Fatal("Write cancelado no regresó")
				}
			}
			runtime.ReadMemStats(&despues)
			delta := despues.TotalAlloc - antes.TotalAlloc
			t.Logf("%s: %d DATA de %d B no enviados, Go TotalAlloc delta=%d B", caso, cantidad, len(bloque), delta)
			if relay.datosRecibidos() != 0 {
				t.Fatal("DATA cancelado llegó al relay")
			}
			if puerta {
				c.liberarEnvio()
				puerta = false
			}
			for _, f := range fs {
				credit := int64(1)
				gen := uint64(0)
				if caso == "credito" {
					credit = 0
					gen = 1
				}
				esperarCreditoPruebaWISP(t, f, credit, gen)
			}
			f := fs[0]
			_ = f.SetWriteDeadline(time.Now().Add(time.Second))
			if caso == "credito" {
				relay.enviar(paqueteContinue(f.id, 1))
				esperarCreditoPruebaWISP(t, f, 1, 2)
			}
			if n, e := f.Write(bloque); n != len(bloque) || e != nil {
				t.Fatalf("recuperación %d %v", n, e)
			}
			_ = f.SetReadDeadline(time.Now().Add(time.Second))
			recibido := make([]byte, len(bloque))
			if n, e := f.Read(recibido); n != len(bloque) || e != nil || !bytes.Equal(recibido, bloque) {
				t.Fatalf("eco %d %v", n, e)
			}
			if c.topeGlobal.enUso() != 0 {
				t.Fatal("reserva de entrada huérfana")
			}
			if delta >= 512<<10 {
				t.Fatalf("copias antes de admitir DATA: %d B", delta)
			}
		})
	}
}
