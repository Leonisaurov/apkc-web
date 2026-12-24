//go:build !js

package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// All class metadata in this fixture is emitted by javac, not hand-crafted
// signatures. The MissingParent class is deliberately omitted from the JAR
// later to verify that incomplete hierarchy evidence does not reject a type.
func fixtureCotasClase(t *testing.T, javac string) (string, string) {
	t.Helper()
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{
		"Self":          "interface Self<T>{}",
		"A":             "class A implements Self<A>{}",
		"Wrong":         "class Wrong implements Self<A>{}",
		"Raw":           "class Raw implements Self{}",
		"Base":          "class Base{}",
		"Child":         "class Child extends Base implements Self<Child>{}",
		"Unrelated":     "final class Unrelated{}",
		"Bounded":       "class Bounded<T extends Self<T>>{}",
		"Simple":        "class Simple<T extends Base>{}",
		"Both":          "class Both<T extends Base & Self<T>>{}",
		"Dep":           "class Dep<A,B extends A>{}",
		"CBox":          "class CBox<T>{}",
		"Nested":        "class Nested<T extends CBox<Base>>{}",
		"NestedGood":    "class NestedGood extends CBox<Base>{}",
		"NestedWrong":   "class NestedWrong extends CBox<Child>{}",
		"MissingParent": "class MissingParent{}",
		"MissingChild":  "class MissingChild extends MissingParent{}",
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		ruta := filepath.Join(root, n+".java")
		if err := os.WriteFile(ruta, []byte("package p; public "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, ruta)
	}
	if b, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	jar := filepath.Join(root, "bounds.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for n := range fuentes {
		if n == "MissingParent" {
			continue
		}
		p := "p/" + n + ".class"
		b, err := os.ReadFile(filepath.Join(lib, p))
		if err != nil {
			t.Fatal(err)
		}
		w, err := z.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return lib, jar
}

func TestCotasClaseContraJavac17(t *testing.T) {
	javac := os.Getenv("JAVAC17")
	if javac == "" {
		javac = "javac"
	}
	v, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(v)), "javac 17.") {
		t.Fatalf("sin javac 17: exporta JAVAC17 (%v %s)", err, v)
	}
	lib, jar := fixtureCotasClase(t, javac)
	rutas := []string{jarAridadGenerica(t), jar}
	root := t.TempDir()
	casos := []struct {
		nombre, fuente string
		acepta         bool
	}{
		{"fbound_good", "class S { p.Bounded<p.A> f; }", true},
		{"fbound_wrong", "class S { p.Bounded<p.Wrong> f; }", false},
		{"simple_good", "class S { p.Simple<p.Child> f; }", true},
		{"simple_bad", "class S { p.Simple<p.Unrelated> f; }", false},
		{"both_good", "class S { p.Both<p.Child> f; }", true},
		{"both_bad", "class S { p.Both<p.Base> f; }", false},
		{"dependent_good", "class S { p.Dep<p.Base,p.Child> f; }", true},
		{"dependent_bad", "class S { p.Dep<p.Child,p.Base> f; }", false},
		{"nested_good", "class S { p.Nested<p.NestedGood> f; }", true},
		{"nested_wrong", "class S { p.Nested<p.NestedWrong> f; }", false},
		{"nested_argument_wrong", "class S { p.CBox<p.Simple<p.Unrelated>> f; }", false},
		{"raw_owner", "class S { p.Bounded f; }", true},
		{"wildcard_any", "class S { p.Bounded<?> f; }", true},
		{"wildcard_lower_valid", "class S { p.Simple<? super p.Child> f; }", true},
		{"wildcard_lower_invalid", "class S { p.Simple<? super p.Unrelated> f; }", false},
		{"return_bad", "class S { p.Simple<p.Unrelated> f(){return null;} }", false},
		{"param_bad", "class S { void f(p.Simple<p.Unrelated> x){} }", false},
		{"local_bad", "class S { void f(){p.Simple<p.Unrelated> x;} }", false},
		{"new_bad", "class S { Object f(){return new p.Simple<p.Unrelated>();} }", false},
		{"new_good", "class S { Object f(){return new p.Simple<p.Child>();} }", true},
		{"new_diamond", "class S { Object f(){return new p.Simple<>();} }", true},
		{"extends_bad", "class S extends p.Simple<p.Unrelated>{}", false},
		{"source_fbound_good", "class Local implements p.Self<Local>{} class S { p.Bounded<Local> f; }", true},
		{"source_fbound_wrong", "class Local implements p.Self<p.A>{} class S { p.Bounded<Local> f; }", false},
		{"source_raw_bound", "class Local implements p.Self{} class S { p.Bounded<Local> f; }", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ruta := filepath.Join(root, "S.java")
			if err := os.WriteFile(ruta, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, err := exec.Command(javac, "--release", "8", "-cp", lib, "-d", root, ruta).CombinedOutput()
			if (err == nil) != c.acepta {
				t.Fatalf("oráculo javac acepta=%v, err=%v %s", c.acepta, err, b)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("compilador acepta=%v err=%v", c.acepta, err)
			}
			if !c.acepta && (len(out) != 0 || !strings.Contains(err.Error(), "fuera de cota genérica")) {
				t.Fatalf("rechazo no específico / emisión parcial: %v (%d clases)", err, len(out))
			}
		})
	}
	// Complete javac rejected Raw above when it knew the actual raw edge.
	// Its JAR lacks a class Signature for Raw: our compiler has no evidence
	// that it is not merely a stripped generic stub. MissingParent is also
	// deliberately absent. Preserve the existing unknown cases.
	for _, fuente := range []string{
		"class S { p.Bounded<p.Raw> f; }",
		"class S { p.Simple<p.MissingChild> f; }",
	} {
		out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
		if err != nil || len(out) == 0 {
			t.Fatalf("rechazo sin metadata suficiente: %s: %v", fuente, err)
		}
	}
}
