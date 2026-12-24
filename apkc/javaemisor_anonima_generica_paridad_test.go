//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAnonimaGenericaContraJavac17(t *testing.T) {
	j := javac17Exigido(t)
	java := filepath.Join(filepath.Dir(j), "java")
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	fuentes := map[string]string{
		"G": "public interface G<T>{int f(T s);default int d(){return 1;}static int s(){return 5;}}",
		"J": "public interface J<U> extends G<U>{}", "K": "public interface K extends G<String>{}", "Supply": "public interface Supply<T>{T value();}", "Box": "public interface Box<T>{}", "N": "public interface N<T>{int f(Box<T> b);}", "Num": "public class Num{}", "AbstractBox": "public abstract class AbstractBox<T>{public AbstractBox(){}public abstract T get();}",
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		p := filepath.Join(root, n+".java")
		if err := os.WriteFile(p, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, p)
	}
	if b, err := exec.Command(j, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac fixture: %v %s", err, b)
	}
	rutas := []string{jarConstantesAlias(t), jarObligaciones(t), jarAbstractBoxAnonima(t)}
	for _, c := range casosAnonimasGenericas {
		t.Run(c.nombre, func(t *testing.T) {
			dir := filepath.Join(root, c.nombre)
			ref := filepath.Join(dir, "javac")
			propio := filepath.Join(dir, "apkc")
			for _, p := range []string{ref, propio} {
				if err := os.MkdirAll(p, 0755); err != nil {
					t.Fatal(err)
				}
			}
			p := filepath.Join(dir, "S.java")
			if err := os.WriteFile(p, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			b, jerr := exec.Command(j, "--release", "8", "-cp", lib, "-d", ref, p).CombinedOutput()
			if (jerr == nil) != c.acepta {
				t.Fatalf("oráculo javac: %v %s", jerr, b)
			}
			salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != c.acepta {
				t.Fatalf("compilador: acepta=%v err=%v", c.acepta, err)
			}
			if err != nil {
				if len(salida) > 0 {
					t.Fatal("clases tras rechazo")
				}
				return
			}
			rb, err := os.ReadFile(filepath.Join(ref, "S$1.class"))
			if err != nil {
				t.Fatal(err)
			}
			validaAnonimaGenerica(t, c, []claseEmitida{{interno: "S$1", datos: rb}})
			validaAnonimaGenerica(t, c, salida)
			for _, cl := range salida {
				p := filepath.Join(propio, filepath.FromSlash(cl.interno)+".class")
				if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, cl.datos, 0644); err != nil {
					t.Fatal(err)
				}
			}
			cond := "S.make().f(\"x\")==7"
			switch c.nombre {
			case "captura":
				cond = "new S().make(9).f(\"x\")==9"
			case "retorno":
				cond = "S.make().value().equals(\"ok\")"
			case "argumento_anidado":
				cond = "S.make().f(null)==7"
			case "superclase_generica":
				cond = "S.make().get().equals(\"ok\")"
			case "superclase_propia":
				cond = "S.make().f()==7"
			}
			extra := ""
			if c.nombre == "directa" {
				extra = `boolean cast=false; try { ((p.G)S.make()).f(new Object()); } catch(ClassCastException expected){cast=true;} if(!cast)throw new AssertionError("faltó checkcast");`
			}
			driver := filepath.Join(dir, "Driver.java")
			if err := os.WriteFile(driver, []byte("public class Driver {public static void main(String[] a){if(!("+cond+"))throw new AssertionError(\"dispatch\"); "+extra+"}}"), 0644); err != nil {
				t.Fatal(err)
			}
			cp := propio + string(os.PathListSeparator) + lib
			if b, err := exec.Command(j, "--release", "8", "-cp", cp, "-d", propio, driver).CombinedOutput(); err != nil {
				t.Fatalf("driver: %v %s", err, b)
			}
			if b, err := exec.Command(java, "-Xverify:all", "-cp", cp, "Driver").CombinedOutput(); err != nil {
				t.Fatalf("JVM: %v %s", err, b)
			}
		})
	}
}
