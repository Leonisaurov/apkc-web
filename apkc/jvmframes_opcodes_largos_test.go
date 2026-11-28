package main

// Los seis opcodes de bits y desplazamiento de `long` cerraban una laguna: el emisor ya los escribía
// (`javaemisor.go`), pero ni la tabla del caminante (`jvmopcode.go`) ni el intérprete de marcos
// (`jvmframes.go`) los conocían, así que `walkJvmCode` abortaba antes de llegar al dex. Esta prueba
// compila la sonda por la ruta entera —que pasa por `framesDeMetodo`— y compara con javac 17 el
// bytecode y la altura de pila que el análisis calcula: una cuenta mal simulada cambia `max_stack`
// aunque el bytecode emitido sea correcto (y `codeAttr` rechaza la simulación que se pasa de alto).

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// fuenteMarcosBitsLargos: una sonda mínima con un método por opcode, para que cada cuenta se mida
// por separado y el fallo nombre la forma que falta.
const fuenteMarcosBitsLargos = `package p;
public class OpLargosMarcos {
    static long mAnd(long a, long b) { return a & b; }
    static long mOr(long a, long b) { return a | b; }
    static long mXor(long a, long b) { return a ^ b; }
    static long mShl(long a, int n) { return a << n; }
    static long mShr(long a, int n) { return a >> n; }
    static long mUshr(long a, int n) { return a >>> n; }
}
`

// casosMarcosBitsLargos: método, byte del opcode y nombre que da el caminante, medidos con
// `javac 17 --release 8` y `javap -c` sobre esta sonda (el `lreturn` va siempre en el pc siguiente).
var casosMarcosBitsLargos = []struct {
	metodo, nombre string
	op             byte
}{
	{"mAnd", "land", 0x7f},
	{"mOr", "lor", 0x81},
	{"mXor", "lxor", 0x83},
	{"mShl", "lshl", 0x79},
	{"mShr", "lshr", 0x7b},
	{"mUshr", "lushr", 0x7d},
}

func metodoDeClaseMarcos(t *testing.T, clases []classFull, nombre string) classMethod {
	t.Helper()
	for _, c := range clases {
		for _, m := range c.Methods {
			if m.Name == nombre {
				return m
			}
		}
	}
	t.Fatalf("el método %s no está en las clases compiladas", nombre)
	return classMethod{}
}

// describeCamino: lo que `walkJvmCode` dice del `Code`, en la forma `pc:nombre`, para dejar constancia
// de que los seis bytes se caminan y de que ninguno se sale del sitio de otro.
func describeCamino(instrs []jvmInstr) string {
	partes := make([]string, 0, len(instrs))
	for _, in := range instrs {
		partes = append(partes, fmt.Sprintf("%d:%s", in.pc, in.name))
	}
	return strings.Join(partes, " ")
}

// TestLosMarcosConBitsYDesplazamientosLargosSeCalculanIgualQueJavac: la sonda entera se compila con
// el emisor (ruta que exige `walkJvmCode` y `aplica`) y se compara con javac 17. Además se desarman
// los seis bytes seguidos y se comprueba el efecto de pila opcode a opcode.
func TestLosMarcosConBitsYDesplazamientosLargosSeCalculanIgualQueJavac(t *testing.T) {
	jar := jarDelSDKExigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/OpLargosMarcos.java", contenido: fuenteMarcosBitsLargos}}

	emitidas, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("la sonda con los seis opcodes no compila: %v", err)
	}
	raiz := t.TempDir()
	pon(t, raiz, "p/OpLargosMarcos.java", fuenteMarcosBitsLargos)
	suyas := compilaConJavac(t, javac17Exigido(t), jar, raiz, fuentes)

	// Antes de la tabla nueva el primer byte ya abortaba con «opcode outside the table this fork
	// measured»; ahora los seis se leen y ninguno lleva operandos.
	seis := []byte{0x7f, 0x81, 0x83, 0x79, 0x7b, 0x7d}
	caminadas, err := walkJvmCode(seis)
	if err != nil {
		t.Fatalf("walkJvmCode rechaza los seis opcodes de `long`: %v", err)
	}
	if len(caminadas) != len(casosMarcosBitsLargos) {
		t.Fatalf("walkJvmCode devuelve %d instrucciones y son seis", len(caminadas))
	}
	for i, c := range casosMarcosBitsLargos {
		in := caminadas[i]
		if in.op != c.op || in.name != c.nombre || len(in.ops) != 0 {
			t.Errorf("en el byte %d: %s con %d operandos, se esperaba %s sin operandos",
				i, in.name, len(in.ops), c.nombre)
		}
	}
	t.Logf("walkJvmCode(sonda) = %s", describeCamino(caminadas))

	var nuestra classFull
	for _, e := range emitidas {
		cf, err := readClassFull(e.datos)
		if err != nil {
			t.Fatalf("leyendo nuestra clase: %v", err)
		}
		if strings.Contains(cf.Name, "OpLargosMarcos") {
			nuestra = cf
		}
	}
	for _, c := range casosMarcosBitsLargos {
		mi := metodoDeClaseMarcos(t, []classFull{nuestra}, c.metodo)
		suyo := metodoDeClaseMarcos(t, suyas, c.metodo)
		if !bytes.Equal(mi.Code, suyo.Code) {
			t.Errorf("%s: nuestro Code=% x y javac=% x", c.metodo, mi.Code, suyo.Code)
		}
		if mi.MaxStack != suyo.MaxStack {
			t.Errorf("%s: max_stack %d y javac %d", c.metodo, mi.MaxStack, suyo.MaxStack)
		}
		instr, err := walkJvmCode(mi.Code)
		if err != nil {
			t.Errorf("%s: walkJvmCode rechaza el Code emitido: %v", c.metodo, err)
			continue
		}
		t.Logf("walkJvmCode(%s) = %s", c.metodo, describeCamino(instr))
	}
}

