package main

import "testing"

const fuenteAnonimaCampo = `public class Host {
    public static int input() { return 5; }
    Parent a = new Parent(input()) {
        public int result() { return super.result() + 1; }
    };
    static Parent b = new Parent(8L) {
        public int result() { return super.result() + 2; }
    };
    public int result() { return a.result() + b.result(); }
}`
const fuentePadreAnonimaCampo = `public class Parent {
    int n;
    public Parent(long v) { n = (int)v + 10; }
    public Parent(int v) { n = v; }
    public int result() { return n; }
}`

func TestAnonimaCampoConstructorSobrecargaYExterior(t *testing.T) {
	fs := []fuenteJava{{nombre: "src/Host.java", contenido: fuenteAnonimaCampo}, {nombre: "src/Parent.java", contenido: fuentePadreAnonimaCampo}}
	emitidas, err := compilarProyectoJava(fs, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	clases := map[string]classFull{}
	for _, e := range emitidas {
		c, err := readClassFull(e.datos)
		if err != nil {
			t.Fatal(err)
		}
		clases[c.Name] = c
	}
	for _, caso := range []struct {
		nombre, desc string
		captura      bool
	}{
		{"LHost$1;", "(LHost;I)V", true}, {"LHost$2;", "(J)V", false},
	} {
		c, ok := clases[caso.nombre]
		if !ok {
			t.Fatalf("falta %s", caso.nombre)
		}
		m, ok := buscaMetodo(c, "<init>")
		if !ok || m.Desc != caso.desc || !m.HasCode {
			t.Fatalf("%s constructor %+v", caso.nombre, m)
		}
		if !c.EnclosingMethod || c.Enclosing.clase != "LHost;" || c.Enclosing.nombre != "" {
			t.Fatalf("%s enclosing %+v", caso.nombre, c.Enclosing)
		}
		if (len(c.Fields) == 1) != caso.captura {
			t.Fatalf("%s captura %+v", caso.nombre, c.Fields)
		}
	}
}

func TestAnonimaCampoConstructorRechazaIncompatibles(t *testing.T) {
	for _, f := range []string{
		"public class Bad { Runnable x = new Runnable(3) { public void run() {} }; }",
		"public class Bad { Object x = new Object(3) {}; }",
		"public class Bad { static Object x = new Object() { public String toString() { return Bad.this.toString(); } }; }",
	} {
		if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Bad.java", contenido: f}}, jarDelSDK(t)); err == nil {
			t.Fatalf("caso inválido aceptado: %s", f)
		}
	}
}
