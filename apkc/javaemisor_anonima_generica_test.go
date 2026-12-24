package main

import (
	"archive/zip"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

type casoAnonimaGenerica struct {
	nombre, fuente, firma, puenteNombre, puenteDesc string
	acepta                                          bool
}

var casosAnonimasGenericas = []casoAnonimaGenerica{
	{"directa", `public class S { public static p.G<String> make(){return new p.G<String>(){public int f(String s){return 7;}};} }`, "Ljava/lang/Object;Lp/G<Ljava/lang/String;>;", "f", "(Ljava/lang/Object;)I", true},
	{"captura", `public class S { public p.G<String> make(int n){return new p.G<String>(){public int f(String s){return n;}};} }`, "Ljava/lang/Object;Lp/G<Ljava/lang/String;>;", "f", "(Ljava/lang/Object;)I", true},
	{"hereda", `public class S { public static p.J<String> make(){return new p.J<String>(){public int f(String s){return 7;}};} }`, "Ljava/lang/Object;Lp/J<Ljava/lang/String;>;", "f", "(Ljava/lang/Object;)I", true},
	{"hereda_fijado", `public class S { public static p.K make(){return new p.K(){public int f(String s){return 7;}};} }`, "", "f", "(Ljava/lang/Object;)I", true},
	{"retorno", `public class S { public static p.Supply<String> make(){return new p.Supply<String>(){public String value(){return "ok";}};} }`, "Ljava/lang/Object;Lp/Supply<Ljava/lang/String;>;", "value", "()Ljava/lang/Object;", true},
	{"argumento_anidado", `public class S { public static p.N<String> make(){return new p.N<String>(){public int f(p.Box<String> b){return 7;}};} }`, "Ljava/lang/Object;Lp/N<Ljava/lang/String;>;", "", "", true},
	{"superclase_generica", `public class S { public static p.AbstractBox<String> make(){return new p.AbstractBox<String>(){public String get(){return "ok";}};} }`, "Lp/AbstractBox<Ljava/lang/String;>;", "get", "()Ljava/lang/Object;", true},
	{"superclase_incorrecta", `public class S { public static p.AbstractBox<String> make(){return new p.AbstractBox<String>(){public Object get(){return null;}};} }`, "", "", "", false},
	{"superclase_propia", `class Base { Base(){} public int f(){return 1;} } public class S { public static Base make(){return new Base(){public int f(){return 7;}};} }`, "", "", "", true},
	{"superclase_final", `final class Base {} public class S { public static Base make(){return new Base(){};} }`, "", "", "", false},
	{"superclase_ctor_ausente", `class Base {Base(int i){}} public class S { public static Base make(){return new Base(){};} }`, "", "", "", false},
	{"cruda", `public class S { public static p.G make(){return new p.G(){public int f(Object s){return 7;}};} }`, "", "", "", true},
	{"faltante", `public class S { public static p.G<String> make(){return new p.G<String>(){};} }`, "", "", "", false},
	{"equivocada", `public class S { public static p.G<String> make(){return new p.G<String>(){public int f(p.Num s){return 7;}};} }`, "", "", "", false},
	{"borrado_incorrecto", `public class S { public static p.G<String> make(){return new p.G<String>(){public int f(Object s){return 7;}};} }`, "", "", "", false},
	{"retorno_incorrecto", `public class S { public static p.Supply<String> make(){return new p.Supply<String>(){public Object value(){return null;}};} }`, "", "", "", false},
	{"firma_incorrecta", `public class S { public static p.G<p.Num> make(){return new p.G<String>(){public int f(String s){return 7;}};} }`, "", "", "", false},
	{"argumento_anidado_incorrecto", `public class S { public static p.N<String> make(){return new p.N<String>(){public int f(p.Box<p.Num> b){return 7;}};} }`, "", "", "", false},
	{"comodin", `public class S { public static p.G<?> make(){return new p.G<?> (){public int f(Object b){return 7;}};} }`, "", "", "", false},
	{"privada", `public class S { public static p.G<String> make(){return new p.G<String>(){private int f(String s){return 7;}};} }`, "", "", "", false},
}

func validaAnonimaGenerica(t *testing.T, c casoAnonimaGenerica, salida []claseEmitida) {
	t.Helper()
	var anon *classFull
	for _, cl := range salida {
		if cl.interno == "S$1" {
			x, err := readClassFull(cl.datos)
			if err != nil {
				t.Fatal(err)
			}
			anon = &x
		}
	}
	if anon == nil {
		t.Fatal("falta clase anónima S$1")
	}
	if anon.Signature != c.firma {
		t.Fatalf("Signature: %q, esperado %q", anon.Signature, c.firma)
	}
	if c.nombre == "superclase_generica" && anon.Super != "Lp/AbstractBox;" {
		t.Fatalf("superclase=%s", anon.Super)
	}
	if c.nombre == "superclase_propia" && anon.Super != "LBase;" {
		t.Fatalf("superclase=%s", anon.Super)
	}
	if !anon.EnclosingMethod {
		t.Fatal("falta EnclosingMethod")
	}
	cantidad := 0
	for _, m := range anon.Methods {
		if m.Access&accBridge != 0 {
			cantidad++
			if m.Name != c.puenteNombre || m.Desc != c.puenteDesc || m.Access&accSynthetic == 0 || m.Access&accPublic == 0 {
				t.Fatalf("puente erróneo: %+v", m)
			}
		}
	}
	if (cantidad == 1) != (c.puenteNombre != "") {
		t.Fatalf("puentes=%d", cantidad)
	}
}
func TestAnonimaGenericaSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t), jarAbstractBoxAnonima(t)}
	for _, c := range casosAnonimasGenericas {
		t.Run(c.nombre, func(t *testing.T) {
			salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v err=%v", c.acepta, err)
			}
			if err != nil && len(salida) > 0 {
				t.Fatal("clases emitidas tras rechazo")
			}
			if err == nil {
				validaAnonimaGenerica(t, c, salida)
			}
		})
	}
}

// javac17 --release 8 -g:none, source: package p; public abstract class AbstractBox<T>{ public AbstractBox(){} public abstract T get(); }
const fixtureAbstractBoxAnonima = "yv66vgAAADQADwoAAgADBwAEDAAFAAYBABBqYXZhL2xhbmcvT2JqZWN0AQAGPGluaXQ+AQADKClWBwAIAQANcC9BYnN0cmFjdEJveAEABENvZGUBAANnZXQBABQoKUxqYXZhL2xhbmcvT2JqZWN0OwEACVNpZ25hdHVyZQEABSgpVFQ7AQAoPFQ6TGphdmEvbGFuZy9PYmplY3Q7PkxqYXZhL2xhbmcvT2JqZWN0OwQhAAcAAgAAAAAAAgABAAUABgABAAkAAAARAAEAAQAAAAUqtwABsQAAAAAEAQAKAAsAAQAMAAAAAgANAAEADAAAAAIADg=="

func jarAbstractBoxAnonima(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "abstractbox.jar")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("p/AbstractBox.class")
	if err != nil {
		t.Fatal(err)
	}
	b, err := base64.StdEncoding.DecodeString(fixtureAbstractBoxAnonima)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write(b); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}
