//go:build !js

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

const probeRetencion = `import java.lang.reflect.AnnotatedElement;
public class Probe {
 static void verify(AnnotatedElement e, String label) {
  Live live=e.getAnnotation(Live.class);
  if(live==null)throw new AssertionError("missing RUNTIME Live "+label);
  if(live.value()!=17)throw new AssertionError("Live default "+label+"="+live.value());
  if(!e.isAnnotationPresent(Deprecated.class))throw new AssertionError("missing RUNTIME Deprecated "+label);
  if(e.isAnnotationPresent(Src.class))throw new AssertionError("SOURCE leaked "+label);
  if(e.isAnnotationPresent(Def.class))throw new AssertionError("default CLASS leaked "+label);
  if(e.isAnnotationPresent(Build.class))throw new AssertionError("CLASS leaked "+label);
  if(e.getDeclaredAnnotations().length!=2)throw new AssertionError("count "+label);
 }
 public static void main(String[] args)throws Exception {
  verify(S.class,"type");verify(S.class.getField("field"),"field");
  verify(S.class.getConstructor(),"constructor");verify(S.class.getMethod("f"),"method");
  if(!Live.class.getMethod("value").getDefaultValue().equals(17) ||
     !Src.class.getMethod("value").getDefaultValue().equals(7) ||
     !Def.class.getMethod("value").getDefaultValue().equals(11) ||
     !Build.class.getMethod("value").getDefaultValue().equals(13))
   throw new AssertionError("defaults");
  System.out.println("RETENTION_TYPE_FIELD_CTOR_METHOD_DEFAULTS_OK");
 }
}
`
const probeRetencionExterna = `import p.Src; import p.Def; import p.Build; import p.Live;
import java.lang.reflect.AnnotatedElement;
public class Probe {
 static void verify(AnnotatedElement e, String label) {
  Live live=e.getAnnotation(Live.class);
  if(live==null)throw new AssertionError("missing external RUNTIME Live "+label);
  if(live.value()!=17)throw new AssertionError("external Live default "+label+"="+live.value());
  if(e.getDeclaredAnnotations().length!=1)throw new AssertionError("external annotation count "+label);
  if(e.isAnnotationPresent(Src.class))throw new AssertionError("external SOURCE leaked "+label);
  if(e.isAnnotationPresent(Def.class))throw new AssertionError("external default CLASS leaked "+label);
  if(e.isAnnotationPresent(Build.class))throw new AssertionError("external CLASS leaked "+label);
 }
 public static void main(String[] args)throws Exception {
  verify(S.class,"type");verify(S.class.getField("field"),"field");
  verify(S.class.getConstructor(),"constructor");verify(S.class.getMethod("f"),"method");
  if(!Live.class.getMethod("value").getDefaultValue().equals(17))throw new AssertionError("defaults");
  System.out.println("RETENTION_EXTERNAL_CLASSFILE_METADATA_OK");
 }
}
`
const fuenteRetencionExterna = `import p.Src; import p.Def; import p.Build; import p.Live;
@Src @Def @Build @Live public class S {
 @Src @Def @Build @Live public int field;
 @Src @Def @Build @Live public S(){}
 @Src @Def @Build @Live public int f(){return 1;}
}
`

