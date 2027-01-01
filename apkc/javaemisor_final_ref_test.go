package main

import "testing"

const fuenteReferenciaFinal = `public class Tokens {
    private static final Object TOKEN = new Object();
    static final String NAME = "ready";
    public Object token() { return TOKEN; }
    public String name() { return NAME; }
}`

func TestReferenciaFinalNoEsConstantValue(t *testing.T) {
	salida, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Tokens.java", contenido: fuenteReferenciaFinal}}, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range salida {
		cf, err := readClassFull(x.datos)
		if err != nil {
			t.Fatal(err)
		}
		if cf.Name != "LTokens;" {
			continue
		}
		visto := map[string]bool{}
		for _, f := range cf.Fields {
			visto[f.Name] = true
			if f.Name == "TOKEN" && (f.Access != accPrivate|accStatic|accFinal || f.HasConst) {
				t.Fatalf("TOKEN no es final no constante: %+v", f)
			}
			if f.Name == "NAME" && (!f.HasConst || f.Access != accStatic|accFinal) {
				t.Fatalf("NAME dejó de ser constante: %+v", f)
			}
		}
		if !visto["TOKEN"] || !visto["NAME"] {
			t.Fatal("faltan campos de Tokens")
		}
		if _, ok := buscaMetodo(cf, "<clinit>"); !ok {
			t.Fatal("falta <clinit>")
		}
	}
	if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Bad.java", contenido: "class Bad { static final Object X=new Object(); static void f(){X=new Object();} }"}}, jarDelSDK(t)); err == nil {
		t.Fatal("reasignación final aceptada")
	}
}
