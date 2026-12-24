//go:build !js

package main

import (
	"archive/zip"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// Classes generated independently by javac, including public visibility
// bridges from an inaccessible superclass and generic/covariant dispatch.
var fixturesPuentesResolucion = map[string]string{
	"Mapper":        `public interface Mapper<T>{int map(T value);}`,
	"Box":           `public class Box implements Mapper<Box>{public int map(Box value){return 1;}public int map(int value){return 2;}}`,
	"Child":         `public class Child extends Box{}`,
	"Parent":        `public class Parent<T>{public T value(){return null;}public int take(T x){return 1;}}`,
	"Derived":       `public class Derived extends Parent<String>{public String value(){return "";}public int take(String x){return 2;}}`,
	"CovariantBase": `public class CovariantBase{public Object get(){return null;}}`,
	"Covariant":     `public class Covariant extends CovariantBase{public String get(){return "";}}`,
	"GenericIface":  `public interface GenericIface<T>{T apply(T x);}`,
	"SpecialIface":  `public interface SpecialIface extends GenericIface<String>{String apply(String x);}`,
	"Hidden":        `class Hidden{public Object touch(Object x){return x;}}`,
	"Visible":       `public class Visible extends Hidden{public String touch(String x){return x;}}`,
	"Ordinary":      `public class Ordinary{public int map(Object x){return 1;}public int map(int x){return 2;}}`,
}

var casosPuentesResolucion = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"typed_good", `class S {static int call(b.Box b,b.Box x){return b.map(x);}}`, true},
	{"ordinary_good", `class S {static int call(b.Box b){return b.map(1);}}`, true},
	{"wrong_bad", `class S {static int call(b.Box b){return b.map("bad");}}`, false},
	{"inherited_good", `class S {static int call(b.Child b,b.Box x){return b.map(x);}}`, true},
	{"inherited_wrong", `class S {static int call(b.Child b){return b.map("bad");}}`, false},
	{"source_child_good", `class S extends b.Box {int call(b.Box x){return map(x);}}`, true},
	{"source_child_bad", `class S extends b.Box {int call(){return map("bad");}}`, false},
	{"raw_interface", `class S {static int call(b.Mapper b){return b.map("raw");}}`, true},
	{"typed_interface", `class S {static int call(b.Mapper<b.Box> b,b.Box x){return b.map(x);}}`, true},
	{"typed_interface_bad", `class S {static int call(b.Mapper<b.Box> b){return b.map("bad");}}`, false},
	{"class_bridge_good", `class S {static int call(b.Derived b){return b.take("good");}}`, true},
	{"class_bridge_bad", `class S {static int call(b.Derived b){return b.take(new Object());}}`, false},
	{"raw_parent", `class S {static int call(b.Parent b){return b.take(new Object());}}`, true},
	{"typed_parent", `class S {static int call(b.Parent<String> b){return b.take("good");}}`, true},
	{"typed_parent_bad", `class S {static int call(b.Parent<String> b){return b.take(new Object());}}`, false},
	{"covariant_good", `class S {static String call(b.Covariant b){return b.get();}}`, true},
	{"covariant_parent", `class S {static Object call(b.CovariantBase b){return b.get();}}`, true},
	{"covariant_generic", `class S {static String call(b.Derived b){return b.value();}}`, true},
	{"interface_bridge_good", `class S {static String call(b.SpecialIface b){return b.apply("good");}}`, true},
	{"interface_bridge_bad", `class S {static Object call(b.SpecialIface b){return b.apply(new Object());}}`, false},
	{"source_interface_good", `abstract class S implements b.SpecialIface {String call(){return apply("good");}}`, true},
	{"source_interface_bad", `abstract class S implements b.SpecialIface {Object call(){return apply(new Object());}}`, false},
	{"visibility_bridge_inherited", `class S {static Object call(b.Visible b){return b.touch(new Object());}}`, true},
	{"visibility_bridge_narrow", `class S {static String call(b.Visible b){return b.touch("good");}}`, true},
	{"ordinary_object", `class S {static int call(b.Ordinary b){return b.map("normal overload");}}`, true},
	{"ordinary_int", `class S {static int call(b.Ordinary b){return b.map(1);}}`, true},
}

