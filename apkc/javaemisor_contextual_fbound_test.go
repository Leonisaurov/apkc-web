//go:build !js

package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInferenciaRetornoContextualConCota(t *testing.T) {
	j := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{
		"Box":      "public interface Box<T>{}",
		"Self":     "public interface Self<T>{}",
		"A":        "public class A implements Self<A>{}",
		"B":        "public class B implements Self<B>{}",
		"Wrong":    "public class Wrong implements Self<A>{}",
		"Pair":     "public interface Pair<A,B>{}",
		"Sink":     "public interface Sink<T,A,R>{}",
		"Source":   "public interface Source<T>{ <R,A>R collect(Sink<? super T,A,R> c); }",
		"SubBox":   "public interface SubBox<T> extends Box<T>{}",
		"Read":     "public interface Read<T>{}",
		"ReadSub":  "public interface ReadSub<T> extends Read<T>{}",
		"Provider": "public interface Provider<T>{}",
		"Factory": `public class Factory {
          public static <T> Box<T> one(T x){return null;}
          public static <T> Box<T> pair(T x,T y){return null;}
          public static <T extends Self<T>> Box<T> bound(T x){return null;}
          public static <T extends Self<T>> Box<T> pairBound(T x,T y){return null;}
          public static <T> Pair<T,A> count(){return null;}
          public static <T> Pair<T,Box<T>> empty(){return null;}
          public static <T extends Self<T>> Box<T> boundedEmpty(){return null;}
          public static <T> Box<T> only(T x){return null;}
          public static <T> T id(T x){return x;}
          public static <T> Sink<T,?,Box<T>> sink(){return null;}
          public static <T> Sink<T,?,SubBox<T>> subsink(){return null;}
          public static <T> Box<T> read(Read<? extends T> r){return null;}
          public static <T> Box<T> provide(Provider<? extends Read<T>> p){return null;}
          public static <T> Box<T> boxed(Read<T> p){return null;}
          public static <T> void copy(Read<? super T> d,Read<? extends T> s){}
          public static <T> void accept(Read<? super T> d){}
          public static <T> Box<T> fromSuper(Read<? super T> d){return null;}
          public static <T> void provideSuper(Provider<? super Read<T>> p,T x){}
          public static <T> Box<T> arrayBox(T[] x){return null;}
          public static <T> T[] arrayCopy(T[] x){return x;}
          public static <T extends Self<T>> void boundArray(T[] x){}
          @SafeVarargs public static <T> Box<T> pack(T... x){return null;}




        }`,
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, e := exec.Command(j, args...).CombinedOutput(); e != nil {
		t.Fatalf("fixture javac: %v %s", e, b)
	}
	jar := filepath.Join(root, "fixture.jar")
	f, e := os.Create(jar)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for n := range fuentes {
		src := filepath.Join(lib, "p", n+".class")
		b, e := os.ReadFile(src)
		if e != nil {
			t.Fatal(e)
		}
		w, e := z.Create("p/" + n + ".class")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		n, s string
		ok   bool
	}{
		{"directa", "p.Box<String> f(String x){return p.Factory.one(x);}", true},
		{"objetivo_amplia", "p.Box<Object> f(String x){return p.Factory.one(x);}", true},
		{"invariante_bad", "p.Box<p.A> f(String x){return p.Factory.one(x);}", false},
		{"null_objetivo", "p.Box<String> f(){return p.Factory.one(null);}", true},
		{"pair_lub_objetivo", "p.Box<Object> f(String x,p.A y){return p.Factory.pair(x,y);}", true},
		{"pair_bad", "p.Box<String> f(String x,p.A y){return p.Factory.pair(x,y);}", false},
		{"wild_upper", "p.Box<? extends Object> f(String x){return p.Factory.one(x);}", true},
		{"wild_upper_bad", "p.Box<? extends p.A> f(String x){return p.Factory.one(x);}", false},
		{"wild_lower", "p.Box<? super String> f(String x){return p.Factory.one(x);}", true},
		{"wild_lower_null", "p.Box<? super String> f(){return p.Factory.one(null);}", true},
		{"bound_good", "p.Box<p.A> f(p.A x){return p.Factory.bound(x);}", true},
		{"bound_wrong_target", "p.Box<p.B> f(p.A x){return p.Factory.bound(x);}", false},
		{"bound_wrong_self", "p.Box<p.Wrong> f(p.Wrong x){return p.Factory.bound(x);}", false},
		{"bound_null_good", "p.Box<p.A> f(){return p.Factory.bound(null);}", true},
		{"bound_null_bad", "p.Box<p.Wrong> f(){return p.Factory.bound(null);}", false},
		{"bound_wildcard", "p.Box<?> f(p.A x){return p.Factory.bound(x);}", true},
		{"bound_pair", "p.Box<p.A> f(p.A x,p.A y){return p.Factory.pairBound(x,y);}", true},
		{"bound_pair_bad", "p.Box<?> f(p.A x,p.B y){return p.Factory.pairBound(x,y);}", false},
		{"target_only_fixed_good", "p.Pair<String,p.A> f(){return p.Factory.count();}", true},
		{"target_only_fixed_bad", "p.Pair<String,p.B> f(){return p.Factory.count();}", false},
		{"target_only_wild_bad", "p.Pair<?,p.B> f(){return p.Factory.count();}", false},
		{"target_only_wild_good", "p.Pair<?,p.A> f(){return p.Factory.count();}", true},
		{"target_only_nested_good", "p.Pair<String,p.Box<String>> f(){return p.Factory.empty();}", true},
		{"target_only_nested_bad", "p.Pair<String,p.Box<p.A>> f(){return p.Factory.empty();}", false},
		{"explicit_empty_good", "p.Pair<String,p.Box<String>> f(){return p.Factory.<String>empty();}", true},
		{"explicit_empty_bad", "p.Pair<String,p.Box<String>> f(){return p.Factory.<p.A>empty();}", false},
		{"explicit_bound_good", "p.Box<p.A> f(){return p.Factory.<p.A>boundedEmpty();}", true},
		{"explicit_bound_bad", "p.Box<p.Wrong> f(){return p.Factory.<p.Wrong>boundedEmpty();}", false},
		{"explicit_arg_good", "p.Box<Object> f(String x){return p.Factory.<Object>only(x);}", true},
		{"explicit_arg_bad", "p.Box<String> f(p.A x){return p.Factory.<String>only(x);}", false},
		{"explicit_arity_bad", "p.Pair<String,p.A> f(){return p.Factory.<String,p.A>count();}", false},
		{"explicit_primitive_bad", "p.Pair<String,p.A> f(){return p.Factory.<int>count();}", false},
		{"explicit_direct_return", "String f(String x){return p.Factory.<String>id(x);}", true},
		{"explicit_direct_return_bad", "String f(p.A x){return p.Factory.<p.A>id(x);}", false},
		{"poly_argument_good", "p.Box<String> f(p.Source<String> s){return s.collect(p.Factory.sink());}", true},
		{"poly_argument_bad", "p.Box<p.A> f(p.Source<String> s){return s.collect(p.Factory.sink());}", false},
		{"poly_explicit_good", "p.Box<String> f(p.Source<String> s){return s.collect(p.Factory.<String>sink());}", true},
		{"poly_explicit_bad", "p.Box<p.A> f(p.Source<String> s){return s.collect(p.Factory.<p.A>sink());}", false},
		{"direct_result_subtype", "p.Box<String> f(p.Source<String> s,p.Sink<String,p.A,p.SubBox<String>> c){return s.collect(c);}", true},
		{"poly_wild_upper", "p.Box<? extends Object> f(p.Source<String> s){return s.collect(p.Factory.sink());}", true},
		{"poly_wild_lower", "p.Box<? super String> f(p.Source<String> s){return s.collect(p.Factory.sink());}", true},
		{"poly_ancestor", "p.Box<String> f(p.Source<String> s){return s.collect(p.Factory.subsink());}", true},
		{"poly_ancestor_bad", "p.Box<p.A> f(p.Source<String> s){return s.collect(p.Factory.subsink());}", false},
		{"poly_fixed_good", "void sink(p.Sink<String,?,p.Box<String>> c){} void f(){sink(p.Factory.sink());}", true},
		{"poly_fixed_bad", "void sink(p.Sink<String,?,p.Box<String>> c){} void f(){sink(p.Factory.<p.A>sink());}", false},
		{"poly_wrong_receiver", "p.Box<String> f(p.Source<p.A> s){return s.collect(p.Factory.sink());}", false},
		{"nested_lower_dest_good", "p.Box<Object> f(p.Read<String> x){return p.Factory.read(x);}", true},
		{"nested_lower_dest_bad", "p.Box<p.A> f(p.Read<String> x){return p.Factory.read(x);}", false},
		{"nested_upper_generic_good", "p.Box<String> f(p.Provider<p.Read<String>> x){return p.Factory.provide(x);}", true},
		{"nested_upper_generic_invariant_bad", "p.Box<Object> f(p.Provider<p.Read<String>> x){return p.Factory.provide(x);}", false},
		{"nested_upper_capture_good", "p.Box<String> f(p.Provider<? extends p.Read<String>> x){return p.Factory.provide(x);}", true},
		{"nested_upper_capture_bad", "p.Box<p.A> f(p.Provider<? extends p.Read<String>> x){return p.Factory.provide(x);}", false},
		{"nested_upper_subtype_good", "p.Box<String> f(p.Provider<p.ReadSub<String>> x){return p.Factory.provide(x);}", true},
		{"nested_upper_subtype_bad", "p.Box<p.A> f(p.Provider<p.ReadSub<String>> x){return p.Factory.provide(x);}", false},
		{"nested_upper_unbounded_bad", "p.Box<String> f(p.Provider<?> x){return p.Factory.provide(x);}", false},
		{"nested_upper_lower_bad", "p.Box<String> f(p.Provider<? super p.Read<String>> x){return p.Factory.provide(x);}", false},
		{"nested_upper_raw_good", "p.Box<String> f(p.Provider x){return p.Factory.provide(x);}", true},
		{"nested_capture_dest_upper_good", "p.Box<? extends Object> f(p.Read<? extends String> x){return p.Factory.boxed(x);}", true},
		{"nested_capture_dest_lower_good", "p.Box<? super String> f(p.Read<? super String> x){return p.Factory.boxed(x);}", true},
		{"nested_capture_dest_upper_bad", "p.Box<? extends p.A> f(p.Read<? extends String> x){return p.Factory.boxed(x);}", false},
		{"nested_capture_dest_equality_bad", "p.Box<String> f(p.Read<? extends String> x){return p.Factory.boxed(x);}", false},
		{"copy_wildcards_good", "void f(p.Read<? super Object> d,p.Read<? extends String> s){p.Factory.copy(d,s);}", true},
		{"copy_unknown_capture_bad", "void f(p.Read<?> d,p.Read<String> s){p.Factory.copy(d,s);}", false},
		{"copy_upper_capture_bad", "void f(p.Read<? extends Object> d,p.Read<String> s){p.Factory.copy(d,s);}", false},
		{"only_unbounded_capture_good", "void f(p.Read<?> d){p.Factory.accept(d);}", true},
		{"only_upper_capture_good", "void f(p.Read<? extends String> d){p.Factory.accept(d);}", true},
		{"super_capture_return_upper_good", "p.Box<? extends String> f(p.Read<? extends String> d){return p.Factory.fromSuper(d);}", true},
		{"super_capture_return_equal_bad", "p.Box<String> f(p.Read<? extends String> d){return p.Factory.fromSuper(d);}", false},
		{"super_capture_return_any_good", "p.Box<?> f(p.Read<?> d){return p.Factory.fromSuper(d);}", true},
		{"super_capture_return_lower_bad", "p.Box<? super String> f(p.Read<? extends String> d){return p.Factory.fromSuper(d);}", false},

		{"upper_from_unbounded_good", "p.Box<Object> f(p.Read<?> d){return p.Factory.read(d);}", true},
		{"upper_from_unbounded_bad", "p.Box<String> f(p.Read<?> d){return p.Factory.read(d);}", false},
		{"upper_from_lower_good", "p.Box<Object> f(p.Read<? super String> d){return p.Factory.read(d);}", true},
		{"upper_from_lower_bad", "p.Box<String> f(p.Read<? super String> d){return p.Factory.read(d);}", false},
		{"nested_super_upper_bad", "void f(p.Provider<? extends p.Read<String>> d,String s){p.Factory.provideSuper(d,s);}", false},
		{"nested_super_valid", "void f(p.Provider<Object> d,String s){p.Factory.provideSuper(d,s);}", true},
		{"overload_erasure_bad", "void g(p.Box<String> x){} void g(p.Box<p.A> x){}", false},
		{"overload_erasure_return_bad", "String g(p.Box<String> x){return null;} Object g(p.Box<p.A> x){return null;}", false},
		{"overload_same_params_bad", "void g(String x){} void g(java.lang.String x){}", false},
		{"overload_return_only_bad", "String g(int x){return null;} Object g(int x){return null;}", false},
		{"overload_static_instance_bad", "static void g(String x){} void g(String x){}", false},
		{"overload_varargs_array_bad", "void g(String... x){} void g(String[] x){}", false},
		{"constructor_erasure_bad", "S(p.Box<String> x){} S(p.Box<p.A> x){}", false},
		{"overload_distinct_good", "void g(p.Box<String> x){} void g(p.SubBox<String> x){}", true},
		{"constructor_distinct_good", "S(p.Box<String> x){} S(p.SubBox<String> x){}", true},
		{"generic_array_box_good", "p.Box<String> f(String[] x){return p.Factory.arrayBox(x);}", true},
		{"generic_array_box_bad", "p.Box<p.A> f(String[] x){return p.Factory.arrayBox(x);}", false},
		{"generic_array_copy_good", "String[] f(String[] x){return p.Factory.arrayCopy(x);}", true},
		{"generic_array_copy_bad", "p.A[] f(String[] x){return p.Factory.arrayCopy(x);}", false},
		{"generic_array_copy_widen", "Object[] f(String[] x){return p.Factory.arrayCopy(x);}", true},
		{"generic_array_rank_good", "p.Box<String[]> f(String[][] x){return p.Factory.arrayBox(x);}", true},
		{"generic_array_rank_bad", "p.Box<String> f(String[][] x){return p.Factory.arrayBox(x);}", false},
		{"generic_array_primitive_element_good", "p.Box<int[]> f(int[][] x){return p.Factory.arrayBox(x);}", true},
		{"generic_array_primitive_element_bad", "p.Box<String[]> f(int[][] x){return p.Factory.arrayBox(x);}", false},
		{"generic_array_bound_good", "void f(p.A[] x){p.Factory.boundArray(x);}", true},
		{"generic_array_bound_bad", "void f(p.Wrong[] x){p.Factory.boundArray(x);}", false},
		{"generic_array_parameterized_good", "p.Box<p.Read<String>> f(p.Read<String>[] x){return p.Factory.arrayBox(x);}", true},
		{"generic_array_parameterized_bad", "p.Box<p.Read<p.A>> f(p.Read<String>[] x){return p.Factory.arrayBox(x);}", false},
		{"generic_array_wildcard_good", "p.Box<p.Read<?>> f(p.Read<?>[] x){return p.Factory.arrayBox(x);}", true},
		{"generic_array_wildcard_bad", "p.Box<p.Read<String>> f(p.Read<?>[] x){return p.Factory.arrayBox(x);}", false},
		{"generic_array_primitive_not_reference_bad", "p.Box<Object> f(int[] x){return p.Factory.arrayBox(x);}", false},
		{"varargs_context_string", `p.Box<String> f(){return p.Factory.pack("a","b");}`, true},
		{"varargs_context_object_homogeneous", `p.Box<Object> f(){return p.Factory.pack("a","b");}`, true},
		// The tiny synthetic classpath declares Object/String and fixture A,
		// not boxed Integer. Mixed boxing is measured separately on actual SDK JARs.
		{"varargs_context_object_mixed", `p.Box<Object> f(p.A a){return p.Factory.pack("a",a);}`, true},
		{"varargs_context_wild_upper", `p.Box<? extends Object> f(){return p.Factory.pack("a");}`, true},
		{"varargs_context_wild_any", `p.Box<?> f(){return p.Factory.pack("a");}`, true},
		{"varargs_context_explicit", `p.Box<String> f(){return p.Factory.<String>pack("a");}`, true},
		{"varargs_context_empty", `p.Box<String> f(){return p.Factory.pack();}`, true},
		{"varargs_context_primitive_array", `p.Box<int[]> f(int[] a){return p.Factory.pack(a);}`, true},
		{"varargs_context_primitive_pair", `p.Box<int[]> f(int[] a,int[] b){return p.Factory.pack(a,b);}`, true},
		{"varargs_context_primitive_object", `p.Box<Object> f(int[] a){return p.Factory.pack(a);}`, true},
		{"varargs_context_fixed_array", `p.Box<String> f(String[] a){return p.Factory.pack(a);}`, true},
		{"varargs_context_fixed_object", `p.Box<Object> f(String[] a){return p.Factory.pack(a);}`, true},
		{"varargs_context_fixed_null", `p.Box<String> f(){return p.Factory.pack((String[])null);}`, true},
		{"varargs_context_string_null", `p.Box<String> f(){return p.Factory.pack((String)null);}`, true},
		{"varargs_context_mixed_bad", `p.Box<String> f(p.A a){return p.Factory.pack("a",a);}`, false},
		{"varargs_context_wrong_bad", `p.Box<p.A> f(){return p.Factory.pack("a");}`, false},
		{"varargs_context_explicit_bad", `p.Box<Object> f(){return p.Factory.<String>pack("a");}`, false},
	}
	for _, c := range cases {
		t.Run(c.n, func(t *testing.T) {
			d := filepath.Join(root, c.n)
			if e := os.MkdirAll(d, 0755); e != nil {
				t.Fatal(e)
			}
			src := "public class S{ " + c.s + " }"
			p := filepath.Join(d, "S.java")
			if e := os.WriteFile(p, []byte(src), 0644); e != nil {
				t.Fatal(e)
			}
			b, jerr := exec.Command(j, "--release", "8", "-cp", lib, "-d", d, p).CombinedOutput()
			if (jerr == nil) != c.ok {
				t.Fatalf("javac esperado=%v: %v %s", c.ok, jerr, b)
			}
			out, e := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: src}}, []string{jarConstantesAlias(t), jar})
			if (e == nil) != c.ok || (!c.ok && len(out) > 0) {
				t.Fatalf("apkc esperado=%v: %v clases=%d", c.ok, e, len(out))
			}
			if c.ok {
				cf, err := readClassFull(out[0].datos)
				if err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(c.n, "varargs_context_") {
					// Compare runtime array component against independent javac,
					// not just acceptance or method descriptor.
					b, err := os.ReadFile(filepath.Join(d, "S.class"))
					if err != nil {
						t.Fatal(err)
					}
					jcf, err := readClassFull(b)
					if err != nil {
						t.Fatal(err)
					}
					alloc := func(c classFull) string {
						var a []string
						for _, m := range c.Methods {
							if m.Name == "f" {
								for _, op := range strings.Split(formaDeMetodo(t, c, m), " | ") {
									i := strings.IndexByte(op, ' ')
									if i >= 0 {
										ins := op[i+1:]
										if strings.HasPrefix(ins, "anewarray ") || strings.HasPrefix(ins, "newarray ") || strings.HasPrefix(ins, "multianewarray ") {
											a = append(a, ins)
										}
									}
								}
							}
						}
						return strings.Join(a, " | ")
					}
					got, want := alloc(cf), alloc(jcf)
					if got != want {
						t.Fatalf("reificación varargs: APKC %q javac %q", got, want)
					}
				}
			}
		})
	}
}