// TestFalsificacionDeLosMarcosSinLaTablaDeOpcodesLargos: quitar las seis entradas de la tabla tiene
// que devolver el aborto literal del usuario, antes del dex. Es la prueba de que la laguna estaba en
// el caminante y no en el emisor, que ya escribía los bytes correctos.
func TestFalsificacionDeLosMarcosSinLaTablaDeOpcodesLargos(t *testing.T) {
	jar := jarDelSDKExigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/OpLargosMarcos.java", contenido: fuenteMarcosBitsLargos}}
	guardados := map[byte]jvmOpcode{}
	for _, op := range []byte{0x79, 0x7b, 0x7d, 0x7f, 0x81, 0x83} {
		guardados[op] = jvmMeasured[op]
		delete(jvmMeasured, op)
	}
	defer func() {
		for op, k := range guardados {
			jvmMeasured[op] = k
		}
	}()

	_, err := compilarProyectoJava(fuentes, jar)
	if err == nil {
		t.Fatal("sin las seis entradas la sonda compiló: la falsificación no falsifica")
	}
	if !strings.Contains(err.Error(), "opcode outside the table this fork measured") {
		t.Errorf("el rechazo no nombra la laguna del caminante: %v", err)
	}
	t.Logf("sin la tabla: %v", err)
}

// TestLosMarcosSimulanElEfectoDePilaDeLosOpcodesLargos: los desplazamientos consumen un largo y el
// entero del contador (que va arriba) y devuelven un largo; los de bits consumen dos largos y
// devuelven otro. La falsificación con dos enteros tiene que rechazarse por nombre.
func TestLosMarcosSimulanElEfectoDePilaDeLosOpcodesLargos(t *testing.T) {
	for _, c := range casosMarcosBitsLargos {
		pila := []tipoVerif{verifLargo, verifLargo}
		if c.op == 0x79 || c.op == 0x7b || c.op == 0x7d {
			pila = []tipoVerif{verifLargo, verifInt}
		}
		a := &analisis{est: estadoFrame{pila: pila}}
		_, sigue, err := a.aplica(jvmInstr{pc: 0, op: c.op, name: c.nombre})
		if err != nil {
			t.Fatalf("%s: el análisis de marcos rechaza su propia cuenta: %v", c.nombre, err)
		}
		if !sigue {
			t.Errorf("%s: el análisis corta el bloque en una instrucción sin salto", c.nombre)
		}
		if len(a.est.pila) != 1 || a.est.pila[0] != verifLargo {
			t.Errorf("%s: deja %v y debía dejar un solo largo", c.nombre, a.est.pila)
		}

		mala := &analisis{est: estadoFrame{pila: []tipoVerif{verifInt, verifInt}}}
		if _, _, err := mala.aplica(jvmInstr{pc: 0, op: c.op, name: c.nombre}); err == nil {
			t.Errorf("%s: aceptó dos enteros en la pila", c.nombre)
		}
	}
}
