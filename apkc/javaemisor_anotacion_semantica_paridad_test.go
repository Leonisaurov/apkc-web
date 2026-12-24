//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAnotacionSemanticaContraJavac17(t *testing.T) {
	j := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	args := []string{"--release", "8", "-g:none", "-d", lib}
	for n, s := range anotacionFuentes {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, err := exec.Command(j, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	cs := map[string][]byte{}
	for n := range anotacionFuentes {
		b, err := os.ReadFile(filepath.Join(lib, "p", n+".class"))
		if err != nil {
			t.Fatal(err)
		}
		cs[n] = b
	}
	jar := construirJarAnotaciones(t, cs)
	i := 0
	probarAnotaciones(t, jar, func(s string) bool {
		i++
		out := filepath.Join(root, "out", string(rune('a'+i)))
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(out, "S.java")
		if err := os.WriteFile(p, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		return exec.Command(j, "--release", "8", "-cp", lib, "-d", out, p).Run() == nil
	})
}
