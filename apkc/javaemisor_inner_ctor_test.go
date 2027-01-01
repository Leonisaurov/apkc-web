package main

import "testing"

const fuenteCtorInterno = `public class OuterCtor {
    int bias = 3;
    public class Cell {
        int base = 4;
        final long number;
        public Cell(long n) {
            number = n + base + bias;
        }
        public long value() { return number; }
    }
    public long compute(long n) {
        return new Cell(n).value();
    }
}`

func TestConstructorInternoExplicitoCapturaYFirma(t *testing.T) {
	clases, err := compilarProyectoJava([]fuenteJava{{nombre: "src/OuterCtor.java", contenido: fuenteCtorInterno}}, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range clases {
		cf, err := readClassFull(c.datos)
		if err != nil {
			t.Fatal(err)
		}
		if cf.Name == "LOuterCtor$Cell;" {
			ctor, ok := buscaMetodo(cf, "<init>")
			if !ok || ctor.Desc != "(LOuterCtor;J)V" || !ctor.HasCode {
				t.Fatalf("constructor interno inválido: %+v", ctor)
			}
			count := 0
			for _, f := range cf.Fields {
				if f.Name == "this$0" && f.Desc == "LOuterCtor;" && f.Access == accFinal|accSynthetic {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("captura exterior inesperada: %+v", cf.Fields)
			}
			return
		}
	}
	t.Fatal("falta clase interna")
}
func TestConstructorInternoEstaticoNoInventaExterior(t *testing.T) {
	for _, fuente := range []string{
		"public class Bad { class Inner { Inner(int n) {} } static Inner bad() { return new Inner(2); } }",
		"public class Bad { class Inner { Inner(int n) {} Inner() { this(2); } } }",
	} {
		if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Bad.java", contenido: fuente}}, jarDelSDK(t)); err == nil {
			t.Fatal("caso inválido o no medido aceptado")
		}
	}
}
