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

// Actual Javac-generated signatures and a real SDK: no hand-authored
// fake Optional, List, or generic method declaration.
var fixturesAdaptacionArgumentos = map[string]string{
	"Source":     `public interface Source<T>{T next();}`,
	"Sink":       `public interface Sink<T>{T take(T x);void push(T x);T with(T x,int counter);}`,
	"StringSink": `public abstract class StringSink implements Sink<String>{}`,
	"Util":       `public class Util{public static int count;public static int tick(){return ++count;}public static <T> T id(T x){return x;}public static <T> T choose(T x,T y){return x;}public static <T extends CharSequence> T seq(T x){return x;}}`,
	"Overloads":  `public class Overloads{public static Object take(Object x){return x;}public static String take(String x){return x;}}`,
}

var casosAdaptacionArgumentos = []struct {
	nombre, fuente string
	acepta         bool
}{
	{"optional_string", `import java.util.*; class S {static String call(Iterator<String> a,Optional<String> b){return b.orElse(a.next());}}`, true},
	{"optional_raw", `import java.util.*; class S {static Object call(Iterator<String> a,Optional b){return b.orElse(a.next());}}`, true},
	{"optional_object", `import java.util.*; class S {static Object call(Iterator<String> a,Optional<Object> b){return b.orElse(a.next());}}`, true},
	{"optional_iface", `import java.util.*; class S {static CharSequence call(Iterator<String> a,Optional<CharSequence> b){return b.orElse(a.next());}}`, true},
	{"optional_mismatch", `import java.util.*; class S {static String call(Iterator<Integer> a,Optional<String> b){return b.orElse(a.next());}}`, false},
	{"optional_direct", `import java.util.*; class S {static String call(String a,Optional<String> b){return b.orElse(a);}}`, true},
	{"optional_raw_producer_bad", `import java.util.*; class S {static String call(Iterator a,Optional<String> b){return b.orElse(a.next());}}`, false},
	{"optional_capture_source", `import java.util.*; class S {static String call(Iterator<? extends String> a,Optional<String> b){return b.orElse(a.next());}}`, true},
	{"list_boolean", `import java.util.*; class S {static boolean call(Iterator<String> a,List<String> b){return b.add(a.next());}}`, true},
	{"list_super", `import java.util.*; class S {static boolean call(Iterator<String> a,List<? super String> b){return b.add(a.next());}}`, true},
	{"list_raw", `import java.util.*; class S {static boolean call(Iterator<String> a,List b){return b.add(a.next());}}`, true},
	{"list_iface", `import java.util.*; class S {static boolean call(Iterator<String> a,List<CharSequence> b){return b.add(a.next());}}`, true},
	{"list_mismatch", `import java.util.*; class S {static boolean call(Iterator<Integer> a,List<String> b){return b.add(a.next());}}`, false},
	{"source_string_sink", `class S {static String call(b.Source<String> a,b.Sink<String> b){return b.take(a.next());}}`, true},
	{"source_raw_sink", `class S {static Object call(b.Source<String> a,b.Sink b){return b.take(a.next());}}`, true},
	{"source_void_sink", `class S {static void call(b.Source<String> a,b.Sink<String> b){b.push(a.next());}}`, true},
	{"source_inherited_sink", `class S {static String call(b.Source<String> a,b.StringSink b){return b.take(a.next());}}`, true},
	{"source_nested_list", `import java.util.List; class S {static List<String> call(b.Source<List<String>> a,b.Sink<List<String>> b){return b.take(a.next());}}`, true},
	{"source_nested_bad", `import java.util.List; class S {static List<String> call(b.Source<List<Integer>> a,b.Sink<List<String>> b){return b.take(a.next());}}`, false},
	{"source_array", `class S {static String[] call(b.Source<String[]> a,b.Sink<String[]> b){return b.take(a.next());}}`, true},
	{"source_order", `class S {static String call(b.Source<String> a,b.Sink<String> sink){return sink.with(a.next(),b.Util.tick());}}`, true},
	{"static_inferred", `class S {static String call(b.Source<String> a){return b.Util.id(a.next());}}`, true},
	{"static_inferred_object", `class S {static Object call(b.Source<String> a){return b.Util.id(a.next());}}`, true},
	{"static_explicit_string", `class S {static String call(b.Source<String> a){return b.Util.<String>id(a.next());}}`, true},
	{"static_explicit_object", `class S {static Object call(b.Source<String> a){return b.Util.<Object>id(a.next());}}`, true},
	{"static_choose_same", `class S {static String call(b.Source<String> a){return b.Util.choose(a.next(),"x");}}`, true},
	{"static_choose_object", `class S {static Object call(b.Source<String> a){return b.Util.choose(a.next(),new Object());}}`, true},
	{"static_bounded", `class S {static CharSequence call(b.Source<String> a){return b.Util.seq(a.next());}}`, true},
	{"ordinary_overload", `class S {static String call(b.Source<String> a){return b.Overloads.take(a.next());}}`, true},
}

