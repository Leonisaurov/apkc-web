//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func javacAlias(t *testing.T, fuente string) (classFull, error) {
	t.Helper()
	raiz := t.TempDir()
	pon(t, raiz, "S.java", fuente)
	exe, err := exec.LookPath("javac")
	var prefijo []string
	if err != nil {
		exe, err = exec.LookPath("java")
		if err != nil {
			t.Fatal("falta el compilador Java")
		}
		prefijo = []string{"-m", "jdk.compiler/com.sun.tools.javac.Main"}
	}
	args := append(prefijo, "-proc:none", "-source", "8", "-target", "8", "-Xlint:-options", "-d", raiz, filepath.Join(raiz, "S.java"))
	out, err := exec.Command(exe, args...).CombinedOutput()
	if err != nil {
		t.Logf("javac: %s", out)
		return classFull{}, err
	}
	b, err := os.ReadFile(filepath.Join(raiz, "S.class"))
	if err != nil {
		t.Fatal(err)
	}
	return readClassFull(b)
}
func TestConstanteAliasContraJavac(t *testing.T) {
	for _, fuente := range []string{fuenteAliasCadena, fuenteAliasTipos} {
		j, err := javacAlias(t, fuente)
		if err != nil {
			t.Fatal(err)
		}
		clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: fuente}}, []string{jarConstantesAlias(t)})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range clases {
			if c.interno != "S" {
				continue
			}
			n, err := readClassFull(c.datos)
			if err != nil {
				t.Fatal(err)
			}
			if len(n.Fields) != len(j.Fields) {
				t.Fatal("difieren los campos")
			}
			for i, a := range n.Fields {
				b := j.Fields[i]
				if a.Name != b.Name || a.Desc != b.Desc || a.HasConst != b.HasConst || a.ConstTag != b.ConstTag || a.ConstInt != b.ConstInt || a.ConstLong != b.ConstLong || a.ConstStr != b.ConstStr {
					t.Fatalf("ConstantValue difiere: propio %#v / javac %#v", a, b)
				}
			}
		}
	}
	for _, s := range sondasAliasRechazados {
		t.Run(s.nombre, func(t *testing.T) {
			_, err := javacAlias(t, s.fuente)
			if (err != nil) != s.invalidoJava {
				t.Fatalf("clasificación Java incorrecta: %v", err)
			}
		})
	}
}
