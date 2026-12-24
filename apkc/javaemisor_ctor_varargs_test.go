package main

import (
	"strings"
	"testing"
)

type casoCtorVarargs struct {
	nombre, fuente, clase, metodo, desc string
	acepta                              bool
	empaqueta                           bool
}

var casosCtorVarargs = []casoCtorVarargs{
	{"vacio", `class A { A(int... x){} } class S { A f(){return new A();} }`, "S", "f", "([I)V", true, true},
	{"varios", `class A { A(int... x){} } class S { A f(){return new A(1,2,3);} }`, "S", "f", "([I)V", true, true},
	{"arreglo", `class A { A(int... x){} } class S { A f(int[] x){return new A(x);} }`, "S", "f", "([I)V", true, false},
	{"null_arreglo", `class A { A(String... x){} } class S { A f(){return new A(null);} }`, "S", "f", "([Ljava/lang/String;)V", true, false},
	{"refs", `class A { A(int n,String... x){} } class S { A f(){return new A(1,"a","b");} }`, "S", "f", "(I[Ljava/lang/String;)V", true, true},
	{"ancho", `class A { A(long... x){} } class S { A f(){return new A(1,2);} }`, "S", "f", "([J)V", true, true},
	{"preferir_fijo", `class A { A(long x){} A(int... x){} } class S { A f(){return new A(1);} }`, "S", "f", "(J)V", true, false},
	{"preferir_especifico", `class A { A(Object... x){} A(String... x){} } class S { A f(){return new A("a");} }`, "S", "f", "([Ljava/lang/String;)V", true, true},
	{"primitivo_especifico", `class A { A(long... x){} A(int... x){} } class S { A f(){return new A(1,2);} }`, "S", "f", "([I)V", true, true},
	{"vacio_primitivo_especifico", `class A { A(long... x){} A(int... x){} } class S { A f(){return new A();} }`, "S", "f", "([I)V", true, true},
	{"prefijo_distinto", `class A { A(Object x,Object... v){} A(String... v){} } class S { A f(){return new A("a");} }`, "S", "f", "([Ljava/lang/String;)V", true, true},
	{"prefijo_ambiguo", `class A { A(String x,String... v){} A(String... v){} } class S { A f(){return new A("a");} }`, "", "", "", false, false},
	{"privado_fijo", `class A {private A(String x){} public A(Object... x){} } class S { A f(){return new A("a");} }`, "S", "f", "([Ljava/lang/Object;)V", true, true},
	{"privado_super", `class A {private A(String x){} public A(Object... x){} } class S extends A { S(){super("a");} }`, "S", "<init>", "([Ljava/lang/Object;)V", true, true},
	{"super_vacio", `class A {A(int... x){}} class S extends A {}`, "S", "<init>", "([I)V", true, true},
	{"super_implicito_escrito", `class A {A(String... x){}} class S extends A {S(){}}`, "S", "<init>", "([Ljava/lang/String;)V", true, true},
	{"super_varios", `class A {A(int... x){}} class S extends A {S(){super(1,2);}}`, "S", "<init>", "([I)V", true, true},
	{"this_varios", `class S {S(){this(1,2);} S(int... x){}}`, "S", "<init>", "([I)V", true, true},
	{"tipo_incompatible", `class A {A(String x){}} class S {A f(){return new A(1);}}`, "", "", "", false, false},
	{"boolean_incompatible", `class A {A(long... x){}} class S {A f(){return new A(true);}}`, "", "", "", false, false},
	{"estrechar_incompatible", `class A {A(byte x){}} class S {A f(){return new A(1);}}`, "", "", "", false, false},
	{"arreglo_incompatible", `class A {A(float... x){}} class S {A f(double[] x){return new A(x);}}`, "", "", "", false, false},
	{"faltante_fijo", `class A {A(int x,String... v){}} class S {A f(){return new A();}}`, "", "", "", false, false},
	{"ambigua", `class A {A(String... x){} A(Integer... x){}} class S {A f(){return new A();}}`, "", "", "", false, false},
	{"super_privado", `class A {private A(String... x){}} class S extends A {}`, "", "", "", false, false},
	{"super_tipo_incompatible", `class A {A(String x){}} class S extends A {S(){super(1);}}`, "", "", "", false, false},
}

