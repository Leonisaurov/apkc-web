//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAridadGenericaContraJavac17(t *testing.T) {
	javac := os.Getenv("JAVAC17")
	if javac == "" {
		javac = "javac"
	}
	v, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(v)), "javac 17.") {
		t.Fatalf("sin javac 17: exporta JAVAC17 (%v %s)", err, v)
	}
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"--release", "8", "-d", lib}
	for nombre, fuente := range map[string]string{
		"Pair":     "package p; public interface Pair<A,B>{}",
		"Box":      "package p; public interface Box<T>{}",
		"Concrete": "package p; public class Concrete<T>{public Concrete(){}}",
	} {
		ruta := filepath.Join(root, nombre+".java")
		if err := os.WriteFile(ruta, []byte(fuente), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, ruta)
	}
	if b, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	for _, caso := range casosAridadGenerica {
		t.Run(caso.nombre, func(t *testing.T) {
			ruta := filepath.Join(root, "S.java")
			if err := os.WriteFile(ruta, []byte(caso.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, err := exec.Command(javac, "--release", "8", "-cp", lib, "-d", lib, ruta).CombinedOutput()
			if (err == nil) != caso.acepta {
				t.Fatalf("javac acepta=%v, err=%v %s", caso.acepta, err, b)
			}
		})
	}
}