func fixturePuentesResolucion(t *testing.T, javac string) (string, string) {
	t.Helper()
	d := t.TempDir()
	lib := filepath.Join(d, "lib")
	if e := os.MkdirAll(lib, 0755); e != nil {
		t.Fatal(e)
	}
	args := []string{"--release", "8", "-g:lines,source", "-d", lib}
	for n, s := range fixturesPuentesResolucion {
		p := filepath.Join(d, n+".java")
		if e := os.WriteFile(p, []byte("package b; "+s), 0644); e != nil {
			t.Fatal(e)
		}
		args = append(args, p)
	}
	if b, e := exec.Command(javac, args...).CombinedOutput(); e != nil {
		t.Fatalf("fixture javac: %v %s", e, b)
	}
	jar := filepath.Join(d, "bridge.jar")
	f, e := os.Create(jar)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	// Check both source declarations and the actual inherited/visibility bridge
	// bytes remain in classFull. The source candidate filter must never mutate it.
	esperados := map[string]map[string]bool{
		"Box":          {"map(Ljava/lang/Object;)I": true},
		"Derived":      {"take(Ljava/lang/Object;)I": true, "value()Ljava/lang/Object;": true},
		"Covariant":    {"get()Ljava/lang/Object;": true},
		"SpecialIface": {"apply(Ljava/lang/Object;)Ljava/lang/Object;": true},
		"Visible":      {"touch(Ljava/lang/Object;)Ljava/lang/Object;": true},
	}
	for n := range fixturesPuentesResolucion {
		ruta := "b/" + n + ".class"
		b, e := os.ReadFile(filepath.Join(lib, ruta))
		if e != nil {
			t.Fatal(e)
		}
		cf, e := readClassFull(b)
		if e != nil {
			t.Fatal(e)
		}
		bridges := map[string]bool{}
		for _, m := range cf.Methods {
			if m.Access&(accBridge|accSynthetic) == accBridge|accSynthetic {
				bridges[m.Name+m.Desc] = true
			}
		}
		if len(bridges) != len(esperados[n]) {
			t.Fatalf("fixture %s: puentes %v requiere %v", n, bridges, esperados[n])
		}
		for k := range bridges {
			if !esperados[n][k] {
				t.Fatalf("fixture %s: puente %s inesperado", n, k)
			}
		}
		w, e := z.Create(ruta)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	if e := f.Close(); e != nil {
		t.Fatal(e)
	}
	return lib, jar
}

// Symbolic invocation operands, opcode and Methodref owner are the source
// compilation contract. In particular raw receiver calls still use Object
// and JVM virtual dispatch; no generated bridge is deleted from the JAR.
func llamadasPuentesResolucion(t *testing.T, cf classFull) []string {
	t.Helper()
	m, ok := buscaMetodo(cf, "call")
	if !ok {
		t.Fatal("sin metodo call")
	}
	ins, e := walkJvmCode(m.Code)
	if e != nil {
		t.Fatal(e)
	}
	p := poolIndex{cf.p}
	var r []string
	for _, i := range ins {
		switch i.op {
		case 0xb6, 0xb7, 0xb8, 0xb9:
			owner, n, d, iface := p.refOf(int(binary.BigEndian.Uint16(i.ops)))
			r = append(r, fmt.Sprintf("%02x:%s.%s%s:%v", i.op, owner, n, d, iface))
		}
	}
	return r
}

func TestResolucionPuentesSinteticosContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	lib, jar := fixturePuentesResolucion(t, javac)
	cp := []string{jarAridadGenerica(t), jar}
	for _, c := range casosPuentesResolucion {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			src := filepath.Join(d, "S.java")
			if e := os.WriteFile(src, []byte(c.fuente), 0644); e != nil {
				t.Fatal(e)
			}
			if b, e := exec.Command(javac, "--release", "8", "-g:lines,source", "-cp", lib, "-d", d, src).CombinedOutput(); (e == nil) != c.acepta {
				t.Fatalf("oráculo javac esperado %v: %v %s", c.acepta, e, b)
			}
			ours, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, cp)
			if (e == nil) != c.acepta {
				t.Fatalf("APKC acepta esperado %v: %v", c.acepta, e)
			}
			if !c.acepta {
				if len(ours) != 0 {
					t.Fatalf("emisión parcial inválida: %d", len(ours))
				}
				return
			}
			if len(ours) != 1 {
				t.Fatalf("clases %d", len(ours))
			}
			b, e := os.ReadFile(filepath.Join(d, "S.class"))
			if e != nil {
				t.Fatal(e)
			}
			ref, e := readClassFull(b)
			if e != nil {
				t.Fatal(e)
			}
			g, e := readClassFull(ours[0].datos)
			if e != nil {
				t.Fatal(e)
			}
			a, w := llamadasPuentesResolucion(t, ref), llamadasPuentesResolucion(t, g)
			if !reflect.DeepEqual(a, w) {
				t.Fatalf("invocaciones Javac=%v APKC=%v", a, w)
			}
		})
	}
}

