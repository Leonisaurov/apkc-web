//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSobrecargaInvarianteContraJavac17(t *testing.T) {
	javac := javac17Exigido(t)
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	fuentes := map[string]string{
		"Box": "public interface Box<T>{}",
		"Num": "public class Num{}",
		"Sub": "public class Sub extends Num{}",
		"Outer": `public class Outer<T> {public class Inner {
			public int pick(Box<Num> x){return 1;}
			public int pick(Object x){return 2;}
		}}`,
		"Ops": `public class Ops {
			public static int pick(Box<Num> x){return 1;}
			public static int pick(Object x){return 2;}
			public static int phase(Box<Num> x,int n){return 1;}
			public static int phase(Object x,long n){return 2;}
			public int inst(Box<Num> x){return 1;}
			public int inst(Object x){return 2;}
			public static int fail(Box<Num> x,int n){return 1;}
			public static int fail(Object x,boolean n){return 2;}
			public static int nested(Box<Box<Num>> x){return 1;}
			public static int nested(Object x){return 2;}
		}`,
	}
	args := []string{"--release", "8", "-d", lib}
	for n, s := range fuentes {
		path := filepath.Join(root, n+".java")
		if err := os.WriteFile(path, []byte("package p; "+s), 0644); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	if b, err := exec.Command(javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac biblioteca: %v %s", err, b)
	}
	clases := map[string][]byte{}
	for n := range fuentes {
		path := "p/" + n + ".class"
		b, err := os.ReadFile(filepath.Join(lib, path))
		if err != nil {
			t.Fatal(err)
		}
		clases[path] = b
	}
	miembro, err := os.ReadFile(filepath.Join(lib, "p/Outer$Inner.class"))
	if err != nil {
		t.Fatal(err)
	}
	clases["p/Outer$Inner.class"] = miembro
	rutas := []string{jarConstantesAlias(t), jarDeDependencia(t, root, clases)}
	t.Run("miembro_outer_crudo_observacion", func(t *testing.T) {
		// Un miembro sin Signature de parámetros propios puede depender
		// del tipo del outer. La observación acredita por qué no filtramos;
		// no afirma que APKC soporte toda la selección de receptores anidados.
		d := t.TempDir()
		p := filepath.Join(d, "S.java")
		if err := os.WriteFile(p, []byte(`class S {
			int raw(p.Outer.Inner o,p.Box<p.Sub> x){return o.pick(x);}
			int typed(p.Outer<p.Num>.Inner o,p.Box<p.Sub> x){return o.pick(x);}
		}`), 0644); err != nil {
			t.Fatal(err)
		}
		if b, err := exec.Command(javac, "--release", "8", "-cp", lib, "-d", d, p).CombinedOutput(); err != nil {
			t.Fatalf("javac: %v %s", err, b)
		}
		data, err := os.ReadFile(filepath.Join(d, "S.class"))
		if err != nil {
			t.Fatal(err)
		}
		cf, err := readClassFull(data)
		if err != nil {
			t.Fatal(err)
		}
		refs := refsDeMetodo(t, cf.p)
		for _, desc := range []string{"(Lp/Box;)I", "(Ljava/lang/Object;)I"} {
			if !contieneRef(refs, [3]string{"p/Outer$Inner", "pick", desc}) {
				t.Fatalf("falta la referencia javac %s", desc)
			}
		}
		cp, err := abrirClasspath(rutas)
		if err != nil {
			t.Fatal(err)
		}
		defer cp.cerrar()
		e := &emisor{
			ctx: &contextoJava{busc: cp, propias: map[string]*jclas{}},
			locales: map[string]localVar{"x": {desc: "Lp/Box;", genericoDeclarado: true,
				generico: &tipoArgumento{nombre: "p.Box", args: []tipoArgumento{{nombre: "p.Sub"}}}}},
		}
		cands, err := e.ctx.candidatosDe("p/Outer$Inner", "pick", 1, true)
		if err != nil || len(cands) != 2 {
			t.Fatalf("candidatas: %v %v", cands, err)
		}
		if got := e.filtraSobrecargaInvariante("pick", cands, []jexpr{jacceso{nombre: "x"}}, []string{"Lp/Box;"}); len(got) != 2 {
			t.Fatalf("el filtro eliminó una candidata del miembro: %v", got)
		}
	})
	for _, c := range []struct {
		nombre, fuente, metodo, desc string
	}{
		{"param_incompatible", `class S {int f(p.Box<p.Sub> x){return p.Ops.pick(x);}}`, "pick", "(Ljava/lang/Object;)I"},
		{"param_compatible", `class S {int f(p.Box<p.Num> x){return p.Ops.pick(x);}}`, "pick", "(Lp/Box;)I"},
		{"local_declarada", `class S {int f(p.Box<p.Sub> x){p.Box<p.Sub> y=x;return p.Ops.pick(y);}}`, "pick", "(Ljava/lang/Object;)I"},
		{"instancia", `class S {int f(p.Ops o,p.Box<p.Sub> x){return o.inst(x);}}`, "inst", "(Ljava/lang/Object;)I"},
		{"fase_estricta", `class S {int f(p.Box<p.Sub> x){return p.Ops.phase(x,1);}}`, "phase", "(Ljava/lang/Object;J)I"},
		{"anidado", `class S {int f(p.Box<p.Box<p.Sub>> x){return p.Ops.nested(x);}}`, "nested", "(Ljava/lang/Object;)I"},
		{"crudo", `class S {int f(p.Box x){return p.Ops.pick(x);}}`, "pick", "(Lp/Box;)I"},
		{"nulo", `class S {int f(){return p.Ops.pick(null);}}`, "pick", "(Lp/Box;)I"},
		{"rechazo", `class S {int f(p.Box<p.Sub> x){return p.Ops.fail(x,1);}}`, "fail", ""},
		{"implicita", `class S {int choose(p.Box<p.Num> x){return 1;} int choose(Object x){return 2;} int f(p.Box<p.Sub> x){return choose(x);}}`, "choose", "(Ljava/lang/Object;)I"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := t.TempDir()
			path := filepath.Join(d, "S.java")
			if err := os.WriteFile(path, []byte(c.fuente), 0644); err != nil {
				t.Fatal(err)
			}
			jout, jerr := exec.Command(javac, "--release", "8", "-cp", lib, "-d", d, path).CombinedOutput()
			acepta := c.desc != ""
			if (jerr == nil) != acepta {
				t.Fatalf("javac acepta=%v: %v %s", acepta, jerr, jout)
			}
			out, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: c.fuente}}, rutas)
			if (err == nil) != acepta {
				t.Fatalf("APKC acepta=%v: %v", acepta, err)
			}
			if !acepta {
				if len(out) != 0 {
					t.Fatal("rechazo emitió clases")
				}
				return
			}
			b, err := os.ReadFile(filepath.Join(d, "S.class"))
			if err != nil {
				t.Fatal(err)
			}
			jc, err := readClassFull(b)
			if err != nil {
				t.Fatal(err)
			}
			refs := func(p *pool) []string {
				var ds []string
				for _, r := range refsDeMetodo(t, p) {
					if r[1] == c.metodo {
						ds = append(ds, r[2])
					}
				}
				return ds
			}
			for _, p := range []*pool{jc.p, poolDeEmitida(t, out, "S")} {
				if got := refs(p); !reflect.DeepEqual(got, []string{c.desc}) {
					t.Fatalf("descriptor: %v, quería %s", got, c.desc)
				}
			}
		})
	}
}