const fuenteRunnerOptional = `import java.util.*;
public class RunnerOptional {
 public static void main(String[] ignored) {
  @SuppressWarnings({"rawtypes","unchecked"}) Iterator<String> polluted=(Iterator)Collections.singletonList(42).iterator();
  try {
   S.call(polluted, Optional.of("present"));
   throw new AssertionError("erased call accepted polluted value before Optional.orElse");
  } catch (ClassCastException correct) {
   System.out.println("polluted value rejected at String argument adaptation");
  }
  if (!S.call(Collections.singletonList("fallback").iterator(),Optional.empty()).equals("fallback")) throw new AssertionError();
  System.out.println("ordinary typed value intact");
 }
}
`

const fuenteRunnerOrder = `import b.*;
public class RunnerOrder {
 public static void main(String[] ignored) {
  final int[] invoked={0};
  Source raw=()->Integer.valueOf(42);
  @SuppressWarnings("unchecked") Source<String> polluted=(Source<String>)raw;
  Sink<String> sink=new Sink<String>() {
   public String take(String x){invoked[0]++;return x;}
   public void push(String x){invoked[0]++;}
   public String with(String x,int counter){invoked[0]++;return x;}
  };
  Util.count=0;
  try { S.call(polluted,sink);throw new AssertionError("expected checkcast"); }
  catch(ClassCastException correct){
   if(Util.count!=0||invoked[0]!=0)throw new AssertionError("later argument or invocation ran before adaptation");
  }
  if(!S.call(()->"ok",sink).equals("ok")||Util.count!=1||invoked[0]!=1)throw new AssertionError("ordinary evaluation order");
  System.out.println("argument adaptation stops later evaluation; typed path runs once");
 }
}
`

