//go:build !js

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// El oráculo se ejecuta sobre la misma matriz sin SDK. Si el ejecutable
// javac no está instalado pero existe jdk.compiler (p.ej. una distribución
// recortada de OpenJDK), su punto de entrada por java es el mismo compilador.
// -source/-target 8 no depende de ct.sym y basta: aquí se mide el lenguaje,
// no una API introducida en cierta versión de Java.
func TestAsignacionArregloContraJavac(t *testing.T) {
	ejecutable, err := exec.LookPath("javac")
	var prefijo []string
	if err != nil {
		ejecutable, err = exec.LookPath("java")
		if err != nil {
			t.Fatal("No hay compilador Java para el oráculo de arreglos")
		}
		prefijo = []string{"-m", "jdk.compiler/com.sun.tools.javac.Main"}
	}
	for _, s := range sondasAsignacionArreglo {
		t.Run(s.nombre, func(t *testing.T) {
			raiz := t.TempDir()
			pon(t, raiz, "S.java", s.fuente)
			args := append(append([]string(nil), prefijo...), "-proc:none", "-source", "8", "-target", "8", "-Xlint:-options", "-d", raiz, filepath.Join(raiz, "S.java"))
			salida, err := exec.Command(ejecutable, args...).CombinedOutput()
			if (err == nil) != s.valido {
				t.Fatalf("el resultado de javac no coincide con la regla medida: %v\n%s", err, salida)
			}
			if !s.valido && !strings.Contains(string(salida), "incompatible types") && !strings.Contains(string(salida), "cannot be converted") && !strings.Contains(string(salida), "cannot be applied") {
				t.Fatalf("javac rechazó por un motivo ajeno a la conversión: %s", salida)
			}
		})
	}
}
