//go:build js && wasm

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall/js"
	"testing"
)

// Estos oráculos son exclusivamente de prueba. Go/WASM no puede abrir un
// proceso con os/exec. En Node, el anfitrión de pruebas puede ejecutar las
// herramientas de lectura/verificación del SDK sobre los bytes que produjo
// el WASM. Nunca se carga este puente en el apkc.wasm de producción.
//
// La habilitación explícita y la lista cerrada evitan convertir el ayudante
// en un lanzador general. No se utiliza shell ni se modifican los artefactos.
func ejecutarOraculoSDK(t *testing.T, herramienta string, combinar bool, args ...string) ([]byte, error) {
	t.Helper()
	if os.Getenv("APKC_TEST_NODE_ORACLES") != "1" {
		return nil, fmt.Errorf("el oráculo externo requiere APKC_TEST_NODE_ORACLES=1 en el runner Node de pruebas")
	}
	nombre := filepath.Base(herramienta)
	iguales := func(prefijo ...string) bool {
		if len(args) != len(prefijo)+1 {
			return false
		}
		for i, s := range prefijo {
			if args[i] != s {
				return false
			}
		}
		return args[len(args)-1] != "" && !strings.HasPrefix(args[len(args)-1], "-")
	}
	admitido := false
	switch nombre {
	case "aapt2":
		admitido = len(args) == 5 && args[0] == "dump" && args[1] == "xmltree" && args[3] == "--file" && args[2] != "" && !strings.HasPrefix(args[2], "-") && args[4] != ""
	case "apksigner":
		admitido = iguales("verify", "--verbose")
	case "zipalign":
		admitido = iguales("-c", "-p", "4")
	case "dexdump":
		admitido = iguales() || iguales("-f")
	case "unzip":
		admitido = iguales("-l")
	}
	if !admitido {
		return nil, fmt.Errorf("oráculo no autorizado para la prueba: %s", nombre)
	}
	// Solo herramientas que habría resuelto el test por el PATH o desde el
	// build-tools del SDK; no basta con renombrar un ejecutable al basename.
	resuelto := false
	if ruta, err := exec.LookPath(nombre); err == nil && filepath.Clean(ruta) == filepath.Clean(herramienta) {
		resuelto = true
	}
	for _, sdk := range []string{os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT")} {
		if sdk == "" || nombre == "unzip" {
			continue
		}
		rel, err := filepath.Rel(filepath.Join(sdk, "build-tools"), herramienta)
		if err == nil && !filepath.IsAbs(rel) {
			partes := strings.Split(filepath.ToSlash(rel), "/")
			resuelto = resuelto || len(partes) == 2 && partes[0] != ".." && partes[0] != "." && partes[1] == nombre
		}
	}
	if !resuelto {
		return nil, fmt.Errorf("ruta del oráculo no resuelta por PATH/SDK: %s", nombre)
	}
	requerir := js.Global().Get("require")
	if requerir.Type() != js.TypeFunction {
		return nil, fmt.Errorf("el oráculo requiere el anfitrión Node, no el navegador")
	}
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	lista := make([]any, len(args))
	for i, arg := range args {
		lista[i] = arg
	}
	proceso := requerir.Invoke("child_process").Call("spawnSync", herramienta, js.ValueOf(lista), js.ValueOf(map[string]any{
		"cwd": dir, "encoding": "utf8", "shell": false, "timeout": 120000, "maxBuffer": 128 << 20,
	}))
	leer := func(campo string) string {
		v := proceso.Get(campo)
		if v.Type() != js.TypeString {
			return ""
		}
		return v.String()
	}
	out := leer("stdout")
	if combinar {
		out += leer("stderr")
	}
	if v := proceso.Get("error"); v.Truthy() {
		return []byte(out), fmt.Errorf("oráculo %s: %s", nombre, v.Get("message").String())
	}
	estado := proceso.Get("status")
	if estado.Type() != js.TypeNumber || estado.Int() != 0 {
		return []byte(out), fmt.Errorf("oráculo %s terminó con estado %s (señal %s)", nombre, estado.String(), proceso.Get("signal").String())
	}
	t.Logf("oráculo SDK externo sobre salida WASM: %s rc=0", nombre)
	return []byte(out), nil
}

// El opt-in de pruebas no autoriza otros comandos ni ejecutables renombrados.
func TestOraculoSDKWASMRechazaAccionesAjenas(t *testing.T) {
	t.Setenv("APKC_TEST_NODE_ORACLES", "")
	if _, err := ejecutarOraculoSDK(t, "aapt2", false, "dump", "xmltree", "a.apk", "--file", "AndroidManifest.xml"); err == nil {
		t.Fatal("sin opt-in se admitió un oráculo")
	}
	t.Setenv("APKC_TEST_NODE_ORACLES", "1")
	for _, caso := range []struct {
		ruta string
		args []string
	}{
		{"/bin/sh", []string{"-c", "true"}},
		{"aapt2", []string{"link", "a.apk"}},
		{"apksigner", []string{"sign", "a.apk"}},
		{"zipalign", []string{"-f", "4", "a.apk"}},
		{filepath.Join(t.TempDir(), "dexdump"), []string{"a.dex"}},
	} {
		if _, err := ejecutarOraculoSDK(t, caso.ruta, true, caso.args...); err == nil {
			t.Fatalf("se admitió una acción ajena: %s", caso.ruta)
		}
	}
}
