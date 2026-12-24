package main

import (
	"strings"
	"testing"
)

var sondasLiteralClaseCalificado = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"simple", `public class S { static Class<String> f(){return String.class;} }`, true},
	{"qualified", `public class S { static Class<String> f(){return java.lang.String.class;} }`, true},
	{"nested", `import java.util.Map; public class S { static Class<Map.Entry> f(){return Map.Entry.class;} }`, true},
	{"fully_qualified_nested", `public class S { static Class<java.util.Map.Entry> f(){return java.util.Map.Entry.class;} }`, true},
	{"nested_array", `import java.util.Map; public class S { static Class<Map.Entry[][]> f(){return Map.Entry[][].class;} }`, true},
	{"own_nested", `public class S { static class In{} static Class<S.In> f(){return S.In.class;} }`, true},
	{"own_nested_deep", `public class S { static class In{ static class Deep{} } static Class<S.In.Deep[]> f(){return S.In.Deep[].class;} }`, true},
	{"primitive", `public class S { static Class<Integer> f(){return int.class;} }`, true},
	{"void", `public class S { static Class<Void> f(){return void.class;} }`, true},
	{"primitive_array", `public class S { static Class<int[][]> f(){return int[][].class;} }`, true},
	{"wildcard", `public class S { static Class<? extends Number> f(){return int.class;} }`, true},
	{"wildcard_super", `public class S { static Class<? super String> f(){return Object.class;} }`, true},
	{"wrong_simple", `public class S { static Class<Integer> f(){return String.class;} }`, false},
	{"wrong_nested", `import java.util.Map; public class S { static Class<String> f(){return Map.Entry.class;} }`, false},
	{"wrong_primitive", `public class S { static Class<Long> f(){return int.class;} }`, false},
	{"wrong_array", `public class S { static Class<String[]> f(){return int[].class;} }`, false},
	{"wrong_wildcard", `public class S { static Class<? extends Number> f(){return boolean.class;} }`, false},
	{"void_array", `public class S { static Class f(){return void[].class;} }`, false},
	{"invalid_qualified", `public class S { static Class f(){return java.lang.String.foo.class;} }`, false},
	{"invalid_field", `public class S { static Class f(){return System.out.class;} }`, false},
	{"parameterized_target", `public class S { static Class f(){return java.util.List<String>.class;} }`, false},
	{"type_variable", `public class S<T> { Class f(){return T.class;} }`, false},
	{"ordinary_dotted", `public class S { static int f(){return java.lang.Integer.MAX_VALUE;} }`, true},
	{"ordinary_indexed", `public class S { static int f(int[] a){return a[0];} }`, true},
	{"class_method", `public class S { static String f(){return java.lang.String.class.getName();} }`, true},
	{"enum_literal", `import java.util.stream.Collector; public class S { static Collector.Characteristics f(String v){return Enum.valueOf(Collector.Characteristics.class,v);} }`, true},
	{"enum_bad", `public class S { static Object f(String v){return Enum.valueOf(String.class,v);} }`, false},
	{"annotation_array", `@interface Mark { Class value(); } @Mark(java.lang.String[][].class) public class S {}`, true},
	{"annotation_class_values", `@interface Mark { Class[] value(); } @Mark({java.lang.String.class,int[].class,void.class}) public class S {}`, true},
	{"annotation_enum", `@interface Mark { java.lang.annotation.RetentionPolicy value(); } @Mark(java.lang.annotation.RetentionPolicy.RUNTIME) public class S {}`, true},
}

func verificaLiteralClaseCalificado(t *testing.T, s string, acepta bool, jar string) []claseEmitida {
	t.Helper()
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: s}}, []string{jar})
	if acepta != (err == nil) {
		t.Fatalf("acepta=%v err=%v", acepta, err)
	}
	if !acepta {
		if len(salida) > 0 {
			t.Fatal("clases después de rechazo")
		}
		return nil
	}
	if len(dexDeNuestrasClases(t, salida)) == 0 {
		t.Fatal("DEX vacío")
	}
	return salida
}

func TestLiteralClaseCalificadoConSDK(t *testing.T) {
	jar := jarDelSDK(t)
	for _, s := range sondasLiteralClaseCalificado {
		t.Run(s.nombre, func(t *testing.T) { verificaLiteralClaseCalificado(t, s.fuente, s.acepta, jar) })
	}
}

// Explicit class literal parsing is transactional with respect to lookahead:
// the old dotted-field/postfix routes keep their own grammar.
func TestLiteralClaseCalificadoParser(t *testing.T) {
	fuentes := []struct {
		src, nombre string
		dim         int
		primitivo   bool
	}{
		{"java.lang.String.class", "java.lang.String", 0, false},
		{"Map.Entry[][].class", "Map.Entry", 2, false},
		{"int[].class", "int", 1, true},
		{"void.class", "void", 0, true},
	}
	for _, s := range fuentes {
		a := analizadorJava{toks: tokensLiteralClase(t, s.src)}
		x, ok, err := a.literalDeClase()
		v, es := x.(jclase)
		if err != nil || !ok || !es || v.nombre != s.nombre || v.dimensiones != s.dim || v.primitivo != s.primitivo {
			t.Fatalf("%s: %#v %v", s.src, x, err)
		}
	}
	for _, s := range []string{"java.lang.Integer.MAX_VALUE", "a.b()", "a.b[0]"} {
		a := analizadorJava{toks: tokensLiteralClase(t, s)}
		if _, ok, err := a.literalDeClase(); ok || err != nil || a.i != 0 {
			t.Fatalf("lookahead consumió %s", s)
		}
	}
	for _, s := range []string{"void[].class", "int" + strings.Repeat("[]", 256) + ".class", "var.class"} {
		a := analizadorJava{toks: tokensLiteralClase(t, s)}
		if _, _, err := a.literalDeClase(); err == nil {
			t.Fatalf("literal inválido aceptado %s", s)
		}
	}
}

func tokensLiteralClase(t *testing.T, s string) []tokenJava {
	t.Helper()
	ts, err := tokenizarJava(s)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}
