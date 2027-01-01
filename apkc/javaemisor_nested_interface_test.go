package main

import "testing"

// Synthetic public member interface: Java makes it static without the
// static modifier. Its constant and method are used from the outer class.
const fuenteInterfazMiembro = `public class Outer {
    public interface Rule {
        int BASE = 7;
        int apply(int x);
    }
    public static int use(Rule r) {
        return r.apply(Rule.BASE);
    }
}`
const fuenteImplMiembro = `public class Impl implements Outer.Rule {
    public int apply(int x) {
        return x + 2;
    }
}`

func TestInterfazMiembroNoCapturaExterior(t *testing.T) {
	fuentes := []fuenteJava{{nombre: "src/Outer.java", contenido: fuenteInterfazMiembro}, {nombre: "src/Impl.java", contenido: fuenteImplMiembro}}
	salida, err := compilarProyectoJava(fuentes, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	clases := map[string]classFull{}
	for _, c := range salida {
		cf, err := readClassFull(c.datos)
		if err != nil {
			t.Fatal(err)
		}
		clases[cf.Name] = cf
	}
	miembro, ok := clases["LOuter$Rule;"]
	if !ok {
		t.Fatal("falta la interfaz miembro")
	}
	if miembro.Access != accPublic|accInterface|accAbstract {
		t.Fatalf("flags ClassFile %#x", miembro.Access)
	}
	if len(miembro.Fields) != 1 || miembro.Fields[0].Name != "BASE" || miembro.Fields[0].Access != accPublic|accStatic|accFinal {
		t.Fatalf("campos incorrectos: %+v", miembro.Fields)
	}
	if len(miembro.Methods) != 1 || miembro.Methods[0].Name != "apply" || miembro.Methods[0].HasCode {
		t.Fatalf("métodos incorrectos: %+v", miembro.Methods)
	}
	if len(miembro.Inners) != 1 || miembro.Inners[0].access != accPublic|accStatic|accInterface|accAbstract {
		t.Fatalf("InnerClasses de Rule: %+v", miembro.Inners)
	}
	exterior := clases["LOuter;"]
	if len(exterior.Inners) != 1 || exterior.Inners[0] != miembro.Inners[0] {
		t.Fatalf("InnerClasses del exterior: %+v", exterior.Inners)
	}
	impl := clases["LImpl;"]
	if len(impl.Interfaces) != 1 || impl.Interfaces[0] != "LOuter$Rule;" {
		t.Fatalf("interfaces de Impl: %+v", impl.Interfaces)
	}
	// Reject invalid modifiers rather than silently emitting an invalid class.
	if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/Bad.java", contenido: "public class Bad { public final interface Rule {} }"}}, jarDelSDK(t)); err == nil {
		t.Fatal("una interfaz final ilegal se aceptó")
	}
}

func TestInterfazMiembroVisibilidadEImplicitos(t *testing.T) {
	fuentes := []fuenteJava{
		{nombre: "src/Scope.java", contenido: `public class Scope {
            interface Default {}
            public static abstract interface Explicit {}
            private interface Hidden {}
        }`},
		{nombre: "src/Contract.java", contenido: `public interface Contract {
            interface Nested {}
        }`},
	}
	salida, err := compilarProyectoJava(fuentes, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]int{"LScope$Default;": accStatic | accAbstract | accInterface,
		"LScope$Explicit;":  accPublic | accStatic | accAbstract | accInterface,
		"LScope$Hidden;":    accPrivate | accStatic | accAbstract | accInterface,
		"LContract$Nested;": accPublic | accStatic | accAbstract | accInterface}
	for _, c := range salida {
		cf, err := readClassFull(c.datos)
		if err != nil {
			t.Fatal(err)
		}
		flags, exists := expected[cf.Name]
		if !exists {
			continue
		}
		if cf.Access != flags&^(accStatic|accPrivate) || len(cf.Fields) != 0 || len(cf.Methods) != 0 {
			t.Fatalf("%s ClassFile flags or captures: %#x %v %v", cf.Name, cf.Access, cf.Fields, cf.Methods)
		}
		if len(cf.Inners) != 1 || cf.Inners[0].access != flags {
			t.Fatalf("%s InnerClasses %#v", cf.Name, cf.Inners)
		}
		delete(expected, cf.Name)
	}
	if len(expected) != 0 {
		t.Fatalf("faltan interfaces %v", expected)
	}
}
