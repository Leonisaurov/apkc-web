package main

import (
	"strings"
	"testing"
)

func TestConstructoresDeclaradosNoHeredados(t *testing.T) {
	casos := []struct {
		n, s string
		ok   bool
	}{
		{"propio_default", `class A {} class S { A f(){ return new A(); } }`, true},
		{"propio_final", `final class A {} class S { A f(){ return new A(); } }`, true},
		{"propio_enum", `enum A { X } class S { A f(){ return new A(); } }`, false},
		{"propio_abstract", `abstract class A {} class S { A f(){ return new A(); } }`, false},
		{"propio_interfaz", `interface A {} class S { A f(){ return new A(); } }`, false},
		{"propio_privado", `class A { private A(){} } class S { A f(){ return new A(); } }`, false},
		{"propio_privado_mismo", `class S { private S(){} Object f(){ return new S(); } }`, true},
		{"propio_no_heredado", `class A {} class B extends A { B(int a){} } class S { B f(){return new B();} }`, false},
		{"propio_parent_ausente", `class A { A(int a){} } class S extends A {}`, false},
		{"propio_parent_privado", `class A { private A(){} } class S extends A {}`, false},
		{"propio_parent_explicito", `class A { A(int a){} } class S extends A { S(){super(1);} }`, true},
		{"propio_super_privado", `class A { private A(int a){} } class S extends A { S(){super(1);} }`, false},
		{"propio_hereda_final", `final class A {} class S extends A {}`, false},
		{"propio_static_nested", `class A { static class B { static int f(){return 8;} } } class S { int g(){return A.B.f();} }`, true},
	}
	for _, c := range casos {
		t.Run(c.n, func(t *testing.T) {
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.s}}, []string{jarConstantesAlias(t)})
			if (err == nil) != c.ok || (!c.ok && len(out) > 0) {
				t.Fatalf("ok=%v error=%v class=%d", c.ok, err, len(out))
			}
			if c.n == "propio_static_nested" && err == nil {
				var found bool
				for _, cl := range out {
					if cl.interno == "S" {
						cf, e := readClassFull(cl.datos)
						if e != nil {
							t.Fatal(e)
						}
						for _, m := range cf.Methods {
							if m.Name == "g" && strings.Contains(leeCodigo(t, m), "invokestatic") {
								found = true
							}
						}
					}
				}
				if !found {
					t.Fatal("no nested invokestatic")
				}
			}
		})
	}
}

func TestImportDeAnidadaDeclarada(t *testing.T) {
	casos := []struct {
		n, src string
		ok     bool
	}{
		{"explicito", `package app; import p.Outer.Nested; class S { int f(){return Nested.value();} }`, true},
		{"estrella", `package app; import p.Outer.*; class S { int f(){return Nested.value();} }`, true},
		{"homonimo_paquete", `package app; import p.Outer.Nested; class S { int f(){return Nested.value();} }`, true},
		{"conflicto", `package app; import p.Outer.Nested; import q.Other.Nested; class S { int f(){return Nested.value();} }`, false},
		{"unidad_conflicto", `package app; import p.Outer.Nested; class Nested{} class S { int f(){return Nested.value();} }`, false},
		{"dolar_top_level", `package app; import p.Outer.Fake; class S { int f(){return Fake.value();} }`, false},
	}
	for _, c := range casos {
		t.Run(c.n, func(t *testing.T) {
			fuentes := []fuenteJava{
				{nombre: "S.java", contenido: c.src},
				{nombre: "Outer.java", contenido: `package p; public class Outer { public static class Nested { public static int value(){return 7;} } }`},
				{nombre: "Other.java", contenido: `package q; public class Other { public static class Nested { public static int value(){return 8;} } }`},
				{nombre: "Outer$Fake.java", contenido: `package p; public class Outer$Fake { public static int value(){return 9;} }`},
			}
			if c.n == "homonimo_paquete" {
				fuentes = append(fuentes, fuenteJava{nombre: "Nested.java", contenido: `package app; public class Nested { public static int value(){return 99;} }`})
			}
			out, err := compilarProyectoJavaConClasspath(fuentes, []string{jarConstantesAlias(t)})
			if (err == nil) != c.ok || (!c.ok && len(out) > 0) {
				t.Fatalf("acepta=%v err=%v clases=%d", c.ok, err, len(out))
			}
			if c.ok {
				var found bool
				for _, cl := range out {
					if cl.interno == "app/S" {
						cf, err := readClassFull(cl.datos)
						if err != nil {
							t.Fatal(err)
						}
						for _, m := range cf.Methods {
							if m.Name == "f" {
								for _, in := range cf.Inners {
									if in.inner == "Lp/Outer$Nested;" {
										found = true
									}
								}
							}
						}
					}
				}
				if !found {
					t.Fatal("no se utilizó p/Outer$Nested")
				}
			}
		})
	}
}
