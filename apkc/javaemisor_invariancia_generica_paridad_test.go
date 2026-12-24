//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInvarianciaGenericaContraJavac17(t *testing.T) {
	j := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{"Read": "public interface Read<T>{T get(int i);}", "Child": "public interface Child<U> extends Read<U>{}", "Fixed": "public interface Fixed extends Read<String>{}", "Num": "public class Num{}", "MyNum": "public class MyNum extends Num{}", "Box": "public interface Box<T>{}", "N": "public interface N<T>{int f(Box<T> arg);}", "Sink": "public interface Sink<T>{void take(T x);}", "G": "public interface G<T>{int f(T x);}", "J": "public interface J<U> extends G<U>{}"}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, err := exec.Command(j, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	for _, c := range casosInvariancia {
		t.Run(c.nombre, func(t *testing.T) {
			out := filepath.Join(root, c.nombre)
			if err := os.MkdirAll(out, 0755); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(out, "S.java")
			if err := os.WriteFile(p, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, jerr := exec.Command(j, "--release", "8", "-cp", lib, "-d", out, p).CombinedOutput()
			if (jerr == nil) != c.acepta {
				t.Fatalf("oráculo javac: %v %s", jerr, b)
			}
			clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("compilador: acepta=%v err=%v", c.acepta, err)
			}
			if err != nil && len(clases) > 0 {
				t.Fatal("clases emitidas al rechazar")
			}
		})
	}
}
