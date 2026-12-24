package main

import "testing"

// TestColorCortoTraeAlfaOpaco: el enlazador expande el #RGB corto a seis dígitos y le antepone
// el alfa opaco, igual que al #RRGGBB. Sin ese prefijo el arsc guarda #00333333/#00eeeeee donde
// aapt2 escribe #ff333333/#ffeeeeee. El oráculo se acota a las dos entradas medidas con
// `aapt2 dump resources` (0x01010098 y 0x010100d4), no al dump completo byte a byte.
func TestColorCortoTraeAlfaOpaco(t *testing.T) {
	casos := []struct {
		texto string
		datos uint32
	}{
		{"#333", 0xff333333},
		{"#eee", 0xffeeeeee},
		// El alfa explícito que no es opaco se conserva: la corrección solo toca `case 3`.
		{"#80ff0000", 0x80ff0000},
	}
	for _, caso := range casos {
		valor, err := colorDeTexto(caso.texto)
		if err != nil {
			t.Fatalf("%q no se leyó como color: %v", caso.texto, err)
		}
		if valor.tipo != 0x1d {
			t.Errorf("%q: tipo 0x%x, quiero 0x1d (ARGB8)", caso.texto, valor.tipo)
		}
		datos := valor.datos
		if datos != caso.datos {
			t.Errorf("%q: datos 0x%08x, quiero 0x%08x", caso.texto, datos, caso.datos)
		}
	}

	// Aserciones explícitas sobre los dos valores medidos, no solo sobre la tabla.
	valor, err := colorDeTexto("#333")
	if err != nil {
		t.Fatalf("#333 no se leyó como color: %v", err)
	}
	datos := valor.datos
	if datos != 0xff333333 {
		t.Errorf("#333: datos 0x%08x, quiero 0xff333333", datos)
	}
	valor, err = colorDeTexto("#eee")
	if err != nil {
		t.Fatalf("#eee no se leyó como color: %v", err)
	}
	datos = valor.datos
	if datos != 0xffeeeeee {
		t.Errorf("#eee: datos 0x%08x, quiero 0xffeeeeee", datos)
	}

	// La forma larga sigue dando lo mismo que la corta: el cambio no la toca.
	valor, err = colorDeTexto("#333333")
	if err != nil {
		t.Fatalf("#333333 no se leyó como color: %v", err)
	}
	if valor.datos != 0xff333333 {
		t.Errorf("#333333: datos 0x%08x, quiero 0xff333333", valor.datos)
	}
}
