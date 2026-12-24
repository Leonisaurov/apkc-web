//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Oráculo independiente: javac compila las declaraciones del classpath,
// no las entradas sintéticas que escribe el test portable. Así se mide
// aceptación y rechazo del mismo fuente contra una implementación externa.
func TestObligacionesAbstractasContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	raiz := t.TempDir()
	fuentes := map[string]string{
		"G":   "public interface G<T>{int f(T o); default int d(){return 1;} static int s(){return 2;}}",
		"J":   "public interface J<U> extends G<U>{}",
		"K":   "public interface K extends G<String>{}",
		"Box": "public interface Box<T>{}",
		"N":   "public interface N<T>{int f(Box<T> o);}",
		"D":   "public interface D{default int d(){return 1;}}",
		"E":   "public interface E{default int d(){return 2;}}",
	}
	lib := filepath.Join(raiz, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		ruta := filepath.Join(raiz, n+".java")
		if err := os.WriteFile(ruta, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, ruta)
	}
	if out, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("fixture javac: %v\n%s", err, out)
	}
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	verifica := func(t *testing.T, nombre, fuente string, acepta, aceptaJavac bool) {
		t.Helper()
		d := t.TempDir()
		ruta := filepath.Join(d, "S.java")
		if err := os.WriteFile(ruta, []byte(fuente), 0644); err != nil {
			t.Fatal(err)
		}
		out, e := exec.Command(javac, "--release", "8", "-classpath", lib, "-d", d, ruta).CombinedOutput()
		if (e == nil) != aceptaJavac {
			t.Fatalf("javac %s acepta=%v: %v\n%s", nombre, aceptaJavac, e, out)
		}
		cs, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
		if (e == nil) != acepta {
			t.Fatalf("APKC %s acepta=%v clases=%d error=%v", nombre, acepta, len(cs), e)
		}
		if !acepta && len(cs) > 0 {
			t.Fatal("rechazo con clases emitidas")
		}
	}
	for _, c := range casosObligaciones {
		t.Run("fuente_"+c.nombre, func(t *testing.T) { verifica(t, c.nombre, c.fuente, c.acepta, c.acepta) })
	}
	for _, c := range casosObligacionesJar {
		t.Run("jar_"+c.nombre, func(t *testing.T) {
			verifica(t, c.nombre, c.fuente, c.acepta, c.acepta)
		})
	}
}
