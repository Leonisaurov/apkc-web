package main

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func apkIconoRasterDePrueba(t *testing.T, declaraIcono bool) []byte {
	t.Helper()
	doc := manifiestoDelStudio()
	if declaraIcono {
		app := doc.raiz.hijos[1]
		app.attrs = append(app.attrs, atributoEscribir{ns: "android", nombre: "icon", id: 0x01010002,
			tipo: tipoReferencia, datos: 0x7f040000})
	}
	manifest, err := escribeAXML(doc)
	if err != nil {
		t.Fatal(err)
	}
	tabla := tablaDelStudio()
	tabla.global = append(tabla.global, "res/drawable/test_icon.png")
	tabla.nombresTipo = append(tabla.nombresTipo, "drawable")
	tabla.claves = append(tabla.claves, "test_icon")
	tabla.tipos = append(tabla.tipos, tipoEscribir{id: 4, specFlags: []uint32{0}, bloques: []bloqueEscribir{{
		entradas: []entradaEscribir{{clave: 3, valor: valorEscribir{tipo: 0x03, datos: uint32(len(tabla.global) - 1)}}},
	}}})
	arsc, err := escribeTablaRecursos(tabla)
	if err != nil {
		t.Fatal(err)
	}
	var pngBytes bytes.Buffer
	icon := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			icon.Set(x, y, color.RGBA{R: 220, G: uint8(20 + y*10), B: uint8(30 + x*10), A: 255})
		}
	}
	if err := png.Encode(&pngBytes, icon); err != nil {
		t.Fatal(err)
	}
	entries := map[string][]byte{"AndroidManifest.xml": manifest, "resources.arsc": arsc}
	if declaraIcono {
		entries["res/drawable/test_icon.png"] = pngBytes.Bytes()
	}
	var apk bytes.Buffer
	zw := zip.NewWriter(&apk)
	for name, payload := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return apk.Bytes()
}

func iconoDesdeLoadIconDePrueba(t *testing.T, apk []byte) (*imagenVista, *maquinaDalvik, *objetoDalvik) {
	t.Helper()
	rom := &romDalvik{arbol: map[string]*romNodo{}}
	rom.poneBinario("/data/app/com.hola.apkcstudio/base.apk", apk)
	m := maquinaDeStubs()
	m.rom = rom
	info := applicationInfoSembrada(appInstaladaSembrada{paquete: "com.hola.apkcstudio",
		etiqueta: "Hola apkc", apkRuta: "/data/app/com.hola.apkcstudio/base.apk"})
	drawableAny, ok, err := m.intentaStub([]string{"Landroid/content/pm/ApplicationInfo;"}, "loadIcon",
		"(Landroid/content/pm/PackageManager;)Landroid/graphics/drawable/Drawable;",
		[]any{objDe("Landroid/content/pm/PackageManager;")}, info)
	if err != nil || !ok {
		t.Fatalf("ApplicationInfo.loadIcon: ok=%v err=%v", ok, err)
	}
	drawable, ok := drawableAny.(*objetoDalvik)
	if !ok || drawable == nil {
		t.Fatalf("loadIcon no devolvió Drawable: %T", drawableAny)
	}
	icon, _ := drawable.campos["drawable.imagenD17"].(*imagenVista)
	view := objDe("Landroid/widget/ImageView;")
	if _, ok, err := m.intentaStub([]string{"Landroid/widget/ImageView;"}, "setImageDrawable",
		"(Landroid/graphics/drawable/Drawable;)V", []any{drawable}, view); err != nil || !ok {
		t.Fatalf("ImageView.setImageDrawable: ok=%v err=%v", ok, err)
	}
	return icon, m, view
}

func TestLoadIconRasterizaLaAPKPropietariaYUsaFallbackAndroid(t *testing.T) {
	apkConIcono := apkIconoRasterDePrueba(t, true)
	icono, m, vista := iconoDesdeLoadIconDePrueba(t, apkConIcono)
	if icono == nil || icono.Nombre != "drawable/test_icon" || icono.Ancho != 8 || icono.Alto != 8 || len(icono.Pixeles) == 0 {
		t.Fatalf("no se rasterizó el icono real de la APK instalada: %+v", icono)
	}
	publicados := m.recursosDeVista()
	if len(publicados) != 1 || publicados[0].ID != "" || publicados[0].Imagen == nil ||
		publicados[0].Imagen.Nombre != "drawable/test_icon" {
		t.Fatalf("setImageDrawable no publicó los píxeles del APK instalado: %+v (vista %p)", publicados, vista)
	}

	apkSinIcono := apkIconoRasterDePrueba(t, false)
	if iconoDeAPKInstalada(apkSinIcono) != nil {
		t.Fatal("APK sin android:icon produjo un icono declarado")
	}
	fallback, m, vista := iconoDesdeLoadIconDePrueba(t, apkSinIcono)
	if fallback == nil || fallback.Nombre != "android:mipmap/sym_def_app_icon" ||
		fallback.Ancho != 108 || fallback.Alto != 108 || len(fallback.Pixeles) == 0 {
		t.Fatalf("PackageManager no entregó el fallback rasterizado del framework: %+v", fallback)
	}
	publicados = m.recursosDeVista()
	if len(publicados) != 1 || publicados[0].Imagen == nil ||
		publicados[0].Imagen.Nombre != "android:mipmap/sym_def_app_icon" {
		t.Fatalf("setImageDrawable no publicó el fallback de framework: %+v (vista %p)", publicados, vista)
	}
}
