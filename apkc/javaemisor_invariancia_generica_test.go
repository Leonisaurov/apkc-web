package main

import "testing"

var casosInvariancia = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"local", `class S{void f(p.Read<String> x){p.Read<String> y=x;}}`, true},
	{"local_bad", `class S{void f(p.Read<p.Num> x){p.Read<String> y=x;}}`, false},
	{"raw_to_typed", `class S{void f(p.Read x){p.Read<String> y=x;}}`, true},
	{"typed_to_raw", `class S{void f(p.Read<String> x){p.Read y=x;}}`, true},
	{"invar_subtype", `class S{void f(p.Read<p.MyNum> x){p.Read<p.Num> y=x;}}`, false},
	{"extends", `class S{void f(p.Read<p.MyNum> x){p.Read<? extends p.Num> y=x;}}`, true},
	{"extends_bad", `class S{void f(p.Read<p.Num> x){p.Read<? extends p.MyNum> y=x;}}`, false},
	{"super", `class S{void f(p.Read<p.Num> x){p.Read<? super p.MyNum> y=x;}}`, true},
	{"super_bad", `class S{void f(p.Read<p.MyNum> x){p.Read<? super p.Num> y=x;}}`, false},
	{"wildcard_any", `class S{void f(p.Read<? extends p.Num> x){p.Read<?> y=x;}}`, true},
	{"wildcard_to_exact", `class S{void f(p.Read<? extends p.Num> x){p.Read<p.Num> y=x;}}`, false},
	{"wildcard_to_wider", `class S{void f(p.Read<? extends p.MyNum> x){p.Read<? extends p.Num> y=x;}}`, true},
	{"wildcard_super", `class S{void f(p.Read<? super p.Num> x){p.Read<? super p.MyNum> y=x;}}`, true},
	{"wildcard_super_bad", `class S{void f(p.Read<? super p.MyNum> x){p.Read<? super p.Num> y=x;}}`, false},
	{"inherit", `class S{void f(p.Child<String> x){p.Read<String> y=x;}}`, true},
	{"inherit_bad", `class S{void f(p.Child<p.Num> x){p.Read<String> y=x;}}`, false},
	{"fixed_bad", `class S{void f(p.Fixed x){p.Read<p.Num> y=x;}}`, false},
	{"wildcard_inherit", `class S{void f(p.Child<? extends p.MyNum> x){p.Read<? extends p.Num> y=x;}}`, true},
	{"nested_bad", `class S{void f(p.Read<p.Read<p.MyNum>> x){p.Read<p.Read<p.Num>> y=x;}}`, false},
	{"nested_wildcard", `class S{void f(p.Read<p.Read<p.MyNum>> x){p.Read<? extends p.Read<? extends p.Num>> y=x;}}`, true},
	{"return_bad", `class S{p.Read<String> f(p.Read<p.Num> x){return x;}}`, false},
	{"return_call_bad", `class S{p.Read<String> f(p.Read<p.Read<p.Num>> x){return x.get(0);}}`, false},
	{"return_call_good", `class S{p.Read<String> f(p.Read<p.Read<String>> x){return x.get(0);}}`, true},
	{"assign_bad", `class S{void f(p.Read<p.Num> x, p.Read<String> y){y=x;}}`, false},
	{"field_bad", `class S{p.Read<String> y;void f(p.Read<p.Num> x){this.y=x;}}`, false},
	{"call_param_good", `class S{void f(p.N<String> n,p.Box<String> v){n.f(v);}}`, true},
	{"call_param_bad", `class S{void f(p.N<String> n,p.Box<p.Num> v){n.f(v);}}`, false},
	{"call_scalar_good", `class S{void f(p.Sink<p.Num> n,p.MyNum v){n.take(v);}}`, true},
	{"call_scalar_bad", `class S{void f(p.Sink<String> n,p.Num v){n.take(v);}}`, false},
	{"call_scalar_capture", `class S{void f(p.Sink<? extends p.Num> n,p.MyNum v){n.take(v);}}`, false},
	{"call_scalar_null", `class S{void f(p.Sink<? extends p.Num> n){n.take(null);}}`, true},
	{"call_scalar_super", `class S{void f(p.Sink<? super p.Num> n,p.MyNum v){n.take(v);}}`, true},
	{"call_scalar_super_bad", `class S{void f(p.Sink<? super p.MyNum> n,p.Num v){n.take(v);}}`, false},
	{"inherited_method_bad", `class S{int f(p.J<String> n,p.Num v){return n.f(v);}}`, false},
	{"static_param_bad", `class S{static void take(p.Read<String> n){} void f(p.Read<p.Num> n){take(n);}}`, false},
	{"instance_param_bad", `class S{void take(p.Read<String> n){} void f(S s,p.Read<p.Num> n){s.take(n);}}`, false},
	{"nested_call_argument_bad", `class S{void take(String n){} void f(S s,p.Read<p.Num> x){s.take(x.get(0));}}`, false},
	{"nested_call_argument_good", `class S{void take(String n){} void f(S s,p.Read<String> x){s.take(x.get(0));}}`, true},
	{"nested_generic_arg_bad", `class S { void take(p.Read<String> n) {} void f(p.Read<p.Read<p.Num>> x){take(x.get(0));} }`, false},
	{"nested_generic_arg_good", `class S { void take(p.Read<String> n) {} void f(p.Read<p.Read<String>> x){take(x.get(0));} }`, true},
	{"static_return_arg_bad", `class S { static p.Read<p.Num> get(){return null;} void take(p.Read<String> n){} void f(){take(S.get());} }`, false},
	{"implicit_return_arg_bad", `class S { p.Read<p.Num> get(){return null;} void take(p.Read<String> n){} void f(){take(get());} }`, false},
	{"null", `class S{p.Read<String> y=null;void f(){p.Read<String> z=null;}}`, true},
}

func TestInvarianciaGenericaSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}
	for _, c := range casosInvariancia {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v err=%v", c.acepta, err)
			}
			if err != nil && len(out) > 0 {
				t.Fatal("clases emitidas al rechazar")
			}
		})
	}
}
