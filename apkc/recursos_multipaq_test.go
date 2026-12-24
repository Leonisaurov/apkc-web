package main

import (
	"archive/zip"
	"encoding/binary"
	"io"
	"os"
	"testing"
)

func tablaConDosPaquetes(t *testing.T) []byte {
	t.Helper()
	base, err := escribeTablaRecursos(tablaDelStudio())
	if err != nil {
		t.Fatal(err)
	}
	feature, err := escribeTablaRecursos(tablaEscribir{
		idPaquete:     0x80,
		nombrePaquete: "com.hola.feature",
		global:        []string{"res/layout/main.xml"},
		globalUTF8:    true,
		nombresTipo:   []string{"bool"},
		claves:        []string{"feature_enabled"},
		clavesUTF8:    true,
		tipos: []tipoEscribir{{
			id:        1,
			specFlags: []uint32{0},
			bloques: []bloqueEscribir{{entradas: []entradaEscribir{{
				clave: 0, valor: valorEscribir{tipo: 0x12, datos: 1},
			}}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	globalSize := int(u32re(base, 16))
	basePackage := 12 + globalSize
	featurePackage := 12 + int(u32re(feature, 16))
	baseSize := int(u32re(base, basePackage+4))
	featureSize := int(u32re(feature, featurePackage+4))
	out := append([]byte(nil), base[:12]...)
	binary.LittleEndian.PutUint32(out[4:8], uint32(12+globalSize+baseSize+featureSize))
	binary.LittleEndian.PutUint32(out[8:12], 2)
	out = append(out, base[12:basePackage+baseSize]...)
	featureOffset := len(out)
	out = append(out, feature[featurePackage:featurePackage+featureSize]...)
	// Los paquetes de split pueden desplazar sus type ids para coexistir con los de base.
	binary.LittleEndian.PutUint32(out[featureOffset+284:featureOffset+288], 1)
	return out
}

func TestLeeTablaResuelvePaquetesConPoolsLocales(t *testing.T) {
	tr, err := leeTabla(tablaConDosPaquetes(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.paquetes) != 2 {
		t.Fatalf("read %d packages, want 2", len(tr.paquetes))
	}
	if tr.idPaquete != 0x7f || tr.nombrePaquete != "com.hola.apkcstudio" {
		t.Fatalf("primary package = %#x %q", tr.idPaquete, tr.nombrePaquete)
	}
	if got, ok := tr.idDeNombre("id", "pulsar"); !ok || got != 0x7f010000 {
		t.Fatalf("base package id = %#08x, %v; want 0x7f010000", got, ok)
	}
	bl := tr.bloqueDeTipoEnPaquete(0x80, 2)
	if bl == nil || bl.nombre != "bool" || bl.nombrePaquete != "com.hola.feature" {
		t.Fatalf("feature type 1 was not resolved from its package pools: %#v", bl)
	}
	tipo, clave, ok := tr.nombreDeId(0x80020000)
	if !ok || tipo != "bool" || clave != "feature_enabled" {
		t.Fatalf("feature resource name = %q/%q, %v", tipo, clave, ok)
	}
	if v, ok := tr.valorDeId(0x80020000); !ok || v.tipo != 0x12 || v.datos != 1 {
		t.Fatalf("feature resource value = %#v, %v", v, ok)
	}
	if _, _, ok := tr.entradaDeId(0x7f010000); !ok {
		t.Fatal("the primary package resource no longer resolves")
	}
}

func TestLeeBibliotecasValidaCabeceraEntradasYTamano(t *testing.T) {
	b := make([]byte, 12+260)
	binary.LittleEndian.PutUint16(b[0:2], trozoBiblioteca)
	binary.LittleEndian.PutUint16(b[2:4], 12)
	binary.LittleEndian.PutUint32(b[4:8], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[8:12], 1)
	binary.LittleEndian.PutUint32(b[12:16], 0x80)
	for i, r := range "com.hola.feature" {
		binary.LittleEndian.PutUint16(b[16+i*2:], uint16(r))
	}
	got, err := leeBibliotecas(b, 0x7f, 0, 12, len(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].idPaquetePropietario != 0x7f || got[0].idPaquete != 0x80 || got[0].nombre != "com.hola.feature" {
		t.Fatalf("library map = %#v", got)
	}
	if _, err := leeBibliotecas(b, 0x7f, 0, 12, len(b)-1); err == nil {
		t.Fatal("accepted a library entry whose declared chunk size is short")
	}
	duplicada := append([]byte(nil), b...)
	binary.LittleEndian.PutUint32(duplicada[8:12], 2)
	duplicada = append(duplicada, b[12:]...)
	binary.LittleEndian.PutUint32(duplicada[4:8], uint32(len(duplicada)))
	if _, err := leeBibliotecas(duplicada, 0x7f, 0, 12, len(duplicada)); err == nil {
		t.Fatal("accepted duplicate library package ids")
	}
}

// TestLeeTablaAABMultiPaqueteReal usa un APK universal generado por bundletool desde una muestra
// externa. Se opta por variable para que la fixture grande no entre al repositorio ni a CI.
func TestLeeTablaAABMultiPaqueteReal(t *testing.T) {
	apk := os.Getenv("APKC_AAB_MULTI_PACKAGE_APK")
	if apk == "" {
		t.Skip("set APKC_AAB_MULTI_PACKAGE_APK to the extracted bundletool universal APK")
	}
	z, err := zip.OpenReader(apk)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var data []byte
	for _, f := range z.File {
		if f.Name != "resources.arsc" {
			continue
		}
		if f.UncompressedSize64 > 64<<20 {
			t.Fatalf("resources.arsc is %d bytes; fixture exceeds the 64 MiB test limit", f.UncompressedSize64)
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err = io.ReadAll(io.LimitReader(r, (64<<20)+1))
		closeErr := r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		break
	}
	if len(data) == 0 {
		t.Fatal("universal APK has no resources.arsc")
	}
	tr, err := leeTabla(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.paquetes) != 2 || tr.paquetes[0].id != 0x7f || tr.paquetes[1].id != 0x80 {
		t.Fatalf("read packages %#v; want package IDs 0x7f and 0x80", tr.paquetes)
	}
	if tr.paquetes[0].nombre != "com.watchfacestudio.testinstall" || tr.paquetes[1].nombre != "com.samsung.android.wearable.dwf.base.runtime" {
		t.Fatalf("unexpected package names %q and %q", tr.paquetes[0].nombre, tr.paquetes[1].nombre)
	}
	mapaRuntime := false
	for _, lib := range tr.bibliotecas {
		if lib.idPaquetePropietario == 0x80 && lib.idPaquete == 0x80 && lib.nombre == "com.samsung.android.wearable.dwf.base.runtime" {
			mapaRuntime = true
		}
	}
	if !mapaRuntime {
		t.Fatalf("runtime library mapping was not preserved: %#v", tr.bibliotecas)
	}
	var featureID uint32
	for _, bl := range tr.bloques {
		if bl.idPaquete != 0x80 {
			continue
		}
		for i, e := range bl.entradas {
			if !e.ausente {
				featureID = 0x80000000 | uint32(bl.id)<<16 | uint32(i)
				break
			}
		}
		if featureID != 0 {
			break
		}
	}
	if featureID == 0 {
		t.Fatal("runtime package contains no present resource entry")
	}
	if _, _, ok := tr.entradaDeId(featureID); !ok {
		t.Fatalf("resource id %#08x from the runtime package did not resolve", featureID)
	}
}
