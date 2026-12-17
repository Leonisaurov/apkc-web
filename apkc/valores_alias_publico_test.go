package main

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestAliasEscalarPublicoFramework(t *testing.T) {
	m := &marcoRecursos{
		ids: map[string]uint32{"color/black": 0x01060000, "color/interno": 0x01060001,
			"string/ok": 0x01040000, "bool/publico": 0x01110000, "integer/publico": 0x010e0000, "fraction/publico": 0x01130000},
		publicos: map[uint32]bool{0x01060000: true, 0x01040000: true, 0x01110000: true, 0x010e0000: true, 0x01130000: true},
	}
	for _, caso := range []struct {
		forma string
		tipo  byte
		dato  uint32
		bien  bool
	}{
		{`<item type="color" name="alias">@android:color/black</item>`, tipoReferencia, 0x01060000, true},
		{`<color name="alias">@android:color/black</color>`, tipoReferencia, 0x01060000, true},
		{`<string name="alias">@android:string/ok</string>`, tipoReferencia, 0x01040000, true},
		{`<bool name="alias">@android:bool/publico</bool>`, tipoReferencia, 0x01110000, true},
		{`<integer name="alias">@android:integer/publico</integer>`, tipoReferencia, 0x010e0000, true},
		{`<fraction name="alias">@android:fraction/publico</fraction>`, tipoReferencia, 0x01130000, true},
		{`<color name="literal">#010203</color>`, 0x1d, 0xff010203, true},
		{`<bool name="literal">true</bool>`, tipoBooleano, 0xffffffff, true},
		{`<integer name="literal">42</integer>`, tipoEnteroDec, 42, true},
		{`<string name="literal">texto</string>`, tipoCadena, 0, true},
		{`<color name="alias">@android:color/interno</color>`, 0, 0, false},
		{`<color name="alias">@android:string/ok</color>`, 0, 0, false},
		{`<color name="alias">@android:color/ausente</color>`, 0, 0, false},
		{`<color name="alias">@color/proyecto</color>`, 0, 0, false},
	} {
		d := xml.NewDecoder(strings.NewReader(caso.forma))
		tok, err := d.Token()
		if err != nil {
			t.Fatal(err)
		}
		r, _, err := recursoDeValor(d, tok.(xml.StartElement), m)
		if !caso.bien {
			if err == nil {
				t.Errorf("alias inesperadamente admitido: %s", caso.forma)
			}
			continue
		}
		if err != nil || r.valor.tipo != caso.tipo || r.valor.datos != caso.dato {
			t.Errorf("%s: salida %+v, error %v", caso.forma, r.valor, err)
		}
	}
}

func TestAliasLeeLaVisibilidadDelSpec(t *testing.T) {
	b, err := escribeTablaRecursos(tablaEscribir{
		idPaquete: 1, nombrePaquete: "android", nombresTipo: []string{"color"}, claves: []string{"visible", "interno"},
		tipos: []tipoEscribir{{id: 1, specFlags: []uint32{0x40000000, 0}, bloques: []bloqueEscribir{
			{entradas: []entradaEscribir{{clave: 0}, {clave: 1}}},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m, err := leeMarco(b)
	if err != nil {
		t.Fatal(err)
	}
	p, err := referenciaDeFramework("@android:color/visible", m)
	if err != nil || p != 0x01010000 || !m.publicos[p] {
		t.Fatalf("no se leyó el bit público: %x %v", p, err)
	}
	priv, err := referenciaDeFramework("@android:color/interno", m)
	if err != nil || priv != 0x01010001 || m.publicos[priv] {
		t.Fatalf("visibilidad del recurso interno incorrecta: %x %v", priv, err)
	}
}
