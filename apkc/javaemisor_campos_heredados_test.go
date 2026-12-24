package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

var casosCamposHeredados = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"interfaz", `interface A { int X=7; } interface B extends A {} class S { static int f(){return B.X;} }`, true},
	{"diamante", `interface A { int X=7; } interface B extends A {} interface C extends A {} class S implements B,C { static int f(){return X;} }`, true},
	{"superclase", `class A { public static final int X=7; } class B extends A {} class S extends B { static int f(){return X;} }`, true},
	{"instancia", `class A { protected int x; } class B extends A {} class S { static int f(B b){return b.x;} }`, true},
	{"oculta", `interface A { int X=7; } interface B extends A { int X=8; } class S { static int f(){return B.X;} }`, true},
	{"oculta_clase", `interface A { int X=7; } class B implements A { static final int X=8; } class S extends B { static int f(){return X;} }`, true},
	{"alias", `interface A { String X="title"; } interface B extends A {} class S { static final String Y=B.X; static String f(){return Y;} }`, true},
	{"ambigua", `interface A { int X=7; } interface B { int X=7; } class S implements A,B { static int f(){return X;} }`, false},
	{"ambigua_super", `interface A { int X=7; } class B { public static final int X=7; } class S extends B implements A { static int f(){return S.X;} }`, false},
	{"ambigua_rama", `interface A { int X=7; } interface B extends A { int X=8; } interface C extends A {} interface D extends B,C {} class S {static int f(){return D.X;} }`, false},
	{"privada", `class A { private static final int X=7; } class S extends A { static int f(){return X;} }`, false},
	{"privada_directa", `class A { private static final int X=7; } class S { static int f(){return A.X;} }`, false},
	{"no_estatica", `class A { public int x; } class B extends A {} class S { static int f(){return B.x;} }`, false},
	{"no_estatica_simple", `class A { public int x; } class S extends A { static int f(){return x;} }`, false},
	{"privada_oculta", `class A { public static final int X=7; } class B extends A {private static final int X=8;} class S extends B { static int f(){return X;} }`, false},
}

func TestCamposHeredadosSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	for _, c := range casosCamposHeredados {
		t.Run(c.nombre, func(t *testing.T) {
			clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, []string{jar})
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v, clases=%d, error=%v", c.acepta, len(clases), err)
			}
			if err == nil {
				for _, cl := range clases {
					cf, err := readClassFull(cl.datos)
					if err != nil {
						t.Fatal(err)
					}
					if cl.interno == "S" {
						esperado := byte(0)
						switch c.nombre {
						case "interfaz", "diamante", "superclase":
							esperado = 7
						case "oculta", "oculta_clase":
							esperado = 8
						}
						if esperado != 0 {
							for _, m := range cf.Methods {
								if m.Name == "f" && !bytes.Equal(m.Code, []byte{0x10, esperado, 0xac}) {
									t.Fatalf("literal elegido: %x, esperado %d", m.Code, esperado)
								}
							}
						}
					}
				}
			}
		})
	}
}

func TestCamposHeredadosPaquetesSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	casos := []struct {
		nombre, read string
		acepta       bool
	}{
		{"protected", "return b.x;", true},
		{"protected_super", "return a.x;", false},
		{"package", "return b.y;", false},
		{"private", "return b.z;", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			base := `package p; public class A { protected int x; int y; private int z; }`
			sub := `package q; public class B extends p.A { int f(B b,p.A a){` + c.read + `} }`
			_, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "p/A.java", contenido: base}, {nombre: "q/B.java", contenido: sub}}, []string{jar})
			if (err == nil) != c.acepta {
				t.Fatalf("acepta=%v, error=%v", c.acepta, err)
			}
		})
	}
}

func TestCamposHeredadosClasspathSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	origen, err := compilarProyectoJavaConClasspath([]fuenteJava{
		{nombre: "src/p/A.java", contenido: `package p; public interface A { String TITLE="title"; }`},
		{nombre: "src/p/B.java", contenido: `package p; public interface B extends A {}`},
		{nombre: "src/p/C.java", contenido: `package p; public class C implements B { public final int INSTANCE=7; }`},
	}, []string{jar})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "externo.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, c := range origen {
		w, err := z.Create(c.interno + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(c.datos); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	res, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: `public class S extends p.C { static final String V=p.B.TITLE; static final String W=TITLE; static String f(){return p.C.TITLE;} }`}}, []string{jar, ruta})
	if err != nil {
		t.Fatal(err)
	}
	cl, err := readClassFull(res[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"V", "W"} {
		encontrado := false
		for _, f := range cl.Fields {
			if f.Name == n {
				encontrado = true
				if !f.HasConst || f.ConstTag != cpString || f.ConstStr != "title" {
					t.Fatalf("constant %s: %#v", n, f)
				}
			}
		}
		if !encontrado {
			t.Fatalf("no consta %s", n)
		}
	}
}

func TestCamposHeredadosConstanteInstanciaJar(t *testing.T) {
	// Un ConstantValue en campo final de instancia no lo convierte en static.
	jar := jarConstantesAlias(t)
	origen, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "A.java", contenido: `public class A {public final int X=7;}`}}, []string{jar})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "instancia.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("A.class")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write(origen[0].datos); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`class S extends A { static int f(){return S.X;} }`, `class S extends A { static int f(){return X;} }`} {
		if _, err = compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: s}}, []string{jar, ruta}); err == nil {
			t.Fatal("aceptó campo de instancia estático")
		}
	}
}
