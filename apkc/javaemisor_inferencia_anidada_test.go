package main

import "testing"

var casosInferenciaAnidada = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"directa", `public class S{static String f(p.Read<String> x){return p.Factory.nested(x);}}`, true},
	{"incompatible", `public class S{static p.Num f(p.Read<String> x){return p.Factory.nested(x);}}`, false},
	{"object_widen", `public class S{static Object f(p.Read<String> x){return p.Factory.nested(x);}}`, true},
	{"herencia", `public class S{static String f(p.Child<String> x){return p.Factory.nested(x);}}`, true},
	{"herencia_bad", `public class S{static String f(p.Child<p.Num> x){return p.Factory.nested(x);}}`, false},
	{"herencia_fija", `public class S{static String f(p.Fixed x){return p.Factory.nested(x);}}`, true},
	{"deep", `public class S{static String f(p.Box<p.Read<String>> x){return p.Factory.deep(x);}}`, true},
	{"deep_bad", `public class S{static String f(p.Box<p.Read<p.Num>> x){return p.Factory.deep(x);}}`, false},
	{"deep_invar_bad", `public class S{static String f(p.Box<p.Child<String>> x){return p.Factory.deep(x);}}`, false},
	{"raw", `public class S{static Object f(p.Read x){return p.Factory.nested(x);}}`, true},
	{"raw_bad", `public class S{static String f(p.Read x){return p.Factory.nested(x);}}`, false},
	{"same", `public class S{static String f(p.Read<String> x,p.Read<String> y){return p.Factory.same(x,y);}}`, true},
	{"same_conflict", `public class S{static Object f(p.Read<String> x,p.Read<p.Num> y){return p.Factory.same(x,y);}}`, false},
	{"mixed", `public class S{static p.Num f(p.Read<p.Num> x,p.MyNum y){return p.Factory.mix(x,y);}}`, true},
	{"mixed_conflict", `public class S{static Object f(p.Read<String> x,p.Num y){return p.Factory.mix(x,y);}}`, false},
	{"bounded", `public class S{static p.MyNum f(p.Read<p.MyNum> x){return p.Factory.bounded(x);}}`, true},
	{"bound_bad", `public class S{static p.Num f(p.Read<String> x){return p.Factory.bounded(x);}}`, false},
	{"generic_return", `public class S{static p.Box<String> f(p.Read<String> x){return p.Factory.boxed(x);}}`, true},
	{"generic_return_bad", `public class S{static p.Box<String> f(p.Read<p.Num> x){return p.Factory.boxed(x);}}`, false},
	{"ignored_conflict", `public class S{static void f(p.Read<String> x,p.Read<p.Num> y){p.Factory.used(x,y);}}`, false},
	{"ignored_good", `public class S{static void f(p.Read<String> x,p.Read<String> y){p.Factory.used(x,y);}}`, true},
	{"wild_extends", `public class S{static p.Num f(p.Read<p.MyNum> x){return p.Factory.ext(x);}}`, true},
	{"wild_extends_actual", `public class S{static p.Num f(p.Read<? extends p.MyNum> x){return p.Factory.ext(x);}}`, true},
	{"wild_extends_bad", `public class S{static p.MyNum f(p.Read<p.Num> x){return p.Factory.ext(x);}}`, false},
	{"two_formals", `public class S{static String f(p.Read<p.Num> x,p.Box<String> y){return p.Factory.multi(x,y);}}`, true},
	{"two_formals_bad", `public class S{static String f(p.Read<String> x,p.Box<p.Num> y){return p.Factory.multi(x,y);}}`, false},
	{"capture_extends", `public class S{static p.Num f(p.Read<? extends p.MyNum> x){return p.Factory.nested(x);}}`, true},
	{"capture_extends_bad", `public class S{static p.MyNum f(p.Read<? extends p.Num> x){return p.Factory.nested(x);}}`, false},
	{"capture_any", `public class S{static Object f(p.Read<?> x){return p.Factory.nested(x);}}`, true},
	{"capture_super", `public class S{static Object f(p.Read<? super p.Num> x){return p.Factory.nested(x);}}`, true},
	{"capture_conflict", `public class S{static Object f(p.Read<? extends p.Num> x,p.Read<p.Num> y){return p.Factory.same(x,y);}}`, false},
	{"capture_double", `public class S{static Object f(p.Read<?> x,p.Read<?> y){return p.Factory.same(x,y);}}`, false},
	{"capture_generic_return", `public class S{static p.Box<? extends p.Num> f(p.Read<? extends p.Num> x){return p.Factory.boxed(x);}}`, true},
	{"capture_generic_bad", `public class S{static p.Box<p.Num> f(p.Read<? extends p.Num> x){return p.Factory.boxed(x);}}`, false},
	{"raw_conflict", `public class S{static void f(p.Pair<String,p.Num> a,p.Read raw){p.Factory.pairAndRaw(a,raw);}}`, false},
	{"raw_same", `public class S{static void f(p.Pair<String,String> a,p.Read raw){p.Factory.pairAndRaw(a,raw);}}`, true},
	{"dependent_bound", `public class S{static p.MyNum f(p.Read<p.Num> x,p.Box<p.MyNum> y){return p.Factory.dependent(x,y);}}`, true},
	{"dependent_bound_bad", `public class S{static Object f(p.Read<String> x,p.Box<p.Num> y){return p.Factory.dependent(x,y);}}`, false},
}

func TestInferenciaAnidadaSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	for _, c := range casosInferenciaAnidada {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v err=%v", c.acepta, err)
			}
			if err != nil && len(out) > 0 {
				t.Fatal("clases emitidas tras rechazo")
			}
			if err == nil {
				if len(out) != 1 {
					t.Fatalf("clases=%d", len(out))
				}
				if _, err = readClassFull(out[0].datos); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
