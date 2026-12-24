//go:build !js

package main

import (
	"archive/zip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Measured existing one-parameter expression lambda in constructor context.
// javac --release 8 supplies the Java SE lambda bootstrap metadata missing from
// some Android compile-time jars. APC's classpath is the configured SDK.
func TestLambdaThrowsNominalContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	sdk := jarDelSDKExigido(t)
	root := t.TempDir()
	// A real external class file is a separate path from source declaration.
	ext := filepath.Join(root, "Act.java")
	if err := os.WriteFile(ext, []byte("package p; public interface Act {void run(Object x) throws java.io.IOException;}"), 0644); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(root, "lib")
	if b, err := exec.Command(javac, "--release", "8", "-d", lib, ext).CombinedOutput(); err != nil {
		t.Fatalf("javac interface externa: %v %s", err, b)
	}
	jar := filepath.Join(root, "external.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("p/Act.class")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(lib, "p", "Act.class"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(b); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre, sam, cuerpo, externo, sitio string
		valido, jar                         bool
	}{
		{"allowed_exact", " throws java.io.IOException", " throws java.io.IOException", "", "new H(x -> read(x));", true, false},
		{"allowed_super", " throws Exception", " throws java.io.IOException", "", "new H(x -> read(x));", true, false},
		{"allowed_unused", " throws java.io.IOException", "", "", "new H(x -> read(x));", true, false},
		{"allowed_multiple", " throws java.io.IOException, java.sql.SQLException", " throws java.sql.SQLException", "", "new H(x -> read(x));", true, false},
		{"disallowed_none", "", " throws java.io.IOException", "", "new H(x -> read(x));", false, false},
		{"disallowed_narrow", " throws java.io.IOException", " throws Exception", "", "new H(x -> read(x));", false, false},
		{"outer_decl_does_not_leak", "", " throws java.io.IOException", " throws java.io.IOException", "new H(x -> read(x));", false, false},
		{"outer_catch_does_not_leak", "", " throws java.io.IOException", "", "try {new H(x -> read(x));} catch(Exception e) {}", false, false},
		{"allowed_unchecked", "", " throws RuntimeException", "", "new H(x -> read(x));", true, false},
		{"external_exact", "", " throws java.io.IOException", "", "new H(x -> read(x));", true, true},
		{"external_narrow", "", " throws Exception", "", "new H(x -> read(x));", false, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			prefijo, tipo := fmt.Sprintf("interface Act {void run(Object x)%s;}\n", c.sam), "Act"
			if c.jar {
				prefijo, tipo = "", "p.Act"
			}
			src := prefijo + fmt.Sprintf("class H {H(%s a) {}}\nclass S {void read(Object x)%s {} void f()%s {%s}}", tipo, c.cuerpo, c.externo, c.sitio)
			d := t.TempDir()
			p := filepath.Join(d, "S.java")
			if err := os.WriteFile(p, []byte(src), 0644); err != nil {
				t.Fatal(err)
			}
			jout, jerr := exec.Command(javac, "--release", "8", "-classpath", jar, "-d", d, p).CombinedOutput()
			if (jerr == nil) != c.valido {
				t.Fatalf("javac oráculo: %v %s", jerr, jout)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: src}}, []string{sdk, jar})
			if (err == nil) != c.valido {
				t.Fatalf("aceptación esperado=%v: %v", c.valido, err)
			}
			if err != nil {
				if len(out) != 0 {
					t.Fatal("clases tras rechazo")
				}
				if !strings.Contains(err.Error(), "excepción comprobada") {
					t.Fatalf("rechazo de otra causa: %v", err)
				}
				return
			}
			ref, err := os.ReadFile(filepath.Join(d, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			suya, err := readClassFull(ref)
			if err != nil {
				t.Fatal(err)
			}
			emitida := porInterno(out, "S")
			if emitida == nil {
				t.Fatal("falta S")
			}
			nuestra, err := readClassFull(emitida.datos)
			if err != nil {
				t.Fatal(err)
			}
			for _, cf := range []classFull{suya, nuestra} {
				m, ok := buscaMetodo(cf, "lambda$f$0")
				if !ok || m.Desc != "(Ljava/lang/Object;)V" || m.Access != accPrivate|accSynthetic || len(cf.BootstrapMethods) != 1 {
					t.Fatalf("lambda/Bootstrap inesperado: %+v", m)
				}
			}
			if a, b := formaInvocacionesExcepciones(t, suya), formaInvocacionesExcepciones(t, nuestra); !reflect.DeepEqual(a, b) {
				t.Fatalf("enlace/throws javac=%v apkc=%v", a, b)
			}
			// The nominal SAM declares its exception metadata even when the
			// body throws no checked exception; compare exact order as javac.
			a, _ := buscaMetodo(suya, "lambda$f$0")
			b, _ := buscaMetodo(nuestra, "lambda$f$0")
			if !reflect.DeepEqual(a.Thrown, b.Thrown) {
				t.Fatalf("Exceptions javac=%v apkc=%v", a.Thrown, b.Thrown)
			}
		})
	}
}
