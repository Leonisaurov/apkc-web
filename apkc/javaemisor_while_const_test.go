package main

import "testing"

const fuenteWhileConst = `public class Loop {
    public int finite(int n) {
        while (true) {
            if (n == 0) { break; }
            n--;
        }
        return n;
    }
    public int forever() {
        while (true) {
            while (true) { break; }
        }
    }
    public int returns() {
        while (true) { return 7; }
    }
    public void read(java.io.InputStream source) {
        while (true) {
            try {
                source.read();
            } catch (java.io.IOException e) {
                break;
            }
        }
    }
}`

func TestWhileConstanteSalidaYBucleAnidado(t *testing.T) {
	salida, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Loop.java", contenido: fuenteWhileConst}}, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	var cs []classFull
	for _, x := range salida {
		c, err := readClassFull(x.datos)
		if err != nil {
			t.Fatal(err)
		}
		cs = append(cs, c)
	}
	if b, err := dexDeClases(cs); err != nil || len(b) == 0 {
		t.Fatalf("DEX %v (%d bytes)", err, len(b))
	}
	if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Bad.java", contenido: "class Bad { void f(){while(false){return;}} }"}}, jarDelSDK(t)); err == nil {
		t.Fatal("while(false) inalcanzable aceptado")
	}
}
