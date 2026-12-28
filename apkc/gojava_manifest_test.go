package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func compileManifestFixture(t *testing.T, dir string, sources []fuenteJava, classpath string) *goJavaManifest {
	t.Helper()
	classDir := filepath.Join(dir, "build", "classes")
	if err := os.MkdirAll(classDir, 0o755); err != nil {
		t.Fatal(err)
	}
	classpathPaths := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		classpathPaths = append(classpathPaths, sdkJar)
	}
	emitted, err := compilarProyectoJavaConClasspath(sources, classpathPaths)
	if err != nil {
		t.Fatalf("full Java fixture compile: %v", err)
	}
	if err := escribirClases(classDir, emitted); err != nil {
		t.Fatal(err)
	}
	manifest, err := buildGoJavaManifest(sources, classpath, classDir, emitted)
	if err != nil {
		t.Fatalf("build manifest from actual emitter output: %v", err)
	}
	return manifest
}

func fixtureSources(a, b string) []fuenteJava {
	return []fuenteJava{
		{nombre: "src/p/A.java", contenido: a},
		{nombre: "src/p/B.java", contenido: b},
	}
}

func TestGoJavaManifestFullCompileOwnershipAndDeterministicReload(t *testing.T) {
	sources := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public int value() { return 1; } public static class Nested { public int n() { return 2; } } }
class SideTop { int side() { return 3; } }
`,
		`package p; public class B { public int call(A a) { return a.value(); } }
`,
	)
	dir := t.TempDir()
	manifest := compileManifestFixture(t, dir, sources, "android-stub-sha:fixture")
	if len(manifest.Classes) != 4 {
		t.Fatalf("expected A, A$Nested, SideTop, B classes, got %d: %#v", len(manifest.Classes), manifest.Classes)
	}
	for _, name := range []string{"p/A.class", "p/A$Nested.class", "p/SideTop.class", "p/B.class"} {
		if _, ok := manifest.Classes[name]; !ok {
			t.Errorf("missing emitted output %s", name)
		}
	}
	for name, class := range manifest.Classes {
		wantOwner := "src/p/A.java"
		if name == "p/B.class" {
			wantOwner = "src/p/B.java"
		}
		if class.Source != wantOwner {
			t.Errorf("%s owner = %q, want emitter source %q", name, class.Source, wantOwner)
		}
		if class.SHA256 == "" || class.API == "" {
			t.Errorf("%s has incomplete output/API fingerprint", name)
		}
	}
	if manifest.Classes["p/A.class"].Constants["LIMIT:I"] != "00000007" {
		t.Fatalf("constant fingerprint missing: %#v", manifest.Classes["p/A.class"].Constants)
	}

	path := filepath.Join(dir, "build", "java-incremental-manifest.json")
	if err := writeGoJavaManifest(path, manifest); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := readGoJavaManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeGoJavaManifest(path, loaded); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("manifest serialization changed after reload")
	}
	diff := validateGoJavaManifest(path, filepath.Join(dir, "build", "classes"), "android-stub-sha:fixture", sources)
	if !diff.Valid || diff.APIStableCandidate || len(diff.ChangedSources) != 0 {
		t.Fatalf("baseline manifest did not validate unchanged sources: %+v", diff)
	}
}

func TestGoJavaManifestClassifyBodyAPIConstantAndNestedChanges(t *testing.T) {
	base := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public int value() { return 1; } public static class Nested { public int n() { return 2; } } }
class SideTop { int side() { return 3; } }
`,
		`package p; public class B { public int call(A a) { return a.value(); } }
`,
	)
	old := compileManifestFixture(t, t.TempDir(), base, "cp1")
	body := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public int value() { return 8; } public static class Nested { public int n() { return 2; } } }
class SideTop { int side() { return 3; } }
`, base[1].contenido)
	bodyNext := compileManifestFixture(t, t.TempDir(), body, "cp1")
	bodyDiff := compareGoJavaManifests(old, bodyNext)
	if !bodyDiff.APIStableCandidate || len(bodyDiff.ChangedAPI) != 0 || len(bodyDiff.ChangedConstants) != 0 {
		t.Fatalf("body edit must retain API/constant fingerprint: %+v", bodyDiff)
	}
	if len(bodyDiff.ChangedOutputs) == 0 {
		t.Fatal("body edit did not change emitted class bytes")
	}

	api := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public long value() { return 8; } public static class Nested { public int n() { return 2; } } }
class SideTop { int side() { return 3; } }
`, base[1].contenido)
	apiDiff := compareGoJavaManifests(old, compileManifestFixture(t, t.TempDir(), api, "cp1"))
	if apiDiff.APIStableCandidate || len(apiDiff.ChangedAPI) == 0 {
		t.Fatalf("signature edit was not invalidated: %+v", apiDiff)
	}

	constant := fixtureSources(
		`package p; public class A { public static final int LIMIT = 9; public int value() { return 1; } public static class Nested { public int n() { return 2; } } }
class SideTop { int side() { return 3; } }
`, base[1].contenido)
	constantDiff := compareGoJavaManifests(old, compileManifestFixture(t, t.TempDir(), constant, "cp1"))
	if constantDiff.APIStableCandidate || len(constantDiff.ChangedConstants) == 0 {
		t.Fatalf("constant edit was not invalidated: %+v", constantDiff)
	}

	nested := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public int value() { return 1; } public static class Nested { public int n() { return 2; } } public static class Added { public int x() { return 4; } } }
