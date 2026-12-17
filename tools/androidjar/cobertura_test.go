package main

import "testing"

func TestCotejaFirmasPorPaquete(t *testing.T) {
	e := map[string]map[string]bool{
		"demo/A":       {"f antes I": true, "m consta ()V": true},
		"demo/B":       {"m ausente ()I": true},
		"otro/Externa": {},
	}
	r := map[string]map[string]bool{
		"demo/A":       {"m consta ()V": true, "m adicional ()Z": true},
		"otro/Externa": {},
		"otro/Nueva":   {"m prueba ()I": true},
	}
	c := cotejaFirmas(e, r)
	want := cuentaAPI{
		ClasesOraculo: 3, ClasesJAR: 3, ClasesIguales: 2, ClasesFaltantes: 1, ClasesSoloJAR: 1,
		MiembrosOraculo: 3, MiembrosJAR: 3, MiembrosIguales: 1,
		MiembrosFaltantesConClase: 1, MiembrosFaltantesPorClase: 1, MiembrosSoloJAR: 2,
	}
	if c.Total != want {
		t.Fatalf("total %+v, se esperaba %+v", c.Total, want)
	}
	if len(c.Paquetes) != 2 || c.Paquetes["demo"].MiembrosFaltantesPorClase != 1 ||
		c.Paquetes["otro"].ClasesSoloJAR != 1 || c.Paquetes["otro"].MiembrosSoloJAR != 1 {
		t.Fatalf("paquetes incorrectos: %+v", c.Paquetes)
	}
}
