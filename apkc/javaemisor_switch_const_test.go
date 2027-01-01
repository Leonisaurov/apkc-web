package main

import "testing"

const fuenteSwitchConst = `public class Selector {
    public interface Codes {
        int A = 7;
        int B = 8;
        int MAX = 2147483647;
        int MIN = -2147483647;
    }
    public int select(int n) {
        switch (n) {
            case Codes.A: return 11;
            case Codes.B: return 13;
            default: return -1;
        }
    }
    public int sparse(int n) {
        switch (n) {
            case Codes.MIN: return 1;
            case Codes.MAX: return 2;
            default: return -1;
        }
    }
    public int high(int n) {
        switch (n) {
            case 2147483646: return 1;
            case Codes.MAX: return 2;
            default: return -1;
        }
    }
}`

func TestSwitchConstantesMiembroYRangoExtremo(t *testing.T) {
	salida, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Selector.java", contenido: fuenteSwitchConst}}, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	var cls []classFull
	for _, x := range salida {
		c, err := readClassFull(x.datos)
		if err != nil {
			t.Fatal(err)
		}
		cls = append(cls, c)
	}
	if dex, err := dexDeClases(cls); err != nil || len(dex) == 0 {
		t.Fatalf("DEX: %v (%d bytes)", err, len(dex))
	}
}

func TestSwitchConstantesRechazaDuplicadoYRango(t *testing.T) {
	for _, fuente := range []string{
		"class A { static final int X=1; int f(int n){switch(n){case X:return 1;case 1:return 2;default:return 0;}} }",
		"class A { static int X=1; int f(int n){switch(n){case X:return 1;default:return 0;}} }",
		"class A { static final long X=1L; int f(int n){switch(n){case X:return 1;default:return 0;}} }",
		"class A { static final int X=256; int f(byte n){switch(n){case X:return 1;default:return 0;}} }",
		"class A { static final int X=1; int f(int n){int X=2; switch(n){case X:return 1;default:return 0;}} }",
		"class A { int f(String n){switch(n){case \"x\":return 1;case \"x\":return 2;default:return 0;}} }",
	} {
		if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/A.java", contenido: fuente}}, jarDelSDK(t)); err == nil {
			t.Fatalf("case inválido aceptado: %s", fuente)
		}
	}
}
