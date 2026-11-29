package main

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// TestValuesEsRAAOrdenConAapt2 cierra la pregunta abierta sobre `camposDeConfig`: sin guardar el
// `rXX` que consume el caso de lengua, `es-rAA` se empaquetaba como 0x1180 y se ordenaba antes de
// `rZZ` (0x31e7) y de `es` (0x7365), al revés que aapt2. El oráculo con build-tools 34.0.0 es:
//
//	cd $PREFIX/oraculo-raa
//	aapt2 compile -o compiled-raa.zip res/values/s.xml res/values-es/s.xml \
//	  res/values-rZZ/s.xml res/values-es-rAA/s.xml
//	aapt2 link -o salida-raa.apk --manifest AndroidManifest.xml --no-auto-version \
//	  -I $PREFIX/sdk34/platforms/android-34/android.jar compiled-raa.zip
//	aapt2 dump resources salida-raa.apk
//	unzip -p salida-raa.apk resources.arsc | base64 -w0
//
// y su volcado literal es:
//
//	Binary APK
//	Package name=com.example.d2 id=7f
//	  type string id=01 entryCount=1
//	    resource 0x7f010000 string/saludo
//	      () "Default"
//	      (rzz) "Region rZZ"
//	      (es) "Region es"
//	      (es-rAA) "Region es rAA"
//
// Como en el proyecto de tres configuraciones, el arsc nuestro es byte a byte igual al de
// build-tools 35.0.1 y con 34.0.0 solo difiere en el u16 reservado del TYPE_SPEC (34 lo deja a 0 y
// 35 escribe el número de bloques, 4).
func TestValuesEsRAAOrdenConAapt2(t *testing.T) {
	if locale := camposDeConfig("es-rAA").locale; locale != 0x41417365 {
		t.Errorf("locale de es-rAA: 0x%08x, quiero 0x41417365 ('e','s','A','A')", locale)
	}
	if locale := camposDeConfig("es-rMX").locale; locale != 0x584d7365 {
		t.Errorf("locale de es-rMX: 0x%08x, quiero 0x584d7365 ('e','s','M','X')", locale)
	}
	valores := []fuenteXML{
		{nombre: "res/values/s.xml", contenido: []byte(`<resources><string name="saludo">Default</string></resources>`)},
		{nombre: "res/values-es/s.xml", contenido: []byte(`<resources><string name="saludo">Region es</string></resources>`), config: "es"},
		{nombre: "res/values-rZZ/s.xml", contenido: []byte(`<resources><string name="saludo">Region rZZ</string></resources>`), config: "rZZ"},
		{nombre: "res/values-es-rAA/s.xml", contenido: []byte(`<resources><string name="saludo">Region es rAA</string></resources>`), config: "es-rAA"},
	}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.example.d2"><application android:label="Region" /></manifest>`)}
	salida, err := enlazarProyecto(valores, nil, nil, manifiesto, marcoDelEnlace(),
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err != nil {
		t.Fatalf("el enlace no salió: %v", err)
	}
	nuestro, err := escribeTablaRecursos(salida.tabla)
	if err != nil {
		t.Fatalf("la tabla no se escribe: %v", err)
	}
	fijado34, err := base64.StdEncoding.DecodeString("AgAMAJwDAAABAAAAAQAcAGAAAAAEAAAAAAAAAAABAAAsAAAAAAAAAAAAAAAKAAAAFwAAACMAAAAHB0RlZmF1bHQACgpSZWdpb24gclpaAAkJUmVnaW9uIGVzAA0NUmVnaW9uIGVzIHJBQQAAAAIgATADAAB/AAAAYwBvAG0ALgBlAHgAYQBtAHAAbABlAC4AZAAyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACABAAAAAAAAUAEAAAAAAAAAAAAAAQAcADAAAAABAAAAAAAAAAAAAAAgAAAAAAAAAAAAAAAGAHMAdAByAGkAbgBnAAAAAQAcACwAAAABAAAAAAAAAAABAAAgAAAAAAAAAAAAAAAGBnNhbHVkbwAAAAACAhAAFAAAAAEAAAABAAAABAAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMAAAAAAQJUAGgAAAABAAAAAQAAAFgAAABAAAAAAAAAAOcxAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAAAAAAAAACAAAAwEAAAABAlQAaAAAAAEAAAABAAAAWAAAAEAAAAAAAAAAZXMAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACAAAAAAAAAAIAAADAgAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAABlc0FBAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMDAAAA")
	if err != nil {
		t.Fatalf("el fixture de 34.0.0 no es base64: %v", err)
	}
	fijado35, err := base64.StdEncoding.DecodeString("AgAMAJwDAAABAAAAAQAcAGAAAAAEAAAAAAAAAAABAAAsAAAAAAAAAAAAAAAKAAAAFwAAACMAAAAHB0RlZmF1bHQACgpSZWdpb24gclpaAAkJUmVnaW9uIGVzAA0NUmVnaW9uIGVzIHJBQQAAAAIgATADAAB/AAAAYwBvAG0ALgBlAHgAYQBtAHAAbABlAC4AZAAyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACABAAAAAAAAUAEAAAAAAAAAAAAAAQAcADAAAAABAAAAAAAAAAAAAAAgAAAAAAAAAAAAAAAGAHMAdAByAGkAbgBnAAAAAQAcACwAAAABAAAAAAAAAAABAAAgAAAAAAAAAAAAAAAGBnNhbHVkbwAAAAACAhAAFAAAAAEABAABAAAABAAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMAAAAAAQJUAGgAAAABAAAAAQAAAFgAAABAAAAAAAAAAOcxAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAAAAAAAAACAAAAwEAAAABAlQAaAAAAAEAAAABAAAAWAAAAEAAAAAAAAAAZXMAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACAAAAAAAAAAIAAADAgAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAABlc0FBAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMDAAAA")
	if err != nil {
		t.Fatalf("el fixture de 35.0.1 no es base64: %v", err)
	}
	if !bytes.Equal(nuestro, fijado35) {
		t.Fatalf("contra 35.0.1: nuestro mide %d y el oráculo %d", len(nuestro), len(fijado35))
	}
	peca := bytes.Index(fijado34, []byte{0x02, 0x02, 0x10, 0x00})
	if peca < 0 {
		t.Fatal("el fixture de 34.0.0 no tiene TYPE_SPEC")
	}
	reservado := peca + 10
	if len(nuestro) != len(fijado34) {
		t.Fatalf("contra 34.0.0: nuestro mide %d y el oráculo %d", len(nuestro), len(fijado34))
	}
	for i := range nuestro {
		if i == reservado || i == reservado+1 {
			continue
		}
		if nuestro[i] != fijado34[i] {
			t.Fatalf("contra 34.0.0: primer byte distinto fuera del reservado en %d: 0x%02x vs 0x%02x",
				i, nuestro[i], fijado34[i])
		}
	}
	if !bytes.Equal(fijado34[reservado:reservado+2], []byte{0x00, 0x00}) ||
		!bytes.Equal(fijado35[reservado:reservado+2], []byte{0x04, 0x00}) ||
		!bytes.Equal(nuestro[reservado:reservado+2], []byte{0x04, 0x00}) {
		t.Errorf("el u16 reservado debería ser 0000 en 34.0.0 y 0004 en 35.0.1 y nuestro: %x / %x / %x",
			fijado34[reservado:reservado+2], fijado35[reservado:reservado+2], nuestro[reservado:reservado+2])
	}
}
