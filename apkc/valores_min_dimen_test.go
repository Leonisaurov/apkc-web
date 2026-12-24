package main

import (
	"bytes"
	"testing"
)

// TestMinWidthHeightResValueEsDimension falsifica la pregunta abierta del §436: la decisión de
// escribir TYPE_DIMENSION sale del bit de formato `dimension` del atributo del framework, no de
// dos ids. `aapt2 dump resources` sobre android-34 da `type=dimension` para minWidth (0x0101013f),
// minHeight (0x01010140), padding (0x010100d5) y textSize (0x01010095), y `type=dimension|enum`
// para layout_width (0x010100f4) y layout_height (0x010100f5); `aapt2 dump xmltree` escribe los
// seis como `200.000000dp`. Los datos esperados del Res_value son:
//
//	200dp -> 0x0000c801, 120dp -> 0x00007801, 200.5dp -> 0x64400021, 0.5dp -> 0x40000031.
//
// La rama se acota por formato: un atributo sin el bit 0x40 sigue siendo cadena, aunque su texto
// tenga unidades.
func TestMinWidthHeightResValueEsDimension(t *testing.T) {
	m := &marcoRecursos{
		ids: map[string]uint32{
			"attr/minWidth":     0x0101013f,
			"attr/minHeight":    0x01010140,
			"attr/padding":      0x010100d5,
			"attr/layout_width": 0x010100f4,
			"attr/layout_height": 0x010100f5,
			"attr/textSize":     0x01010095,
			"attr/alpha":        0x01010031,
		},
		porId: map[uint32]string{},
		valores: map[string]map[string]valorEscribir{},
		// los bits son los que `aapt2 dump resources` imprime como type=… del attr (§106)
		formatos: map[string]uint32{
			"minWidth":      0x40,
			"minHeight":     0x40,
			"padding":       0x40,
			"layout_width":  0x00010040,
			"layout_height": 0x00010040,
			"textSize":      0x40,
			"alpha":         0x20, // float: no tiene el bit de dimension
		},
	}

	casos := []struct {
		atributo string
		texto    string
		datos    uint32
	}{
		{"minWidth", "200dp", 0x0000c801},
		{"minHeight", "120dp", 0x00007801},
		{"minWidth", "150dp", 0x00009601},
		{"minHeight", "80dp", 0x00005001},
		{"minWidth", "200.5dp", 0x64400021},
		{"minHeight", "0.5dp", 0x40000031},
		{"minWidth", "1px", 0x00000100},
		{"minHeight", "2sp", 0x00000202},
		{"minWidth", "3pt", 0x00000303},
		{"minHeight", "4in", 0x00000404},
		{"minWidth", "5mm", 0x00000505},
		{"minHeight", "-5dp", 0xfffffb01},
		{"padding", "16dp", 0x00001001},
		{"layout_width", "200dp", 0x0000c801},
		{"layout_height", "120dp", 0x00007801},
		{"textSize", "14sp", 0x00000e02},
	}
	for _, caso := range casos {
		// La decisión del layout (valorDeAtributo) y la del estilo (valorDeTexto) deben
		// coincidir: las dos alimentan el mismo tipo de Res_value.
		porAtributo, err := valorDeAtributo(attrFuente{nombre: caso.atributo, texto: caso.texto}, m, nil)
		if err != nil {
			t.Fatalf("%s=%q: %v", caso.atributo, caso.texto, err)
		}
		porTexto, err := valorDeTexto(caso.atributo, caso.atributo, caso.texto, m)
		if err != nil {
			t.Fatalf("valorDeTexto %s=%q: %v", caso.atributo, caso.texto, err)
		}
		if porAtributo.tipo != tipoDimenCompleja || porTexto.tipo != tipoDimenCompleja {
			t.Errorf("%s=%q: tipos 0x%x/0x%x, quiero 0x05", caso.atributo, caso.texto, porAtributo.tipo, porTexto.tipo)
		}
		if porAtributo.datos != caso.datos || porTexto.datos != caso.datos {
			t.Errorf("%s=%q: datos 0x%08x/0x%08x, quiero 0x%08x", caso.atributo, caso.texto,
				porAtributo.datos, porTexto.datos, caso.datos)
		}
		quiero := []byte{0x08, 0x00, 0x00, 0x05,
			byte(caso.datos), byte(caso.datos >> 8), byte(caso.datos >> 16), byte(caso.datos >> 24)}
		if bytes.Compare(apilaValor(nil, porAtributo), quiero) != 0 {
			t.Errorf("%s=%q: Res_value % x, quiero % x", caso.atributo, caso.texto,
				apilaValor(nil, porAtributo), quiero)
		}
	}

	// La rama es la causa del cambio: sin la máscara del framework la misma decisión cae en
	// cadena, que es el comportamiento anterior a este arreglo.
	sinFormato := &marcoRecursos{ids: map[string]uint32{}, valores: map[string]map[string]valorEscribir{}, formatos: map[string]uint32{}}
	fallo, err := valorDeAtributo(attrFuente{nombre: "minWidth", texto: "200dp"}, sinFormato, nil)
	if err != nil || fallo.tipo != tipoCadena || fallo.texto != "200dp" {
		t.Errorf("sin formato de minWidth: tipo 0x%x texto %q err %v, quiero cadena 200dp", fallo.tipo, fallo.texto, err)
	}
	// Un atributo con otro formato (float, 0x20) y otro sin formato siguen en cadena aunque el
	// texto lleve unidades: solo cuenta el bit 0x40.
	for _, attr := range []string{"alpha", "desconocido"} {
		v, err := valorDeAtributo(attrFuente{nombre: attr, texto: "200dp"}, m, nil)
		if err != nil || v.tipo != tipoCadena || v.texto != "200dp" {
			t.Errorf("%s=200dp: tipo 0x%x texto %q err %v, quiero cadena sin tocar", attr, v.tipo, v.texto, err)
		}
	}
	// El nombre de un recurso de tipo no es el id de un atributo: `<dimen name="minWidth">`
	// sigue cayendo en la decisión de siempre.
	v, err := valorDeTexto("dimen", "minWidth", "200dp", m)
	if err != nil || v.tipo != tipoCadena {
		t.Errorf("dimen/minWidth: tipo 0x%x err %v, quiero cadena", v.tipo, err)
	}

	// Los colores no se tocan: el #RGB corto y el alfa explícito siguen dando los mismos bytes.
	for _, caso := range []struct {
		texto string
		datos uint32
	}{{"#333", 0xff333333}, {"#80ff0000", 0x80ff0000}} {
		v, err := colorDeTexto(caso.texto)
		if err != nil || v.tipo != 0x1d || v.datos != caso.datos {
			t.Errorf("color %q: tipo 0x%x datos 0x%08x err %v, quiero 0x1d/0x%08x", caso.texto, v.tipo, v.datos, err, caso.datos)
		}
	}
}