class SideTop { int side() { return 3; } }
`, base[1].contenido)
	nestedDiff := compareGoJavaManifests(old, compileManifestFixture(t, t.TempDir(), nested, "cp1"))
	if nestedDiff.APIStableCandidate || len(nestedDiff.AddedClasses) == 0 {
		t.Fatalf("nested class addition was not invalidated: %+v", nestedDiff)
	}

	removed := fixtureSources(
		`package p; public class A { public static final int LIMIT = 7; public int value() { return 1; } }
class SideTop { int side() { return 3; } }
`, base[1].contenido)
	removedDiff := compareGoJavaManifests(old, compileManifestFixture(t, t.TempDir(), removed, "cp1"))
	if removedDiff.APIStableCandidate || len(removedDiff.RemovedClasses) == 0 {
		t.Fatalf("nested class removal was not invalidated: %+v", removedDiff)
	}

	classpathDiff := compareGoJavaManifests(old, compileManifestFixture(t, t.TempDir(), body, "cp2"))
	if classpathDiff.APIStableCandidate || classpathDiff.Reason == "" {
		t.Fatalf("classpath change was not invalidated: %+v", classpathDiff)
	}
}

func TestGoJavaManifestDependencyGraphInvalidatesTransitiveUsers(t *testing.T) {
	base := []fuenteJava{
		{nombre: "src/p/A.java", contenido: `package p; public class A { public int value() { return 1; } }`},
		{nombre: "src/p/B.java", contenido: `package p; public class B { public int call(A a) { return a.value(); } }`},
		{nombre: "src/p/C.java", contenido: `package p; public class C { public int call(B b, A a) { return b.call(a); } }`},
	}
	old := compileManifestFixture(t, t.TempDir(), base, "cp1")
	if got := old.Dependencies["src/p/B.java"]; !equalManifestStrings(got, []string{"src/p/A.java"}) {
		t.Fatalf("B dependency edges = %v, want A", got)
	}
	if got := old.Dependencies["src/p/C.java"]; !equalManifestStrings(got, []string{"src/p/B.java"}) {
		t.Fatalf("C dependency edges = %v, want B", got)
	}
	corrupt := *old
	corrupt.Dependencies = make(map[string][]string, len(old.Dependencies))
	for source, providers := range old.Dependencies {
		corrupt.Dependencies[source] = append([]string(nil), providers...)
	}
	corrupt.Dependencies["src/p/B.java"] = nil
	corruptPath := filepath.Join(t.TempDir(), "manifest.json")
	if err := writeGoJavaManifest(corruptPath, &corrupt); err != nil {
		t.Fatal(err)
	}
	if _, err := readGoJavaManifest(corruptPath); err == nil {
		t.Fatal("dependency graph inconsistent with emitted class references was accepted")
	}
	changed := append([]fuenteJava(nil), base...)
	changed[0].contenido = `package p; public class A { public int value() { return 2; } }`
	next := compileManifestFixture(t, t.TempDir(), changed, "cp1")
	if affected, full := invalidatedGoJavaSources(old, next, []string{"src/p/A.java"}); full ||
		!equalManifestStrings(affected, []string{"src/p/A.java", "src/p/B.java", "src/p/C.java"}) {
		t.Fatalf("A edit must invalidate its transitive dependents: affected=%v full=%t", affected, full)
	}
	if _, full := invalidatedGoJavaSources(old, next, []string{"src/p/Missing.java"}); !full {
		t.Fatal("unknown changed source must require a full compile")
	}
	if _, full := invalidatedGoJavaSources(old, next, []string{"src/p/B.java"}); !full {
		t.Fatal("changed-source list that disagrees with source hashes must require a full compile")
	}
	added := append(append([]fuenteJava(nil), changed...), fuenteJava{nombre: "src/p/D.java", contenido: `package p; class D {}`})
	withAddedSource := compileManifestFixture(t, t.TempDir(), added, "cp1")
	if _, full := invalidatedGoJavaSources(old, withAddedSource, []string{"src/p/A.java"}); !full {
		t.Fatal("source roster change must require a full compile")
	}
}

func TestGoJavaManifestFailsClosedOnStateOrOutputChanges(t *testing.T) {
	sources := fixtureSources(
		`package p; public class A { public int value() { return 1; } }
