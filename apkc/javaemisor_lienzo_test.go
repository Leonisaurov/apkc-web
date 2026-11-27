package main

import (
	"fmt"
	"math"
	"testing"
)

// fuenteLienzoBug reproduce el patrón de `Lienzo.rayo1` y `Lienzo.rayo6`: la misma coordenada del
// parámetro se lee dos veces, primero en una resta y después en una suma. Si el emisor escribe
// la resta con `/2addr` sobre el registro del parámetro, la suma siguiente lee el valor ya
// modificado y da y2=320 en vez de 500 (medido con dexdump sobre el dex del bug).
const fuenteLienzoBug = `public class Lienzo {
    public static float y2(float cx, float cy) {
        float y1 = cy - 180.0f;
        float y2 = cy + 180.0f;
        return y1 - y1 + y2;
    }

    public static float x2(float cx, float cy) {
        float x1 = cx + 36.0f;
        float x2 = cx + 72.0f;
        return x1 - x1 + x2;
    }
}`

// evaluaCuentas: intérprete diminuto de las pocas palabras que estos métodos emiten. No sustituye
// a ART; comprueba que las instrucciones del dex producen los valores que pide la fuente, leyendo
// los literales de `const` desde la propia palabra siguiente. Los argumentos entran sembrados en
// los últimos registros del marco, como los coloca el emisor.
func evaluaCuentas(t *testing.T, insns []uint16, regs, ins int, cx, cy float32) float32 {
	t.Helper()
	valores := map[int]float32{}
	if ins == 2 {
		valores[regs-ins] = cx
		valores[regs-ins+1] = cy
	}
	for i := 0; i < len(insns); {
		u := insns[i]
		op, alta := byte(u), byte(u>>8)
		switch op {
		case 0x14: // const vAA, #float: el literal de 32 bits va en las dos palabras siguientes
			if i+2 >= len(insns) {
				t.Fatal("const sin las dos palabras del literal")
			}
			bits := uint32(insns[i+1]) | uint32(insns[i+2])<<16
			valores[int(alta)] = math.Float32frombits(bits)
			i += 3
		case 0x01: // move vA, vB
			valores[int(alta&0xf)] = valores[int(alta>>4)]
			i++
		case 0xa6, 0xa7: // add-float / sub-float, 23x
			if i+1 >= len(insns) {
				t.Fatal("cuenta de tres registros sin la segunda palabra")
			}
			sig := insns[i+1]
			dest, izq, der := int(alta), int(sig&0xff), int(sig>>8)
			if op == 0xa6 {
				valores[dest] = valores[izq] + valores[der]
			} else {
				valores[dest] = valores[izq] - valores[der]
			}
			i += 2
		case 0xc6, 0xc7: // add-float/2addr / sub-float/2addr, 12x
			dest, fuente := int(alta&0xf), int(alta>>4)
			if op == 0xc6 {
				valores[dest] += valores[fuente]
			} else {
				valores[dest] -= valores[fuente]
			}
			i++
		case 0x0f: // return vAA
			return valores[int(alta)]
		default:
			t.Fatalf("opcode %#02x no medido por este evaluador", op)
		}
	}
	t.Fatal("el método no termina en return")
	return 0
}

// codigoDeLienzo: el cuerpo dalvik del método pedido en el dex que escribe el emisor, con el
// tamaño del marco para saber dónde se siembran los argumentos.
func codigoDeLienzo(t *testing.T, nombre string) (insns []uint16, regs, ins int) {
	t.Helper()
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/Lienzo.java", contenido: fuenteLienzoBug}}, nil)
	if err != nil {
		t.Fatalf("el emisor rechazó el fuente: %v", err)
	}
	clases := []classFull{}
	for _, s := range salida {
		cf, err := readClassFull(s.datos)
		if err != nil {
			t.Fatalf("la clase emitida no se lee: %v", err)
		}
		clases = append(clases, cf)
	}
	dex, err := dexDeClases(clases)
	if err != nil {
		t.Fatalf("dexar la clase: %v", err)
	}
	d, err := readDex(dex)
	if err != nil {
		t.Fatalf("leer el dex: %v", err)
	}
	porClase, err := d.methodsDeCadaClase()
	if err != nil {
		t.Fatalf("repartir los métodos: %v", err)
	}
	for _, c := range d.classes {
		cd := porClase[c.name]
		for _, m := range append(append([]encodedMethod{}, cd.directs...), cd.virtuals...) {
			if d.methods[m.methodIdx].name != nombre {
				continue
			}
			ci, err := d.readCodeItem(m.codeOff)
			if err != nil {
				t.Fatalf("leer el código de %s: %v", nombre, err)
			}
			return ci.insns, int(ci.registersSize), int(ci.insSize)
		}
	}
	t.Fatalf("no aparece el método %s en el dex", nombre)
	return nil, 0, 0
}

