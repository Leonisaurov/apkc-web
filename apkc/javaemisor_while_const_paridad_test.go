//go:build !js

package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWhileConstanteContraJavac17(t *testing.T) {
	jar := jarDelSDKExigido(t)
	javac := javac17Exigido(t)
	f := fuenteJava{nombre: "src/Loop.java", contenido: fuenteWhileConst}
	propias, err := compilarProyectoJava([]fuenteJava{f}, jar)
	if err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	pon(t, raiz, f.nombre, f.contenido)
	salida := filepath.Join(raiz, "javac-out")
	cmd := exec.Command(javac, "--release", "8", "-g:lines,source", "-classpath", jar, "-d", salida, filepath.Join(raiz, f.nombre))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("javac 17: %v\n%s", err, out)
	}
	deJavac, err := leeClases([]string{salida})
	if err != nil {
		t.Fatal(err)
	}
	a, b := buscarClaseEmitida(t, propias, "LLoop;", deJavac)
	for _, own := range a.Methods {
		for _, ref := range b.Methods {
			if own.Name == ref.Name && own.Desc == ref.Desc {
				t.Logf("%s%s lines own=%+v javac=%+v; code own=%x javac=%x", own.Name, own.Desc, own.Lines, ref.Lines, own.Code, ref.Code)
			}
		}
	}
	compararMetodos(t, a, b)
	if err := compararDex(t, propias, deJavac); err != nil {
		t.Fatal(err)
	}
}
