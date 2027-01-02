package main

import "testing"

func TestWISPPrefijoGrandeRespetaCotaPaquetes(t *testing.T) {
	for _, n := range []int{115, topePaquetesMensajeWISP - 1, topePaquetesMensajeWISP} {
		prefijo := make([]byte, 0, n*9+cabeceraWISP)
		for i := 0; i < n; i++ {
			prefijo = append(prefijo, paqueteContinue(7, uint32(i))...)
		}
		prefijo = append(prefijo, paqueteData(9, nil)...)
		id, control, ok := prefijoTramaGrandeWISP(prefijo)
		if n == topePaquetesMensajeWISP {
			if ok || id != 0 || control != 0 {
				t.Errorf("aceptó %d controles más DATA: %d %d %v", n, id, control, ok)
			}
		} else if !ok || id != 9 || control != n*9 {
			t.Errorf("prefijo de %d controles: id=%d control=%d ok=%v", n, id, control, ok)
		}
	}
}
