package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAABGoSeConvierteEnAPKConElMismoModelo(t *testing.T) {
	build := preparaEnlaceGo(t)
	dir := filepath.Dir(build)
	key := debugKeystore(t)
	original := filepath.Join(dir, "original.apk")
	if _, _, _, err := packageWithGoTo(original, packagePlan(false, nil, nil, nativeLibs{}), nil, nil,
		key, "android", "androiddebugkey"); err != nil {
		t.Fatalf("no se pudo escribir el APK de referencia: %v", err)
	}
	aab := filepath.Join(dir, "entrada.aab")
	if err := ensamblarAABDesdeGo(build, dexEntries(build, nil), aab); err != nil {
		t.Fatalf("no se pudo ensamblar el AAB de prueba: %v", err)
	}
	convertido := filepath.Join(dir, "convertido.apk")
	if err := convertirAAB(aab, convertido); err != nil {
		t.Fatalf("no se pudo convertir el AAB a APK: %v", err)
	}
	refBytes, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := os.ReadFile(convertido)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := modeloVistaDeAPKCon(refBytes, "", false)
	if err != nil {
		t.Fatalf("el preview rechazó el APK de referencia: %v", err)
	}
	got, err := modeloVistaDeAPKCon(gotBytes, "", false)
	if err != nil {
		t.Fatalf("el preview rechazó el APK convertido: %v", err)
	}
	refJSON, _ := json.Marshal(ref)
	gotJSON, _ := json.Marshal(got)
	if !bytes.Equal(refJSON, gotJSON) {
		t.Fatalf("el modelo del APK convertido difiere del plan original\nref: %s\ngot: %s", refJSON, gotJSON)
	}
	zipAPK, err := zip.OpenReader(convertido)
	if err != nil {
		t.Fatal(err)
	}
	defer zipAPK.Close()
	entries := map[string]*zip.File{}
	for _, f := range zipAPK.File {
		entries[f.Name] = f
	}
	for _, name := range []string{"AndroidManifest.xml", "resources.arsc", "classes.dex", "res/layout/main.xml"} {
		if entries[name] == nil {
			t.Errorf("al APK convertido le falta %s", name)
		}
	}
}

func TestAABImportadorRechazaModulosSinOmitirlos(t *testing.T) {
	aab := filepath.Join(t.TempDir(), "modulos.aab")
	f, err := os.Create(aab)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"BundleConfig.pb", "base/module.pb", "runtime/module.pb"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte{0x0a, 0x00}); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err = convertirAAB(aab, filepath.Join(t.TempDir(), "salida.apk"))
	if err == nil || !strings.Contains(err.Error(), "módulos adicionales (runtime)") {
		t.Fatalf("se omitió o no se identificó el módulo dinámico: %v", err)
	}
}

func TestAABImportadorRechazaRutaZipHostil(t *testing.T) {
	aab := filepath.Join(t.TempDir(), "hostil.aab")
	f, err := os.Create(aab)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("base/../fuera")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("x"))
	_ = z.Close()
	_ = f.Close()
	err = convertirAAB(aab, filepath.Join(t.TempDir(), "salida.apk"))
	if err == nil || !strings.Contains(err.Error(), "ruta insegura") {
		t.Fatalf("la ruta ZIP hostil no se rechazó: %v", err)
	}
}

func TestLectorProtobufRechazaVarintsYLongitudesTruncados(t *testing.T) {
	for _, raw := range [][]byte{{0x08, 0x80}, {0x0a, 0x02, 0x01}, {0x0d, 0x01}} {
		if _, err := camposProto(raw); err == nil {
			t.Errorf("se aceptó protobuf truncado %x", raw)
		}
	}
}
