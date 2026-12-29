package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const apiMini = `// Signature format: 2.0
package java.lang {

  public class Object {
    ctor public Object();
  }

  public interface CharSequence {
    method public int length();
  }

  public final class String implements java.lang.CharSequence {
    ctor public String();
    method public int length();
  }
}

package android.demo {

  @UiContext public class Base extends java.lang.Object implements java.lang.Runnable {
    ctor public Base();
    field public static final int NUMBER = 42;
    method public <T extends android.demo.Base> T self(int);
    method public void run();
  }
}
`

func TestLeeAPIMinima(t *testing.T) {
	a, err := leeAPI(strings.NewReader(apiMini))
	if err != nil {
		t.Fatal(err)
	}
	b := a.clases["android.demo.Base"]
	if b == nil {
		t.Fatal("no se leyó android.demo.Base")
	}
	if b.interno != "android/demo/Base" {
		t.Errorf("interno %q", b.interno)
	}
	if b.super != "java/lang/Object" {
		t.Errorf("super %q", b.super)
	}
	if len(b.interfaces) != 1 || b.interfaces[0] != "java/lang/Runnable" {
		t.Errorf("interfaces %v", b.interfaces)
	}
	if len(b.campos) != 1 || b.campos[0].nombre != "NUMBER" || !b.campos[0].tieneVal || b.campos[0].valor.i != 42 {
		t.Errorf("campo %+v", b.campos)
	}
	var self *apiMetodo
	for _, m := range b.metodos {
		if m.nombre == "self" {
			self = m
		}
	}
	if self == nil {
		t.Fatal("no se leyó self")
	}
	if self.desc != "(I)Landroid/demo/Base;" {
		t.Errorf("self descriptor %q; el parámetro T debe borrarse a su cota", self.desc)
	}
	if s := a.clases["java.lang.String"]; s == nil || s.interno != "java/lang/String" {
		t.Errorf("String no quedó como java/lang/String: %+v", s)
	}
}

func TestLeeAnnotationDefaultsDeLaFirmaPublica(t *testing.T) {
	a := &apiClase{esAnotacion: true}
	for _, method := range []string{
		`public abstract boolean forRemoval() default false;`,
		`public abstract String since() default "";`,
	} {
		if err := interpretaMetodo(a, method, map[string]*apiClase{}); err != nil {
			t.Fatalf("interpreta %q: %v", method, err)
		}
	}
	got := map[string]string{}
	for _, m := range a.metodos {
		got[m.nombre] = m.annotationDefault
	}
	if got["forRemoval"] != "false" || got["since"] != `""` || len(got) != 2 {
		t.Fatalf("AnnotationDefault values = %#v", got)
	}
}

func TestDeprecatedAPI34RetencionYTargetDesdeFuentePublica(t *testing.T) {
	a := &api{clases: map[string]*apiClase{
		"java.lang.Deprecated": {
			esInterfaz: true, esAnotacion: true,
			metodos: []*apiMetodo{
				{nombre: "forRemoval", desc: "()Z", annotationDefault: "false"},
				{nombre: "since", desc: "()Ljava/lang/String;", annotationDefault: `""`},
			},
		},
	}}
	source := `  @java.lang.annotation.Documented @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target({java.lang.annotation.ElementType.CONSTRUCTOR, java.lang.annotation.ElementType.FIELD, java.lang.annotation.ElementType.LOCAL_VARIABLE, java.lang.annotation.ElementType.METHOD, java.lang.annotation.ElementType.PACKAGE, java.lang.annotation.ElementType.MODULE, java.lang.annotation.ElementType.PARAMETER, java.lang.annotation.ElementType.TYPE}) public @interface Deprecated {`
	if err := applyDeprecatedAPI34Metadata(a, source); err != nil {
		t.Fatal(err)
	}
	meta := a.clases["java.lang.Deprecated"].metaAnotacion
	if meta == nil || meta.retention != "RUNTIME" || !meta.documented ||
		!slices.Equal(meta.target, []string{"CONSTRUCTOR", "FIELD", "LOCAL_VARIABLE", "METHOD", "PACKAGE", "MODULE", "PARAMETER", "TYPE"}) {
		t.Fatalf("metadata @Deprecated = %+v", meta)
	}
	if err := applyDeprecatedAPI34Metadata(a, strings.Replace(source, "RetentionPolicy.RUNTIME", "RetentionPolicy.CLASS", 1)); err == nil {
		t.Fatal("se aceptó una retención distinta de la fuente fijada")
	}
}