// The Android 34 jar actually exposes java/lang/Enum.compareTo(Object) as
// bridge+synthetic. The test uses compiler resolution over the real SDK, not
// a hand-authored Enum stub. A Comparable-typed or raw Comparable receiver
// still uses the ordinary erased interface descriptor.
func TestResolucionPuentesEnumContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	jar := jarDelSDKExigido(t)
	casos := []struct {
		nombre, fuente string
		acepta         bool
	}{
		{"enum_wrong", `import java.util.stream.Collector.Characteristics; class S {static int call(Characteristics a){return a.compareTo("not-an-enum");}}`, false},
		{"enum_typed", `import java.util.stream.Collector.Characteristics; class S {static int call(Characteristics a,Characteristics b){return a.compareTo(b);}}`, true},
		{"enum_null", `import java.util.stream.Collector.Characteristics; class S {static int call(Characteristics a){return a.compareTo(null);}}`, true},
		{"enum_raw_comparable", `class S {static int call(Comparable a){return a.compareTo("raw");}}`, true},
		{"enum_typed_comparable", `import java.util.stream.Collector.Characteristics; class S {static int call(Comparable<Characteristics> a,Characteristics b){return a.compareTo(b);}}`, true},
		{"enum_typed_comparable_wrong", `import java.util.stream.Collector.Characteristics; class S {static int call(Comparable<Characteristics> a){return a.compareTo("wrong");}}`, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			src := filepath.Join(d, "S.java")
			if e := os.WriteFile(src, []byte(c.fuente), 0644); e != nil {
				t.Fatal(e)
			}
			if b, e := exec.Command(javac, "--release", "8", "-g:lines,source", "-cp", jar, "-d", d, src).CombinedOutput(); (e == nil) != c.acepta {
				t.Fatalf("oráculo Javac esperado %v: %v %s", c.acepta, e, b)
			}
			ours, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, []string{jar})
			if (e == nil) != c.acepta {
				t.Fatalf("APKC acepta esperado %v: %v", c.acepta, e)
			}
			if !c.acepta {
				if len(ours) != 0 {
					t.Fatalf("emisión parcial inválida: %d", len(ours))
				}
				return
			}
			if len(ours) != 1 {
				t.Fatalf("clases %d", len(ours))
			}
			b, e := os.ReadFile(filepath.Join(d, "S.class"))
			if e != nil {
				t.Fatal(e)
			}
			ref, e := readClassFull(b)
			if e != nil {
				t.Fatal(e)
			}
			g, e := readClassFull(ours[0].datos)
			if e != nil {
				t.Fatal(e)
			}
			a, w := llamadasPuentesResolucion(t, ref), llamadasPuentesResolucion(t, g)
			if !reflect.DeepEqual(a, w) {
				t.Fatalf("invocaciones Javac=%v APKC=%v", a, w)
			}
		})
	}
}
