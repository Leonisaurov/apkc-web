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

// Compare accepted source and emitted array components with javac. The
// fixture is compiled to an independent jar; no class under test executes.
func TestVarargsDestinoDeParametroFijo(t *testing.T) {
	j := javac17Exigido(t)
	dir := t.TempDir()
	paths := []string{"--release", "8", "-d", dir}
	fixtures := map[string]string{
		"Box":     "public interface Box<T>{}",
		"Factory": "public class Factory { @SafeVarargs public static <T> Box<T> pack(T... x){return null;} }",
		"Outer":   "public class Outer<T> { public class Inner { public void text(Box<String> b){} } }",
		"Sink":    "public class Sink { public static void object(Box<Object> x){} public static void text(Box<String> x){} public void instance(Box<Object> x){} public static void rawWithSignature(Object x,Box<String> marker){} }",
	}
	for n, s := range fixtures {
		p := filepath.Join(dir, n+".java")
		if err := os.WriteFile(p, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	if out, err := exec.Command(j, paths...).CombinedOutput(); err != nil {
		t.Fatalf("fixture javac: %v %s", err, out)
	}
	jar := filepath.Join(dir, "fixture.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	classes, err := filepath.Glob(filepath.Join(dir, "p", "*.class"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range classes {
		name := "p/" + filepath.Base(path)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		w, err := z.Create(name)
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

	cases := []struct {
		name, source string
		ok           bool
	}{
		{"source_static", "static void sink(p.Box<Object> b){} void f(){sink(p.Factory.pack(\"a\"));}", true},
		{"source_qualified", "static void sink(p.Box<Object> b){} void f(){S.sink(p.Factory.pack(\"a\"));}", true},
		{"source_instance", "void sink(p.Box<Object> b){} void f(){this.sink(p.Factory.pack(\"a\"));}", true},
		{"jar_static", "void f(){p.Sink.object(p.Factory.pack(\"a\"));}", true},
		{"jar_instance", "void f(p.Sink s){s.instance(p.Factory.pack(\"a\"));}", true},
		{"empty", "void f(){p.Sink.text(p.Factory.pack());}", true},
		{"raw_return", "Object f(){return p.Factory.pack(\"a\");}", true},
		{"raw_local", "void f(){Object x=p.Factory.pack(\"a\");}", true},
		{"raw_fixed_source", "void sink(Object o){} void f(){sink(p.Factory.pack(\"a\"));}", true},
		{"raw_fixed_signature", "void f(){p.Sink.rawWithSignature(p.Factory.pack(\"a\"),null);}", true},
		{"mixed", "void f(Object x){p.Sink.object(p.Factory.pack(\"a\",x));}", true},
		{"raw_nested_owner", "void f(p.Outer.Inner inner){inner.text(p.Factory.pack());}", true},
		{"invalid", "void f(Object x){p.Sink.text(p.Factory.pack(x));}", false},
	}
	alloc := func(c classFull) string {
		var a []string
		for _, m := range c.Methods {
			if m.Name != "f" {
				continue
			}
			for _, op := range strings.Split(formaDeMetodo(t, c, m), " | ") {
				if i := strings.IndexByte(op, ' '); i >= 0 {
					ins := op[i+1:]
					if strings.HasPrefix(ins, "anewarray ") || strings.HasPrefix(ins, "newarray ") {
						a = append(a, ins)
					}
				}
			}
		}
		return strings.Join(a, " | ")
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := filepath.Join(dir, c.name)
			if err := os.Mkdir(d, 0755); err != nil {
				t.Fatal(err)
			}
			src := "public class S { " + c.source + " }"
			p := filepath.Join(d, "S.java")
			if err := os.WriteFile(p, []byte(src), 0644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(j, "--release", "8", "-cp", dir, "-d", d, p).CombinedOutput()
			if (err == nil) != c.ok {
				t.Fatalf("javac esperado=%v: %v %s", c.ok, err, out)
			}
			ours, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: src}}, []string{jarConstantesAlias(t), jar})
			if (err == nil) != c.ok || (!c.ok && len(ours) > 0) {
				t.Fatalf("APKC esperado=%v: %v clases=%d", c.ok, err, len(ours))
			}
			if !c.ok {
				return
			}
			b, err := os.ReadFile(filepath.Join(d, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			jcf, err := readClassFull(b)
			if err != nil {
				t.Fatal(err)
			}
			cf, err := readClassFull(ours[0].datos)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := alloc(cf), alloc(jcf); got != want {
				t.Fatalf("reificación varargs APKC %q javac %q", got, want)
			}
		})
	}
}
