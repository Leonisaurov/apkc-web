//go:build !js

package main

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func castsVueltaGenerica(t *testing.T, c classFull) []string {
	t.Helper()
	resultado := []string{}
	for _, m := range c.Methods {
		if m.Name == "f" {
			ins, err := walkJvmCode(m.Code)
			if err != nil {
				t.Fatal(err)
			}
			p := poolIndex{c.p}
			for _, in := range ins {
				if in.op == opCheckcast {
					resultado = append(resultado, p.classDescriptor(int(binary.BigEndian.Uint16(in.ops))))
				}
			}
		}
	}
	return resultado
}

func TestRetornoGenericoContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{
		"Read":    "public interface Read<T>{T get(int i);}",
		"Child":   "public interface Child<U> extends Read<U>{}",
		"Fixed":   "public interface Fixed extends Read<String>{}",
		"Num":     "public class Num{}",
		"MyNum":   "public class MyNum extends Num{}",
		"Factory": "public class Factory{public static <T extends Num>T make(){return null;} public static <T>T id(T x){return x;}}",
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		ruta := filepath.Join(root, n+".java")
		if e := os.WriteFile(ruta, []byte("package p; "+s), 0644); e != nil {
			t.Fatal(e)
		}
		args = append(args, ruta)
	}
	if out, e := exec.Command(javac, args...).CombinedOutput(); e != nil {
		t.Fatalf("fixture javac: %v\n%s", e, out)
	}
	jar := filepath.Join(root, "generic.jar")
	f, e := os.Create(jar)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for n := range fuentes {
		b, e := os.ReadFile(filepath.Join(lib, "p", n+".class"))
		if e != nil {
			t.Fatal(e)
		}
		w, e := z.Create("p/" + n + ".class")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	rutas := []string{jarConstantesAlias(t), jar}
	for _, c := range casosRetornoGenerico {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			ruta := filepath.Join(d, "S.java")
			if e := os.WriteFile(ruta, []byte(c.fuente), 0644); e != nil {
				t.Fatal(e)
			}
			out, e := exec.Command(javac, "--release", "8", "-classpath", lib, "-d", d, ruta).CombinedOutput()
			if (e == nil) != c.acepta {
				t.Fatalf("javac: %v\n%s", e, out)
			}
			cs, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (e == nil) != c.acepta {
				t.Fatalf("APKC: %v", e)
			}
			if !c.acepta {
				if len(cs) != 0 {
					t.Fatal("rechazo emitió clase")
				}
				return
			}
			b, e := os.ReadFile(filepath.Join(d, "S.class"))
			if e != nil {
				t.Fatal(e)
			}
			cf, e := readClassFull(b)
			if e != nil {
				t.Fatal(e)
			}
			cr, e := readClassFull(cs[0].datos)
			if e != nil {
				t.Fatal(e)
			}
			if a, b := castsVueltaGenerica(t, cf), castsVueltaGenerica(t, cr); !reflect.DeepEqual(a, b) {
				t.Fatalf("checkcast javac=%v APKC=%v", a, b)
			}
		})
	}
}
