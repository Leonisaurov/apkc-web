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

func TestCapturasCotaClaseContraJavac17(t *testing.T) {
	javac := os.Getenv("JAVAC17")
	if javac == "" {
		javac = "javac"
	}
	v, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(v)), "javac 17.") {
		t.Fatalf("sin javac 17: exporta JAVAC17 (%v %s)", err, v)
	}
	lib, _ := fixtureCotasClase(t, javac)
	root := t.TempDir()
	extras := map[string]string{
		"Open":      "class Open{}",
		"FinalOpen": "final class FinalOpen{}",
		"Marker":    "interface Marker{}",
		"SubA":      "class SubA extends A{}",
		"RefSelf":   "interface RefSelf extends Self<A>{}",
		"Weird":     "class Weird<T> implements Self<T>{}",
		"Recursive": "class Recursive<T extends CBox<T>>{}",
		"BoxA":      "class BoxA extends CBox<BoxA>{}",
		"SubBoxA":   "class SubBoxA extends BoxA{}",
	}
	args := []string{"--release", "8", "-cp", lib, "-d", lib}
	for n, s := range extras {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte("package p; public "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac extras: %v %s", err, b)
	}
	jar := filepath.Join(root, "captures.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	files, err := filepath.Glob(filepath.Join(lib, "p", "*.class"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range files {
		if filepath.Base(p) == "MissingParent.class" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		w, err := z.Create("p/" + filepath.Base(p))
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
	rutas := []string{jarAridadGenerica(t), jar}
	casos := []struct {
		nombre, tipo string
		acepta       bool
	}{
		{"upper_fbound_good", "Bounded<? extends A>", true},
		{"upper_fbound_wrong", "Bounded<? extends Wrong>", false},
		{"upper_fbound_sub_a", "Bounded<? extends SubA>", false},
		{"upper_fbound_open", "Bounded<? extends Open>", true},
		{"upper_fbound_final_open", "Bounded<? extends FinalOpen>", false},
		{"upper_fbound_marker", "Bounded<? extends Marker>", true},
		{"upper_fbound_interface_ref", "Bounded<? extends RefSelf>", false},
		{"upper_fbound_self", "Bounded<? extends Self<A>>", true},
		{"upper_fbound_raw", "Bounded<? extends Raw>", true},
		{"upper_fbound_generic_weird", "Bounded<? extends Weird<A>>", false},
		{"lower_fbound_good", "Bounded<? super A>", true},
		{"lower_fbound_sub_a", "Bounded<? super SubA>", true},
		{"lower_fbound_wrong", "Bounded<? super Wrong>", false},
		{"lower_fbound_open", "Bounded<? super Open>", false},
		{"upper_nominal_good", "Simple<? extends Child>", true},
		{"upper_nominal_super", "Simple<? extends Object>", true},
		{"upper_nominal_open", "Simple<? extends Open>", false},
		{"upper_nominal_final", "Simple<? extends Unrelated>", false},
		{"upper_nominal_marker", "Simple<? extends Marker>", true},
		{"upper_nominal_array", "Simple<? extends int[]>", false},
		{"dep_unknown", "Dep<?,Child>", false},
		{"dep_both_unknown", "Dep<?,?>", true},
		{"dep_upper", "Dep<? extends Base,Child>", false},
		{"dep_lower", "Dep<? super Base,Child>", true},
		{"dep_lower_child", "Dep<? super Child,Base>", false},
		{"dep_both_upper", "Dep<? extends Base,? extends Child>", false},
		{"dep_upper_same", "Dep<? extends Base,? extends Base>", true},
		{"dep_upper_marker", "Dep<? extends Base,? extends Marker>", true},
		{"dep_upper_interface_class", "Dep<? extends Marker,? extends Open>", false},
		{"dep_lower_upper_good", "Dep<? super Base,? extends Child>", true},
		{"dep_lower_upper_bad", "Dep<? super Base,? extends Unrelated>", false},
		{"dep_unknown_upper_obj", "Dep<?,? extends Object>", true},
		{"dep_unknown_lower", "Dep<?,? super Child>", false},
		{"dep_second_upper_super", "Dep<Child,? extends Base>", true},
		{"upper_nested_good", "Nested<? extends NestedGood>", true},
		{"upper_nested_wrong", "Nested<? extends NestedWrong>", false},
		{"upper_nested_box_bad", "Nested<? extends CBox<Child>>", false},
		{"upper_nested_open", "Nested<? extends CBox<?>>", true},
		{"recur_upper_good", "Recursive<? extends BoxA>", true},
		{"recur_upper_bad", "Recursive<? extends SubBoxA>", false},
		{"recur_lower_sub", "Recursive<? super SubBoxA>", true},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			fuente := "import p.*; class S { " + caso.tipo + " f; }"
			p := filepath.Join(root, "S.java")
			if err := os.WriteFile(p, []byte(fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, err := exec.Command(javac, "--release", "8", "-cp", lib, "-d", root, p).CombinedOutput()
			if (err == nil) != caso.acepta {
				t.Fatalf("oráculo javac acepta=%v err=%v %s", caso.acepta, err, b)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
			if (err == nil) != caso.acepta {
				t.Fatalf("compilador acepta=%v err=%v", caso.acepta, err)
			}
			if !caso.acepta && (len(out) != 0 || !strings.Contains(err.Error(), "fuera de cota genérica")) {
				t.Fatalf("rechazo no específico / emisión parcial: %v (%d clases)", err, len(out))
			}
		})
	}
	for _, tipo := range []string{
		"Bounded<? super Raw>",              // stripped/raw third-party Signature is unknown
		"Simple<? extends MissingChild>",    // incomplete parent hierarchy
		"Dep<? extends MissingChild,Child>", // unknown destination hierarchy
	} {
		fuente := "import p.*; class S { " + tipo + " f; }"
		out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, rutas)
		if err != nil || len(out) == 0 {
			t.Fatalf("rechazo sin metadata suficiente: %s: %v", fuente, err)
		}
	}
}
