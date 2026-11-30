package main

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// TestCalificadorDensidadConVersion: un calificador compuesto `hdpi-v21` debe escribir la misma
// densidad en +14 que `camposDeConfig` pone en screenType; la coincidencia exacta de densidadDe se
// come el sufijo de versión y deja el ResTable_config contradiciendo su propio spec (la auditoría
// R-1, frente 8).
func TestCalificadorDensidadConVersion(t *testing.T) {
	casos := []struct {
		cfg      string
		densidad uint16
		sdk      uint16
	}{
		{"hdpi", 240, 4},
		{"hdpi-v21", 240, 21},
		{"xhdpi-v19", 320, 19},
	}
	for _, c := range casos {
		b := configDe(c.cfg)
		if d := binary.LittleEndian.Uint16(b[14:]); d != c.densidad {
			t.Errorf("%q: densidad en +14 es %d, quiero %d", c.cfg, d, c.densidad)
		}
		if d := camposDeConfig(c.cfg).screenType >> 16; d != uint32(c.densidad) {
			t.Errorf("%q: densidad en screenType es %d, quiero %d", c.cfg, d, c.densidad)
		}
		if sdk := binary.LittleEndian.Uint16(b[24:]); sdk != c.sdk {
			t.Errorf("%q: sdkVersion es %d, quiero %d", c.cfg, sdk, c.sdk)
		}
	}
}

// TestAttrMarcoEnStyleable: un `<declare-styleable>` de vista personalizada referencia attrs del
// framework con `android:`; el enlace debe resolverlos con idDeAtributo en vez de abortar con
// «referencia el attr que no está en la tabla» (auditoría R-1, frente 8).
func TestAttrMarcoEnStyleable(t *testing.T) {
	valores := []fuenteXML{{
		nombre: "res/values/attrs.xml",
		contenido: []byte(`<resources>
  <declare-styleable name="Vista">
    <attr name="android:layout_width"/>
  </declare-styleable>
</resources>`),
	}}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.marco"><application/></manifest>`)}
	m := marcoDelEnlace()
	salida, err := enlazarProyecto(valores, nil, nil, manifiesto, m,
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err != nil {
		t.Fatalf("el enlace no salio: %v", err)
	}
	id, err := m.idDeAtributo("layout_width")
	if err != nil {
		t.Fatalf("el marco no conoce layout_width: %v", err)
	}
	if !strings.Contains(salida.r, fmt.Sprintf("%#08x", id)) {
		t.Errorf("R.java no trae el id del attr del marco %#08x:\n%s", id, salida.r)
	}
}

// TestPoolLocalizadoPorConfig: los textos de un string-array localizado van en la configuración del
// pool global, no en la base; si se mezclan en la base el pool no sigue el orden por configuración
// del párrafo 94 (auditoría R-1, frente 8).
func TestPoolLocalizadoPorConfig(t *testing.T) {
	valores := []fuenteXML{
		{nombre: "res/values/strings.xml", contenido: []byte(`<resources>
  <string name="uno">Uno</string>
  <string-array name="colores"><item>Rojo</item><item>Verde</item></string-array>
</resources>`)},
		{nombre: "res/values-es/strings.xml", config: "es", contenido: []byte(`<resources>
  <string-array name="colores"><item>Rojo ES</item><item>Verde ES</item></string-array>
</resources>`)},
	}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.pool"><application/></manifest>`)}
	salida, err := enlazarProyecto(valores, nil, nil, manifiesto, marcoDelEnlace(),
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err != nil {
		t.Fatalf("el enlace no salio: %v", err)
	}
	quiero := []string{"Rojo", "Uno", "Verde", "Rojo ES", "Verde ES"}
	global := salida.tabla.global
	if len(global) != len(quiero) {
		t.Fatalf("el pool global tiene %d textos (%v), quiero %d (%v)", len(global), global, len(quiero), quiero)
	}
	for i := range quiero {
		if global[i] != quiero[i] {
			t.Errorf("pool[%d] es %q, quiero %q (pool: %v)", i, global[i], quiero[i], global)
		}
	}
}

// TestEnteroDecimalConCeroIzquierda: aapt2 lee los valores de enum/flag en decimal, así que `010`
// es diez y `08` es ocho; la base cero de ParseInt los leía octales y abortaba con `08` (auditoría
// R-1, frente 8). El prefijo `0x` se sigue aceptando de forma explícita.
func TestEnteroDecimalConCeroIzquierda(t *testing.T) {
	valores := []fuenteXML{{
		nombre: "res/values/attrs.xml",
		contenido: []byte(`<resources>
  <attr name="modo" format="enum">
    <enum name="diez" value="010" />
    <enum name="ocho" value="08" />
    <enum name="dieciseis" value="0x10" />
  </attr>
</resources>`),
	}}
	manifiesto := fuenteXML{nombre: "AndroidManifest.xml", contenido: []byte(
		`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.decimal"><application/></manifest>`)}
	salida, err := enlazarProyecto(valores, nil, nil, manifiesto, marcoDelEnlace(),
		opcionesDeEnlace{compileSdkVersion: 34, compileSdkCodename: "14"})
	if err != nil {
		t.Fatalf("el enlace no salio: %v", err)
	}
	datos := map[string]uint32{}
	for _, ti := range salida.tabla.tipos {
		if salida.tabla.nombresTipo[int(ti.id)-1] != "attr" || len(ti.bloques) == 0 {
			continue
		}
		for _, e := range ti.bloques[0].entradas {
			if salida.tabla.claves[e.clave] != "modo" {
				continue
			}
			for _, r := range e.registros {
				datos[r.nombreId] = r.valor.datos
			}
		}
	}
	if datos["diez"] != 10 || datos["ocho"] != 8 || datos["dieciseis"] != 16 {
		t.Errorf("los enteros salieron %v, quiero diez=10, ocho=8 y dieciseis=16", datos)
	}
}
