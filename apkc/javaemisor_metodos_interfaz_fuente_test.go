package main

import (
	"strings"
	"testing"
)

// Independently compiled fixture obligations.jar has actual default bytecode
// (G.d, D.d, E.d) and static G.s. No synthetic default is patched in here.
func TestMetodosInterfazDesdeClaseFuente(t *testing.T) {
	jar := []string{jarConstantesAlias(t), jarObligaciones(t)}
	casos := []struct {
		nombre, fuente, opcode, owner string
		acepta                        bool
	}{
		{"default_directo", `public class S implements p.G<String>{public int f(String x){return 1;} int g(){return this.d();}}`, "invokevirtual", "LS;.d:()I", true},
		{"default_heredado", `class A implements p.G<String>{public int f(String x){return 1;}} public class S extends A{int g(){return d();}}`, "invokevirtual", "LS;.d:()I", true},
		{"default_por_subinterfaz", `public class S implements p.J<String>{public int f(String x){return 1;} int g(){return this.d();}}`, "invokevirtual", "LS;.d:()I", true},
		{"default_override", `class A implements p.G<String>{public int f(String x){return 1;} public int d(){return 3;}} public class S extends A{int g(){return d();}}`, "invokevirtual", "LS;.d:()I", true},
		{"receptor_interface", `public class S{int g(p.J<String> x){return x.d();}}`, "invokeinterface", "Lp/J;.d:()I", true},
		{"static_no_heredado_clase", `public class S implements p.G<String>{public int f(String x){return 1;} int g(){return this.s();}}`, "", "", false},
		{"static_no_heredado_interfaz", `public class S{int g(){return p.J.s();}}`, "", "", false},
		{"metodo_ausente", `public class S implements p.G<String>{public int f(String x){return 1;} int g(){return this.missing();}}`, "", "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, jar)
			if (err == nil) != c.acepta || (!c.acepta && len(out) > 0) {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), err)
			}
			if err != nil {
				return
			}
			for _, cl := range out {
				if cl.interno == "S" {
					cf, e := readClassFull(cl.datos)
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range cf.Methods {
						if m.Name == "g" {
							forma := formaDeMetodo(t, cf, m)
							if !strings.Contains(forma, c.opcode+" "+c.owner) {
								t.Fatal(forma)
							}
							return
						}
					}
				}
			}
			t.Fatal("falta método S.g")
		})
	}
}

func TestArgumentoReferenciaCandidatoUnico(t *testing.T) {
	jar := jarDelSDKExigido(t)
	casos := []struct {
		nombre, fuente string
		acepta         bool
	}{
		{"interface_default_good", `import java.util.function.IntUnaryOperator; public class S{IntUnaryOperator g(IntUnaryOperator a,IntUnaryOperator b){return a.andThen(b);}}`, true},
		{"interface_default_bad", `import java.util.function.IntUnaryOperator; public class S{IntUnaryOperator g(IntUnaryOperator a){return a.andThen("wrong");}}`, false},
		{"interface_default_object_bad", `import java.util.function.IntUnaryOperator; public class S{IntUnaryOperator g(IntUnaryOperator a,Object b){return a.andThen(b);}}`, false},
		{"clase_good", `class A{} class B extends A{} public class S{void f(A a){} void g(B b){f(b);}}`, true},
		{"clase_bad", `class A{} public class S{void f(A a){} void g(String b){f(b);}}`, false},
		{"clase_object_bad", `class A{} public class S{void f(A a){} void g(Object b){f(b);}}`, false},
		{"null_good", `class A{} public class S{void f(A a){} void g(){f(null);}}`, true},
		{"cast_good", `class A{} public class S{void f(A a){} void g(Object b){f((A)b);}}`, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, jar)
			if (err == nil) != c.acepta || (!c.acepta && len(out) > 0) {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), err)
			}
		})
	}
}

func TestDefaultGenericoHeredadoDesdeSDK(t *testing.T) {
	jar := jarDelSDKExigido(t)
	casos := []struct {
		nombre, cuerpo string
		acepta         bool
	}{
		{"parametro_tipado", `Function<String,Integer> f(Function<Integer,Integer> after){return this.andThen(after);}`, true},
		{"identity_contextual", `Function<String,Integer> f(){return this.andThen(Function.identity());}`, true},
		{"retorno_incompatible", `Function<String,Integer> f(Function<Integer,String> after){return this.andThen(after);}`, false},
		{"receptor_incompatible", `Function<String,Integer> f(Function<String,Integer> after){return this.andThen(after);}`, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			src := `import java.util.function.Function; public class S implements Function<String,Integer>{public Integer apply(String x){return null;} ` + c.cuerpo + "}"
			out, err := compilarProyectoJava([]fuenteJava{{nombre: "S.java", contenido: src}}, jar)
			if (err == nil) != c.acepta || (!c.acepta && len(out) > 0) {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), err)
			}
			if err != nil {
				return
			}
			for _, cl := range out {
				if cl.interno == "S" {
					cf, e := readClassFull(cl.datos)
					if e != nil {
						t.Fatal(e)
					}
					for _, m := range cf.Methods {
						if m.Name == "f" {
							forma := formaDeMetodo(t, cf, m)
							if !strings.Contains(forma, "invokevirtual LS;.andThen:(Ljava/util/function/Function;)Ljava/util/function/Function;") {
								t.Fatal(forma)
							}
							if c.nombre == "identity_contextual" {
								ins, err := walkJvmCode(m.Code)
								if err != nil {
									t.Fatal(err)
								}
								found := false
								for _, in := range ins {
									if in.name == "invokestatic" {
										o, n, d, iface := (poolIndex{cf.p}).refOf(u2De(in.ops, 0))
										if o == "Ljava/util/function/Function;" && n == "identity" && d == "()Ljava/util/function/Function;" {
											if !iface {
												t.Fatal("identity requiere CONSTANT_InterfaceMethodref")
											}
											found = true
										}
									}
								}
								if !found {
									t.Fatal("no se invocó Function.identity")
								}
							}
							return
						}
					}
				}
			}
			t.Fatal("falta método f del receptor concreto")
		})
	}
}