func escribeArchivoRetencion(t *testing.T, p, s string) {
	t.Helper()
	if e := os.WriteFile(p, []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}
func ejecutaRetencion(t *testing.T, exe string, args ...string) []byte {
	t.Helper()
	b, e := exec.Command(exe, args...).CombinedOutput()
	if e != nil {
		t.Fatalf("%s %v: %v %s", exe, args, e, b)
	}
	return b
}

// Compile independent fixtures and a trusted JVM reflection probe. No
// application code supplied by users or SDK stubs is executed.
func TestRetencionAnotacionContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	java := filepath.Join(filepath.Dir(javac), "java")
	if _, e := os.Stat(java); e != nil {
		java = "java"
	}
	sdk := jarDelSDKExigido(t)
	root := t.TempDir()
	ext := filepath.Join(root, "ext")
	lib := filepath.Join(root, "lib")
	if e := os.MkdirAll(ext, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.MkdirAll(lib, 0755); e != nil {
		t.Fatal(e)
	}
	fs := map[string]string{
		"Src":   "package p; import java.lang.annotation.*; @Retention(RetentionPolicy.SOURCE) public @interface Src { int value() default 7; }",
		"Def":   "package p; public @interface Def { int value() default 11; }",
		"Build": "package p; import java.lang.annotation.*; @Retention(RetentionPolicy.CLASS) public @interface Build { int value() default 13; }",
		"Live":  "package p; import java.lang.annotation.*; @Retention(RetentionPolicy.RUNTIME) public @interface Live { int value() default 17; }",
	}
	args := []string{"--release", "8", "-d", lib}
	names := []string{"Src", "Def", "Build", "Live"}
	for _, n := range names {
		p := filepath.Join(ext, n+".java")
		escribeArchivoRetencion(t, p, fs[n])
		args = append(args, p)
	}
	ejecutaRetencion(t, javac, args...)
	extJar := filepath.Join(root, "external.jar")
	f, e := os.Create(extJar)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for _, n := range names {
		p := "p/" + n + ".class"
		b, e := os.ReadFile(filepath.Join(lib, p))
		if e != nil {
			t.Fatal(e)
		}
		w, e := z.Create(p)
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
	for _, s := range []struct{ nombre, fuente, probe, ext string }{
		{"source", fuenteRetencion, probeRetencion, ""},
		{"external", fuenteRetencionExterna, probeRetencionExterna, extJar},
	} {
		t.Run(s.nombre, func(t *testing.T) {
			dir := t.TempDir()
			j := filepath.Join(dir, "javac")
			a := filepath.Join(dir, "apkc")
			pr := filepath.Join(dir, "probe")
			for _, p := range []string{j, a, pr} {
				if e := os.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
			}
			source := filepath.Join(dir, "S.java")
			escribeArchivoRetencion(t, source, s.fuente)
			args := []string{"--release", "8", "-d", j}
			cp := []string{sdk}
			if s.ext != "" {
				args = append(args, "-cp", s.ext)
				cp = append(cp, s.ext)
			}
			args = append(args, source)
			ejecutaRetencion(t, javac, args...)
			salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: s.fuente}}, cp)
			if err != nil {
				t.Fatal(err)
			}
			for _, cl := range salida {
				p := filepath.Join(a, cl.interno+".class")
				if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(p, cl.datos, 0644); e != nil {
					t.Fatal(e)
				}
			}
			probe := filepath.Join(dir, "Probe.java")
			escribeArchivoRetencion(t, probe, s.probe)
			withExt := func(p string) string {
				if s.ext != "" {
					return p + string(os.PathListSeparator) + s.ext
				}
				return p
			}
			ejecutaRetencion(t, javac, "--release", "8", "-cp", withExt(j), "-d", pr, probe)
			jOut := ejecutaRetencion(t, java, "-Xverify:all", "-cp", withExt(j+string(os.PathListSeparator)+pr), "Probe")
			aOut := ejecutaRetencion(t, java, "-Xverify:all", "-cp", withExt(a+string(os.PathListSeparator)+pr), "Probe")
			if !bytes.Equal(jOut, aOut) {
				t.Fatalf("reflection javac=%q APKC=%q", jOut, aOut)
			}
			t.Logf("JVM reflection exacta: %s", aOut)
			files, e := filepath.Glob(filepath.Join(j, "*.class"))
			if e != nil {
				t.Fatal(e)
			}
			sort.Strings(files)
			oracle := []classFull{}
			for _, p := range files {
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				c, e := readClassFull(b)
				if e != nil {
					t.Fatal(e)
				}
				oracle = append(oracle, c)
			}
			ours := dexDeNuestrasClases(t, salida)
			theirs, e := dexDeClases(oracle)
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(ours, theirs) {
				t.Fatalf("DEX javac/our dexer differs (%d vs %d) at %d", len(ours), len(theirs), primerByteDistinto(ours, theirs))
			}
		})
	}
}
