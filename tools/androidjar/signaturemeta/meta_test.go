package signaturemeta

import (
	"encoding/json"
	"strings"
	"testing"
)

const javaInventory = `// Signature format: 2.0
package java.lang {
  public class Object {
  }
  public final class String implements java.lang.CharSequence {
  }
  public abstract class Number {
  }
  public interface CharSequence {
  }
  public interface Comparable<T> {
  }
  public interface Runnable {
  }
  public class Throwable {
  }
  public class Exception extends java.lang.Throwable {
  }
  public class Class<T> {
  }
  public abstract class Enum<E extends java.lang.Enum<E>> {
  }
}
package java.io {
  public class IOException extends java.lang.Exception {
  }
}
package java.lang.annotation {
  public interface Annotation {
  }
}
package java.util {
  public interface List<E> {
  }
  public interface Map<K,V> {
  }
  public static interface Map.Entry<K,V> {
  }
}
`
const fixtureInventory = `package sample {
  public interface Pair<A, B> {
  }
  public interface Box<T> {
  }
  public class Outer<T extends Number> {
  }
  public class Outer.Inner<U extends java.lang.CharSequence> {
    method public T outer();
  }
  public static class Outer.Static<V> {
    method public V id(V);
  }
  public class Holder<T extends Number, U extends T> implements sample.Pair<T,U> sample.Box<T> {
    method @complex(value=")",nested=@nested(what={"("})) public <T extends java.lang.Exception> U shadow(T) throws T;
    method public <T extends java.lang.Comparable<T> & java.lang.Runnable> T bounded(T);
    method public static <A, B> java.util.Map<A,? super B> map(java.util.List<? extends A>, B...);
    method public java.util.Map.Entry<T,U> entry();
    method public sample.Outer<T>.Inner<java.lang.String> inner();
    method public <E extends java.lang.Exception> void exceptions() throws java.io.IOException, E;
    method public T[] array(T[]);
  }
  public enum Color {
  }
  public @interface Ann {
    method public java.lang.Class<?> type() default java.lang.String.class;
  }
}`

func extractFixture(t *testing.T) Result {
	t.Helper()
	r, e := Extract([]Input{{"java.txt", strings.NewReader(javaInventory)}, {"fixture.txt", strings.NewReader(fixtureInventory)}})
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Issues) > 0 {
		t.Fatalf("issues: %+v", r.Issues)
	}
	return r
}
func TestMetalavaSignaturesAndErasure(t *testing.T) {
	r := extractFixture(t)
	cls := map[string]Class{}
	for _, c := range r.Classes {
		cls[c.Name] = c
	}
	wants := map[string]string{
		"sample/Holder":      "<T:Ljava/lang/Number;U:TT;>Ljava/lang/Object;Lsample/Pair<TT;TU;>;Lsample/Box<TT;>;",
		"sample/Outer$Inner": "<U::Ljava/lang/CharSequence;>Ljava/lang/Object;",
		"sample/Color":       "Ljava/lang/Enum<Lsample/Color;>;",
	}
	for k, w := range wants {
		if cls[k].Signature != w {
			t.Fatalf("%s: %q != %q", k, cls[k].Signature, w)
		}
	}
	m := map[string]Method{}
	for _, a := range r.Methods {
		m[a.Owner+"."+a.Name] = a
	}
	cases := []struct{ key, descriptor, signature string }{
		{"sample/Holder.shadow", "(Ljava/lang/Exception;)Ljava/lang/Number;", "<T:Ljava/lang/Exception;>(TT;)TU;^TT;"},
		{"sample/Holder.bounded", "(Ljava/lang/Comparable;)Ljava/lang/Comparable;", "<T::Ljava/lang/Comparable<TT;>;:Ljava/lang/Runnable;>(TT;)TT;"},
		{"sample/Holder.map", "(Ljava/util/List;[Ljava/lang/Object;)Ljava/util/Map;", "<A:Ljava/lang/Object;B:Ljava/lang/Object;>(Ljava/util/List<+TA;>;[TB;)Ljava/util/Map<TA;-TB;>;"},
		{"sample/Holder.entry", "()Ljava/util/Map$Entry;", "()Ljava/util/Map$Entry<TT;TU;>;"},
		{"sample/Holder.inner", "()Lsample/Outer$Inner;", "()Lsample/Outer<TT;>.Inner<Ljava/lang/String;>;"},
		{"sample/Holder.exceptions", "()V", "<E:Ljava/lang/Exception;>()V^Ljava/io/IOException;^TE;"},
		{"sample/Holder.array", "([Ljava/lang/Number;)[Ljava/lang/Number;", "([TT;)[TT;"},
		{"sample/Outer$Inner.outer", "()Ljava/lang/Number;", "()TT;"},
		{"sample/Outer$Static.id", "(Ljava/lang/Object;)Ljava/lang/Object;", "(TV;)TV;"},
		{"sample/Ann.type", "()Ljava/lang/Class;", "()Ljava/lang/Class<*>;"},
	}
	for _, c := range cases {
		actual := m[c.key]
		if actual.Descriptor != c.descriptor || actual.Signature != c.signature {
			t.Fatalf("%s: %+v, want %s %s", c.key, actual, c.descriptor, c.signature)
		}
	}
	if len(m["sample/Outer$Inner.outer"].Enclosing) != 1 || m["sample/Outer$Inner.outer"].Enclosing[0] != "sample/Outer" {
		t.Fatal("missing enclosing prerequisite")
	}
	if len(m["sample/Outer$Static.id"].Enclosing) != 0 {
		t.Fatal("static nested incorrectly inherited enclosing params")
	}
	json1, _ := json.Marshal(r)
	json2, _ := json.Marshal(extractFixture(t))
	if string(json1) != string(json2) {
		t.Fatal("nondeterministic report")
	}
}
func TestFailClosedInvalidMetalava(t *testing.T) {
	bad := `package sample {
  public class Good<T> {
    method public java.util.List<Missing> unknown();
    method public java.util.List<int> primitive();
    method public java.util.Map<T> arity();
    method public ? directWildcard();
    method public java.util.List<T> ok();
    method public java.util.List<T> collision();
    method public java.util.List<java.lang.String> collision();
  }
  public class Cycle<T extends U, U extends T> {
    method public T unresolved();
  }
  public class MissingBase extends not.here.Missing {
    method public java.util.List<java.lang.String> unrelated();
  }
  public class Duplicate<T> {
  }
  public class Duplicate<U> {
  }
}`
	r, e := Extract([]Input{{"java.txt", strings.NewReader(javaInventory)}, {"bad.txt", strings.NewReader(bad)}})
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Issues) < 8 {
		t.Fatalf("missing explicit unknown/ambiguous diagnostics: %+v", r.Issues)
	}
	for _, m := range r.Methods {
		if m.Owner == "sample/Good" && m.Name == "ok" {
			continue
		}
		if strings.HasPrefix(m.Owner, "sample/") {
			t.Fatalf("unsafe partial candidate %+v", m)
		}
	}
	for _, c := range r.Classes {
		if c.Name == "sample/Cycle" || c.Name == "sample/MissingBase" || c.Name == "sample/Duplicate" {
			t.Fatalf("unsafe class candidate %+v", c)
		}
	}
}
