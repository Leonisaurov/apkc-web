package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var casosObligaciones = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"faltante", `interface I { int f(); } class S implements I {}`, false},
	{"correcta", `interface I { int f(); } class S implements I {public int f(){return 1;}}`, true},
	{"heredada", `interface I{ int f(); } interface J extends I{} class S implements J{}`, false},
	{"super_abstracta", `abstract class A{public abstract int f();} class S extends A{}`, false},
	{"super_concreta", `abstract class A{public abstract int f();} class S extends A{public int f(){return 1;}}`, true},
	{"reabstracta", `class A{public int f(){return 1;}} abstract class B extends A{public abstract int f();} class S extends B{}`, false},
	{"abstracta_permitida", `interface I { int f(); } abstract class S implements I{}`, true},
	{"declaracion_abstracta", `class S{abstract int f();}`, false},
	{"hereda_concreto", `interface I{ int f(); } class A{public int f(){return 1;}} class S extends A implements I{}`, true},
	{"estatico", `interface I{int f();} class S implements I{public static int f(){return 1;}}`, false},
	{"privado", `interface I{int f();} class S implements I{private int f(){return 1;}}`, false},
	{"paquete", `interface I{int f();} class S implements I{int f(){return 1;}}`, false},
	{"retorno", `interface I{long f();} class S implements I{public int f(){return 1;}}`, false},
	{"parametro", `interface I{int f(int n);} class S implements I{public int f(long n){return 1;}}`, false},
	{"diamante", `interface I{int f();} interface J extends I{} interface K extends I{} class S implements J,K{public int f(){return 1;}}`, true},
	{"covariante", `interface I{Object f();} class S implements I{public String f(){return "x";}}`, true},
}

func TestObligacionesAbstractasSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	for _, c := range casosObligaciones {
		t.Run(c.nombre, func(t *testing.T) {
			clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, []string{jar})
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v, clases=%d, err=%v", c.acepta, len(clases), err)
			}
			if err != nil && len(clases) != 0 {
				t.Fatal("emitió clases tras rechazo")
			}
		})
	}
}

