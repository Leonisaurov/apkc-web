package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Las clases de este JAR son fichas de resolución, no runtime. Los
// ConstantValue de las pruebas nacen de nuestro compilador o de javac.
func jarConstantesAlias(t *testing.T) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "tipos.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, nombre := range []string{"java/lang/Object", "java/lang/String"} {
		var b bytes.Buffer
		put := func(v uint16) {
			if err := binary.Write(&b, binary.BigEndian, v); err != nil {
				t.Fatal(err)
			}
		}
		utf := func(s string) { b.WriteByte(1); put(uint16(len(s))); b.WriteString(s) }
		clase := func(i uint16) { b.WriteByte(7); put(i) }
		b.Write([]byte{0xca, 0xfe, 0xba, 0xbe})
		put(0)
		put(52)
		super := uint16(0)
		if nombre == "java/lang/Object" {
			put(3)
			utf(nombre)
			clase(1)
		} else {
			put(5)
			utf(nombre)
			clase(1)
			utf("java/lang/Object")
			clase(3)
			super = 4
		}
		for _, n := range []uint16{0x21, 2, super, 0, 0, 0, 0} {
			put(n)
		}
		w, err := z.Create(nombre + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(b.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return ruta
}

const fuenteAliasCadena = `class Fuente { static final String VALOR="mime_type"; } public class S { public static final String ALIAS=Fuente.VALOR; public static String f(){return ALIAS;} }`

func TestConstanteAliasCadenaSinSDK(t *testing.T) {
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: fuenteAliasCadena}}, []string{jarConstantesAlias(t)})
	if err != nil {
		t.Fatal(err)
	}
	var encontrado bool
	for _, c := range salida {
		if c.interno != "S" {
			continue
		}
		cl, err := readClassFull(c.datos)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range cl.Fields {
			if f.Name == "ALIAS" {
				encontrado = true
				if !f.HasConst || f.ConstTag != cpString || f.ConstStr != "mime_type" {
					t.Fatalf("ConstantValue inválido: %#v", f)
				}
			}
		}
		for _, m := range cl.Methods {
			if m.Name == "<clinit>" {
				t.Fatal("constante estática no debe iniciar en runtime")
			}
		}
	}
	if !encontrado {
		t.Fatal("falta el campo ALIAS")
	}
}

const fuenteAliasTipos = `class Fuente {
 static final String TEXT="mime_type";
 static final int INT=65;
 static final long LONG=9007199254740993L;
 static final float FLOAT=1.25f;
 static final double DOUBLE=1.5;
 static final boolean FLAG=true;
}
public class S {
 static final String A=Fuente.TEXT;
 static final String B=A;
 static final byte BYTE=Fuente.INT;
 static final char CHAR=Fuente.INT;
 static final short SHORT=BYTE;
 static final long LONG=SHORT;
 static final float F=Fuente.LONG;
 static final double D=Fuente.FLOAT;
 static final double EXACTA=Fuente.DOUBLE;
 static final boolean YES=Fuente.FLAG;
 static final int FORWARD=S.LATER;
 static final int LATER=7;
 static String read(){return B;}
 static long readLong(){return LONG;}
 static float readFloat(){return F;}
 static boolean readBool(){return YES;}
}`

