package main

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// TestValuesEsRmxMinusculaEsByteAByteComoAapt2 cierra la duda de la auditoría sobre `values-es-rmx`: la
// región en minúscula se normaliza a mayúsculas al escribir `country`, igual que hace aapt2. El
// oráculo con build-tools 34.0.0 es:
//
//	cd $PREFIX/rmx-oraculo
//	aapt2 compile -o compiled.zip res/values/s.xml res/values-es-rmx/s.xml
//	aapt2 link -o salida.apk --manifest AndroidManifest.xml --no-auto-version \
//	  -I /home/leonisauro/opt/android-sdk/platforms/android-34/android.jar compiled.zip
//	aapt2 dump resources salida.apk
//	unzip -p salida.apk resources.arsc > resources.arsc
//	python3 -c 'd=open("resources.arsc","rb").read(); print(d[0x258+8:0x258+12].hex(" "))'
//
// y su volcado y configuración son:
//
//	Binary APK
//	Package name=com.example.d2 id=7f
//	  type string id=01 entryCount=1
//	    resource 0x7f010000 string/saludo
//	      () "Default"
//	      (es-rMX) "Region es rmx"
//	65 73 4d 58
//
// Como en los fixtures de values-rZZ y values-es-rAA, el u16 reservado del TYPE_SPEC difiere:
// 34.0.0 lo deja a 0 y 35.0.1 escribe el número de bloques (2). Nuestro escritor sigue a 35.
func TestValuesEsRmxMinusculaEsByteAByteComoAapt2(t *testing.T) {
	if got, want := camposDeConfig("es-rmx").locale, uint32(0x584d7365); got != want {
		t.Errorf("locale de es-rmx: 0x%08x, quiero 0x%08x ('e','s','M','X')", got, want)
	}
	if got, want := configDe("es-rmx")[8:12], []byte{'e', 's', 'M', 'X'}; !bytes.Equal(got, want) {
		t.Errorf("config de es-rmx en +8..+11: %x, quiero %x", got, want)
	}
	if got, want := camposDeConfig("es-rMX").locale, uint32(0x584d7365); got != want {
		t.Errorf("locale de es-rMX: 0x%08x, quiero 0x%08x", got, want)
	}
	valores := []fuenteXML{
		{nombre: "res/values/s.xml", contenido: []byte(`<resources><string name="saludo">Default</string></resources>`)},
		{nombre: "res/values-es-rmx/s.xml", contenido: []byte(`<resources><string name="saludo">Region es rmx</string></resources>`), config: "es-rmx"},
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
	fijado34, err := base64.StdEncoding.DecodeString("AgAMAKwCAAABAAAAAQAcAEAAAAACAAAAAAAAAAABAAAkAAAAAAAAAAAAAAAKAAAABwdEZWZhdWx0AA0NUmVnaW9uIGVzIHJteAAAAAACIAFgAgAAfwAAAGMAbwBtAC4AZQB4AGEAbQBwAGwAZQAuAGQAMgAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAQAAAAAAAFABAAAAAAAAAAAAAAEAHAAwAAAAAQAAAAAAAAAAAAAAIAAAAAAAAAAAAAAABgBzAHQAcgBpAG4AZwAAAAEAHAAsAAAAAQAAAAAAAAAAAQAAIAAAAAAAAAAAAAAABgZzYWx1ZG8AAAAAAgIQABQAAAABAAAAAQAAAAQAAAABAlQAaAAAAAEAAAABAAAAWAAAAEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACAAAAAAAAAAIAAADAAAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAABlc01YAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMBAAAA")
	if err != nil {
		t.Fatalf("el fixture de 34.0.0 no es base64: %v", err)
	}
	fijado35, err := base64.StdEncoding.DecodeString("AgAMAKwCAAABAAAAAQAcAEAAAAACAAAAAAAAAAABAAAkAAAAAAAAAAAAAAAKAAAABwdEZWZhdWx0AA0NUmVnaW9uIGVzIHJteAAAAAACIAFgAgAAfwAAAGMAbwBtAC4AZQB4AGEAbQBwAGwAZQAuAGQAMgAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAQAAAAAAAFABAAAAAAAAAAAAAAEAHAAwAAAAAQAAAAAAAAAAAAAAIAAAAAAAAAAAAAAABgBzAHQAcgBpAG4AZwAAAAEAHAAsAAAAAQAAAAAAAAAAAQAAIAAAAAAAAAAAAAAABgZzYWx1ZG8AAAAAAgIQABQAAAABAAIAAQAAAAQAAAABAlQAaAAAAAEAAAABAAAAWAAAAEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACAAAAAAAAAAIAAADAAAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAABlc01YAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMBAAAA")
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
		!bytes.Equal(fijado35[reservado:reservado+2], []byte{0x02, 0x00}) ||
		!bytes.Equal(nuestro[reservado:reservado+2], []byte{0x02, 0x00}) {
		t.Errorf("el u16 reservado debería ser 0000 en 34.0.0 y 0002 en 35.0.1 y nuestro: %x / %x / %x",
			fijado34[reservado:reservado+2], fijado35[reservado:reservado+2], nuestro[reservado:reservado+2])
	}
}
