//go:build !js

package main

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInterfazMiembroContraJavac17(t *testing.T) {
	jar := jarDelSDKExigido(t)
	javac := javac17Exigido(t)
	fuentes := []fuenteJava{
		{nombre: "src/Outer.java", contenido: fuenteInterfazMiembro},
		{nombre: "src/Impl.java", contenido: fuenteImplMiembro},
	}
	nuestras, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	for _, f := range fuentes {
		pon(t, raiz, f.nombre, f.contenido)
	}
	salida := filepath.Join(raiz, "javac-out")
	cmd := exec.Command(javac, "--release", "8", "-g:lines,source", "-classpath", jar, "-d", salida,
		filepath.Join(raiz, fuentes[0].nombre), filepath.Join(raiz, fuentes[1].nombre))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("javac 17: %v\n%s", err, out)
	}
	deJavac, err := leeClases([]string{salida})
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"LOuter;", "LOuter$Rule;", "LImpl;"} {
		a, b := buscarClaseEmitida(t, nuestras, nombre, deJavac)
		if a.Access != b.Access || !reflect.DeepEqual(a.Inners, b.Inners) || !reflect.DeepEqual(a.Interfaces, b.Interfaces) {
			t.Fatalf("%s: flags, InnerClasses o interfaces distintos: %#x/%#x %+v/%+v %v/%v", nombre, a.Access, b.Access, a.Inners, b.Inners, a.Interfaces, b.Interfaces)
		}
		compararMetodos(t, a, b)
	}
	if err := compararDex(t, nuestras, deJavac); err != nil {
		t.Fatal(err)
	}
}