func TestConstructoresVarargsYAcceso(t *testing.T) {
	jar := jarDelSDKExigido(t)
	for _, c := range casosCtorVarargs {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, jar)
			if (err == nil) != c.acepta || (!c.acepta && len(out) > 0) {
				t.Fatalf("acepta=%v err=%v clases=%d", c.acepta, err, len(out))
			}
			if err != nil {
				return
			}
			for _, cl := range out {
				if cl.interno == c.clase {
					cf, e := readClassFull(cl.datos)
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range cf.Methods {
						if m.Name == c.metodo && (c.metodo != "<init>" || m.Desc == "()V") {
							forma := formaDeMetodo(t, cf, m)
							if !strings.Contains(forma, c.desc) {
								t.Fatalf("constructor descriptor %s no aparece: %s", c.desc, forma)
							}
							if strings.Contains(forma, "newarray") != c.empaqueta {
								t.Fatalf("empaquetado=%v: %s", c.empaqueta, forma)
							}
							return
						}
					}
				}
			}
			t.Fatal("no se encontró el metodo de prueba")
		})
	}
}

func TestConstructoresAccesoEntrePaquetes(t *testing.T) {
	casos := []struct {
		n, base, src, desc string
		ok                 bool
	}{
		{"protegido_super", `package p; public class A {protected A(int... v){}}`, `package q; public class S extends p.A {}`, "([I)V", true},
		{"protegido_new", `package p; public class A {protected A(int... v){}}`, `package q; public class S {Object f(){return new p.A(1);}}`, "", false},
		{"protegido_new_subclase", `package p; public class A {protected A(int... v){}}`, `package q; public class S extends p.A {Object f(){return new p.A(1);}}`, "", false},
		{"paquete_new", `package p; public class A {A(int... v){}}`, `package q; public class S {Object f(){return new p.A(1);}}`, "", false},
		{"protegido_fijo_publico_varargs", `package p; public class A {protected A(String v){} public A(Object... v){}}`, `package q; public class S {Object f(){return new p.A("x");}}`, "([Ljava/lang/Object;)V", true},
		{"paquete_super_publico_varargs", `package p; public class A {A(String v){} public A(Object... v){}}`, `package q; public class S extends p.A {S(){super("x");}}`, "([Ljava/lang/Object;)V", true},
	}
	for _, c := range casos {
		t.Run(c.n, func(t *testing.T) {
			out, err := compilarProyectoJava([]fuenteJava{{nombre: "A.java", contenido: c.base}, {nombre: "S.java", contenido: c.src}}, jarDelSDKExigido(t))
			if (err == nil) != c.ok || (!c.ok && len(out) > 0) {
				t.Fatalf("acepta=%v err=%v clases=%d", c.ok, err, len(out))
			}
			if err != nil {
				return
			}
			for _, cl := range out {
				if cl.interno == "q/S" {
					cf, e := readClassFull(cl.datos)
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range cf.Methods {
						if strings.Contains(formaDeMetodo(t, cf, m), "Lp/A;.<init>:"+c.desc) {
							return
						}
					}
				}
			}
			t.Fatal("no se encontró el descriptor de constructor de A")
		})
	}
}

func TestConstructorLambdaFiltraAcceso(t *testing.T) {
	src := `interface F {void f(int x);} interface G {void f(int x);} class A {private A(F f){} A(G g){}} class S {void use(int x){} A make(){return new A(x->use(x));}}`
	out, err := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: src}}, jarDelSDKExigido(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, cl := range out {
		if cl.interno == "S" {
			cf, e := readClassFull(cl.datos)
			if e != nil {
				t.Fatal(e)
			}
			for _, m := range cf.Methods {
				if m.Name == "make" && strings.Contains(formaDeMetodo(t, cf, m), "LA;.<init>:(LG;)V") {
					return
				}
			}
		}
	}
	t.Fatal("constructor público aplicable no elegido")
}

func TestConstructorThisExteriorEstimado(t *testing.T) {
	casos := []struct {
		nombre, expr string
		acepta       bool
	}{
		{"exterior", "Outer.this", true},
		{"receptor_anonimo", "this", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			src := "class A { A(Outer o){} } class Outer { Object f(){return new Runnable(){public void run(){new A(" + c.expr + ");}};} }"
			out, err := compilarProyectoJava([]fuenteJava{{nombre: "Outer.java", contenido: src}}, jarDelSDKExigido(t))
			if (err == nil) != c.acepta || (!c.acepta && len(out) > 0) {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), err)
			}
			if err != nil {
				return
			}
			for _, cl := range out {
				if cl.interno == "Outer$1" {
					cf, e := readClassFull(cl.datos)
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range cf.Methods {
						if m.Name == "run" {
							forma := formaDeMetodo(t, cf, m)
							if !strings.Contains(forma, "LOuter$1;.this$0:LOuter;") || !strings.Contains(forma, "LA;.<init>:(LOuter;)V") {
								t.Fatal(forma)
							}
							return
						}
					}
				}
			}
			t.Fatal("no se encontró constructor del tipo exterior")
		})
	}
}
