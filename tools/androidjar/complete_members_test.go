package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestAgregaMiembrosPublicosSinReemplazar(t *testing.T) {
	parse := func(s string) *api {
		t.Helper()
		out, err := leeAPI(strings.NewReader(s))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	base := parse(`package android.test {
  public class Demo {
    field public static final int OLD = 1;
    method public int existing();
  }
}
`)
	src := parse(`package android.test {
  public class Demo {
    field public static final int OLD = 2;
    field public static final int GOOD = 3;
    field public static final int CHANGED = 4;
    field public static final int SOURCE_ONLY = 6;
    method public float existing();
    method public int good();
    method public int sourceOnly();
  }
}
`)
	oracle := parse(`package android.test {
  public class Demo {
    field public static final int OLD = 2;
    field public static final int GOOD = 3;
    field public static final int CHANGED = 5;
    field public static final int ORACLE_ONLY = 7;
    method public float existing();
    method public int good();
    method public int oracleOnly();
  }
}
`)
	c := base.clases["android.test.Demo"]
	oldField, oldMethod := *c.campos[0], *c.metodos[0]
	oldSuper, oldAccess := c.super, c.access
	if n := agregaMiembrosPublicosFijados(base, src, oracle, "android.test."); n != 2 {
		t.Fatalf("adiciones: %d", n)
	}
	if !reflect.DeepEqual(oldField, *c.campos[0]) || !reflect.DeepEqual(oldMethod, *c.metodos[0]) ||
		c.super != oldSuper || c.access != oldAccess || len(c.campos) != 2 || len(c.metodos) != 2 ||
		c.campos[1].nombre != "GOOD" || c.metodos[1].nombre != "good" {
		t.Fatal("cambió una declaración previa o añadió una no concordante")
	}
	if n := agregaMiembrosPublicosFijados(base, src, oracle, "android.test."); n != 0 {
		t.Fatal("no es idempotente")
	}
}

func TestCorrigeDescriptorAnidadoSoloConFuenteYTipoReal(t *testing.T) {
	const key = "example.Dependent"
	makeAPI := func(desc string) *api {
		return &api{clases: map[string]*apiClase{
			key: {interno: "example/Dependent", metodos: []*apiMetodo{
				{nombre: "type", desc: desc, access: 1},
				{nombre: "untouched", desc: "()I", access: 1},
			}},
			"example.Container":       {interno: "example/Container"},
			"example.Container.Inner": {interno: "example/Container$Inner"},
		}}
	}
	incorrect := "()Lexample/Container/Inner;"
	correct := "()Lexample/Container$Inner;"
	actual, src, pub := makeAPI(incorrect), makeAPI(incorrect), makeAPI(correct)
	if err := corrigeDescriptorAnidado(actual, src, pub, key, "type"); err != nil {
		t.Fatal(err)
	}
	if actual.clases[key].metodos[0].desc != correct || actual.clases[key].metodos[1].desc != "()I" {
		t.Fatal("corrección incorrecta")
	}
	actual = makeAPI(incorrect)
	delete(actual.clases, "example.Container.Inner")
	if err := corrigeDescriptorAnidado(actual, src, pub, key, "type"); err == nil || actual.clases[key].metodos[0].desc != incorrect {
		t.Fatal("aceptó tipo no demostrado")
	}
}

func TestDefaultInterfaceMarkerRetained(t *testing.T) {
	a, err := leeAPI(strings.NewReader(`package example {
  public interface I {
    method public default int inherited(int);
    method public static int fromType();
    method public abstract int missing();
  }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	c := a.clases["example.I"]
	if len(c.metodos) != 3 || !c.metodos[0].defaultInterfaceBody || c.metodos[1].defaultInterfaceBody ||
		c.metodos[1].access&8 == 0 || c.metodos[2].defaultInterfaceBody || c.metodos[2].access&0x400 == 0 {
		t.Fatal("modificadores de interfaz")
	}
	before, err := claseDeStub(c, a.clases, false)
	if err != nil {
		t.Fatal(err)
	}
	after, err := claseDeStub(c, a.clases, true)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(before, after) {
		t.Fatal("opción no modifica code de interfaz")
	}
}
