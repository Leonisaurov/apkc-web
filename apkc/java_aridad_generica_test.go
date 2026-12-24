package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Minimal concrete generic class: its constructor exists for overload
// resolution; this test concerns what the compiler accepts, not runtime.
func jarAridadGenerica(t *testing.T) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "aridad.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for n, tipo := range map[string]struct {
		firma    string
		interfaz bool
	}{
		"p/Concrete":       {"<T:Ljava/lang/Object;>Ljava/lang/Object;", false},
		"p/Unknown":        {"", false},
		"p/Box":            {"<T:Ljava/lang/Object;>Ljava/lang/Object;", true},
		"p/Pair":           {"<A:Ljava/lang/Object;B:Ljava/lang/Object;>Ljava/lang/Object;", true},
		"java/lang/Object": {"", false},
		"java/lang/String": {"", false},
	} {
		p := nuevoPool()
		own := p.clase(n)
		super := 0
		if n != "java/lang/Object" {
			super = p.clase("java/lang/Object")
		}
		metodo := []byte{}
		numMetodos := uint16(0)
		acceso := uint16(accPublic | accSuper)
		if tipo.interfaz {
			acceso = accPublic | accInterface | accAbstract
		} else {
			numMetodos = 1
			metodo = append(u2be(accPublic), u2be(uint16(p.utf8("<init>")))...)
			metodo = append(metodo, u2be(uint16(p.utf8("()V")))...)
			code := []byte{0xb1}
			stack := uint16(0)
			if super != 0 {
				ref := p.metodo("java/lang/Object", "<init>", "()V")
				code = []byte{0x2a, 0xb7, byte(ref >> 8), byte(ref), 0xb1}
				stack = 1
			}
			body := append(u2be(stack), u2be(1)...)
			body = append(body, u4be(uint32(len(code)))...)
			body = append(body, code...)
			body = append(body, 0, 0, 0, 0)
			metodo = append(metodo, 0, 1)
			metodo = append(metodo, attrInfo(p, "Code", body)...)
		}
		attrs := []byte{0, 0}
		if tipo.firma != "" {
			attrs = append([]byte{0, 1}, attrInfo(p, "Signature", u2be(uint16(p.utf8(tipo.firma))))...)
		}
		out := []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 52}
		out = append(out, p.serializar()...)
		for _, v := range []uint16{acceso, uint16(own), uint16(super), 0, 0, numMetodos} {
			out = append(out, u2be(v)...)
		}
		out = append(out, metodo...)
		out = append(out, attrs...)
		w, err := z.Create(n + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(out); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return ruta
}

var casosAridadGenerica = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"field_good", "class S { p.Pair<String,Object> x; }", true},
	{"field_few", "class S { p.Pair<String> x; }", false},
	{"field_many", "class S { p.Box<String,Object> x; }", false},
	{"field_raw", "class S { p.Pair x; }", true},
	{"field_nested_good", "class S { p.Box<p.Pair<String,Object>> x; }", true},
	{"field_nested_bad", "class S { p.Box<p.Pair<String>> x; }", false},
	{"field_bound_good", "class S { p.Box<? extends p.Pair<String,Object>> x; }", true},
	{"field_bound_bad", "class S { p.Box<? extends p.Pair<String>> x; }", false},
	{"field_array_good", "class S { p.Pair<String,Object>[] x; }", true},
	{"field_array_bad", "class S { p.Pair<String>[] x; }", false},
	{"param_good", "class S { void f(p.Pair<String,Object> x) {} }", true},
	{"param_bad", "class S { void f(p.Pair<String> x) {} }", false},
	{"return_bad", "class S { p.Pair<String> f() {return null;} }", false},
	{"return_good", "class S { p.Pair<String,Object> f() {return null;} }", true},
	{"local_good", "class S { void f(){p.Pair<String,Object> x;} }", true},
	{"local_bad", "class S { void f(){p.Pair<String> x;} }", false},
	{"local_nested_bad", "class S { void f(){p.Box<? extends p.Pair<String>> x;} }", false},
	{"new_good", "class S { Object f(){return new p.Concrete<String>();} }", true},
	{"new_bad", "class S { Object f(){return new p.Concrete<String,Object>();} }", false},
	{"new_raw", "class S { Object f(){return new p.Concrete();} }", true},
	{"new_diamond", "class S { Object f(){return new p.Concrete<>();} }", true},
	{"new_nested_bad", "class S { Object f(){return new p.Concrete<p.Pair<String>>();} }", false},
	{"implements_good", "abstract class S implements p.Pair<String,Object> {}", true},
	{"implements_bad", "abstract class S implements p.Pair<String> {}", false},
}

func TestAridadGenericaSinSDK(t *testing.T) {
	rutas := []string{jarAridadGenerica(t)}
	for _, c := range casosAridadGenerica {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v err=%v", c.acepta, err)
			}
			if !c.acepta && (len(out) != 0 || !strings.Contains(err.Error(), "aridad genérica")) {
				t.Fatalf("rechazo no específico o emisión parcial: %v (%d clases)", err, len(out))
			}
		})
	}
	// No Signature in the dependency does not prove non-genericity.
	out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: "class S{p.Unknown<String,Object> x;}"}}, rutas)
	if err != nil || len(out) == 0 {
		t.Fatalf("metadata desconocida rechazada: %v", err)
	}
}

func TestAridadFormalClase(t *testing.T) {
	for _, tc := range []struct {
		firma string
		n     int
		ok    bool
	}{
		{"", 0, false},
		{"Ljava/lang/Object;", 0, false},
		{"<T:Ljava/lang/Object;", 0, false},
		{"<T:Ljava/lang/Object;>", 0, false},
		{"<T:Ljava/lang/Object;>L", 0, false},
		{"<T:Ljava/lang/Object;>Ljava/lang/Object;", 1, true},
		{"<T::Ljava/util/List<Ljava/lang/String;>;>Ljava/lang/Object;", 1, true},
		{"<K:Ljava/lang/Object;V:TK;>Ljava/lang/Object;", 2, true},
		{"<T:Ljava/lang/Object;:Ljava/io/Serializable;U:Ljava/util/List<TT;>;>Ljava/lang/Object;", 2, true},
	} {
		n, ok := aridadFormalClase(tc.firma)
		if n != tc.n || ok != tc.ok {
			t.Errorf("%q: (%d,%v), esperado (%d,%v)", tc.firma, n, ok, tc.n, tc.ok)
		}
	}
}
