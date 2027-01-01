//go:build !js

package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSwitchYReferenciaFinalContraJavac17(t *testing.T) {
	jar := jarDelSDKExigido(t)
	javac := javac17Exigido(t)
	fs := []fuenteJava{{nombre: "src/Selector.java", contenido: fuenteSwitchConst}, {nombre: "src/Tokens.java", contenido: fuenteReferenciaFinal}}
	propias, err := compilarProyectoJava(fs, jar)
	if err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	for _, f := range fs {
		pon(t, raiz, f.nombre, f.contenido)
	}
	salida := filepath.Join(raiz, "javac-out")
	cmd := exec.Command(javac, "--release", "8", "-g:lines,source", "-classpath", jar, "-d", salida, filepath.Join(raiz, fs[0].nombre), filepath.Join(raiz, fs[1].nombre))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("javac 17: %v\n%s", err, out)
	}
	deJavac, err := leeClases([]string{salida})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"LSelector;", "LSelector$Codes;", "LTokens;"} {
		a, b := buscarClaseEmitida(t, propias, n, deJavac)
		compararMetodos(t, a, b)
	}
	if err := compararDex(t, propias, deJavac); err != nil {
		t.Fatal(err)
	}
}
