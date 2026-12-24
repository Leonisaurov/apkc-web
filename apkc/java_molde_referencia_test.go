package main

import (
	"encoding/binary"
	"strings"
	"testing"
)

var sondasMoldeReferencia = []struct {
	nombre, fuente string
	acepta         bool
	estrecha       string
}{
	{"enum_disjoint", `import android.graphics.Paint; public class S { static Paint.Style f(){return (Paint.Style) Paint.Cap.ROUND;} }`, false, ""},
	{"enum_via_object", `import android.graphics.Paint; public class S { static Paint.Style f(){return (Paint.Style)(Object)Paint.Cap.ROUND;} }`, true, "Landroid/graphics/Paint$Style;"},
	{"class_disjoint", `class A{} class B{} public class S{static B f(A a){return (B)a;}}`, false, ""},
	{"class_downcast", `class A{} class B extends A{} public class S{static B f(A a){return (B)a;}}`, true, "LB;"},
	{"class_upcast", `class A{} class B extends A{} public class S{static A f(B a){return (A)a;}}`, true, ""},
	{"final_class_to_interface", `interface I{} final class A{} public class S{static I f(A a){return (I)a;}}`, false, ""},
	{"interface_to_final_class", `interface I{} final class A{} public class S{static A f(I a){return (A)a;}}`, false, ""},
	{"open_class_to_interface", `interface I{} class A{} public class S{static I f(A a){return (I)a;}}`, true, "LI;"},
	{"interface_to_open_class", `interface I{} class A{} public class S{static A f(I a){return (A)a;}}`, true, "LA;"},
	{"final_related", `interface I{} final class A implements I{} public class S{static A f(I a){return (A)a;}}`, true, "LA;"},
	{"interface_cross", `interface I{} interface J{} public class S{static J f(I a){return (J)a;}}`, true, "LJ;"},
	{"array_disjoint", `class A{} class B{} public class S{static B[] f(A[] a){return (B[])a;}}`, false, ""},
	{"array_interface_cross", `interface I{} interface J{} public class S{static J[] f(I[] a){return (J[])a;}}`, true, "[LJ;"},
	{"array_interface_open", `interface I{} class A{} public class S{static A[] f(I[] a){return (A[])a;}}`, true, "[LA;"},
	{"array_primitive_disjoint", `public class S{static long[] f(int[] a){return (long[])a;}}`, false, ""},
	{"array_primitive_to_object_array", `public class S{static Object[] f(int[] a){return (Object[])a;}}`, false, ""},
	{"array_multidim", `public class S{static Object[] f(int[][] a){return (Object[])a;}}`, true, ""},
	{"array_object_downcast", `public class S{static int[] f(Object a){return (int[])a;}}`, true, "[I"},
	{"array_cloneable_downcast", `public class S{static int[] f(Cloneable a){return (int[])a;}}`, true, "[I"},
	{"array_arbitrary_interface", `interface I{} public class S{static I f(int[] a){return (I)a;}}`, false, ""},
	{"array_null", `public class S{static int[] f(){return (int[])null;}}`, true, ""},
	{"reference_null", `class A{} public class S{static A f(){return (A)null;}}`, true, ""},
	{"string_integer", `public class S{static Integer f(String a){return (Integer)a;}}`, false, ""},
}

func verificaMoldeReferencia(t *testing.T, fuente string, acepta bool, estrecha string, jar string) {
	t.Helper()
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, []string{jar})
	if acepta != (err == nil) {
		t.Fatalf("acepta=%v, err=%v", acepta, err)
	}
	if !acepta {
		if len(salida) != 0 || !strings.Contains(err.Error(), "molde de ") {
			t.Fatalf("rechazo no transaccional o ajeno al cast: %v", err)
		}
		return
	}
	if len(dexDeNuestrasClases(t, salida)) == 0 {
		t.Fatal("DEX vacío")
	}
	if estrecha == "" {
		return
	}
	for _, cl := range salida {
		if cl.interno != "S" {
			continue
		}
		cf, e := readClassFull(cl.datos)
		if e != nil {
			t.Fatal(e)
		}
		for _, m := range cf.Methods {
			if m.Name != "f" {
				continue
			}
			ins, e := walkJvmCode(m.Code)
			if e != nil {
				t.Fatal(e)
			}
			p := poolIndex{cf.p}
			for _, in := range ins {
				if in.op == opCheckcast && p.classDescriptor(int(binary.BigEndian.Uint16(in.ops))) == estrecha {
					return
				}
			}
		}
	}
	t.Fatalf("falta checkcast legítimo a %s", estrecha)
}
func TestMoldeReferenciaSinSDK(t *testing.T) {
	jar := jarObjetoArreglo(t)
	for _, s := range sondasMoldeReferencia {
		// Nominal source-only cases require only Object; SDK/Java library names
		// are checked by the measured classpath oracle below.
		if strings.Contains(s.fuente, "android.") || strings.Contains(s.fuente, "String") || strings.Contains(s.fuente, "Integer") || strings.Contains(s.fuente, "Cloneable") {
			continue
		}
		t.Run(s.nombre, func(t *testing.T) { verificaMoldeReferencia(t, s.fuente, s.acepta, s.estrecha, jar) })
	}
}

func TestMoldeReferenciaConSDK(t *testing.T) {
	jar := jarDelSDK(t)
	for _, s := range sondasMoldeReferencia {
		t.Run(s.nombre, func(t *testing.T) { verificaMoldeReferencia(t, s.fuente, s.acepta, s.estrecha, jar) })
	}
}
