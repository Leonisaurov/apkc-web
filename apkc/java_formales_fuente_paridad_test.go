//go:build !js

package main

import (
	"archive/zip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Only nominal Throwable/Exception declarations are necessary in this
// synthetic resolution JAR. The bound fixture itself is compiled by javac.
func jarExcepcionesFormalesFuente(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "throws.jar")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, parent := range map[string]string{"java/lang/Throwable": "java/lang/Object", "java/lang/Exception": "java/lang/Throwable"} {
		w, err := z.Create(name + ".class")
		if err != nil {
			t.Fatal(err)
		}
		b := (classFixture{name: name, super: parent, access: accPublic | accSuper}).bytes()
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// Compare declarations, erased descriptors, complete generic Signature
// attributes and Exceptions independent of class-file constant pool layout.
type formaDeclaracionFuente struct {
	Acceso       int
	Firma, Super string
	Interfaces   []string
	Campos       map[string]string
	Metodos      map[string]string
}

func formaFuenteDeclarativa(c classFull) formaDeclaracionFuente {
	r := formaDeclaracionFuente{Acceso: c.Access, Firma: c.Signature, Super: c.Super, Interfaces: c.Interfaces, Campos: map[string]string{}, Metodos: map[string]string{}}
	for _, f := range c.Fields {
		r.Campos[f.Name+":"+f.Desc] = fmt.Sprintf("%d|%s", f.Access, f.Signature)
	}
	for _, m := range c.Methods {
		r.Metodos[m.Name+m.Desc] = fmt.Sprintf("%d|%s|%v|code=%v", m.Access, m.Signature, m.Thrown, m.HasCode)
	}
	return r
}

func TestFormalesFuenteDeclarativosContraJavac17(t *testing.T) {
	javac := os.Getenv("JAVAC17")
	if javac == "" {
		javac = "javac"
	}
	v, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(v)), "javac 17.") {
		t.Fatalf("sin javac 17: exporta JAVAC17 (%v %s)", err, v)
	}
	lib, jar := fixtureCotasClase(t, javac)
	rutas := []string{jarAridadGenerica(t), jar, jarExcepcionesFormalesFuente(t)}
	casos := []struct {
		nombre, fuente    string
		valido, soportado bool
	}{
		{"simple_control", "class S { int x; }", true, true},
		{"unbounded_class", "class S<T>{}", true, true},
		{"bounded_fields", "class S<T extends p.Base>{T f; T[] arr;}", true, true},
		{"dependent_fields", "class S<T,U extends T>{U f; T x;}", true, true},
		{"forward_bound", "class S<T extends U,U extends p.Base>{T f; U g;}", true, true},
		{"fbound", "class S<T extends p.Self<T>>{T f;}", true, true},
		{"intersection", "class S<T extends p.Base & p.Self<T>>{T f;}", true, true},
		{"interface_methods", "interface S<T>{ T get(); void put(T x); }", true, true},
		{"method_dependent", "interface S<T>{<U extends T> U get(U x);}", true, true},
		{"method_shadow", "abstract class S<T>{abstract T get(); abstract <T extends p.Base> T choose(T x);}", true, true},
		{"method_fbound", "abstract class S {abstract <T extends p.Self<T>> T id(T x);}", true, true},
		{"nested_type_arg", "class S<T>{p.CBox<T> l;p.CBox<? extends T[]> a;}", true, true},
		{"generic_native", "class S {static native <T> T id(T x);}", true, true},
		{"generic_throws", "abstract class S {abstract <E extends Exception> void f() throws E;}", true, true},
		{"generic_throws_mixed", "abstract class S {abstract <E extends Exception> void f() throws E, Exception;}", true, true},
		{"static_method_shadow", "class S<T>{static native <T extends p.Base> T get();}", true, true},
		{"own_bound_good", "class B<T extends p.Base>{} class S{B<p.Child> b;}", true, true},
		{"own_raw", "class B<T extends p.Base>{} class S{B b;}", true, true},
		{"interface_bound", "abstract class S<T extends p.Self<T>>{abstract T f();}", true, true},
		{"array_varargs", "abstract class S<T>{abstract void f(T... x);}", true, true},
		{"formal_as_external_argument", "class S<T>{p.CBox<T> f;}", true, true},
		// Java-valid cases intentionally outside this declaration-only slice.
		{"source_generic_parent", "class Base<A>{} class S<T> extends Base<T>{}", true, false},
		{"source_generic_interface", "interface Base<A>{} interface S<T> extends Base<T>{}", true, false},
		{"explicit_ctor", "class S<T>{S(){}}", true, false},
		{"generic_body", "class S {<T> T id(T x){return x;}}", true, false},
		{"generic_class_body", "class S<T>{T f;T get(){return f;}}", true, false},
		{"mixed_body", "class B<T>{} class S{Object f(){return new B<String>();}}", true, false},
		// Real Javac-negative controls throughout the declaration pipeline.
		{"duplicate_formals", "class S<T,T>{}", false, false},
		{"cyclic_bounds", "class S<T extends U,U extends T>{}", false, false},
		{"self_cycle", "class S<T extends T>{}", false, false},
		{"variable_intersection", "class S<T,U extends T & p.Self<T>>{}", false, false},
		{"primitive_bound", "class S<T extends int>{}", false, false},
		{"array_bound", "class S<T extends String[]>{}", false, false},
		{"two_classes", "class S<T extends p.Base & p.Unrelated>{}", false, false},
		{"interface_then_class", "class S<T extends p.Self<T> & p.Base>{}", false, false},
		{"duplicate_erasure_bound", "class S<T extends p.Self<p.Base> & p.Self<p.Child>>{}", false, false},
		{"inherited_conflicting_bound", "class S<T extends p.Wrong & p.Self<p.Wrong>>{}", false, false},
		{"static_class_formal", "class S<T>{static T f;}", false, false},
		{"static_method_class_formal", "class S<T>{static native T get();}", false, false},
		{"applied_type_variable", "class S<T>{T<String> f;}", false, false},
		{"extends_type_variable", "class S<T> extends T{}", false, false},
		{"implements_type_variable", "class S<T> implements T{}", false, false},
		{"generic_throwable", "class S<T> extends Exception{}", false, false},
		{"undefined_bound", "class S<T extends Unknown>{}", false, false},
		{"erased_method_collision", "abstract class S<T>{abstract void f(T x);abstract void f(Object x);}", false, false},
		{"own_arity_bad", "class B<T>{} class S{B<p.Base,p.Child> b;}", false, false},
		{"own_bound_bad", "class B<T extends p.Base>{} class S{B<p.Unrelated> b;}", false, false},
		{"unused_blank_final", "class S<T>{final T x;}", false, false},
		{"bad_throws_variable", "abstract class S {abstract <E extends p.Base> void f() throws E;}", false, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			p := filepath.Join(d, "S.java")
			if err := os.WriteFile(p, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, err := exec.Command(javac, "--release", "8", "-g:lines,source", "-cp", lib, "-d", d, p).CombinedOutput()
			if (err == nil) != c.valido {
				t.Fatalf("oráculo javac esperado=%v err=%v %s", c.valido, err, b)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.soportado {
				t.Fatalf("compilador soporte esperado=%v err=%v", c.soportado, err)
			}
			if !c.soportado {
				if len(out) != 0 {
					t.Fatalf("emisión parcial: %d clases", len(out))
				}
				if c.valido && !strings.Contains(err.Error(), "fase declarativa") {
					t.Fatalf("frontera no explícita: %v", err)
				}
				return
			}
			esperadas := map[string]formaDeclaracionFuente{}
			files, err := filepath.Glob(filepath.Join(d, "*.class"))
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range files {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				cf, err := readClassFull(b)
				if err != nil {
					t.Fatal(err)
				}
				esperadas[cf.Name] = formaFuenteDeclarativa(cf)
			}
			nuestras := map[string]formaDeclaracionFuente{}
			for _, emitida := range out {
				cf, err := readClassFull(emitida.datos)
				if err != nil {
					t.Fatal(err)
				}
				nuestras[cf.Name] = formaFuenteDeclarativa(cf)
			}
			if !reflect.DeepEqual(esperadas, nuestras) {
				t.Fatalf("metadatos declarativos difieren\njavac=%+v\napkc=%+v", esperadas, nuestras)
			}
		})
	}
}
