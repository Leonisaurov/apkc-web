package main

import (
	"strings"
	"testing"
)

// TestPluralesRechazaCantidadDuplicadaComoAapt2: dos `quantity="one"` en el mismo `<plurals>` hacen
// que `aapt2 compile` salga con rc 1 y `error: duplicate quantity 'one'`. Antes de la reparación el
// enlazador emitía dos registros 0x01000006 y el enlace terminaba sin aviso.
func TestPluralesRechazaCantidadDuplicadaComoAapt2(t *testing.T) {
	valores := []fuenteXML{{
		nombre: "res/values/p.xml",
		contenido: []byte(`<resources><plurals name="p"><item quantity="one">uno</item><item quantity="one">otro</item></plurals></resources>`),
	}}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.pluraldup"><application/></manifest>`)}
	_, err := enlazarProyecto(valores, nil, nil, manifiesto, marcoDelEnlace(),
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err == nil {
		t.Fatal("el enlace aceptó dos quantities one; aapt2 los rechaza con duplicate quantity")
	}
	if !strings.Contains(err.Error(), "one") || !strings.Contains(err.Error(), "duplicada") {
		t.Fatalf("el error no nombra la cantidad duplicada: %v", err)
	}
}

// TestFraccionesNegativasCodificadasComoAapt2: datos leídos del resources.arsc que enlaza aapt2 con
// build-tools 35.0.1 para cada texto (uno por entrada, en este orden). Los positivos están medidos
// además en el párrafo 105 y sirven de control de que la reparación no los cambia.
func TestFraccionesNegativasCodificadasComoAapt2(t *testing.T) {
	casos := []struct {
		texto string
		datos uint32
	}{
		{"-1%", 0xfeb85230},
		{"-5%", 0xf9999a30},
		{"-25%", 0xe0000030},
		{"-50%", 0xc0000030},
		{"-75%", 0xa0000030},
		{"-100%", 0xffffff00},
		{"-150%", 0xff400020},
		{"-5%p", 0xf9999a31},
		{"-100%p", 0xffffff01},
		{"-200%", 0xfffffe00},
		{"-250%", 0xfec00020},
		{"-1000%", 0xfffff600},
		{"10%", 0x0ccccd30},
		{"50%", 0x40000030},
		{"100%", 0x00000100},
		{"150%", 0x00c00020},
		{"200%", 0x00000200},
		{"250%", 0x01400020},
		{"1000%", 0x00000a00},
	}
	for _, caso := range casos {
		v, err := fraccionDeTexto(caso.texto)
		if err != nil {
			t.Errorf("%q: aapt2 lo acepta y aquí salió %v", caso.texto, err)
			continue
		}
		if v.tipo != 0x06 {
			t.Errorf("%q: tipo %#04x, esperado 0x06", caso.texto, v.tipo)
		}
		if v.datos != caso.datos {
			t.Errorf("%q: datos %#010x, esperado %#010x", caso.texto, v.datos, caso.datos)
		}
	}
}
