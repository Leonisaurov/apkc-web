package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Estas fuentes no dependen de ningún Android SDK. Solo comparan la regla
// de asignación e invocación de arreglos de Java, no los tipos de su API.
var sondasAsignacionArreglo = []struct {
	nombre, fuente string
	valido         bool
}{
	{"retorno_primitivo", `public class S { static float[] datos(){ return new float[1]; } static double[] f(){ return datos(); } }`, false},
	{"declaracion_primitivo", `public class S { static float[] datos(){ return new float[1]; } static void f(){ double[] a=datos(); } }`, false},
	{"asignacion_primitivo", `public class S { static void f(float[] b){ double[] a=null; a=b; } }`, false},
	{"expresion_asignacion", `public class S { static double[] f(float[] b){ double[] a=null; return (a=b); } }`, false},
	{"argumento_estatico", `public class S { static void g(double[] a){} static void f(float[] b){ g(b); } }`, false},
	{"argumento_receptor", `public class S { void g(double[] a){} void f(S s,float[] b){ s.g(b); } }`, false},
	{"argumento_calificado", `public class S { static void g(double[] a){} void f(float[] b){ S.g(b); } }`, false},
	{"constructor", `public class S { S(double[] a){} static void f(float[] b){ new S(b); } }`, false},
	{"argumento_varargs", `public class S { static void g(double... a){} static void f(float[] b){ g(b); } }`, false},
	{"retorno_referencias", `class A{} class B{} public class S { static A[] f(B[] b){ return b; } }`, false},
	{"estrechamiento_implicito", `class A{} class B extends A{} public class S { static B[] f(A[] a){ return a; } }`, false},
	{"molde_primitivo_incompatible", `public class S { static double[] f(float[] a){ return (double[])a; } }`, false},
	{"estrechamiento_explicito", `class A{} class B extends A{} public class S { static B[] f(A[] a){ return (B[])a; } }`, true},
	{"primitivo_a_objeto", `public class S { static Object f(float[] b){ return b; } }`, true},
	{"primitivo_a_objetos", `public class S { static Object[] f(float[] b){ return b; } }`, false},
	{"objeto_a_primitivo", `public class S { static float[] f(Object b){ return b; } }`, false},
	{"multidim_a_objetos", `public class S { static Object[] f(float[][] b){ return b; } }`, true},
	{"multidim_primitivo_invariante", `public class S { static double[][] f(float[][] b){ return b; } }`, false},
	{"multidim_a_objetos_doble", `public class S { static Object[][] f(float[][] b){ return b; } }`, false},
	{"elemento_primitivo", `public class S { static void f(float[] b,double[][] a){ a[0]=b; } }`, false},
	{"campo_primitivo", `public class S { double[] a; void f(float[] b){ a=b; } }`, false},
	{"retorno_covarianza", `class A{} class B extends A{} public class S { static A[] f(B[] b){ return b; } }`, true},
	{"asignacion_covarianza", `class A{} class B extends A{} public class S { static void f(B[] b){ A[] a=b; a=b; } }`, true},
	{"argumento_covarianza", `class A{} class B extends A{} public class S { static void g(A[] a){} static void f(B[] b){ g(b); } }`, true},
	{"identidad_primitiva", `public class S { static float[] f(float[] a){ return a; } }`, true},
	{"nulo", `public class S { static float[] f(){ return null; } }`, true},
	{"escalares", `public class S { static double f(float a){ return a; } static void g(double a){} static void h(float a){ g(a); } }`, true},
}

// ClassFile mínimo de Object (solo identidad, sin miembros). El resolutor
// recorre hasta Object al buscar métodos; esta ficha basta sin SDK ni JDK.
// No se ejecuta esta clase ni se incluye en los artefactos de salida.
func jarObjetoArreglo(t *testing.T) string {
	t.Helper()
	var c bytes.Buffer
	put := func(n uint16) {
		if err := binary.Write(&c, binary.BigEndian, n); err != nil {
			t.Fatal(err)
		}
	}
	c.Write([]byte{0xca, 0xfe, 0xba, 0xbe})
	put(0)
	put(52)
	put(3)
	c.WriteByte(1)
	put(uint16(len("java/lang/Object")))
	c.WriteString("java/lang/Object")
	c.WriteByte(7)
	put(1)
	for _, n := range []uint16{0x21, 2, 0, 0, 0, 0, 0} {
		put(n)
	}
	ruta := filepath.Join(t.TempDir(), "objeto.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("java/lang/Object.class")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write(c.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestAsignacionArregloSinSDK(t *testing.T) {
	jar := jarObjetoArreglo(t)
	for _, s := range sondasAsignacionArreglo {
		t.Run(s.nombre, func(t *testing.T) {
			salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: s.fuente}}, []string{jar})
			if s.valido {
				if err != nil || len(salida) == 0 {
					t.Fatalf("fuente válido rechazado: %v", err)
				}
				if len(dexDeNuestrasClases(t, salida)) == 0 {
					t.Fatal("DEX vacío")
				}
			} else {
				if err == nil {
					t.Fatalf("fuente inválido aceptado: %d clases", len(salida))
				}
				if !strings.Contains(err.Error(), "conversión de arreglo") && !strings.Contains(err.Error(), "asign") && !strings.Contains(err.Error(), "parametro varargs") && !strings.Contains(err.Error(), "molde de arreglo") {
					t.Fatalf("rechazo ajeno a la regla de tipos: %v", err)
				}
				if strings.Contains(err.Error(), "no esta en el classpath") {
					t.Fatalf("rechazo por falta de clase, no por tipos: %v", err)
				}
				if !strings.Contains(err.Error(), "linea ") {
					t.Errorf("rechazo sin línea: %v", err)
				}
				t.Logf("%v", err)
			}
		})
	}
}
