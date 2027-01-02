package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestWISPColaNoLiberaAsignacionHastaConsumirBloque(t *testing.T) {
	global := nuevoTopeBytes(1024)
	a, b := nuevaColaBytes(1024, global), nuevaColaBytes(1024, global)
	if err := a.poner(make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
	if n, err := a.leer(make([]byte, 1023)); n != 1023 || err != nil {
		t.Fatalf("Read=%d %v", n, err)
	}
	// El array de 1024 B permanece vivo aunque quede un solo byte sin leer.
	if err := b.poner(make([]byte, 1023)); !errors.Is(err, ErrColaDesbordada) {
		t.Fatalf("presupuesto subcontabilizado: %v", err)
	}
	if n, err := a.leer(make([]byte, 1)); n != 1 || err != nil {
		t.Fatalf("Read final=%d %v", n, err)
	}
	if err := b.poner(make([]byte, 1024)); err != nil {
		t.Fatalf("presupuesto no recuperado: %v", err)
	}
	b.soltar()
	if global.enUso() != 0 {
		t.Fatal("quedaron bytes pendientes")
	}
}

func TestWISPColaAcotaMetadatosDeTramasMinimas(t *testing.T) {
	global := nuevoTopeBytes(1 << 20)
	a := nuevaColaBytes(1<<20, global)
	for i := 0; i < 4096; i++ {
		if e := a.poner([]byte{1}); e != nil {
			t.Fatalf("paquete %d: %v", i, e)
		}
	}
	if err := a.poner([]byte{1}); !errors.Is(err, ErrColaDesbordada) {
		t.Fatalf("sin tope de metadatos: %v", err)
	}
	a.soltar()
	if err := a.poner([]byte{2}); err != nil {
		t.Fatal(err)
	}
}

func TestWISPConfigRechazaVerificacionInsegura(t *testing.T) {
	cfg := NuevaConfigWISP()
	cfg.Habilitado = true
	cfg.Relay = RelaysWISP()[0]
	cfg.VerificacionInsegura = true
	if err := cfg.Validar(); err == nil {
		t.Fatal("se admitió la opción de TLS sin verificación")
	}
}

// La carga adoptada mantiene viva la cabecera original y el sobrante de
// capacidad. La contabilidad no se libera hasta consumir el array completo.
func TestWISPColaAdoptaArrayYCuentaCapacidad(t *testing.T) {
	g := nuevoTopeBytes(128)
	q := nuevaColaBytes(128, g)
	original := make([]byte, 65, 128)
	payload := original[cabeceraWISP:]
	for i := range payload {
		payload[i] = byte(i)
	}
	if err := q.ponerConPropiedad(payload, cap(original)); err != nil {
		t.Fatal(err)
	}
	if &q.trozos[0].datos[0] != &payload[0] || q.reservado != 128 || g.reservado != 128 || g.usado != len(payload) {
		t.Fatalf("no se adoptó/contó array completo: cola=%d global=%d usado=%d", q.reservado, g.reservado, g.usado)
	}
	otra := nuevaColaBytes(128, g)
	if err := otra.poner([]byte{1}); !errors.Is(err, ErrColaDesbordada) {
		t.Fatal("cabecera/capacidad no contadas", err)
	}
	if n, e := q.leer(make([]byte, len(payload)-1)); n != len(payload)-1 || e != nil {
		t.Fatal(n, e)
	}
	if g.reservado != 128 || g.usado != 1 {
		t.Fatalf("liberación parcial: %d/%d", g.reservado, g.usado)
	}
	b := make([]byte, 1)
	if n, e := q.leer(b); n != 1 || e != nil || b[0] != payload[len(payload)-1] {
		t.Fatal(n, e, b)
	}
	if g.reservado != 0 || g.usado != 0 || g.trozos != 0 {
		t.Fatalf("reservas restantes: %+v", g)
	}
}

func TestWISPColaAdopcionCaeACopiaExacta(t *testing.T) {
	for _, limite := range []string{"flujo", "global"} {
		t.Run(limite, func(t *testing.T) {
			global, flujo := 128, 128
			if limite == "flujo" {
				flujo = 60
			} else {
				global = 60
			}
			g := nuevoTopeBytes(global)
			q := nuevaColaBytes(flujo, g)
			original := make([]byte, 65, 128)
			payload := original[cabeceraWISP:]
			copy(payload, bytes.Repeat([]byte{7}, 60))
			if e := q.ponerConPropiedad(payload, cap(original)); e != nil {
				t.Fatal(e)
			}
			if &q.trozos[0].datos[0] == &payload[0] || q.reservado != 60 || g.reservado != 60 {
				t.Fatal("no se copió únicamente la carga")
			}
			payload[0] = 99
			b := make([]byte, 60)
			if n, e := q.leer(b); n != 60 || e != nil || !bytes.Equal(b, bytes.Repeat([]byte{7}, 60)) {
				t.Fatal(n, e)
			}
			if g.reservado != 0 || g.usado != 0 || g.trozos != 0 {
				t.Fatal("reserva huérfana")
			}
		})
	}
}

func BenchmarkWISPColaPropiedad(b *testing.B) {
	for _, propio := range []bool{false, true} {
		nombre := "copia"
		if propio {
			nombre = "adopcion"
		}
		b.Run(nombre, func(b *testing.B) {
			q := nuevaColaBytes(topeBytesFlujoWISP, nuevoTopeBytes(topeBytesGlobalWISP))
			b.ReportAllocs()
			b.SetBytes(16 << 10)
			destino := make([]byte, 16<<10)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				mensaje := make([]byte, cabeceraWISP+16<<10)
				carga := mensaje[cabeceraWISP:]
				asignados := 0
				if propio {
					asignados = cap(mensaje)
				}
				if e := q.ponerConPropiedad(carga, asignados); e != nil {
					b.Fatal(e)
				}
				if n, e := q.leer(destino); n != len(destino) || e != nil {
					b.Fatal(n, e)
				}
			}
		})
	}
}
