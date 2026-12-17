package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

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

func TestDetalleDeCoberturaOrdenEstableYSinDuplicarClases(t *testing.T) {
	e := map[string]map[string]bool{
		"z/B": {"m soloPorClase ()V": true},
		"a/X": {"m z ()V": true, "f a I": true, "m real ()I": true},
		"a/A": {},
	}
	jar := map[string]map[string]bool{"a/X": {"m real ()I": true, "m z (I)V": true}}
	c := cotejaFirmasDetalle(e, jar, true)
	want := &huecosFirmas{Clases: []string{"a/A", "z/B"}, Miembros: []miembroAusente{
		{Clase: "a/X", Firma: "f a I"}, {Clase: "a/X", Firma: "m z ()V"},
	}}
	if !reflect.DeepEqual(c.Detalle, want) || c.Total.MiembrosFaltantesPorClase != 1 || c.Total.MiembrosFaltantesConClase != 2 {
		t.Fatalf("detalle incorrecto: %+v, totales %+v", c.Detalle, c.Total)
	}
	antes, err := json.Marshal(cotejaFirmas(e, jar))
	if err != nil || strings.Contains(string(antes), "detalle") {
		t.Fatalf("el informe anterior cambió: %s (%v)", antes, err)
	}
	sinHuecos, err := json.Marshal(cotejaFirmasDetalle(e, e, true).Detalle)
	if err != nil || string(sinHuecos) != `{"clases_faltantes":[],"miembros_faltantes_con_clase":[]}` {
		t.Fatalf("las listas vacías no conservan su forma: %s (%v)", sinHuecos, err)
	}
}