// TestLienzoCoordenadas: el emisor no debe pisar el registro de una coordenada que se lee de
// nuevo. Con (cx, cy) = (180, 320) la fuente pide y2 = 500 y x2 = 252; el dex del bug daba
// y2 = 320 porque la resta de y1 ya había modificado `cy`.
func TestLienzoCoordenadas(t *testing.T) {
	casos := []struct {
		metodo string
		quiere float32
	}{
		{"y2", 500},
		{"x2", 252},
	}
	for _, caso := range casos {
		insns, regs, ins := codigoDeLienzo(t, caso.metodo)
		valor := evaluaCuentas(t, insns, regs, ins, 180, 320)
		if valor != caso.quiere {
			t.Errorf("%s: el dex produce %g, se esperaba %g", caso.metodo, valor, caso.quiere)
		}
	}
}

// fuenteAuditoriaRepite: cada método lee un parámetro dos veces; la primera cuenta podría
// sobrescribir el registro del parámetro si el emisor solo mira la pila JVM para decidir /2addr.
const fuenteAuditoriaRepite = `public class Auditoria {
    public static int restaSuma(int cx, int cy) {
        int y1 = cy - 180;
        int y2 = cy + 180;
        return y2;
    }
    public static int mulSuma(int cx, int cy) {
        int y1 = cy * 3;
        int y2 = cy + 180;
        return y2;
    }
    public static int negSuma(int a) {
        int r = -a;
        return r + a;
    }
    public static int negDosVeces(int a) {
        int r = -a;
        int s = -a;
        return r - s;
    }
}`

// codigoDeAuditoria: el cuerpo dalvik del método pedido en el dex que escribe el emisor, con el
// tamaño del marco para saber dónde se siembran los argumentos.
func codigoDeAuditoria(t *testing.T, nombre string) (insns []uint16, regs, ins int) {
	t.Helper()
	salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "src/Auditoria.java", contenido: fuenteAuditoriaRepite}}, nil)
	if err != nil {
		t.Fatalf("el emisor rechazó el fuente: %v", err)
	}
	clases := []classFull{}
	for _, s := range salida {
		cf, err := readClassFull(s.datos)
		if err != nil {
			t.Fatalf("la clase emitida no se lee: %v", err)
		}
		clases = append(clases, cf)
	}
	dex, err := dexDeClases(clases)
	if err != nil {
		t.Fatalf("dexar la clase: %v", err)
	}
	d, err := readDex(dex)
	if err != nil {
		t.Fatalf("leer el dex: %v", err)
	}
	porClase, err := d.methodsDeCadaClase()
	if err != nil {
		t.Fatalf("repartir los métodos: %v", err)
	}
	for _, c := range d.classes {
		cd := porClase[c.name]
		for _, m := range append(append([]encodedMethod{}, cd.directs...), cd.virtuals...) {
			if d.methods[m.methodIdx].name != nombre {
				continue
			}
			ci, err := d.readCodeItem(m.codeOff)
			if err != nil {
				t.Fatalf("leer el código de %s: %v", nombre, err)
			}
			return ci.insns, int(ci.registersSize), int(ci.insSize)
		}
	}
	t.Fatalf("no aparece el método %s en el dex", nombre)
	return nil, 0, 0
}

