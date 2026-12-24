//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Independent source oracle: compile only; no class is executed. The
// complete fixture set includes invalid generic Class arguments and ordinary
// nonliteral dotted/indexed expressions.
func TestLiteralClaseCalificadoContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	jar := jarDelSDKExigido(t)
	for _, s := range sondasLiteralClaseCalificado {
		t.Run(s.nombre, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "S.java")
			if err := os.WriteFile(p, []byte(s.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(javac, "--release", "8", "-cp", jar, "-d", dir, p).CombinedOutput()
			if (err == nil) != s.acepta {
				t.Fatalf("oráculo inesperado: %v %s", err, out)
			}
			verificaLiteralClaseCalificado(t, s.fuente, s.acepta, jar)
		})
	}
}