`,
		`package p; public class B { public int call(A a) { return a.value(); } }
`,
	)
	dir := t.TempDir()
	manifest := compileManifestFixture(t, dir, sources, "cp1")
	manifestPath := filepath.Join(dir, "build", "java-incremental-manifest.json")
	classDir := filepath.Join(dir, "build", "classes")
	if err := writeGoJavaManifest(manifestPath, manifest); err != nil {
		t.Fatal(err)
	}
	changed := fixtureSources(
		`package p; public class A { public int value() { return 2; } }
`, sources[1].contenido)

	if diff := validateGoJavaManifest(manifestPath, classDir, "cp2", changed); diff.Valid || diff.Reason == "" {
		t.Fatalf("classpath change should invalidate manifest: %+v", diff)
	}
	deletedSource := []fuenteJava{sources[0]}
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", deletedSource); !diff.Valid || len(diff.RemovedSources) != 1 {
		t.Fatalf("source removal should be explicit invalidation: %+v", diff)
	}
	addedSource := append(append([]fuenteJava(nil), sources...), fuenteJava{nombre: "src/p/C.java", contenido: "package p; class C {}"})
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", addedSource); !diff.Valid || len(diff.AddedSources) != 1 {
		t.Fatalf("source addition should be explicit invalidation: %+v", diff)
	}

	if err := os.WriteFile(filepath.Join(classDir, "p", "B.class"), []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", changed); diff.Valid || diff.Reason == "" {
		t.Fatalf("corrupt output should fail closed: %+v", diff)
	}
	if err := os.Remove(filepath.Join(classDir, "p", "B.class")); err != nil {
		t.Fatal(err)
	}
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", changed); diff.Valid || diff.Reason == "" {
		t.Fatalf("missing output should fail closed: %+v", diff)
	}
	if err := os.WriteFile(filepath.Join(classDir, "p", "Extra.class"), []byte("extra"), 0o644); err != nil {
		t.Fatal(err)
	}
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", changed); diff.Valid || diff.Reason == "" {
		t.Fatalf("extra output should fail closed: %+v", diff)
	}

	if err := os.WriteFile(manifestPath, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if diff := validateGoJavaManifest(manifestPath, classDir, "cp1", changed); diff.Valid || diff.Reason == "" {
		t.Fatalf("corrupt manifest should fail closed: %+v", diff)
	}
}

func TestGoJavaManifestRejectsAmbiguousOrMissingEmitterOwnership(t *testing.T) {
	dir := t.TempDir()
	classDir := filepath.Join(dir, "build", "classes")
	if err := os.MkdirAll(classDir, 0o755); err != nil {
		t.Fatal(err)
	}
	classpathPaths := []string{}
	if sdkJar := os.Getenv("APKC_ANDROID_JAR"); sdkJar != "" {
		classpathPaths = append(classpathPaths, sdkJar)
	}
	emitted, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/p/A.java", contenido: "package p; public class A {}"}}, classpathPaths)
	if err != nil {
		t.Fatal(err)
	}
	if err := escribirClases(classDir, emitted); err != nil {
		t.Fatal(err)
	}
	missingOwner := append([]claseEmitida(nil), emitted...)
	missingOwner[0].fuente = ""
	if _, err := buildGoJavaManifest([]fuenteJava{{nombre: "src/p/A.java", contenido: "package p; public class A {}"}}, "cp", classDir, missingOwner); err == nil {
		t.Fatal("class without emitter ownership was accepted")
	}
	unknownOwner := append([]claseEmitida(nil), emitted...)
	unknownOwner[0].fuente = "src/p/Unknown.java"
	if _, err := buildGoJavaManifest([]fuenteJava{{nombre: "src/p/A.java", contenido: "package p; public class A {}"}}, "cp", classDir, unknownOwner); err == nil {
		t.Fatal("unknown emitter owner was accepted")
	}
	if err := os.WriteFile(filepath.Join(classDir, "p", "Extra.class"), emitted[0].datos, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := buildGoJavaManifest([]fuenteJava{{nombre: "src/p/A.java", contenido: "package p; public class A {}"}}, "cp", classDir, emitted); err == nil {
		t.Fatal("extra class output was accepted")
	}
}

func TestGoJavaManifestRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	for _, contents := range []string{
		`{"version":2,"schema":"apkc-go-java-output/v2","emitter":"apkc-java-emitter/v1","classpath":"x","sources":{},"classes":{},"dependencies":{},"externalRefs":{},"unexpected":true}`,
		`{"version":2,"schema":"apkc-go-java-output/v2","emitter":"apkc-java-emitter/v1","classpath":"x","sources":{},"classes":{},"dependencies":{},"externalRefs":{}} {}`,
	} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readGoJavaManifest(path); err == nil {
			t.Fatalf("untrusted manifest JSON was accepted: %s", contents)
		}
	}
}
