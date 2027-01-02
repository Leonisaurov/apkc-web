package main

import (
	"runtime"
	"testing"
)

// El presupuesto contabiliza trozos vivos, no el backing de descriptores
// que quedó casi vacío tras una ráfaga. Medir muchas colas una a una para
// que nunca excedan la cota global de trozos y conservar solo un DATA.
func TestWISPColasDespuesDeRafagaNoRetienenMetadatos(t *testing.T) {
	const flujos = 64
	global := nuevoTopeBytes(topeBytesGlobalWISP)
	var antes, despues runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	colas := make([]*colaBytes, 0, flujos)
	for i := 0; i < flujos; i++ {
		q := nuevaColaBytes(topeBytesFlujoWISP, global)
		for j := 0; j < topeTrozosFlujoWISP; j++ {
			if err := q.poner([]byte{byte(j)}); err != nil {
				t.Fatal(err)
			}
		}
		var b [1]byte
		for j := 0; j < topeTrozosFlujoWISP-1; j++ {
			if n, err := q.leer(b[:]); n != 1 || err != nil || b[0] != byte(j) {
				t.Fatalf("orden %d: n=%d b=%d err=%v", j, n, b[0], err)
			}
		}
		colas = append(colas, q)
	}
	runtime.GC()
	runtime.ReadMemStats(&despues)
	delta := int64(despues.HeapAlloc) - int64(antes.HeapAlloc)
	t.Logf("%d colas con 1 B vivo cada una tras %d trozos: heap Go retenido delta=%d B", flujos, topeTrozosFlujoWISP, delta)
	if delta > 4<<20 {
		t.Errorf("metadatos retenidos fuera del presupuesto: %d B", delta)
	}
	if global.enUso() != flujos {
		t.Fatalf("presupuesto vivo=%d want %d", global.enUso(), flujos)
	}
	for _, q := range colas {
		var b [1]byte
		if n, err := q.leer(b[:]); n != 1 || err != nil || b[0] != byte((topeTrozosFlujoWISP-1)%256) {
			t.Fatalf("último DATA n=%d b=%d err=%v", n, b[0], err)
		}
		q.cerrar(nil)
	}
	if global.enUso() != 0 || global.reservado != 0 || global.trozos != 0 {
		t.Fatal("reservas residuales")
	}
	runtime.KeepAlive(colas)
}
