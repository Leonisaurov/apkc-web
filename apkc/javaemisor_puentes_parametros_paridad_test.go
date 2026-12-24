//go:build !js

package main

import (
	"archive/zip"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Compara los operandos semánticos, no los números propios de cada pool.
func codigoPuenteNormalizado(t *testing.T, c classFull, m classMethod) []string {
	t.Helper()
	ins, err := walkJvmCode(m.Code)
	if err != nil {
		t.Fatal(err)
	}
	p := poolIndex{c.p}
	var resultado []string
	for _, in := range ins {
		switch in.op {
		case opCheckcast:
			resultado = append(resultado, fmt.Sprintf("%02x:%s", in.op, p.classDescriptor(int(binary.BigEndian.Uint16(in.ops)))))
		case opInvokevirt:
			o, n, d, _ := p.refOf(int(binary.BigEndian.Uint16(in.ops)))
			resultado = append(resultado, fmt.Sprintf("%02x:%s.%s%s", in.op, o, n, d))
		default:
			resultado = append(resultado, fmt.Sprintf("%02x:%x", in.op, in.ops))
		}
	}
	return resultado
}

func TestPuentesParametrosContraJavacYJVM(t *testing.T) {
	javac := javac17Exigido(t)
	java := filepath.Join(filepath.Dir(javac), "java")
	raiz := t.TempDir()
	src, lib, ref, ours := filepath.Join(raiz, "src"), filepath.Join(raiz, "lib"), filepath.Join(raiz, "ref"), filepath.Join(raiz, "ours")
	for _, d := range []string{src, lib, ref, ours} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	fuentes := map[string]string{
		"Wide":        "public interface Wide<T>{T f(T a,long b,double c,T d);}",
		"Sink":        "public interface Sink<T>{void take(T s);}",
		"ArrayLike":   "public interface ArrayLike<T>{int size(T a);}",
		"Num":         "public class Num{}",
		"MyNum":       "public class MyNum extends Num{}",
		"Bound":       "public interface Bound<T extends Num>{T choose(T x);}",
		"GenericBase": "public class GenericBase<T>{public T exchange(T x){return x;}}",
		"Supply":      "public interface Supply<T>{T value();}",
		"ReadLong":    "public interface ReadLong<T>{long read(T x);}",
	}
	args := []string{"--release", "8", "-g:lines,source", "-d", lib}
	for n, s := range fuentes {
		ruta := filepath.Join(src, n+".java")
		if err := os.WriteFile(ruta, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, ruta)
	}
	if out, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("JAR fixture javac: %v\n%s", err, out)
	}
	jar := filepath.Join(raiz, "interfaces.jar")
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for n := range fuentes {
		b, err := os.ReadFile(filepath.Join(lib, "p", n+".class"))
		if err != nil {
			t.Fatal(err)
		}
		w, err := z.Create("p/" + n + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(src, "S.java")
	if err := os.WriteFile(ruta, []byte(fuentePuenteParametros), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(javac, "--release", "8", "-g:lines,source", "-classpath", lib, "-d", ref, ruta).CombinedOutput(); err != nil {
		t.Fatalf("javac S: %v\n%s", err, out)
	}
	cs, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuentePuenteParametros}}, []string{jarConstantesAlias(t), jar})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 {
		t.Fatal("clases", len(cs))
	}
	b, err := os.ReadFile(filepath.Join(ref, "S.class"))
	if err != nil {
		t.Fatal(err)
	}
	referencia, err := readClassFull(b)
	if err != nil {
		t.Fatal(err)
	}
	generado, err := readClassFull(cs[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range firmasPuentesParametros {
		t.Run(p.nombre, func(t *testing.T) {
			g, r := formaPuente(t, generado, p), formaPuente(t, referencia, p)
			gc, rc := codigoPuenteNormalizado(t, generado, g), codigoPuenteNormalizado(t, referencia, r)
			if !reflect.DeepEqual(gc, rc) {
				t.Fatalf("código puente: APKC %v; javac %v", gc, rc)
			}
			if !reflect.DeepEqual(g.Lines, r.Lines) {
				t.Fatalf("líneas puente: APKC %v; javac %v", g.Lines, r.Lines)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(ours, "S.class"), cs[0].datos, 0644); err != nil {
		t.Fatal(err)
	}
	// Una clase puede incorporar una interfaz mediante un método que ya
	// heredaba. El puente debe invocarlo virtualmente y seguir despachando
	// si una subclase concreta lo sobrescribe.
	heredada := `class HBase { public String f(String a,long b,double c,String d){return "base";} }
class H extends HBase implements p.Wide<String>{}
class HChild extends H {public String f(String a,long b,double c,String d){return "child";}}`
	hr := filepath.Join(src, "H.java")
	if err := os.WriteFile(hr, []byte(heredada), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(javac, "--release", "8", "-classpath", lib, "-d", ref, hr).CombinedOutput(); err != nil {
		t.Fatalf("javac H: %v\n%s", err, out)
	}
	hs, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "H.java", contenido: heredada}}, []string{jarConstantesAlias(t), jar})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hs {
		if err := os.WriteFile(filepath.Join(ours, h.interno+".class"), h.datos, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Sobrescritura de un miembro concreto de superclase genérica.
	ks := `public class K extends p.GenericBase<String>{public String exchange(String x){return "override";}}`
	kr := filepath.Join(src, "K.java")
	if err := os.WriteFile(kr, []byte(ks), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(javac, "--release", "8", "-g:lines,source", "-classpath", lib, "-d", ref, kr).CombinedOutput(); err != nil {
		t.Fatalf("javac K: %v\n%s", err, out)
	}
	kcs, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "K.java", contenido: ks}}, []string{jarConstantesAlias(t), jar})
	if err != nil {
		t.Fatal(err)
	}
	if len(kcs) != 1 {
		t.Fatal("clases K", len(kcs))
	}
	gc, err := readClassFull(kcs[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	kb, err := os.ReadFile(filepath.Join(ref, "K.class"))
	if err != nil {
		t.Fatal(err)
	}
	rc, err := readClassFull(kb)
	if err != nil {
		t.Fatal(err)
	}
	pk := firmaPuenteMedida{"exchange", "(Ljava/lang/Object;)Ljava/lang/Object;", "(Ljava/lang/String;)Ljava/lang/String;", 2, 2, 1}
	gm, rm := formaPuente(t, gc, pk), formaPuente(t, rc, pk)
	if !reflect.DeepEqual(codigoPuenteNormalizado(t, gc, gm), codigoPuenteNormalizado(t, rc, rm)) {
		t.Fatal("puente de superclase distinto")
	}
	if err := os.WriteFile(filepath.Join(ours, "K.class"), kcs[0].datos, 0644); err != nil {
		t.Fatal(err)
	}
	mala := `public class K extends p.GenericBase<String>{public Object exchange(Object x){return x;}}`
	if err := os.WriteFile(kr, []byte(mala), 0644); err != nil {
		t.Fatal(err)
	}
	if _, e := exec.Command(javac, "--release", "8", "-classpath", lib, "-d", ref, kr).CombinedOutput(); e == nil {
		t.Fatal("javac acepta colisión de superclase inesperada")
	}
	if salida, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "K.java", contenido: mala}}, []string{jarConstantesAlias(t), jar}); e == nil || len(salida) != 0 {
		t.Fatal("APKC acepta colisión de superclase inesperada")
	}
	// Sólo se ejecuta una sonda propia, sin archivos o servicios externos.
	// El despacho se fuerza por el descriptor BORRADO de cada interfaz.
	runner := `public class Runner {
 public static void main(String[] args) {
  S s=new S();
  p.Wide<String> w=s;
  if(!"last".equals(w.f("first",7L,3.0,"last"))) throw new AssertionError("wide");
  p.Sink<String> sink=s; sink.take("ok"); if(s.hits!=1) throw new AssertionError("sink");
  p.ArrayLike<String[]> arr=s; if(arr.size(new String[]{"a","b"})!=2) throw new AssertionError("array");
  p.Bound<p.MyNum> b=s; p.MyNum v=new p.MyNum(); if(b.choose(v)!=v) throw new AssertionError("bound");
  p.Supply<String> supply=s; if(!"value".equals(supply.value())) throw new AssertionError("return bridge");
  p.ReadLong<String> lr=s; if(lr.read("ok")!=42L) throw new AssertionError("long return");
  p.Wide<String> h=new H(); if(!"base".equals(h.f("a",1L,2.0,"b"))) throw new AssertionError("inherited");
  h=new HChild(); if(!"child".equals(h.f("a",1L,2.0,"b"))) throw new AssertionError("override");
  p.GenericBase<String> g=new K(); if(!"override".equals(g.exchange("x"))) throw new AssertionError("concrete superclass");
  try { ((p.GenericBase)g).exchange(Integer.valueOf(9)); throw new AssertionError("missing superclass cast"); } catch(ClassCastException ok){}
  try { ((p.Wide)w).f(Integer.valueOf(1),7L,3.0,"last"); throw new AssertionError("missing cast"); } catch(ClassCastException ok){}
  try { ((p.Sink)sink).take(Integer.valueOf(2)); throw new AssertionError("missing cast void"); } catch(ClassCastException ok){}
  try { ((p.ArrayLike)arr).size(new Object[2]); throw new AssertionError("missing cast array"); } catch(ClassCastException ok){}
  try { ((p.Bound)b).choose(new p.Num()); throw new AssertionError("missing cast bound"); } catch(ClassCastException ok){}
  try { ((p.ReadLong)lr).read(Integer.valueOf(3)); throw new AssertionError("missing cast long"); } catch(ClassCastException ok){}
  if(s.hits!=1) throw new AssertionError("body called before cast");
  System.out.println("9 despachos y 6 casts comprobados");
 }
}`
	rr := filepath.Join(src, "Runner.java")
	if err := os.WriteFile(rr, []byte(runner), 0644); err != nil {
		t.Fatal(err)
	}
	cp := strings.Join([]string{ref, lib}, string(os.PathListSeparator))
	if out, err := exec.Command(javac, "--release", "8", "-classpath", cp, "-d", ours, rr).CombinedOutput(); err != nil {
		t.Fatalf("runner javac: %v\n%s", err, out)
	}
	cp = strings.Join([]string{ours, lib}, string(os.PathListSeparator))
	out, err := exec.Command(java, "-Xverify:all", "-cp", cp, "Runner").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "9 despachos y 6 casts comprobados") {
		t.Fatalf("JVM: %v\n%s", err, out)
	}
	t.Log(string(out))
}
