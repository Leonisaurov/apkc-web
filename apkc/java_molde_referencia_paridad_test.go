//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Real compiler decides each case from source, never runs a fixture.
// The independent emitter must both accept/reject identically and preserve
// a runtime narrowing instruction for each explicitly measured positive.
func TestMoldeReferenciaContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	jar := jarDelSDKExigido(t)
	for _, s := range sondasMoldeReferencia {
		t.Run(s.nombre, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "S.java")
			if err := os.WriteFile(p, []byte(s.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(javac, "--release", "8", "-cp", jar, "-d", dir, p).CombinedOutput()
			if (err == nil) != s.acepta {
				t.Fatalf("oráculo javac inesperado %v %s", err, out)
			}
			verificaMoldeReferencia(t, s.fuente, s.acepta, s.estrecha, jar)
		})
	}
}