// Fixture JAR sin SDK, con firmas de clase y método declaradas según JVMS.
// El bytecode de default es válido: devuelve un entero constante.
func jarObligaciones(t *testing.T) string {
	t.Helper()
	type tipoM struct {
		n, d, s string
		a       int
		codigo  []byte
	}
	tipo := func(nombre, sig string, interfaces []string, metodos []tipoM) []byte {
		p := nuevoPool()
		own, super := p.clase(nombre), p.clase("java/lang/Object")
		is := []byte{}
		for _, i := range interfaces {
			is = append(is, u2be(uint16(p.clase(i)))...)
		}
		ms := []byte{}
		for _, m := range metodos {
			a := []byte{}
			num := 0
			if m.s != "" {
				a = append(a, attrInfo(p, "Signature", u2be(uint16(p.utf8(m.s))))...)
				num++
			}
			if m.codigo != nil {
				body := append(u2be(1), u2be(2)...)
				body = append(body, u4be(uint32(len(m.codigo)))...)
				body = append(body, m.codigo...)
				body = append(body, 0, 0, 0, 0)
				a = append(a, attrInfo(p, "Code", body)...)
				num++
			}
			ms = append(ms, u2be(uint16(m.a))...)
			ms = append(ms, u2be(uint16(p.utf8(m.n)))...)
			ms = append(ms, u2be(uint16(p.utf8(m.d)))...)
			ms = append(ms, u2be(uint16(num))...)
			ms = append(ms, a...)
		}
		attrs := []byte{}
		num := 0
		if sig != "" {
			attrs = append(attrs, attrInfo(p, "Signature", u2be(uint16(p.utf8(sig))))...)
			num++
		}
		out := []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 52}
		out = append(out, p.serializar()...)
		out = append(out, u2be(accPublic|accInterface|accAbstract)...)
		out = append(out, u2be(uint16(own))...)
		out = append(out, u2be(uint16(super))...)
		out = append(out, u2be(uint16(len(interfaces)))...)
		out = append(out, is...)
		out = append(out, 0, 0)
		out = append(out, u2be(uint16(len(metodos)))...)
		out = append(out, ms...)
		out = append(out, u2be(uint16(num))...)
		return append(out, attrs...)
	}
	ruta := filepath.Join(t.TempDir(), "obligaciones.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	clases := map[string][]byte{
		"p/Wide": tipo("p/Wide", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{
			{"f", "(Ljava/lang/Object;JDLjava/lang/Object;)Ljava/lang/Object;", "(TT;JDTT;)TT;", accPublic | accAbstract, nil},
		}),
		"p/Sink": tipo("p/Sink", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{
			{"take", "(Ljava/lang/Object;)V", "(TT;)V", accPublic | accAbstract, nil},
		}),
		"p/ArrayLike": tipo("p/ArrayLike", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{
			{"size", "(Ljava/lang/Object;)I", "(TT;)I", accPublic | accAbstract, nil},
		}),
		"p/Num":   (classFixture{name: "p/Num", super: "java/lang/Object", access: accPublic | accSuper}).bytes(),
		"p/MyNum": (classFixture{name: "p/MyNum", super: "p/Num", access: accPublic | accSuper}).bytes(),
		"p/Bound": tipo("p/Bound", "<T:Lp/Num;>Ljava/lang/Object;", nil, []tipoM{
			{"choose", "(Lp/Num;)Lp/Num;", "(TT;)TT;", accPublic | accAbstract, nil},
		}),
		"p/Supply":   tipo("p/Supply", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{{"value", "()Ljava/lang/Object;", "()TT;", accPublic | accAbstract, nil}}),
		"p/ReadLong": tipo("p/ReadLong", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{{"read", "(Ljava/lang/Object;)J", "(TT;)J", accPublic | accAbstract, nil}}),
		"p/Read":     tipo("p/Read", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{{"get", "(I)Ljava/lang/Object;", "(I)TT;", accPublic | accAbstract, nil}}),
		"p/Child":    tipo("p/Child", "<U:Ljava/lang/Object;>Ljava/lang/Object;Lp/Read<TU;>;", []string{"p/Read"}, nil),
		"p/Fixed":    tipo("p/Fixed", "Ljava/lang/Object;Lp/Read<Ljava/lang/String;>;", []string{"p/Read"}, nil),
		"p/Factory": tipo("p/Factory", "", nil, []tipoM{
			{"make", "()Lp/Num;", "<T:Lp/Num;>()TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"id", "(Ljava/lang/Object;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(TT;)TT;", accPublic | accStatic, []byte{0x2a, 0xb0}},
			{"nested", "(Lp/Read;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(Lp/Read<TT;>;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"deep", "(Lp/Box;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(Lp/Box<Lp/Read<TT;>;>;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"same", "(Lp/Read;Lp/Read;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(Lp/Read<TT;>;Lp/Read<TT;>;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"mix", "(Lp/Read;Ljava/lang/Object;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(Lp/Read<TT;>;TT;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"bounded", "(Lp/Read;)Lp/Num;", "<T:Lp/Num;>(Lp/Read<TT;>;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"boxed", "(Lp/Read;)Lp/Box;", "<T:Ljava/lang/Object;>(Lp/Read<TT;>;)Lp/Box<TT;>;", accPublic | accStatic, []byte{1, 0xb0}},
			{"used", "(Lp/Read;Lp/Read;)V", "<T:Ljava/lang/Object;>(Lp/Read<TT;>;Lp/Read<TT;>;)V", accPublic | accStatic, []byte{0xb1}},
			{"ext", "(Lp/Read;)Ljava/lang/Object;", "<T:Ljava/lang/Object;>(Lp/Read<+TT;>;)TT;", accPublic | accStatic, []byte{1, 0xb0}},
			{"multi", "(Lp/Read;Lp/Box;)Ljava/lang/Object;", "<K:Ljava/lang/Object;V:Ljava/lang/Object;>(Lp/Read<TK;>;Lp/Box<TV;>;)TV;", accPublic | accStatic, []byte{1, 0xb0}},
			{"pairAndRaw", "(Lp/Pair;Lp/Read;)V", "<T:Ljava/lang/Object;>(Lp/Pair<TT;TT;>;Lp/Read<TT;>;)V", accPublic | accStatic, []byte{0xb1}},
			{"dependent", "(Lp/Read;Lp/Box;)Ljava/lang/Object;", "<K:Ljava/lang/Object;V:TK;>(Lp/Read<TK;>;Lp/Box<TV;>;)TV;", accPublic | accStatic, []byte{1, 0xb0}},
		}),
		"p/G": tipo("p/G", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{
			{"f", "(Ljava/lang/Object;)I", "(TT;)I", accPublic | accAbstract, nil},
			{"d", "()I", "", accPublic, []byte{4, 0xac}},
			{"s", "()I", "", accPublic | accStatic, []byte{5, 0xac}},
		}),
		"p/J":    tipo("p/J", "<U:Ljava/lang/Object;>Ljava/lang/Object;Lp/G<TU;>;", []string{"p/G"}, nil),
		"p/K":    tipo("p/K", "Ljava/lang/Object;Lp/G<Ljava/lang/String;>;", []string{"p/G"}, nil),
		"p/Box":  tipo("p/Box", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, nil),
		"p/Pair": tipo("p/Pair", "<A:Ljava/lang/Object;B:Ljava/lang/Object;>Ljava/lang/Object;", nil, nil),
		"p/N":    tipo("p/N", "<T:Ljava/lang/Object;>Ljava/lang/Object;", nil, []tipoM{{"f", "(Lp/Box;)I", "(Lp/Box<TT;>;)I", accPublic | accAbstract, nil}}),
		"p/D":    tipo("p/D", "", nil, []tipoM{{"d", "()I", "", accPublic, []byte{4, 0xac}}}),
		"p/E":    tipo("p/E", "", nil, []tipoM{{"d", "()I", "", accPublic, []byte{5, 0xac}}}),
	}
	for n, b := range clases {
		w, e := z.Create(n + ".class")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return ruta
}

var casosObligacionesJar = []struct {
	nombre, fuente string
	acepta         bool
	limite         string
}{
	{"raw_ausente", `class S implements p.G{}`, false, "no implementa"},
	{"raw_correcto", `class S implements p.G{public int f(Object o){return 1;}}`, true, ""},
	{"generico_ausente", `class S implements p.G<String>{}`, false, "no implementa"},
	{"generico_equivocado", `class S implements p.G<String>{public int f(Object o){return 1;}}`, false, "no implementa"},
	{"generico_puente", `class S implements p.G<String>{public int f(String o){return 1;}}`, true, ""},
	{"generico_colision_heredada", `class Base{public int f(Object o){return 0;}} class S extends Base implements p.G<String>{public int f(String o){return 1;}}`, false, "colisión por borrado"},
	{"generico_colision_retorno", `class S implements p.G<String>{public int f(String o){return 1;} public long f(Object o){return 2L;}}`, false, "colisión por borrado"},
	{"generico_colision", `class S implements p.G<String>{public int f(String o){return 1;} public int f(Object o){return 2;}}`, false, "colisión por borrado"},
	{"generico_heredado", `class S implements p.J<String>{public int f(Object o){return 1;}}`, false, "no implementa"},
	{"generico_fijado", `class S implements p.K{public int f(Object o){return 1;}}`, false, "no implementa"},
	{"generico_object", `class S implements p.G<Object>{public int f(Object o){return 1;}}`, true, ""},
	{"generico_object_transitivo", `class S implements p.J<Object>{public int f(Object o){return 1;}}`, true, ""},
	{"generico_anidado_correcto", `class S implements p.N<String>{public int f(p.Box<String> o){return 1;}}`, true, ""},
	{"generico_anidado_equivocado", `class S implements p.N<String>{public int f(p.Box<Object> o){return 1;}}`, false, "firma genérica incompatible"},
	{"generico_anidado_crudo", `class S implements p.N<String>{public int f(p.Box o){return 1;}}`, true, ""},
	{"default", `class S implements p.D{}`, true, ""},
	{"defaults_conflicto", `class S implements p.D,p.E{}`, false, "no implementa"},
	{"defaults_resueltos", `class S implements p.D,p.E{public int d(){return 3;}}`, true, ""},
}

func TestObligacionesAbstractasJarSinSDK(t *testing.T) {
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t)}

	for _, c := range casosObligacionesJar {
		t.Run(c.nombre, func(t *testing.T) {
			clases, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (e == nil) != c.acepta {
				t.Fatalf("acepta=%v clases=%d error=%v", c.acepta, len(clases), e)
			}
			if e != nil && c.limite != "" && !strings.Contains(e.Error(), c.limite) {
				t.Fatalf("motivo inesperado: %v", e)
			}
		})
	}
}

func TestObligacionesAbstractasPaquetes(t *testing.T) {
	jar := jarConstantesAlias(t)
	casos := []struct {
		nombre, a, b string
		acepta       bool
	}{
		{"paquete_inaccesible", `package p; public abstract class A{abstract int f();}`, `package q; public class B extends p.A{public int f(){return 1;}}`, false},
		{"proteccion", `package p; public abstract class A{protected abstract int f();}`, `package q; public class B extends p.A{protected int f(){return 1;}}`, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "p/A.java", contenido: c.a}, {nombre: "q/B.java", contenido: c.b}}, []string{jar})
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v clases=%d err=%v", c.acepta, len(out), err)
			}
		})
	}
}