func TestConstanteAliasTiposSinSDK(t *testing.T) {
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: fuenteAliasTipos}}, []string{jarConstantesAlias(t)})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range salida {
		if c.interno != "S" {
			continue
		}
		cl, err := readClassFull(c.datos)
		if err != nil {
			t.Fatal(err)
		}
		campos := map[string]classField{}
		for _, f := range cl.Fields {
			campos[f.Name] = f
		}
		for nombre, valor := range map[string]int32{"BYTE": 65, "CHAR": 65, "SHORT": 65, "YES": 1, "FORWARD": 7, "LATER": 7} {
			f := campos[nombre]
			if !f.HasConst || f.ConstTag != cpInteger || f.ConstInt != valor {
				t.Fatalf("%s: %#v", nombre, f)
			}
		}
		for _, n := range []string{"A", "B"} {
			f := campos[n]
			if !f.HasConst || f.ConstTag != cpString || f.ConstStr != "mime_type" {
				t.Fatalf("%s: %#v", n, f)
			}
		}
		if f := campos["LONG"]; !f.HasConst || f.ConstTag != cpLong || f.ConstLong != 65 {
			t.Fatalf("LONG: %#v", f)
		}
		if f := campos["F"]; !f.HasConst || f.ConstTag != cpFloat || uint32(f.ConstInt) != math.Float32bits(float32(int64(9007199254740993))) {
			t.Fatalf("F: %#v", f)
		}
		for nombre, valor := range map[string]float64{"D": 1.25, "EXACTA": 1.5} {
			f := campos[nombre]
			if !f.HasConst || f.ConstTag != cpDouble || uint64(f.ConstLong) != math.Float64bits(valor) {
				t.Fatalf("%s: %#v", nombre, f)
			}
		}
		for _, m := range cl.Methods {
			if m.Name == "<clinit>" {
				t.Fatal("constant alias generó <clinit>")
			}
			if strings.HasPrefix(m.Name, "read") && bytes.Contains(m.Code, []byte{opGetstatic}) {
				t.Fatalf("lectura no plegada: %s %x", m.Name, m.Code)
			}
		}
		return
	}
	t.Fatal("no se emitió S")
}

var sondasAliasRechazados = []struct {
	nombre, fuente string
	invalidoJava   bool
}{
	{"cadena_a_entero", `public class S { static final String A="m"; static final int B=A; }`, true},
	{"boolean_a_entero", `public class S { static final boolean A=true; static final int B=A; }`, true},
	{"entero_a_boolean", `public class S { static final int A=1; static final boolean B=A; }`, true},
	{"estrechamiento_fuera_rango", `public class S { static final int A=300; static final byte B=A; }`, true},
	{"long_a_int", `public class S { static final long A=1L; static final int B=A; }`, true},
	{"forward_simple", `public class S { static final int A=B; static final int B=1; }`, true},
	{"privada", `class Fuente { private static final int A=1; } public class S { static final int B=Fuente.A; }`, true},
	{"ciclo", `public class S { static final int A=S.B; static final int B=S.A; }`, false},
	{"no_constante", `public class S { static int A=1; static final int B=A; }`, false},
}

func TestConstanteAliasRechazosSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	for _, s := range sondasAliasRechazados {
		t.Run(s.nombre, func(t *testing.T) {
			res, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: s.fuente}}, []string{jar})
			if err == nil || len(res) > 0 {
				t.Fatalf("se aceptó el alias no válido o no medido: %v", err)
			}
			if strings.Contains(err.Error(), "no esta en el classpath") || !strings.Contains(err.Error(), "linea ") {
				t.Fatalf("rechazo ajeno a ConstantValue: %v", err)
			}
			t.Log(err)
		})
	}
}

func TestConstanteAliasClasspathSinSDK(t *testing.T) {
	jar := jarConstantesAlias(t)
	origen, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/p/Fuente.java", contenido: `package p; public class Fuente { public static final String A="externa"; public static final long L=6L; public static final boolean Z=true; }`}}, []string{jar})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "externo.jar")
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, c := range origen {
		w, err := z.Create(c.interno + ".class")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(c.datos); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	res, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/S.java", contenido: `public class S { static final String A=p.Fuente.A; static final double D=p.Fuente.L; static final boolean Z=p.Fuente.Z; }`}}, []string{jar, ruta})
	if err != nil {
		t.Fatal(err)
	}
	cl, err := readClassFull(res[0].datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range cl.Fields {
		switch f.Name {
		case "A":
			if !f.HasConst || f.ConstTag != cpString || f.ConstStr != "externa" {
				t.Fatalf("%#v", f)
			}
		case "D":
			if !f.HasConst || f.ConstTag != cpDouble || uint64(f.ConstLong) != math.Float64bits(6) {
				t.Fatalf("%#v", f)
			}
		case "Z":
			if !f.HasConst || f.ConstTag != cpInteger || f.ConstInt != 1 {
				t.Fatalf("%#v", f)
			}
		}
	}
}
