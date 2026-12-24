package main

import (
	"encoding/base64"
	"testing"
)

// javac 17 --release 8 -g:none de la sonda sin Android:
//
//	final class Presion {
//	    static double f(float x) {
//	        long l0=100,l1=101,l2=102,l3=103,l4=104,l5=105;
//	        int i0=20,i1=21,i2=22;
//	        double z=x+0.25f;
//	        return z+l0+l1+l2+l3+l4+l5+i0+i1+i2;
//	    }
//	    public static void main(String[] a) {System.out.println(f(0.5f));}
//	}
const presionParJavac = "yv66vgAAADQAKgoAAgADBwAEDAAFAAYBABBqYXZhL2xhbmcvT2JqZWN0AQAGPGluaXQ+AQADKClWBQAAAAAAAABkBQAAAAAAAABlBQAAAAAAAABmBQAAAAAAAABnBQAAAAAAAABoBQAAAAAAAABpBD6AAAAJABUAFgcAFwwAGAAZAQAQamF2YS9sYW5nL1N5c3RlbQEAA291dAEAFUxqYXZhL2lvL1ByaW50U3RyZWFtOwQ/AAAACgAcAB0HAB4MAB8AIAEAB1ByZXNpb24BAAFmAQAEKEYpRAoAIgAjBwAkDAAlACYBABNqYXZhL2lvL1ByaW50U3RyZWFtAQAHcHJpbnRsbgEABChEKVYBAARDb2RlAQAEbWFpbgEAFihbTGphdmEvbGFuZy9TdHJpbmc7KVYAMAAcAAIAAAAAAAMAAAAFAAYAAQAnAAAAEQABAAEAAAAFKrcAAbEAAAAAAAgAHwAgAAEAJwAAAGAABAASAAAAVBQAB0AUAAlCFAALNwUUAA03BxQADzcJFAARNwsQFDYNEBU2DhAWNg8iEhNijTkQGBAfimMhimMWBYpjFgeKYxYJimMWC4pjFQ2HYxUOh2MVD4djrwAAAAAACQAoACkAAQAnAAAAGAADAAEAAAAMsgAUEhq4ABu2ACGxAAAAAAAA"

func TestDexPresionParBajoConLocalesCanonicos(t *testing.T) {
	datos, err := base64.StdEncoding.DecodeString(presionParJavac)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := readClassFull(datos)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := buscaMetodo(cf, "f")
	if !ok {
		t.Fatal("f no está en el ClassFile")
	}
	td := newDexTables()
	if err := td.collectClasses([]classFull{cf}); err != nil {
		t.Fatal(err)
	}
	td.orderTables()
	p := &traduce{t: td, x: poolIndex{p: cf.p}, clase: cf, m: m, locales: m.LocalCount,
		base: m.MaxStack + m.LocalCount + 1}
	// El reparto ordinario todavía reproduce la presión; solo se reintenta
	// el método completo al detectar ese error, no por nombre de clase.
	if err := p.recorre(); !esPresionParBajo(err) {
		t.Fatalf("la sonda ya no llega a la fragmentación de la banda baja: %v", err)
	}

	data, err := dexDeClases([]classFull{cf})
	if err != nil {
		t.Fatal(err)
	}
	d, err := readDex(data)
	if err != nil {
		t.Fatal(err)
	}
	programa, err := cargaPrograma(d)
	if err != nil {
		t.Fatal(err)
	}
	clase := "LPresion;"
	f := programa.clases[clase].metodos["f(F)D"]
	if f == nil {
		t.Fatal("f(F)D no está en el DEX")
	}
	for _, caso := range []struct {
		entrada  float32
		esperado float64
	}{{0.5, 678.75}, {-0.25, 678}, {1048576, 1049254.25}} {
		maquina := nuevaMaquina(programa, nil)
		valor, err := maquina.ejecutaCuerpo(clase, f, []any{caso.entrada}, []string{"F"})
		if err != nil || valor != caso.esperado {
			t.Fatalf("f(%v): resultado DEX %v (%T), esperado %v: %v", caso.entrada, valor, valor, caso.esperado, err)
		}
	}
}
