package main

import (
	"os"
	"path/filepath"
	"testing"
)

func selectiveFixture(t *testing.T) ([]fuenteJava, string, string, string) {
	t.Helper()
	dir := t.TempDir()
	sources := []fuenteJava{
		{nombre: "src/p/A.java", contenido: `package p; public class A { public int value() { return 1; } }`},
		{nombre: "src/p/B.java", contenido: `package p; public class B { public int call(A a) { return a.value(); } }`},
	}
	classpathPaths := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		classpathPaths = append(classpathPaths, sdkJar)
	}
	emitted, err := compilarProyectoJavaConClasspath(sources, classpathPaths)
	if err != nil {
		t.Fatalf("baseline full compile: %v", err)
	}
	classDir := filepath.Join(dir, "build", "classes")
	if err := escribirClases(classDir, emitted); err != nil {
		t.Fatal(err)
	}
	classpath := "sdk-fixture-v1"
	manifest, err := buildGoJavaManifest(sources, classpath, classDir, emitted)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "build", "java-incremental-manifest.json")
	if err := writeGoJavaManifest(manifestPath, manifest); err != nil {
		t.Fatal(err)
	}
	return sources, classDir, manifestPath, classpath
}

func classBytesByPath(classes []claseEmitida) map[string][]byte {
	out := make(map[string][]byte, len(classes))
	for _, c := range classes {
		out[c.interno+".class"] = c.datos
	}
	return out
}

func TestGoJavaSelectiveBodyEditEmitsOneUnitAndMatchesCleanBuild(t *testing.T) {
	sources, classDir, manifestPath, classpath := selectiveFixture(t)
	changed := append([]fuenteJava(nil), sources...)
	changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
	routes := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		routes = append(routes, sdkJar)
	}
	result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Selective || result.EmittedClasses != 1 || len(result.Classes) != 1 || result.TotalClasses != 2 || result.Manifest == nil {
		t.Fatalf("simple body edit did not use selected emission: selective=%t emitted=%d writes=%d total=%d fallback=%q",
			result.Selective, result.EmittedClasses, len(result.Classes), result.TotalClasses, result.FallbackReason)
	}
	clean, err := compilarProyectoJavaConClasspath(changed, routes)
	if err != nil {
		t.Fatalf("clean full compile: %v", err)
	}
	if err := escribirClasesSelectivasAtomico(classDir, result.Classes); err != nil {
		t.Fatal(err)
	}
	if err := writeGoJavaManifest(manifestPath, result.Manifest); err != nil {
		t.Fatal(err)
	}
	cleanBytes := classBytesByPath(clean)
	partialFiles, err := filepath.Glob(filepath.Join(classDir, "p", "*.class"))
	if err != nil {
		t.Fatal(err)
	}
	if len(partialFiles) != len(cleanBytes) {
		t.Fatalf("selective transaction output roster differs: selective=%d clean=%d", len(partialFiles), len(cleanBytes))
	}
	for path, want := range cleanBytes {
		got, readErr := os.ReadFile(filepath.Join(classDir, filepath.FromSlash(path)))
		if readErr != nil || string(got) != string(want) {
			t.Fatalf("selective class differs from clean full output: %s err=%v", path, readErr)
		}
	}
	updated, err := readGoJavaManifest(manifestPath)
	if err != nil || len(updated.Classes) != 2 || updated.Sources[changed[0].nombre] != digestBytes([]byte(changed[0].contenido)) {
		t.Fatalf("selective manifest was not persisted from validated state: manifest=%+v err=%v", updated, err)
	}
	partialDir, cleanDir := classDir, filepath.Join(t.TempDir(), "clean")
	if err := escribirClases(cleanDir, clean); err != nil {
		t.Fatal(err)
	}
	partialDexClasses, err := leeClases([]string{partialDir})
	if err != nil {
		t.Fatal(err)
	}
	cleanClasses, err := leeClases([]string{cleanDir})
	if err != nil {
		t.Fatal(err)
	}
	partialDex, err := dexDeClases(partialDexClasses)
	if err != nil {
		t.Fatal(err)
	}
	cleanDex, err := dexDeClases(cleanClasses)
	if err != nil {
		t.Fatal(err)
	}
	if string(partialDex) != string(cleanDex) {
		t.Fatal("selective and clean full DEX bytes differ")
	}
}

