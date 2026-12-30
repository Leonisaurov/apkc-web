package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoJavaOutputOwnershipPrunesOnlyUnchangedOwnedClasses(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "classes")
	sources := []fuenteJava{{nombre: "src/p/A.java", contenido: "class A {}"}}
	initial := []claseEmitida{
		{interno: "p/A", datos: []byte("class A bytes"), fuente: sources[0].nombre},
		{interno: "p/Extra", datos: []byte("owned Extra bytes"), fuente: sources[0].nombre},
	}
	plan, err := planGoJavaOwnedOutputs(dir, sources, initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := escribirClases(dir, initial); err != nil {
		t.Fatal(err)
	}
	if err := applyGoJavaOutputPlan(dir, plan); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(dir, "foreign", "Foreign.class")
	if err := os.MkdirAll(filepath.Dir(foreign), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("foreign class bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	current := []claseEmitida{{interno: "p/A", datos: []byte("class A bytes"), fuente: sources[0].nombre}}
	plan, err = planGoJavaOwnedOutputs(dir, sources, current)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Remove) != 1 || plan.Remove[0] != "p/Extra.class" {
		t.Fatalf("stale ownership plan = %v, want only p/Extra.class", plan.Remove)
	}
	if err := escribirClases(dir, current); err != nil {
		t.Fatal(err)
	}
	if err := applyGoJavaOutputPlan(dir, plan); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "p", "Extra.class")); !os.IsNotExist(err) {
		t.Fatalf("stale Go-owned class remains: %v", err)
	}
	if got, err := os.ReadFile(foreign); err != nil || string(got) != "foreign class bytes" {
		t.Fatalf("foreign class changed or disappeared: bytes=%q err=%v", got, err)
	}
	if !validGoJavaOwnedOutputs(dir) {
		t.Fatal("fresh ownership record failed output hash validation")
	}
}

func TestGoJavaOutputOwnershipFailsClosedOnUnknownOrModifiedStaleClass(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "classes")
	source := fuenteJava{nombre: "src/p/A.java", contenido: "class A {}"}
	current := []claseEmitida{{interno: "p/A", datos: []byte("A"), fuente: source.nombre}}
	unknown := filepath.Join(dir, "p", "Legacy.class")
	if err := os.MkdirAll(filepath.Dir(unknown), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unknown, []byte("unknown ownership"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := planGoJavaOwnedOutputs(dir, []fuenteJava{source}, current); err == nil {
		t.Fatal("existing class without prior ownership was accepted or blessed")
	}
	if _, err := os.Stat(unknown); err != nil {
		t.Fatalf("unknown class was deleted: %v", err)
	}

	ownedDir := filepath.Join(t.TempDir(), "classes")
	initial := append(append([]claseEmitida(nil), current...), claseEmitida{
		interno: "p/Removed", datos: []byte("original"), fuente: source.nombre,
	})
	plan, err := planGoJavaOwnedOutputs(ownedDir, []fuenteJava{source}, initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := escribirClases(ownedDir, initial); err != nil {
		t.Fatal(err)
	}
	if err := applyGoJavaOutputPlan(ownedDir, plan); err != nil {
		t.Fatal(err)
	}
	removed := filepath.Join(ownedDir, "p", "Removed.class")
	if err := os.WriteFile(removed, []byte("edited outside compiler"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := planGoJavaOwnedOutputs(ownedDir, []fuenteJava{source}, current); err == nil {
		t.Fatal("modified stale class was accepted for deletion")
	}
	if got, err := os.ReadFile(removed); err != nil || string(got) != "edited outside compiler" {
		t.Fatalf("modified stale class was changed: bytes=%q err=%v", got, err)
	}
}
