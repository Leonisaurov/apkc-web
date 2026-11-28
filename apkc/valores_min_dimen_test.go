package main

import (
	"bytes"
	"testing"
)

// TestMinWidthHeightResValueEsDimension falsifica la pregunta abierta del §436: los atributos
// minWidth (0x0101013f) y minHeight (0x01010140) del framework se escriben como TYPE_DIMENSION,
// no como TYPE_STRING. Los datos esperados salen de `aapt2 dump xmltree` sobre el APK que
// aapt2 enlaza del mismo proyecto, y del Res_value leído en resources.arsc:
//
//	200dp -> 0x0000c801, 120dp -> 0x00007801, 200.5dp -> 0x64400021, 0.5dp -> 0x40000031.
//
// La rama se acota por id de atributo: el mismo texto en otro atributo sigue siendo cadena.
func TestMinWidthHeightResValueEsDimension(t *testing.T) {
	m := &marcoRecursos{
		ids: map[string]uint32{
			"attr/minWidth":     idMinWidth,
			"attr/minHeight":    idMinHeight,
			"attr/layout_width": 0x010100f4,
			"attr/textSize":     0x01010095,
		},
		porId:   map[uint32]string{},
		valores: map[string]map[string]valorEscribir{},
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

	// La rama es la causa del cambio: sin los ids del framework (o con otro atributo) la misma
	// decisión cae en cadena, que es el comportamiento anterior a este arreglo.
	sinIds := &marcoRecursos{ids: map[string]uint32{}, valores: map[string]map[string]valorEscribir{}}
	fallo, err := valorDeAtributo(attrFuente{nombre: "minWidth", texto: "200dp"}, sinIds, nil)
	if err != nil || fallo.tipo != tipoCadena || fallo.texto != "200dp" {
		t.Errorf("sin id de minWidth: tipo 0x%x texto %q err %v, quiero cadena 200dp", fallo.tipo, fallo.texto, err)
	}
	for _, attr := range []string{"layout_width", "textSize"} {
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