func fixtureAdaptacionArgumentos(t *testing.T, javac string) (string, string) {
	t.Helper()
	d := t.TempDir()
	lib := filepath.Join(d, "lib")
	if e := os.MkdirAll(lib, 0755); e != nil {
		t.Fatal(e)
	}
	args := []string{"--release", "8", "-g:lines,source", "-d", lib}
	for n, s := range fixturesAdaptacionArgumentos {
		p := filepath.Join(d, n+".java")
		if e := os.WriteFile(p, []byte("package b; "+s), 0644); e != nil {
			t.Fatal(e)
		}
		args = append(args, p)
	}
	if b, e := exec.Command(javac, args...).CombinedOutput(); e != nil {
		t.Fatalf("fixture javac: %v %s", e, b)
	}
	jar := filepath.Join(d, "fixture.jar")
	f, e := os.Create(jar)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for n := range fixturesAdaptacionArgumentos {
		ruta := "b/" + n + ".class"
		b, e := os.ReadFile(filepath.Join(lib, ruta))
		if e != nil {
			t.Fatal(e)
		}
		w, e := z.Create(ruta)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	if e := f.Close(); e != nil {
		t.Fatal(e)
	}
	return lib, jar
}

// Compare the actual sequence of invocation and checkcast operands. A
// cast after an outer invoke does not count as one before its argument;
// the Methodref remains erased even when this argument is adapted.
func eventosAdaptacionArgumentos(t *testing.T, cf classFull) []string {
	t.Helper()
	m, ok := buscaMetodo(cf, "call")
	if !ok {
		t.Fatal("sin call")
	}
	ins, e := walkJvmCode(m.Code)
	if e != nil {
		t.Fatal(e)
	}
	p := poolIndex{cf.p}
	var r []string
	for _, i := range ins {
		switch i.op {
		case opCheckcast:
			r = append(r, "cast:"+p.classDescriptor(int(binary.BigEndian.Uint16(i.ops))))
		case 0xb6, 0xb7, 0xb8, 0xb9:
			o, n, d, iface := p.refOf(int(binary.BigEndian.Uint16(i.ops)))
			r = append(r, fmt.Sprintf("%02x:%s.%s%s:%v", i.op, o, n, d, iface))
		}
	}
	return r
}

func TestAdaptacionArgumentosGenericosContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	sdk := jarDelSDKExigido(t)
	lib, jar := fixtureAdaptacionArgumentos(t, javac)
	cp := []string{sdk, jar}
	for _, c := range casosAdaptacionArgumentos {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			src := filepath.Join(d, "S.java")
			if e := os.WriteFile(src, []byte(c.fuente), 0644); e != nil {
				t.Fatal(e)
			}
			if b, e := exec.Command(javac, "--release", "8", "-g:lines,source", "-cp", lib, "-d", d, src).CombinedOutput(); (e == nil) != c.acepta {
				t.Fatalf("oráculo Javac esperado %v: %v %s", c.acepta, e, b)
			}
			ours, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, cp)
			if (e == nil) != c.acepta {
				t.Fatalf("APKC acepta esperado %v: %v", c.acepta, e)
			}
			if !c.acepta {
				if len(ours) != 0 {
					t.Fatalf("emisión parcial: %d", len(ours))
				}
				return
			}
			if len(ours) != 1 {
				t.Fatalf("clases %d", len(ours))
			}
			b, e := os.ReadFile(filepath.Join(d, "S.class"))
			if e != nil {
				t.Fatal(e)
			}
			ref, e := readClassFull(b)
			if e != nil {
				t.Fatal(e)
			}
			g, e := readClassFull(ours[0].datos)
			if e != nil {
				t.Fatal(e)
			}
			a, w := eventosAdaptacionArgumentos(t, ref), eventosAdaptacionArgumentos(t, g)
			if !reflect.DeepEqual(a, w) {
				t.Fatalf("Javac=%v APKC=%v", a, w)
			}
			// Execute only the two runtime witnesses: real Optional.of(...) and a
			// side-effecting later argument. Heap pollution is intentionally local.
			runner, fuente, esperado := "", "", ""
			switch c.nombre {
			case "optional_string":
				runner, fuente, esperado = "RunnerOptional", fuenteRunnerOptional, "polluted value rejected"
			case "source_order":
				runner, fuente, esperado = "RunnerOrder", fuenteRunnerOrder, "argument adaptation stops later evaluation"
			}
			if runner != "" {
				p := filepath.Join(d, runner+".java")
				if e := os.WriteFile(p, []byte(fuente), 0644); e != nil {
					t.Fatal(e)
				}
				cl := d + string(os.PathListSeparator) + lib
				if b, e := exec.Command(javac, "--release", "8", "-cp", cl, "-d", d, p).CombinedOutput(); e != nil {
					t.Fatalf("runner javac: %v %s", e, b)
				}
				java := filepath.Join(filepath.Dir(javac), "java")
				if b, e := exec.Command(java, "-cp", cl, runner).CombinedOutput(); e != nil || !strings.Contains(string(b), esperado) {
					t.Fatalf("JVM referencia: %v %s", e, b)
				}
				if e := os.WriteFile(filepath.Join(d, "S.class"), ours[0].datos, 0644); e != nil {
					t.Fatal(e)
				}
				if b, e := exec.Command(java, "-cp", cl, runner).CombinedOutput(); e != nil || !strings.Contains(string(b), esperado) {
					t.Fatalf("JVM APKC: %v %s", e, b)
				} else {
					t.Logf("JVM APKC: %s", b)
				}
			}
		})
	}
}