func TestGoJavaSelectiveFallsBackForUnprovenASTAndState(t *testing.T) {
	cases := []struct {
		name             string
		change           string
		wantCompileError bool
	}{
		{name: "signature", change: `package p; public class A { public long value() { return 2; } }`},
		{name: "visibility-api", change: `package p; public class A { private int value() { return 2; } }`, wantCompileError: true},
		{name: "constant", change: `package p; public class A { public static final int LIMIT = 9; public int value() { return 2; } }`},
		{name: "nested", change: `package p; public class A { private int secret = 1; public class Nested { public int read() { return secret; } } public int value() { return 2; } }`},
		{name: "anonymous", change: `package p; public class A { public int value() { Object x = new Object() {}; return 2; } }`},
	}
	routes := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		routes = append(routes, sdkJar)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sources, classDir, manifestPath, classpath := selectiveFixture(t)
			changed := append([]fuenteJava(nil), sources...)
			changed[0].contenido = tc.change
			result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, manifestPath)
			if result.Selective || result.FallbackReason == "" || (err == nil && result.EmittedClasses < 2) ||
				(tc.wantCompileError != (err != nil)) {
				t.Fatalf("unproven %s edit did not fall back to full compile: %+v", tc.name, result)
			}
		})
	}
	t.Run("missing manifest", func(t *testing.T) {
		sources, classDir, _, classpath := selectiveFixture(t)
		changed := append([]fuenteJava(nil), sources...)
		changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
		result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, filepath.Join(t.TempDir(), "missing.json"))
		if err != nil || result.Selective || result.FallbackReason == "" || result.EmittedClasses != 2 {
			t.Fatalf("missing manifest did not fall back: result=%+v err=%v", result, err)
		}
	})
	t.Run("corrupt manifest", func(t *testing.T) {
		sources, classDir, manifestPath, classpath := selectiveFixture(t)
		if err := os.WriteFile(manifestPath, []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
		changed := append([]fuenteJava(nil), sources...)
		changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
		result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, manifestPath)
		if err != nil || result.Selective || result.FallbackReason == "" || result.EmittedClasses != 2 {
			t.Fatalf("corrupt manifest did not fall back: result=%+v err=%v", result, err)
		}
	})
	t.Run("classpath changed", func(t *testing.T) {
		sources, classDir, manifestPath, classpath := selectiveFixture(t)
		changed := append([]fuenteJava(nil), sources...)
		changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
		result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath+"-different", classDir, manifestPath)
		if err != nil || result.Selective || result.FallbackReason == "" || result.EmittedClasses != 2 {
			t.Fatalf("classpath change did not fall back: result=%+v err=%v", result, err)
		}
	})
	t.Run("source roster changed", func(t *testing.T) {
		sources, classDir, manifestPath, classpath := selectiveFixture(t)
		changed := append([]fuenteJava(nil), sources...)
		changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
		changed = append(changed, fuenteJava{nombre: "src/p/C.java", contenido: `package p; public class C {}`})
		result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, manifestPath)
		if err != nil || result.Selective || result.FallbackReason == "" || result.EmittedClasses != 3 {
			t.Fatalf("source roster change did not fall back: result=%+v err=%v", result, err)
		}
	})
	t.Run("corrupt output", func(t *testing.T) {
		sources, classDir, manifestPath, classpath := selectiveFixture(t)
		if err := os.WriteFile(filepath.Join(classDir, "p", "B.class"), []byte("damaged"), 0o644); err != nil {
			t.Fatal(err)
		}
		changed := append([]fuenteJava(nil), sources...)
		changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
		result, err := compilarGoJavaSelectivamenteExperimental(changed, routes, classpath, classDir, manifestPath)
		if err != nil || result.Selective || result.FallbackReason == "" || result.EmittedClasses != 2 {
			t.Fatalf("corrupt output did not fall back: result=%+v err=%v", result, err)
		}
	})
}

func TestGoJavaEmitterReportsSyntheticAccessorsForSelectiveGate(t *testing.T) {
	sources := []fuenteJava{{nombre: "src/p/Outer.java", contenido: `package p; public class Outer { private int secret = 1; public class Inner { public int read() { return secret; } } }`}}
	routes := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		routes = append(routes, sdkJar)
	}
	classes, err := compilarProyectoJavaConClasspath(sources, routes)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range classes {
		if c.interno == "p/Outer" && len(c.sinteticos) > 0 {
			return
		}
	}
	t.Fatal("outer class emitted by an anonymous/nested access did not report its synthetic accessor obligation")
}
