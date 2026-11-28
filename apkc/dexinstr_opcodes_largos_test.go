package main

// Round-trip completo de los seis opcodes de bits y desplazamiento de `long`: fuente → `.class` por
// `codeAttr` (que exige `walkJvmCode` y el análisis de marcos) → dex → `readDex`. Comparar solo el
// `Code` del emisor, como hace `javaemisor_tres_defectos_test.go`, no ve la segunda capa del bug: el
// despachador de `dexinstr.go` y la tabla de formas de `cuentaAncha`.
//
// Las doce palabras que se esperan aquí salieron de `d8` 35.0.1 y `dexdump -d` sobre dos sondas de
// `javac 17 --release 8`: `and-long/2addr v0, v2` = c020, `or-long/2addr` = c120, `xor-long/2addr` =
// c220, `shl-long/2addr` = c320, `shr-long/2addr` = c420, `ushr-long/2addr` = c520; con los dos
// operandos vivos, `and-long v0, v2, v4` = a000 0204 y la misma serie hasta `ushr-long` = a500 0204.

import (
	"fmt"
	"testing"
)

var casosRoundTripLargos = []struct {
	nombre, clase, args, expr, otro string
	opDos, opTres             byte
}{
	{"And", "AuditAnd", "long a, long b", "a & b", "b", 0xc0, 0xa0},
	{"Or", "AuditOr", "long a, long b", "a | b", "b", 0xc1, 0xa1},
	{"Xor", "AuditXor", "long a, long b", "a ^ b", "b", 0xc2, 0xa2},
	{"Shl", "AuditShl", "long a, int n", "a << n", "n", 0xc3, 0xa3},
	{"Shr", "AuditShr", "long a, int n", "a >> n", "n", 0xc4, 0xa4},
	{"Ushr", "AuditUshr", "long a, int n", "a >>> n", "n", 0xc5, 0xa5},
}

// dexDeFuenteLarga: la ruta entera, sin esquivar `codeAttr`.
func dexDeFuenteLarga(t *testing.T, nombre, fuente string) []byte {
	t.Helper()
	emitidas, err := compilarProyectoJava([]fuenteJava{{nombre: "src/" + nombre + ".java", contenido: fuente}}, jarDelSDKExigido(t))
	if err != nil {
		t.Fatalf("compilando con nuestro emisor: %v", err)
	}
	clases := make([]classFull, 0, len(emitidas))
	for _, e := range emitidas {
		cf, err := readClassFull(e.datos)
		if err != nil {
			t.Fatalf("leyendo la clase emitida: %v", err)
		}
		clases = append(clases, cf)
	}
	dex, err := dexDeClases(clases)
	if err != nil {
		t.Fatalf("dexando la clase emitida: %v", err)
	}
	if _, err := readDex(dex); err != nil {
		t.Fatalf("releyendo nuestro dex: %v", err)
	}
	return dex
}

// primeraPalabraDeF: la primera unidad del `code_item` del método `f`.
func primeraPalabraDeF(t *testing.T, dex []byte) uint16 {
	t.Helper()
	d, err := readDex(dex)
	if err != nil {
		t.Fatalf("leyendo el dex: %v", err)
	}
	ci, err := codeItemDeMetodo(d, "f")
	if err != nil {
		t.Fatalf("buscando el method f: %v", err)
	}
	if len(ci.insns) < 2 {
		t.Fatalf("el code_item de f tiene %d palabras y se esperaban al menos dos", len(ci.insns))
	}
	return ci.insns[0]
}

// TestAuditRoundTripOpcodesLargos: los seis casos del auditor, ahora en verde. Cada uno se dexea y
// su primera palabra debe ser la forma `/2addr` medida con `dexdump`.
func TestAuditRoundTripOpcodesLargos(t *testing.T) {
	for _, c := range casosRoundTripLargos {
		t.Run(c.nombre, func(t *testing.T) {
			fuente := fmt.Sprintf("public class %s {\n    static long f(%s) { return %s; }\n}\n",
				c.clase, c.args, c.expr)
			dex := dexDeFuenteLarga(t, c.clase, fuente)
			palabra := primeraPalabraDeF(t, dex)
			if byte(palabra&0xff) != c.opDos {
				t.Errorf("%s: opcode %#02x en la primera palabra %#04x, se esperaba %#02x",
					c.nombre, byte(palabra&0xff), palabra, c.opDos)
			}
			t.Logf("%s: %#04x (%d bytes de dex)", c.nombre, palabra, len(dex))
		})
	}
}

// TestAuditRoundTripOpcodesLargosConOperandoVivo: los mismos seis cuando el izquierdo se relee
// detrás, donde `dexdump` midió la forma de tres registros y el contador de desplazamiento sigue
// siendo una sola palabra. Falsa la rama dedicada de `cuentaAncha` si se aplicara `sueltaPar` al
// derecho.
func TestAuditRoundTripOpcodesLargosConOperandoVivo(t *testing.T) {
	for _, c := range casosRoundTripLargos {
		t.Run(c.nombre, func(t *testing.T) {
			fuente := fmt.Sprintf("public class %sVivo {\n    static long guardado;\n    static long guardado2;\n    static long f(%s) { long r = %s; guardado = a; guardado2 = %s; return r; }\n}\n",
				c.clase, c.args, c.expr, c.otro)
			dex := dexDeFuenteLarga(t, c.clase+"Vivo", fuente)
			palabra := primeraPalabraDeF(t, dex)
			if byte(palabra&0xff) != c.opTres {
				t.Errorf("%s: opcode %#02x en la primera palabra %#04x, se esperaba %#02x",
					c.nombre, byte(palabra&0xff), palabra, c.opTres)
			}
			t.Logf("%s: %#04x (%d bytes de dex)", c.nombre, palabra, len(dex))
		})
	}
}
