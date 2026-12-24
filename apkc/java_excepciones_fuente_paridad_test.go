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

func jarExcepcionesFuenteMedidas(t *testing.T, javac string) (string, string) {
	t.Helper()
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{
		"Lib":      `package p; public class Lib {public Lib() throws java.io.IOException {} public static void read() throws java.io.IOException {} public static void unchecked() throws RuntimeException {} public static void fatal() throws Error {} public static <X extends Throwable> String get(Producer<? extends X> p) throws X {return null;} public static <X extends Exception> void sneaky() throws X {}}`,
		"Producer": `package p; public interface Producer<T> {T get();}`,
		"Res":      `package p; public class Res implements AutoCloseable {public void close() throws java.io.IOException {}}`,
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	jar := filepath.Join(root, "exceptions.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	agregar := func(n string, b []byte) {
		w, err := z.Create(n + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	for n, s := range map[string]string{"java/lang/Throwable": "java/lang/Object", "java/lang/Exception": "java/lang/Throwable", "java/io/IOException": "java/lang/Exception", "java/lang/RuntimeException": "java/lang/Exception", "java/lang/Error": "java/lang/Throwable"} {
		agregar(n, (classFixture{name: n, super: s, access: accPublic | accSuper}).bytes())
	}
	agregar("java/lang/AutoCloseable", (classFixture{name: "java/lang/AutoCloseable", super: "java/lang/Object", access: accPublic | accInterface | accAbstract, methods: []memberFixture{{name: "close", descriptor: "()V", access: accPublic | accAbstract, exceptions: []string{"java/lang/Exception"}}}}).bytes())
	for n := range fuentes {
		b, err := os.ReadFile(filepath.Join(lib, "p", n+".class"))
		if err != nil {
			t.Fatal(err)
		}
		agregar("p/"+n, b)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return lib, jar
}

// Compare selected invocation owner/name/descriptor, not constant-pool index
// or catch lowering offsets. Includes exact Exceptions attributes per method.
func formaInvocacionesExcepciones(t *testing.T, c classFull) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, m := range c.Methods {
		ins, err := walkJvmCode(m.Code)
		if err != nil {
			t.Fatal(err)
		}
		r := []string{fmt.Sprintf("throws:%v", m.Thrown)}
		for _, in := range ins {
			if in.op != opInvokevirt && in.op != opInvokespec && in.op != opInvokestat && in.op != opInvointf {
				continue
			}
			if len(in.ops) < 2 {
				t.Fatal("invoke without reference")
			}
			own, n, d, _ := (poolIndex{p: c.p}).refOf(int(in.ops[0])<<8 | int(in.ops[1]))
			if own == "Lp/Lib;" || own == "Ljava/util/Optional;" || own == "LS;" {
				r = append(r, fmt.Sprintf("%02x:%s.%s%s", in.op, own, n, d))
			}
		}
		out[m.Name+m.Desc] = r
	}
	return out
}

func TestExcepcionesComprobadasContraJavac17(t *testing.T) {
	j := javac17Exigido(t)
	lib, jar := jarExcepcionesFuenteMedidas(t, j)
	rutas := []string{jarConstantesAlias(t), jar}
	casos := []struct {
		nombre, fuente string
		valido         bool
	}{
		{"checked_bad", `class S { void f(){p.Lib.read();}}`, false},
		{"checked_declared", `class S { void f() throws java.io.IOException{p.Lib.read();}}`, true},
		{"checked_caught", `class S { void f(){try{p.Lib.read();}catch(java.io.IOException e){}}}`, true},
		{"wrong_catch", `class S { void f(){try{p.Lib.read();}catch(RuntimeException e){}}}`, false},
		{"catch_body", `class S { void f(){try{p.Lib.read();}catch(java.io.IOException e){p.Lib.read();}}}`, false},
		{"finally_body", `class S { void f(){try{p.Lib.read();}catch(java.io.IOException e){}finally{p.Lib.read();}}}`, false},
		{"own_bad", `class S { void read() throws java.io.IOException{} void f(){read();}}`, false},
		{"own_declared", `class S { void read() throws java.io.IOException{} void f() throws java.io.IOException {read();}}`, true},
		{"unchecked", `class S { void f(){p.Lib.unchecked();p.Lib.fatal();}}`, true},
		{"new_bad", `class S {void f(){new p.Lib();}}`, false},
		{"new_declared", `class S {void f() throws java.io.IOException{new p.Lib();}}`, true},
		{"implicit_super_bad", `class S extends p.Lib {}`, false},
		{"explicit_super_good", `class S extends p.Lib {S() throws java.io.IOException{super();}}`, true},
		{"direct_throw_bad", `class S { void f(java.io.IOException e){throw e;}}`, false},
		{"direct_throw_declared", `class S {void f(java.io.IOException e) throws java.io.IOException{throw e;}}`, true},
		{"direct_throw_caught", `class S {void f(java.io.IOException e){try{throw e;}catch(java.io.IOException x){}}}`, true},
		{"direct_unchecked", `class S {void f(RuntimeException e){throw e;}}`, true},
		{"direct_error", `class S {void f(Error e){throw e;}}`, true},
		{"direct_null", `class S {void f(){throw null;}}`, true},
		{"direct_string", `class S {void f(String e){throw e;}}`, false},
		{"resource_bad", `class S {void f(){try(p.Res r=new p.Res()) {}}}`, false},
		{"resource_declared", `class S {void f() throws java.io.IOException{try(p.Res r=new p.Res()) {}}}`, true},
		{"generic_bad", `class S {String f(p.Producer<java.io.IOException> x){return p.Lib.get(x);}}`, false},
		{"generic_declared", `class S {String f(p.Producer<java.io.IOException> x) throws java.io.IOException{return p.Lib.get(x);}}`, true},
		{"generic_caught", `class S {String f(p.Producer<java.io.IOException> x){try{return p.Lib.get(x);}catch(java.io.IOException e){return null;}}}`, true},
		{"generic_unchecked", `class S {String f(p.Producer<RuntimeException> x){return p.Lib.get(x);}}`, true},
		{"generic_bad_bound", `class S {String f(p.Producer<String> x){return p.Lib.get(x);}}`, false},
		{"generic_unconstrained", `class S {void f(){p.Lib.sneaky();}}`, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			p := filepath.Join(d, "S.java")
			if err := os.WriteFile(p, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, jerr := exec.Command(j, "--release", "8", "-cp", lib, "-d", d, p).CombinedOutput()
			if (jerr == nil) != c.valido {
				t.Fatalf("oráculo javac: %v %s", jerr, b)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.valido {
				t.Fatalf("aceptación esperada=%v err=%v", c.valido, err)
			}
			if err != nil {
				if len(out) != 0 {
					t.Fatalf("emisión parcial: %d", len(out))
				}
				if c.nombre != "direct_string" && c.nombre != "generic_bad_bound" && !strings.Contains(err.Error(), "excepción") && !strings.Contains(err.Error(), "throws") {
					t.Fatalf("rechazo no comprobado: %v", err)
				}
				return
			}
			if len(out) != 1 {
				t.Fatalf("clases: %d", len(out))
			}
			ref, err := os.ReadFile(filepath.Join(d, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			cf, err := readClassFull(ref)
			if err != nil {
				t.Fatal(err)
			}
			mia, err := readClassFull(out[0].datos)
			if err != nil {
				t.Fatal(err)
			}
			if a, b := formaInvocacionesExcepciones(t, cf), formaInvocacionesExcepciones(t, mia); !reflect.DeepEqual(a, b) {
				t.Fatalf("enlace/throws javac=%v apkc=%v", a, b)
			}
		})
	}
}

// Real private API29 SDK witness: optional external artifact, never packaged.
func TestOptionalExcepcionesSDKPrivado(t *testing.T) {
	sdk := os.Getenv("APKC_CHECKED_SDK_JAR")
	if sdk == "" {
		t.Skip("SDK privado API29 no configurado")
	}
	j := javac17Exigido(t)
	casos := []struct {
		nombre, fuente string
		valido         bool
	}{
		{"optional_checked_bad", `class S {String f(java.util.Optional<String> value,java.util.function.Supplier<java.io.IOException> missing){return value.orElseThrow(missing);}}`, false},
		{"optional_declared", `class S {String f(java.util.Optional<String> value,java.util.function.Supplier<java.io.IOException> missing) throws java.io.IOException{return value.orElseThrow(missing);}}`, true},
		{"optional_caught", `class S {String f(java.util.Optional<String> value,java.util.function.Supplier<java.io.IOException> missing){try{return value.orElseThrow(missing);}catch(java.io.IOException e){return null;}}}`, true},
		{"optional_unchecked", `class S {String f(java.util.Optional<String> value,java.util.function.Supplier<RuntimeException> missing){return value.orElseThrow(missing);}}`, true},
		{"optional_bound_bad", `class S {String f(java.util.Optional<String> value,java.util.function.Supplier<String> missing){return value.orElseThrow(missing);}}`, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			p := filepath.Join(d, "S.java")
			if err := os.WriteFile(p, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, jerr := exec.Command(j, "-source", "8", "-target", "8", "-Xlint:-options", "-proc:none", "-bootclasspath", sdk, "-d", d, p).CombinedOutput()
			if (jerr == nil) != c.valido {
				t.Fatalf("oráculo javac SDK: %v %s", jerr, b)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, []string{sdk})
			if (err == nil) != c.valido {
				t.Fatalf("aceptación esperada=%v err=%v", c.valido, err)
			}
			if err != nil {
				if len(out) != 0 {
					t.Fatal("clases tras rechazo")
				}
				return
			}
			ref, err := os.ReadFile(filepath.Join(d, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			cf, err := readClassFull(ref)
			if err != nil {
				t.Fatal(err)
			}
			mia, err := readClassFull(out[0].datos)
			if err != nil {
				t.Fatal(err)
			}
			if a, b := formaInvocacionesExcepciones(t, cf), formaInvocacionesExcepciones(t, mia); !reflect.DeepEqual(a, b) {
				t.Fatalf("enlace/throws javac=%v apkc=%v", a, b)
			}
		})
	}
}
