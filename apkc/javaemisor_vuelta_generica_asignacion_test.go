package main

import (
	"bytes"
	"strings"
	"testing"
)

var casosRetornoGenerico = []struct {
	nombre, fuente string
	acepta         bool
	cast           bool
}{
	{"directo", `class S {static String f(p.Read<String> r){return r.get(0);}}`, true, true},
	{"incorrecto", `class S {static String f(p.Read<p.MyNum> r){return r.get(0);}}`, false, false},
	{"objeto", `class S {static Object f(p.Read<String> r){return r.get(0);}}`, true, false},
	{"superior", `class S {static p.Num f(p.Read<p.MyNum> r){return r.get(0);}}`, true, true},
	{"arreglo", `class S {static String[] f(p.Read<String[]> r){return r.get(0);}}`, true, true},
	{"arreglo_incorrecto", `class S {static String[] f(p.Read<p.MyNum[]> r){return r.get(0);}}`, false, false},
	{"herencia", `class S {static String f(p.Child<String> r){return r.get(0);}}`, true, true},
	{"herencia_incorrecta", `class S {static String f(p.Child<p.MyNum> r){return r.get(0);}}`, false, false},
	{"fijado", `class S {static String f(p.Fixed r){return r.get(0);}}`, true, true},
	{"anidado", `class S {static String f(p.Read<p.Read<String>> r){return r.get(0).get(0);}}`, true, true},
	{"anidado_incorrecto", `class S {static String f(p.Read<p.Read<p.MyNum>> r){return r.get(0).get(0);}}`, false, false},
	{"local", `class S {static String f(p.Read<String> r){p.Read<String> a=r;return a.get(0);}}`, true, true},
	{"local_incorrecto", `class S {static String f(p.Read<p.MyNum> r){p.Read<p.MyNum> a=r;return a.get(0);}}`, false, false},
	{"local_crudo", `class S {static String f(p.Read<String> r){p.Read a=r;return a.get(0);}}`, false, false},
	{"campo", `class S {p.Read<String> r;String f(){return r.get(0);}}`, true, true},
	{"campo_incorrecto", `class S {p.Read<p.MyNum> r;String f(){return r.get(0);}}`, false, false},
	{"cast_explicito", `class S {static String f(p.Read r){return (String)r.get(0);}}`, true, true},
	{"crudo", `class S {static String f(p.Read r){return r.get(0);}}`, false, false},
	{"generic_method_target", `class S {static p.MyNum f(){return p.Factory.make();}}`, true, true},
	{"generic_method_target_bad", `class S {static String f(){return p.Factory.make();}}`, false, false},
	{"generic_method_argument", `class S {static String f(){return p.Factory.id("x");}}`, true, true},
	{"generic_method_argument_bad", `class S {static String f(p.MyNum n){return p.Factory.id(n);}}`, false, false},
}

func TestRetornoGenericoAsignacionSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	for _, c := range casosRetornoGenerico {
		t.Run(c.nombre, func(t *testing.T) {
			out, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (e == nil) != c.acepta {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), e)
			}
			if e != nil {
				if len(out) != 0 {
					t.Fatal("clases emitidas tras rechazo")
				}
				return
			}
			cf, e := readClassFull(out[0].datos)
			if e != nil {
				t.Fatal(e)
			}
			for _, m := range cf.Methods {
				if m.Name == "f" {
					ins, e := walkJvmCode(m.Code)
					if e != nil {
						t.Fatal(e)
					}
					var ops []byte
					for _, i := range ins {
						ops = append(ops, i.op)
					}
					if bytes.Contains(ops, []byte{opCheckcast}) != c.cast {
						t.Fatalf("cast=%v, código %x", c.cast, m.Code)
					}
				}
			}
			if len(dexDeNuestrasClases(t, out)) == 0 {
				t.Fatal("DEX vacío")
			}
		})
	}
}

func TestRetornoGenericoSinCastFicticio(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	for _, s := range []string{
		`class S {static String f(p.Read<p.MyNum> r){return r.get(0);}}`,
		`class S {static String f(p.Child<p.MyNum> r){return r.get(0);}}`,
	} {
		_, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: s}}, rutas)
		if e == nil || !strings.Contains(e.Error(), "retorno de llamada") {
			t.Fatalf("diagnóstico: %v", e)
		}
	}
}