func TestCoreAnnotationMetadataRequiresPinnedRuntimeShape(t *testing.T) {
	public := `package java.lang.annotation {
  @java.lang.annotation.Documented @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target(java.lang.annotation.ElementType.ANNOTATION_TYPE) public @interface Documented {
  }
  @java.lang.annotation.Documented @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target(java.lang.annotation.ElementType.ANNOTATION_TYPE) public @interface Inherited {
  }
  @java.lang.annotation.Documented @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target(java.lang.annotation.ElementType.ANNOTATION_TYPE) public @interface Retention {
    method public abstract java.lang.annotation.RetentionPolicy value();
  }
  @java.lang.annotation.Documented @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target(java.lang.annotation.ElementType.ANNOTATION_TYPE) public @interface Target {
    method public abstract java.lang.annotation.ElementType[] value();
  }
}`
	a, err := leeAPI(strings.NewReader(public))
	if err != nil {
		t.Fatal(err)
	}
	if err := applyAPI34CoreAnnotationMetadata(a, public); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Documented", "Inherited", "Retention", "Target"} {
		meta := a.clases["java.lang.annotation."+name].metaAnotacion
		if meta == nil || meta.retention != "RUNTIME" || !meta.documented || !slices.Equal(meta.target, []string{"ANNOTATION_TYPE"}) {
			t.Fatalf("%s metadata = %#v", name, meta)
		}
	}
	bad := strings.Replace(public, "RetentionPolicy.RUNTIME) @java.lang.annotation.Target", "RetentionPolicy.CLASS) @java.lang.annotation.Target", 1)
	if err := applyAPI34CoreAnnotationMetadata(a, bad); err == nil {
		t.Fatal("accepted non-runtime core annotation metadata")
	}
}

func TestFormatoDe(t *testing.T) {
	if got := formatoDe("dimension|enum"); got != 0x00010040 {
		t.Errorf("dimension|enum = %#x", got)
	}
	if got := formatoDe("flags"); got != 0x00020000 {
		t.Errorf("flags = %#x", got)
	}
}

func TestArscMinimo(t *testing.T) {
	recursos := []recurso{
		{tipo: "attr", nombre: "gravity", id: 0x010100af},
		{tipo: "id", nombre: "center", id: 0x0102c000},
		{tipo: "style", nombre: "Theme", id: 0x01030000},
	}
	attrs := map[string]*defAtributo{
		"gravity": {formato: 0x00020000, flags: true, items: map[string]int64{"center": 0x11}},
	}
	b, err := escribeARSC(recursos, attrs)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 12 || b[0] != 0x02 || b[1] != 0x00 {
		t.Fatalf("no empieza como RES_TABLE: % x", b[:min(12, len(b))])
	}
	// el paquete declara tres tipos con entradas
	if len(b) < 300 {
		t.Errorf("tabla de %d bytes: no parece tener paquete", len(b))
	}
}

func TestD18GeneratedJarJavac(t *testing.T) {
	javac, e := exec.LookPath("javac")
	if e != nil {
		t.Skip("javac unavailable")
	}
	signature := `package demo {
  public class First {
    method public demo.Outer.Inner nested();
  }
  public class Outer {
    ctor public Outer();
    method public <T extends demo.Outer> T find(int);
    method public static void spread(float...);
  }
  public static class Outer.Inner extends demo.Outer {
    ctor public Outer.Inner();
  }
  public class Generic<T extends demo.Outer> {
    method public T[] array();
    field public T element;
  }
}`
	a, e := leeAPI(strings.NewReader(signature))
	if e != nil {
		t.Fatal(e)
	}
	if a.clases["demo.First"].metodos[0].desc != "()Ldemo/Outer$Inner;" {
		t.Fatal(a.clases["demo.First"].metodos[0].desc)
	}
	g := a.clases["demo.Generic"]
	if g.metodos[0].desc != "()[Ldemo/Outer;" || g.campos[0].desc != "Ldemo/Outer;" {
		t.Fatalf("generic erasure: %v %v", g.metodos[0].desc, g.campos[0].desc)
	}
	dir := t.TempDir()
	jar := filepath.Join(dir, "test.jar")
	var classes []*apiClase
	for _, name := range a.orden {
		classes = append(classes, a.clases[name])
	}
	if e = escribeJar(jar, classes, a.clases, nil, "", "", false); e != nil {
		t.Fatal(e)
	}
	java := `import demo.*; class Probe { Outer.Inner f(First x,Outer y) { Outer.spread(1f,2f); Outer.Inner n=x.nested(); return y.find(1); } }`
	file := filepath.Join(dir, "Probe.java")
	if e = os.WriteFile(file, []byte(java), 0600); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(javac, "--release", "8", "-classpath", jar, "-d", dir, file)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("javac %v: %s", e, out)
	}
}

func TestD19DependencyClosure(t *testing.T) {
	a := &api{clases: map[string]*apiClase{}}
	for _, n := range []string{"Root", "Base", "Iface", "Outer", "Outer$Child", "Outer$Sibling", "Result", "Leaf", "Bound", "Unrelated"} {
		a.clases[n] = &apiClase{nombre: n, interno: "demo/" + n}
	}
	a.clases["Root"].super = "demo/Base"
	a.clases["Root"].interfaces = []string{"demo/Iface"}
	a.clases["Root"].metodos = []*apiMetodo{{desc: "([Ldemo/Outer$Child;)Ldemo/Result;", signature: "<T:Ldemo/Bound;>(TT;)TT;"}}
	a.clases["Result"].campos = []*apiCampo{{desc: "[Ldemo/Leaf;"}}
	got, e := cierreClasesD19(a, map[string]bool{"Root": true})
	if e != nil {
		t.Fatal(e)
	}
	if len(got) != 9 {
		t.Fatalf("closure %d: %v", len(got), got)
	}
	for _, c := range got {
		if c.nombre == "Unrelated" {
			t.Fatal("unrelated class")
		}
	}
	if _, e = cierreClasesD19(a, map[string]bool{"missing": true}); e == nil {
		t.Fatal("unknown seed accepted")
	}
}
