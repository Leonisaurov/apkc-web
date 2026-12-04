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

func TestAABManifiestoFeatureClasificaEntregaCondicionalYDependencias(t *testing.T) {
	dist := namespaceDistribucionAAB
	android := namespaceAndroidAAB
	maxSDK := elementoManifestTest(dist, "max-sdk", [][]byte{aabAttrTest(dist, "value", "32")})
	conditions := elementoManifestTest(dist, "conditions", nil, maxSDK)
	installTime := elementoManifestTest(dist, "install-time", nil, conditions)
	delivery := elementoManifestTest(dist, "delivery", nil, installTime)
	fusing := elementoManifestTest(dist, "fusing", [][]byte{aabAttrTest(dist, "include", "false")})
	module := elementoManifestTest(dist, "module", nil, delivery, fusing)
	usesSplit := elementoManifestTest("", "uses-split", [][]byte{aabAttrTest(android, "name", "shared")})
	manifest := documentoManifestTest(elementoManifestTest("", "manifest", nil, module, usesSplit))

	got, err := resumenManifiestoModuloAAB(manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.tipo != "feature" || got.entrega != "install-time condicional" || got.fusion != "excluido" ||
		strings.Join(got.condiciones, ",") != "max-sdk=32" || strings.Join(got.dependencias, ",") != "shared" {
		t.Fatalf("el manifest de feature perdió su entrega o dependencias: %+v", got)
	}
}

func TestAABManifiestoAssetPackOnDemandYFastFollow(t *testing.T) {
	onDemand := elementoManifestTest(namespaceDistribucionAAB, "on-demand", nil)
	module := elementoManifestTest(namespaceDistribucionAAB, "module", nil,
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil, onDemand))
	got, err := resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), true)
	if err != nil {
		t.Fatal(err)
	}
	if got.tipo != "asset pack" || got.entrega != "on-demand" {
		t.Fatalf("el asset pack on-demand quedó mal clasificado: %+v", got)
	}

	fastFollow := elementoManifestTest(namespaceDistribucionAAB, "fast-follow", nil)
	module = elementoManifestTest(namespaceDistribucionAAB, "module", nil,
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil, fastFollow))
	got, err = resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), false)
	if err != nil {
		t.Fatal(err)
	}
	if got.entrega != "fast-follow" {
		t.Fatalf("fast-follow quedó mal clasificado: %+v", got)
	}
}

func TestAABManifiestoProtoRechazaArbolProfundo(t *testing.T) {
	var child []byte = elementoManifestTest("", "leaf", nil)
	for i := 0; i < maxProfundidadManifestAAB+2; i++ {
		child = elementoManifestTest("", "node", nil, child)
	}
	err := func() error {
		_, err := arbolManifestProtoAAB(documentoManifestTest(child))
		return err
	}()
	if err == nil || !strings.Contains(err.Error(), "supera") {
		t.Fatalf("el manifest con profundidad excesiva no se rechazó: %v", err)
	}
}

func TestAABManifiestoRechazaDeclaracionesDeEntregaDuplicadas(t *testing.T) {
	module := elementoManifestTest(namespaceDistribucionAAB, "module",
		[][]byte{aabAttrTest(namespaceDistribucionAAB, "onDemand", "true")},
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil,
			elementoManifestTest(namespaceDistribucionAAB, "on-demand", nil)))
	_, err := resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), false)
	if err == nil || !strings.Contains(err.Error(), "combina") {
		t.Fatalf("se aceptaron las sintaxis de entrega antigua y nueva juntas: %v", err)
	}
}

func aabVarintTest(v uint64) []byte {
	var b []byte
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func aabBytesFieldTest(number int, value []byte) []byte {
	b := aabVarintTest(uint64(number<<3 | 2))
	b = append(b, aabVarintTest(uint64(len(value)))...)
	return append(b, value...)
}

func aabAttrTest(namespace, name, value string) []byte {
	var out []byte
	if namespace != "" {
		out = append(out, aabBytesFieldTest(1, []byte(namespace))...)
	}
	out = append(out, aabBytesFieldTest(2, []byte(name))...)
	return append(out, aabBytesFieldTest(3, []byte(value))...)
}

func elementoManifestTest(namespace, name string, attrs [][]byte, children ...[]byte) []byte {
	var element []byte
	if namespace != "" {
		element = append(element, aabBytesFieldTest(2, []byte(namespace))...)
	}
	element = append(element, aabBytesFieldTest(3, []byte(name))...)
	for _, attr := range attrs {
		element = append(element, aabBytesFieldTest(4, attr)...)
	}
	for _, child := range children {
		element = append(element, aabBytesFieldTest(5, aabBytesFieldTest(1, child))...)
	}
	return element
}

func documentoManifestTest(element []byte) []byte {
	return aabBytesFieldTest(1, element)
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