// evaluaEnteras: intérprete diminuto de las palabras que emiten estos métodos. Los argumentos
// entran sembrados en los últimos registros del marco, como los coloca el emisor.
func evaluaEnteras(t *testing.T, insns []uint16, regs, ins int, args ...int) int {
	t.Helper()
	valores := map[int]int{}
	for i, a := range args {
		valores[regs-ins+i] = a
	}
	for i := 0; i < len(insns); {
		u := insns[i]
		op, alta := byte(u), byte(u>>8)
		switch op {
		case 0x00: // nop
			i++
		case 0x01: // move vA, vB
			valores[int(alta&0xf)] = valores[int(alta>>4)]
			i++
		case 0x12: // const/4 vA, #+B
			v := int(alta >> 4)
			if v > 7 {
				v -= 16
			}
			valores[int(alta&0xf)] = v
			i++
		case 0x11, 0x13: // const/16 vAA, #+BBBB
			v := int(int16(insns[i+1]))
			valores[int(alta)] = v
			i += 2
		case 0x14: // const vAA, #+BBBBBBBB
			bits := uint32(insns[i+1]) | uint32(insns[i+2])<<16
			valores[int(alta)] = int(int32(bits))
			i += 3
		case 0x90, 0x91, 0x92, 0x93, 0x94: // add/sub/mul/div/rem-int, 23x
			sig := insns[i+1]
			dest, izq, der := int(alta), int(sig&0xff), int(sig>>8)
			switch op {
			case 0x90:
				valores[dest] = valores[izq] + valores[der]
			case 0x91:
				valores[dest] = valores[izq] - valores[der]
			case 0x92:
				valores[dest] = valores[izq] * valores[der]
			case 0x93:
				valores[dest] = valores[izq] / valores[der]
			case 0x94:
				valores[dest] = valores[izq] % valores[der]
			}
			i += 2
		case 0xb0, 0xb1, 0xb2, 0xb3, 0xb4: // add/sub/mul/div/rem-int/2addr, 12x
			dest, fuente := int(alta&0xf), int(alta>>4)
			switch op {
			case 0xb0:
				valores[dest] += valores[fuente]
			case 0xb1:
				valores[dest] -= valores[fuente]
			case 0xb2:
				valores[dest] *= valores[fuente]
			case 0xb3:
				valores[dest] /= valores[fuente]
			case 0xb4:
				valores[dest] %= valores[fuente]
			}
			i++
		case 0x7b: // neg-int vA, vB
			valores[int(alta&0xf)] = -valores[int(alta>>4)]
			i++
		case 0x0f: // return vAA
			return valores[int(alta)]
		default:
			t.Fatalf("opcode %#02x no medido por este evaluador (u=%#04x)", op, u)
		}
	}
	t.Fatal("el método no termina en return")
	return 0
}

// TestAuditoriaVuelca: deja registrada la forma de palabra que elige el emisor para los cuatro
// métodos, para distinguir las formas 12x que pisan el local de las 23x que lo conservan.
func TestAuditoriaVuelca(t *testing.T) {
	for _, nombre := range []string{"restaSuma", "mulSuma", "negSuma", "negDosVeces"} {
		insns, regs, ins := codigoDeAuditoria(t, nombre)
		texto := ""
		for _, u := range insns {
			texto += fmt.Sprintf("%04x ", u)
		}
		t.Logf("%s: regs=%d ins=%d insns=[%s]", nombre, regs, ins, texto)
	}
}

// TestAuditoriaRepiteLectura: un local entero o un parámetro negado se lee dos veces; la cuenta
// intermedia no debe pisar su registro con /2addr ni con neg-int sobre el propio operando.
func TestAuditoriaRepiteLectura(t *testing.T) {
	casos := []struct {
		metodo string
		args   []int
		quiere int
	}{
		{"restaSuma", []int{180, 320}, 500},
		{"mulSuma", []int{180, 320}, 500},
		{"negSuma", []int{5}, 0},
		{"negDosVeces", []int{5}, 0},
	}
	for _, caso := range casos {
		insns, regs, ins := codigoDeAuditoria(t, caso.metodo)
		valor := evaluaEnteras(t, insns, regs, ins, caso.args...)
		if valor != caso.quiere {
			t.Errorf("%s: el dex produce %d, se esperaba %d", caso.metodo, valor, caso.quiere)
		}
	}
}
