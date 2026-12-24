package signaturemeta

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignaturesAgainstJavac(t *testing.T) {
	javac := os.Getenv("SIGNATUREMETA_JAVAC")
	if javac == "" {
		var err error
		javac, err = exec.LookPath("javac")
		if err != nil {
			t.Skip("javac unavailable; pure extractor tests still run")
		}
	}
	javap := filepath.Join(filepath.Dir(javac), "javap")
	if _, err := os.Stat(javap); err != nil {
		t.Skip("javap unavailable")
	}
	root := t.TempDir()
	sources := map[string]string{
		"Pair": "public interface Pair<A,B>{}",
		"Box":  "public interface Box<T>{}",
		"Outer": `public class Outer<T extends Number>{
    public class Inner<U extends CharSequence>{public T outer(){return null;}}
    public static class Static<V>{public V id(V v){return v;}}
  }`,
		"Holder": `public class Holder<T extends Number,U extends T> implements Pair<T,U>,Box<T>{
    public <T extends Exception> U shadow(T ex)throws T{return null;}
    public <T extends Comparable<T>&Runnable>T bounded(T x){return x;}
    public static <A,B> java.util.Map<A,? super B> map(java.util.List<? extends A> a,B... b){return null;}
    public java.util.Map.Entry<T,U> entry(){return null;}
    public Outer<T>.Inner<String> inner(){return null;}
    public <E extends Exception>void exceptions()throws java.io.IOException,E{}
    public T[] array(T[] a){return a;}
  }`,
		"Color": "public enum Color{RED}",
		"Ann":   "public @interface Ann{Class<?> type() default String.class;}",
	}
	args := []string{"--release", "8", "-d", root}
	for n, s := range sources {
		f := filepath.Join(root, n+".java")
		if e := os.WriteFile(f, []byte("package sample;"+s), 0600); e != nil {
			t.Fatal(e)
		}
		args = append(args, f)
	}
	if out, e := exec.Command(javac, args...).CombinedOutput(); e != nil {
		t.Fatalf("javac: %v\n%s", e, out)
	}
	r := extractFixture(t)
	// javap resolves the actual Signature attribute, not the printed
	// Java approximation from our own parser.
	type got struct {
		cls     string
		methods map[string]string
	}
	cache := map[string]got{}
	get := func(n string) got {
		t.Helper()
		if x, ok := cache[n]; ok {
			return x
		}
		out, e := exec.Command(javap, "-v", filepath.Join(root, n+".class")).CombinedOutput()
		if e != nil {
			t.Fatalf("javap %s: %v\n%s", n, e, out)
		}
		x := got{methods: map[string]string{}}
		name, desc := "", ""
		for _, line := range strings.Split(string(out), "\n") {
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(line, "Signature:") {
				_, sig, ok := strings.Cut(line, "//")
				if ok {
					x.cls = strings.TrimSpace(sig)
				}
				continue
			}
			if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.HasSuffix(trim, ";") && strings.Contains(trim, "(") {
				header, _, _ := strings.Cut(trim, "(")
				fields := strings.Fields(header)
				if len(fields) > 0 {
					name = fields[len(fields)-1]
					desc = ""
				}
				continue
			}
			if strings.HasPrefix(trim, "descriptor:") {
				desc = strings.TrimSpace(strings.TrimPrefix(trim, "descriptor:"))
				continue
			}
			if strings.HasPrefix(trim, "Signature:") && name != "" && desc != "" {
				_, sig, ok := strings.Cut(line, "//")
				if ok {
					x.methods[name+desc] = strings.TrimSpace(sig)
				}
			}
		}
		cache[n] = x
		return x
	}
	count := 0
	for _, c := range r.Classes {
		if !strings.HasPrefix(c.Name, "sample/") {
			continue
		}
		if got := get(c.Name).cls; got != c.Signature {
			t.Fatalf("%s: javac %q, extractor %q", c.Name, got, c.Signature)
		}
		count++
	}
	for _, m := range r.Methods {
		if !strings.HasPrefix(m.Owner, "sample/") {
			continue
		}
		got := get(m.Owner).methods[m.Name+m.Descriptor]
		if got != m.Signature {
			t.Fatalf("%s.%s%s: javac %q, extractor %q", m.Owner, m.Name, m.Descriptor, got, m.Signature)
		}
		count++
	}
	if count < 15 {
		t.Fatalf("only %d attributes compared", count)
	}
	t.Logf("%d exact class/method Signature attributes matched javac", count)
}
