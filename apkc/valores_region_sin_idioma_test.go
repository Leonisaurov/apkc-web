package main

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// TestValuesRZZEsByteAByteComoAapt2 falsifica la duda de `res/values-rZZ/`: aapt2 NO rechaza el
// calificador por nombre, lo acepta y escribe una configuración `(rzz)` distinta de la base `()`.
// El oráculo que da el fixture (build-tools 35.0.1, la versión que fija el u16 de +10 del
// TYPE_SPEC en 0x0002, como el fixture de values-es-rMX) es:
//
//	cd $PREFIX/oraculo-d2
//	aapt2 compile -o compiled-35.zip res/values/s.xml res/values-rZZ/s.xml
//	aapt2 link -o salida-35.apk --manifest AndroidManifest.xml --no-auto-version \
//	  -I $ANDROID_HOME/platforms/android-35/android.jar compiled-35.zip
//	aapt2 dump resources salida-35.apk   # () "Default" / (rzz) "Region rZZ"
//	unzip -p salida-35.apk resources.arsc | base64 -w0
//
// Antes del arreglo escribíamos 'z','z' en country; aapt2 empaqueta "zzr" en language (e7 31).
func TestValuesRZZEsByteAByteComoAapt2(t *testing.T) {
	valores := []fuenteXML{
		{nombre: "res/values/s.xml", contenido: []byte(`<resources><string name="saludo">Default</string></resources>`)},
		{nombre: "res/values-rZZ/s.xml", contenido: []byte(`<resources><string name="saludo">Region rZZ</string></resources>`), config: "rZZ"},
	}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.example.d2"><application android:label="Region" /></manifest>`)}
	salida, err := enlazarProyecto(valores, nil, nil, manifiesto, marcoDelEnlace(),
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err != nil {
		t.Fatalf("el enlace no salio: %v", err)
	}
	nuestro, err := escribeTablaRecursos(salida.tabla)
	if err != nil {
		t.Fatalf("la tabla no se escribe: %v", err)
	}
	fijado, err := base64.StdEncoding.DecodeString("AgAMAKgCAAABAAAAAQAcADwAAAACAAAAAAAAAAABAAAkAAAAAAAAAAAAAAAKAAAABwdEZWZhdWx0AAoKUmVnaW9uIHJaWgAAAAIgAWACAAB/AAAAYwBvAG0ALgBlAHgAYQBtAHAAbABlAC4AZAAyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACABAAAAAAAAUAEAAAAAAAAAAAAAAQAcADAAAAABAAAAAAAAAAAAAAAgAAAAAAAAAAAAAAAGAHMAdAByAGkAbgBnAAAAAQAcACwAAAABAAAAAAAAAAABAAAgAAAAAAAAAAAAAAAGBnNhbHVkbwAAAAACAhAAFAAAAAEAAgABAAAABAAAAAECVABoAAAAAQAAAAEAAABYAAAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAAAAAAAAAgAAAMAAAAAAQJUAGgAAAABAAAAAQAAAFgAAABAAAAAAAAAAOcxAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAAAAAAAAACAAAAwEAAAA=")
	if err != nil {
		t.Fatalf("el fixture no es base64: %v", err)
	}
	if !bytes.Equal(nuestro, fijado) {
		primera := -1
		for i := 0; i < len(nuestro) && i < len(fijado); i++ {
			if nuestro[i] != fijado[i] {
				primera = i
				break
			}
		}
		t.Errorf("el arsc nuestro mide %d y el de aapt2 %d; primer byte distinto en %d", len(nuestro), len(fijado), primera)
	}
}
