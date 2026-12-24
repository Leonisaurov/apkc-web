//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInferenciaAnidadaContraJavac17(t *testing.T) {
	j := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{"Read": "public interface Read<T>{T get(int i);}", "Child": "public interface Child<U> extends Read<U>{}", "Fixed": "public interface Fixed extends Read<String>{}", "Num": "public class Num{}", "MyNum": "public class MyNum extends Num{}", "Box": "public interface Box<T>{}", "Pair": "public interface Pair<A,B>{}", "Factory": `public class Factory{public static <T>T nested(Read<T> x){return null;} public static <T>T deep(Box<Read<T>> x){return null;} public static <T>T same(Read<T> x,Read<T> y){return null;} public static <T>T mix(Read<T> x,T y){return null;} public static <T extends Num>T bounded(Read<T> x){return null;} public static <T>Box<T> boxed(Read<T> x){return null;} public static <T>void used(Read<T> x,Read<T> y){} public static <T>T ext(Read<? extends T> x){return null;} public static <K,V>V multi(Read<K> x,Box<V> y){return null;} public static <T>void pairAndRaw(Pair<T,T> a,Read<T> b){} public static <K,V extends K>V dependent(Read<K> x,Box<V> y){return null;}}`}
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
	for _, c := range casosInferenciaAnidada {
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
			if err != nil {
				if len(clases) > 0 {
					t.Fatal("clases tras rechazo")
				}
				return
			}
			ref, err := os.ReadFile(filepath.Join(out, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			cf, err := readClassFull(ref)
			if err != nil {
				t.Fatal(err)
			}
			mia, err := readClassFull(clases[0].datos)
			if err != nil {
				t.Fatal(err)
			}
			a, b2 := castsVueltaGenerica(t, cf), castsVueltaGenerica(t, mia)
			if !reflect.DeepEqual(a, b2) {
				t.Fatalf("checkcasts javac=%v apkc=%v", a, b2)
			}
		})
	}
}
