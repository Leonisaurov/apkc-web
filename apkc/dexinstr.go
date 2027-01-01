package main

// Traducción del código JVM a palabras dalvik, para el subconjunto que este fork dexa.
//
// Cada formato que se emite aquí salió de las palabras que `d8` escribió sobre los mismos
// `.class` (docs/evidencia.md §21): no hay ni un número de opcode ni una disposición de operandos
// tomada de un manual. Lo que no está medido no se emite: se rechaza por nombre, que es la única
// forma de que un proyecto que necesita más formato lo diga en vez de compilar un dex a medias.
//
// El modelo es una pila sobre registros. Cada entrada de la pila JVM es un registro dalvik; los
// argumentos de un método viven arriba del todo (el formato los busca en `registers_size -
// ins_size`, medido en §20) y los temporales debajo. Un `dup` no cuesta una instrucción: empuja el
// mismo registro, igual que hizo `d8` con el `new`/`dup` del listener.

import (
	"math"
	"sort"
	"strings"
)

// Los opcodes dalvik que este traductor sabe escribir, con el número que tienen en las palabras de
// d8. Un formato 11x pone el registro en la mitad alta de la primera unidad; un 12x parte esa mitad
// en dos nibbles de cuatro bits; un 21c lleva el índice en la segunda unidad; un 22c hace lo mismo
// con dos registros en nibbles; un 35c cuenta los argumentos y reparte registros entre dos
// unidades. La lista es corta a propósito: lo que falta está dicho en los rechazos.
const (
	opRetorna     = 0x0f // 11x return vAA
	opRetornaV    = 0x0e // 10x return-void
	opMueveResult = 0x0a // 11x move-result vAA, medido en el parrafo 66 (`0a00` tras un
	// invoke-static que devuelve I)
	opMueveResultObj = 0x0c // 11x move-result-object vAA

	// los moves de registro, medidos en el parrafo 71: `move v0, v1` sale `0110` y
	// `move-object v0, v3` sale `0730` (12x, destino en el nibble bajo y fuente en el alto)
	opMueve       = 0x01 // 12x move vA, vB
	opMueveObjeto = 0x07 // 12x move-object vA, vB

	// las mismas tres copias en la forma 22v —destino de OCHO bits y fuente de DIECISÉIS—, medida sobre
	// el fichero que escribe `d8 --debug` (parrafo 86): `0202 1200` es `move/from16 v2, v18`,
	// `0501 1300` `move-wide/from16 v1, v19` y `0801 1300` `move-object/from16 v1, v19`. Es lo que hace
	// `d8` cuando una instrucción de cuatro bits tiene que leer un registro alto: lo baja.
	opMueveFrom16       = 0x02 // 22v move/from16 vAA, vBBBB
	opMueveWideFrom16   = 0x05 // 22v move-wide/from16 vAA, vBBBB
	opMueveObjetoFrom16 = 0x08 // 22v move-object/from16 vAA, vBBBB

	// el `long` en el dex, medido con `dexdump -d` sobre `d8 --release` en las sondas `L`, `V` y `M`
	// (parrafo 74): dos registros por valor, el de en medio de cada trío de acceso a campo
	opMueveWide       = 0x04 // 12x move-wide vA, vB
	opMueveResultWide = 0x0b // 11x move-result-wide vAA, `0b00`
	opRetornaWide     = 0x10 // 11x return-wide vAA, `1000`
	opConstWide16     = 0x16 // 21c const-wide/16 vAA, #+BBBB (`1600 0100`)
	opConstWide32     = 0x17 // const-wide/32 vAA, #+BBBBBBBB (`1700 7011 0100`)
	opConstWide       = 0x18 // const-wide vAA, #+BBBBBBBBBBBBBBBB, cuatro unidades (`1800 cb04 fb71 1f01`)
	opIGetWide        = 0x53 // 22c iget-wide vAA, vBB, field@CCCC (`5320 0000`)
	opIPutWide        = 0x5a // 22c iput-wide vAA, vBB, field@CCCC (`5a01 0000`)
	opSGetWide        = 0x61 // 21c sget-wide vAA, field@BBBB (`6102 0000`)
	opSPutWide        = 0x68 // 21c sput-wide vAA, field@BBBB (`6802 0000`)
	opIntALargo       = 0x81 // 12x int-to-long vA, vB (`8120`)
	opLargoAInt       = 0x84 // 12x long-to-int v1, v0 (`8401`)
	opConst4          = 0x12 // 11n const/4 vAA, #+B
	opConst16         = 0x13 // 21c const/16 vAA, #+BBBB
	opConstAlto16     = 0x15 // 21c const/high16 vAA, #+BBBB0000
	opConst           = 0x14 // 31u const vAA, #+BBBBBBBB —asi sale `1.0f` (`1400 0000 803f`, parrafo 80)
	opConstWideAlto16 = 0x19 // 21c const-wide/high16 vAA, #+BBBB000000000000 (`1902 f03f` = 1.0, parrafo 80)
	opConstString     = 0x1a // 21c const-string vAA, string@BBBB
	opConstClase      = 0x1c // 21c const-class vAA, type@BBBB (medido en el parrafo 89: `1c00 0700`)
	opNuevaInstancia  = 0x22 // 21c new-instance vAA, type@BBBB
	opIget            = 0x52 // 22c iget vAA, vBB, field@CCCC
	opIgetObject      = 0x54 // 22c iget-object vAA, vBB, field@CCCC
	opIputObject      = 0x5b // 22c iput-object vAA, vBB, field@CCCC
	opInvocaVirtual   = 0x6e // 35c invoke-virtual
	opInvocaSuper     = 0x6f // 35c invoke-super
	opInvocaDirecto   = 0x70 // 35c invoke-direct
	opInvocaEstatico  = 0x71 // 35c invoke-static
	opInvocaInterfaz  = 0x72 // 35c invoke-interface

	// leidos de `d8` sobre la sonda del parrafo 50: `sget v0, field@0` sale 0x60 y su indice,
	// `sput` 0x67, `check-cast v1, type@1` 0x1f y su indice, `return-object v1` 0x11. Las dos de
	// referencia se midieron el 2026-11-01 sobre `System.out.println` (parrafo 62):
	// `sget-object v0, field@0` es `6200 0000` y `sput-object v1, field@1` es `6901 0100`, o sea la
	// misma forma 21c y el mismo hueco de dos opcodes entre el entero y el de objeto (wide en medio).
	opSget       = 0x60 // 21c sget vAA, field@BBBB
	opSput       = 0x67 // 21c sput vAA, field@BBBB
	opSgetObject = 0x62 // 21c sget-object vAA, field@BBBB
	opSputObject = 0x69 // 21c sput-object vAA, field@BBBB

	// Los dos switch, medidos en el parrafo 64: `d8` escribe `packed-switch v0, +0x30` (0x2b) con el
	// payload `0100` + tamaño + first_key + destinos detrás de todos los cuerpos, y en `--debug`
	// `sparse-switch v0, +0x20` (0x2c) con `0200` + tamaño + pares (clave, destino) ascendentes. En los
	// dos, si ninguna clave casa se sigue por la instrucción siguiente, así que el defecto se escribe
	// como un `goto` de una unidad detrás del switch.
	opCambioEmpaquetado = 0x2b // 31t packed-switch vAA, +BBBBBBBB
	opCambioDisperso    = 0x2c // 31t sparse-switch vAA, +BBBBBBBB
	identEmpaquetado    = 0x0100
	identDisperso       = 0x0200
	opCheckcastDex      = 0x1f // 21c check-cast vAA, type@BBBB
	opInstanceDex       = 0x20 // 22c instance-of vAA, vBB, type@CCCC (`2010 0002` en `Ins2.f`, parrafo 79)
	opRetornaObjeto     = 0x11 // 11x return-object vAA
	opIput              = 0x59 // 22c iput vAA, vBB, field@CCCC (visto en el <init> de la sonda)

	// los accesos a campos estrechos, medidos con `d8` y `dexdump` sobre `Ang` (los cuatro tipos de
	// una palabra que no son `int` ni `float`). En la 22c de instancia: `iget-boolean` 0x55,
	// `iget-byte` 0x56, `iget-char` 0x57 y `iget-short` 0x58, con sus `iput-*` 0x5c-0x5f. En la 21c
	// estática: `sget-boolean` 0x63, `sget-byte` 0x64, `sget-char` 0x65 y `sget-short` 0x66, con sus
	// `sput-*` 0x6a-0x6d. El `int` y el `float` siguen por la forma genérica 0x52/0x59 y 0x60/0x67.
	opIgetBoolean = 0x55 // 22c iget-boolean vAA, vBB, field@CCCC (`5510 0600`)
	opIgetByte    = 0x56 // 22c iget-byte (`5610 0000`)
	opIgetChar    = 0x57 // 22c iget-char (`5710 0200`)
	opIgetShort   = 0x58 // 22c iget-short (`5810 0400`)
	opIputBoolean = 0x5c // 22c iput-boolean (`5c01 0600`)
	opIputByte    = 0x5d // 22c iput-byte (`5d01 0000`)
	opIputChar    = 0x5e // 22c iput-char (`5e01 0200`)
	opIputShort   = 0x5f // 22c iput-short (`5f01 0400`)
	opSgetBoolean = 0x63 // 21c sget-boolean (`6300 0700`)
	opSgetByte    = 0x64 // 21c sget-byte (`6400 0100`)
	opSgetChar    = 0x65 // 21c sget-char (`6500 0300`)
	opSgetShort   = 0x66 // 21c sget-short (`6600 0500`)
	opSputBoolean = 0x6a // 21c sput-boolean (`6a00 0700`)
	opSputByte    = 0x6b // 21c sput-byte (`6b00 0100`)
	opSputChar    = 0x6c // 21c sput-char (`6c00 0300`)
	opSputShort   = 0x6d // 21c sput-short (`6d00 0500`)

	// los monitores, medidos con `d8`/`dexdump` sobre `Moni`: `monitor-enter` 0x1d y `monitor-exit`
	// 0x1e, los dos 11x con la referencia del candado en vAA (`1d01`, `1e01`).
	opMonitorEntra = 0x1d // 11x monitor-enter vAA
	opMonitorSale  = 0x1e // 11x monitor-exit vAA

	// las comparaciones anchas, medidas en el párrafo 81 sobre dos sondas de `d8 --debug` leídas con
	// `readDex`: bloque contiguo 0x2d..0x31, formato 23x (`op|AA` y después `BB|CC<<8`), con el
	// destino en un registro suelto y las dos parejas de operandos detrás. El 0x32 (`if-eq`) estaba
	// medido desde el párrafo 52 y es con el que se consume el entero que dejan.
	opFcmplDex = 0x2d // 23x fcmpl vAA, vBB, vCC
	opFcmpgDex = 0x2e // 23x fcmpg
	opDcmplDex = 0x2f // 23x dcmpl
	opDcmpgDex = 0x30 // 23x dcmpg
	opLcmpDex  = 0x31 // 23x lcmp

	// los arreglos, medidos en el parrafo 66 sobre `Arreglos` dexado por `d8` y desarmado con
	// `dexdump -d` del aparato: `array-length v0, v0` sale `2100` (12x, destino en el nibble bajo y
	// fuente en el alto), `new-array v0, v0, [I` sale `2300 0500` (22c: registros en el byte alto y el
	// type_id detrás), `aget v2, v3, v1` sale `4402 0301` (23x: op | AA, después BB | CC<<8), y las
	// variantes de objeto están en el mismo hueco: `aget-object` 0x46, `aput` 0x4b, `aput-object` 0x4d.
	opLongitudArreglo = 0x21 // 12x array-length vA, vB
	opNuevoArreglo    = 0x23 // 22c new-array vA, vB, type@CCCC
	opAget            = 0x44 // 23x aget vAA, vBB, vCC
	opAgetAncho       = 0x45 // 23x aget-wide, medido en `Arr.leeLargo` (parrafo 84)
	opAgetObjeto      = 0x46 // 23x aget-object vAA, vBB, vCC
	opAput            = 0x4b // 23x aput vAA, vBB, vCC
	opAputAncho       = 0x4c // 23x aput-wide, medido en `Arr.escribeLargo` (parrafo 84)
	opAputObjeto      = 0x4d // 23x aput-object vAA, vBB, vCC
	// los arreglos estrechos, medidos con `d8` y `dexdump` sobre `Arre`: `aget-boolean` 0x47,
	// `aget-byte` 0x48, `aget-char` 0x49 y `aget-short` 0x4a, con sus `aput-*` 0x4e-0x51. El JVM
	// usa `baload`/`bastore` para el `byte[]` y el `boolean[]`, así que cuál de los dos sale depende
	// del tipo del arreglo (`[B` o `[Z`), que este traductor rastrea sobre la pila.
	opAgetBoolean = 0x47 // 23x aget-boolean vAA, vBB, vCC (`4700 0001`)
	opAgetByte    = 0x48 // 23x aget-byte (`4800 0001`)
	opAgetChar    = 0x49 // 23x aget-char (`4900 0001`)
	opAgetShort   = 0x4a // 23x aget-short (`4a00 0001`)
	opAputBoolean = 0x4e // 23x aput-boolean (`4e02 0001`)
	opAputByte    = 0x4f // 23x aput-byte (`4f02 0001`)
	opAputChar    = 0x50 // 23x aput-char (`5002 0001`)
	opAputShort   = 0x51 // 23x aput-short (`5102 0001`)

	// las excepciones, medidas en el parrafo 71 sobre `T` dexado por `d8`: `throw v1` sale `2701`
	// (11x) y el handler empieza con `move-exception vAA` (0x0d, 11x) cuando la excepcion se usa
	opMueveExcepcion = 0x0d // 11x move-exception vAA
	opLanza          = 0x27 // 11x throw vAA

	// la familia de cuentas enteras sobre dos registros, en el orden ad-sub-mul-div-rem que la
	// sonda verifico en cuatro de sus miembros (add 0xb0, sub 0xb1, div 0xb3, y el shl 0xb8 de la
	// misma tabla contigua) y que la otra familia, la de literal, reproduce en el mismo orden
	// (add-int/lit8 0xd8, mul 0xda, div 0xdb, rem 0xdc)
	opSumaInt2    = 0xb0 // 12x add-int/2addr
	opRestaInt2   = 0xb1 // 12x sub-int/2addr
	opMultiplica2 = 0xb2 // 12x mul-int/2addr
	opDivide2     = 0xb3 // 12x div-int/2addr
	opResiduo2    = 0xb4 // 12x rem-int/2addr

	// las branquias, leidas de las palabras de `d8` sobre la sonda del parrafo 52: `if (a == b)`
	// escribe 0x2133 = if-ne v1, v2 y su desplazamiento en la unidad siguiente; `ifne` sobre un
	// entero sale if-nez 0x39; `ifnull` sale if-eqz 0x38 (el nulo es cero para dalvik) y `goto`
	// 0x28 con el desplazamiento de ocho bits en la mitad alta de su propia unidad.
	opSalto  = 0x28 // 10t goto +AAAA (ocho bits en la mitad alta de la propia unidad)
	opGoto16 = 0x29 // 21t goto/16 +AAAA (desplazamiento de 16 bits en la unidad siguiente)
	opGoto32 = 0x2a // 30t goto/32 +AAAAAAAA (32 bits con signo en las dos unidades siguientes)
	// familia de dos registros (22c con desplazamiento) y de uno (21t), en el mismo orden que la
	// de enteros del JVMS: eq, ne, lt, ge, gt, le
	opIfEq, opIfNe, opIfLt, opIfGe, opIfGt, opIfLe       = 0x32, 0x33, 0x34, 0x35, 0x36, 0x37
	opIfEqz, opIfNez, opIfLtz, opIfGez, opIfGtz, opIfLez = 0x38, 0x39, 0x3a, 0x3b, 0x3c, 0x3d
)

// las dos tablas de branquias. La inversion de la condicion ya la hizo javac al escribir el .class
// (el emisor la midio en el parrafo 52), asi que aqui solo se cambia de mnemonic: `if_icmpne` del
// JVMS es `if-ne` de dalvik, y `ifnonnull` es `if-nez`, porque el null es cero para la maquina.
var ifContraCero = map[string]byte{
	"ifeq": opIfEqz, "ifne": opIfNez, "iflt": opIfLtz, "ifge": opIfGez, "ifgt": opIfGtz, "ifle": opIfLez,
	"ifnull": opIfEqz, "ifnonnull": opIfNez,
}

var ifEntreDos = map[string]byte{
	"if_icmpeq": opIfEq, "if_icmpne": opIfNe, "if_icmplt": opIfLt,
	"if_icmpge": opIfGe, "if_icmpgt": opIfGt, "if_icmple": opIfLe,
	// la comparacion de referencias baja a las mismas `if-eq`/`if-ne` de dos registros (parrafo 89)
	"if_acmpeq": opIfEq, "if_acmpne": opIfNe,
}

// inversaBranquia empareja cada if-* de dalvik con su contraria. La condicional larga no existe en
// el formato: cuando el destino no cabe en 16 bits, d8 invierte la condición y pone el salto de
// verdad en un goto/32 (medido con javac 17 y d8 sobre `Largo32`: `ifle` del .class sale `if-gtz v2, +5; goto/32`).
var inversaBranquia = map[byte]byte{
	opIfEq: opIfNe, opIfNe: opIfEq,
	opIfLt: opIfGe, opIfGe: opIfLt,
	opIfGt: opIfLe, opIfLe: opIfGt,
	opIfEqz: opIfNez, opIfNez: opIfEqz,
	opIfLtz: opIfGez, opIfGez: opIfLtz,
	opIfGtz: opIfLez, opIfLez: opIfGtz,
}

// saltoAtras guarda el destino y el origen de una branquia JVM que vuelve hacia atrás. Con el pc de
// una carga anterior basta para saber que esa lectura se repetirá después de la cuenta.
type saltoAtras struct {
	destino int
	origen  int
}

// traduce es el estado de un método mientras se traduce. Se corre dos veces: la primera con una
// base tan ancha como la pila máxima que midió javap, para saber cuántos temporales hacen falta de
// verdad; la segunda con esa cuenta como base, que es lo que fija dónde caen los argumentos y por
// tanto las palabras definitivas.
type traduce struct {
	t             *dexTables
	x             poolIndex
	clase         classFull
	m             classMethod
	base          int           // primer registro de los locales: cuántos temporales se usan
	locales       int           // m.LocalCount, medido sobre el .class
	enPila        []int         // registro de cada entrada de la pila JVM
	pilaTipo      []byte        // tipo de arreglo primitivo de cada entrada (0 si no lo es o no se sabe)
	pilaAncho     []bool        // la entrada ocupa dos palabras (`long`/`double`), para las permutaciones
	pilaMove      []byte        // move con el que se copia la entrada si hay que desalojarla (0 si no se sabe)
	tipoLocal     map[int]byte  // por ranura de local JVM: tipo de arreglo primitivo (0 si no)
	ultimaLectura map[int]int   // por ranura de local JVM: último pc en que se lee, para no pisarlo con /2addr
	lecturas      map[int][]int // por ranura de local JVM: TODOS los pc de carga, no solo el último
	retrocesos    []saltoAtras  // pares destino/origen de las branquias que vuelven hacia atrás
	libres        []int         // temporales ya muertos
	renom         map[int]int   // local JVM -> registro que lo guarda, cuando d8 lo fundió con otro
	fijos         map[int]bool  // temporal que quedó atado a un local: ya no es reusable
	kindFijo      map[int]byte  // move (opMueve/Objeto/Wide) con el que se copió un registro atado, para desalojarlo
	altos         map[int]bool  // registro ALTO de un par vivo: no se libera hasta que muera el par
	pcs           map[int]int   // pc JVM -> unidad dalvik donde cae su instrucción, para resolver saltos
	promover      map[int]byte  // pc JVM -> escalón de la branquia: 16, 32 o condicional con 32
	saltos        []parcheDEX   // branquias abiertas: dónde va el desplazamiento y a qué pc apunta

	localesCanonicos bool // segundo reparto: cada local conserva su ranura en todo el método

	// la reconciliación del reparto en los puntos de unión (dexunion.go): los pc donde empieza un
	// bloque, los que se alcanzan cayendo, el reparto canónico de cada comienzo, los saltos que llegan
	// a cada uno y los bloques que igualan a los que no coinciden
	comienzos map[int]bool
	caidas    map[int]bool
	pilaEn    map[int]estadoPila
	sitios    []puntoDeUnion
	union     map[int][]int
	pads      []padRecon
	fronteras []fronteraUnion
	cargas    []cargaSwitch // payloads de switch, que se escriben al final del cuerpo
	siguiente int           // próximo temporal nuevo
	pico      int           // el mayor número de temporal usado
	techo     bool          // la base es un límite duro: solo en la pasada que escribe las palabras
	w         []uint16
	outs      int // la llamada más ancha, que es el outs_size del §20
	err       error
}

func (p *traduce) falla(in jvmInstr, motivo string) {
	if p.err == nil {
		p.err = &traduceError{pc: in.pc, nombre: in.name, motivo: motivo}
	}
}

type traduceError struct {
	pc     int
	nombre string
	motivo string
}

func (e *traduceError) Error() string {
	return "at pc " + itoa(e.pc) + ", " + e.nombre + ": " + e.motivo
}

// esPresupuesto: el fallo es del reparto de registros —la base se quedó corta—, y eso se arregla
// repitiendo la medida con más temporales. Cualquier otro motivo (un opcode sin medir, un tipo sin
// internar) no mejora subiendo la base y se devuelve tal cual, sin dar vueltas.
func esPresupuesto(err error) bool {
	te, ok := err.(*traduceError)
	if !ok {
		return false
	}
	return strings.HasPrefix(te.motivo, "it needs more temporaries") ||
		strings.HasPrefix(te.motivo, "it needs more wide temporaries") ||
		strings.HasPrefix(te.motivo, "the /range block needs more temporaries")
}

// esPresionParBajo distingue la fragmentación de la banda baja de un opcode
// desconocido. Ampliar solo el marco no crea más pares de cuatro bits.
func esPresionParBajo(err error) bool {
	e, ok := err.(*traduceError)
	return ok && e.motivo == "no low register pair is free to carry a high wide slot down"
}

// Un alias de un local alto es válido en una secuencia lineal, pero no
// necesariamente domina sus usos tras una rama o un handler. Repartir todos
// los locales de ese método en sus ranuras canónicas es la salida segura.
const motivoAliasLocalNoDominante = "a high local alias may not dominate all control-flow paths"

func requiereLocalesCanonicos(err error) bool {
	e, ok := err.(*traduceError)
	return esPresionParBajo(err) || (ok && e.motivo == motivoAliasLocalNoDominante)
}
func (p *traduce) requiereAliasCanonico(in jvmInstr) bool {
	if !p.localesCanonicos && (len(p.comienzos) > 0 || len(p.m.Tries) > 0) {
		p.falla(in, motivoAliasLocalNoDominante)
		return true
	}
	return false
}

// ocupado: el registro no se puede repartir. Está ocupado si es un local (`fijos`), si es la mitad
// alta de un par vivo (`altos`) o si lo usa un valor de la pila. Sin esta comprobación el par nuevo
// caía sobre la mitad alta de un par vivo: medido en ART con `ArrMain`, donde `move-result-wide v7`
// (par v7,v8) y `int-to-double` pedían (8,9) y los dos pares se solapaban en v8.
func (p *traduce) ocupado(r int) bool {
	if p.fijos[r] || p.altos[r] {
		return true
	}
	for _, v := range p.enPila {
		if v == r {
			return true
		}
	}
	return false
}

// toma: un registro temporal nuevo, o el último que murió. Reutilizar es lo que hace el marco más
// pequeño; la muerte la decide suelta, que mira la pila antes de devolver el registro.
func (p *traduce) toma(in jvmInstr) int {
	if n := len(p.libres); n > 0 {
		r := p.libres[n-1]
		p.libres = p.libres[:n-1]
		return r
	}
	r := p.siguiente
	p.siguiente++
	for p.ocupado(r) {
		r = p.siguiente
		p.siguiente++
	}
	if p.siguiente > p.pico {
		p.pico = p.siguiente
	}
	if p.techo && r >= p.base {
		p.falla(in, "it needs more temporaries than the max stack javap measured")
	}
	return r
}

// tomaPar: dos registros **consecutivos** para un valor ancho. Las formas `*-wide` del dex nombran la
// mitad baja y la alta se sobreentiende, así que un par suelto no vale: medido en `d8` sobre `L` y `V`
// (parrafo 74), donde `const-wide/16 v0` va seguido de `add-long/2addr v0, v4` y del `return-wide v0`.
// La bolsa se recorre entera buscando el par consecutivo **más bajo**, no solo las dos últimas
// entradas: medido con `Lp/Ver;flotantes` después del §80, donde la bolsa `[0 2 3 4 5 6 7]` sí tenía
// par (2,3) y la regla de las dos últimas pedía dos registros nuevos, llevando el marco a v17.
func (p *traduce) tomaPar(in jvmInstr) int {
	bajo := -1
	for _, a := range p.libres {
		if bajo >= 0 && a >= bajo {
			continue
		}
		for _, b := range p.libres {
			if b == a+1 {
				bajo = a
				break
			}
		}
	}
	if bajo >= 0 {
		vivas := []int{}
		for _, r := range p.libres {
			if r != bajo && r != bajo+1 {
				vivas = append(vivas, r)
			}
		}
		p.libres = vivas
		p.marcaPar(bajo)
		return bajo
	}
	r := p.siguiente
	for p.ocupado(r) || p.ocupado(r+1) {
		r += 2
	}
	p.siguiente = r + 2
	if p.siguiente > p.pico {
		p.pico = p.siguiente
	}
	p.marcaPar(r)
	if p.techo && r+1 >= p.base {
		p.falla(in, "it needs more wide temporaries than the max stack javap measured")
	}
	return r
}

// marcaPar: la mitad alta del par queda protegida mientras el par viva en la pila (ver `altos`).
func (p *traduce) marcaPar(r int) {
	if p.altos == nil {
		p.altos = map[int]bool{}
	}
	p.altos[r+1] = true
}

// sueltaPar: devuelve las dos mitades, en el orden que `tomaPar` vuelve a reconocer, solo cuando el
// par ya no está en la pila; la marca de la mitad alta se retira con él.
func (p *traduce) sueltaPar(r int) {
	for _, vivo := range p.enPila {
		if vivo == r {
			return
		}
	}
	delete(p.altos, r+1)
	p.suelta(r + 1)
	p.suelta(r)
}

// cargaLargo: `lconst_0`, `lconst_1` y `ldc2_w` bajan a las tres formas de constante ancha que escribe
// d8, según el tamaño del valor: `const-wide/16` (`1600 0200`), `const-wide/32` (`1700 7011 0100`) o
// `const-wide` con los ocho bytes en little-endian (`1800 cb04 fb71 1f01` para 1234567890123L).
func (p *traduce) cargaLargo(in jvmInstr, v int64) {
	// las constantes anchas nombran el registro en ocho bits: se pide un par que quepa
	r := p.tomaParBajo(in, 0xfe)
	if p.err != nil {
		return
	}
	if !p.octeto(r, in) {
		return
	}
	switch {
	case v == int64(int16(v)):
		p.palabra(uint16(opConstWide16) | uint16(r&0xff)<<8)
		p.palabra(uint16(int16(v)))
	case v == int64(int32(v)):
		p.palabra(uint16(opConstWide32) | uint16(r&0xff)<<8)
		p.palabra(uint16(uint32(v)))
		p.palabra(uint16(uint32(v) >> 16))
	default:
		p.palabra(uint16(opConstWide) | uint16(r&0xff)<<8)
		for i := 0; i < 4; i++ {
			p.palabra(uint16(uint64(v) >> uint(16*i)))
		}
	}
	p.pushAncho(r)
}

// cuentaAncha: las cuentas de `long`, `float` y `double`, con el mismo reparto que
// `cuentaEntera` (parrafo 66): `/2addr` sobre el operando muerto, conmutando si hace falta, y la forma
// de tres registros si los dos siguen vivos. Medido en `d8`: `add-long/2addr v0, v4` (`bb40`),
// `mul-long v4, v4, v0` (`9d04 0400`) y `div-long/2addr v0, v2` (`be20`) (parrafo 74); para el punto
// flotante, `sub-float/2addr v0, v1` = `c701` en `resta` y `add`/`mul`/`div` de `double` =
// 0xcb/0xcd/0xce en `suma`, `por` y `divide`, leidos sobre su fichero en el parrafo 80. Las formas de
// tres registros del `float` y del `double` no las escribio ninguna sonda, así que ese camino se
// rechaza por nombre.
//
// Los seis de bits y desplazamiento de `long` se midieron con `d8` 35.0.1 y `dexdump -d` sobre dos
// sondas de `javac 17 --release 8`: `and` 0xc020, `or` 0xc120, `xor` 0xc220, `shl` 0xc320, `shr`
// 0xc420 y `ushr` 0xc520 en la forma `/2addr`, y `a000 0204`, `a100 0204`, `a200 0204`, `a300 0204`,
// `a400 0204` y `a500 0204` en la de tres registros cuando los dos operandos siguen vivos. Los tres
// desplazamientos tienen el contador `int` de UNA palabra, así que no se suelta con `sueltaPar` y no
// conmutan: van por una rama propia.
func (p *traduce) cuentaAncha(in jvmInstr) {
	dos := map[string]byte{
		"ladd": 0xbb, "lsub": 0xbc, "lmul": 0xbd, "ldiv": 0xbe, "lrem": 0xbf,
		"fadd": 0xc6, "fsub": 0xc7, "fmul": 0xc8, "fdiv": 0xc9, "frem": 0xca,
		"dadd": 0xcb, "dsub": 0xcc, "dmul": 0xcd, "ddiv": 0xce, "drem": 0xcf,
		"land": 0xc0, "lor": 0xc1, "lxor": 0xc2,
		"lshl": 0xc3, "lshr": 0xc4, "lushr": 0xc5,
	}
	tres := map[string]byte{
		"ladd": 0x9b, "lsub": 0x9c, "lmul": 0x9d, "ldiv": 0x9e, "lrem": 0x9f,
		// la forma de tres registros de `float` y `double` (23x), medida en el §130 sobre el
		// fichero de `d8`: `ab02 0210` = `add-double v2, v2, v16` cuando un operando no cabe en un
		// nibble y no hay `/2addr` que lo cubra
		"fadd": 0xa6, "fsub": 0xa7, "fmul": 0xa8, "fdiv": 0xa9, "frem": 0xaa,
		"dadd": 0xab, "dsub": 0xac, "dmul": 0xad, "ddiv": 0xae, "drem": 0xaf,
		"land": 0xa0, "lor": 0xa1, "lxor": 0xa2,
		"lshl": 0xa3, "lshr": 0xa4, "lushr": 0xa5,
	}
	op, ok := dos[in.name]
	if !ok {
		p.falla(in, "a wide arithmetic opcode this translator does not know")
		return
	}
	conmuta := strings.HasSuffix(in.name, "add") || strings.HasSuffix(in.name, "mul") ||
		in.name == "land" || in.name == "lor" || in.name == "lxor"
	desplaza := in.name == "lshl" || in.name == "lshr" || in.name == "lushr"
	// el `long` y el `double` ocupan dos palabras; el `float` comparte la tabla pero es una
	ancho := in.name[0] == 'l' || in.name[0] == 'd'
	b := p.pop(in)
	a := p.pop(in)
	if p.err != nil {
		return
	}
	vivo := func(r int) bool {
		for _, v := range p.enPila {
			if v == r || v+1 == r {
				return true
			}
		}
		return p.vivoLocal(r, in.pc)
	}
	// la forma de dos registros exige que los dos operandos quepan en un nibble; si no, la de tres
	// registros (23x) es la única que los puede nombrar, y es la que escribe `d8` (§130). Con un
	// operando muerto, `d8` usa ese mismo registro como destino (`ab00 0010` = `add-double v0, v0,
	// v16`), así que no hace falta temporal.
	cabe := func(r int) bool { return !p.techo || (r >= 0 && r <= 15) }
	if desplaza {
		// El derecho es el contador `int`: una sola palabra, no un par. No conmuta, así que el
		// resultado nunca se escribe sobre él; solo se usa `/2addr` cuando el largo izquierdo
		// muere aquí, y si sigue vivo se pide un par nuevo para la forma de tres registros.
		tresDesplaza := func(destino int) {
			tresOp, medida := tres[in.name]
			if !medida {
				p.falla(in, "a shift opcode with no measured three-register form")
				return
			}
			if !p.octeto(destino, in) || !p.octeto(a, in) || !p.octeto(b, in) {
				return
			}
			u1, u2 := unidad23x(tresOp, destino, a, b)
			p.palabra(u1)
			p.palabra(u2)
			p.pushAncho(destino)
			p.sueltaPar(a)
			p.suelta(b)
		}
		if !vivo(a) && cabe(a) && cabe(b) {
			if !p.nibble(a, in) || !p.nibble(b, in) {
				return
			}
			p.palabra(unidad12x(op, a, b))
			p.pushAncho(a)
			p.suelta(b)
			return
		}
		if !vivo(a) {
			tresDesplaza(a)
			return
		}
		r := p.tomaPar(in)
		if p.err != nil {
			return
		}
		// No conmuta: aunque el contador muera aquí, el resultado ancho no se escribe sobre
		// una sola palabra suya. La forma de tres registros es la que midió `dexdump`.
		tresDesplaza(r)
		return
	}
	tresRegistros := func(destino int) {
		tresOp, medida := tres[in.name]
		if !medida {
			p.falla(in, "a wide arithmetic opcode with no measured three-register form")
			return
		}
		if !p.octeto(destino, in) || !p.octeto(a, in) || !p.octeto(b, in) {
			return
		}
		u1, u2 := unidad23x(tresOp, destino, a, b)
		p.palabra(u1)
		p.palabra(u2)
		if ancho {
			p.pushAncho(destino)
		} else {
			p.push(destino)
		}
		p.sueltaPar(a)
		p.sueltaPar(b)
	}
	switch {
	case !vivo(a):
		if cabe(a) && cabe(b) {
			if !p.nibble(a, in) || !p.nibble(b, in) {
				return
			}
			p.palabra(unidad12x(op, a, b))
			if ancho {
				p.pushAncho(a)
			} else {
				p.push(a)
			}
			p.sueltaPar(b)
			return
		}
		tresRegistros(a)
	case conmuta && !vivo(b):
		if cabe(a) && cabe(b) {
			if !p.nibble(b, in) || !p.nibble(a, in) {
				return
			}
			p.palabra(unidad12x(op, b, a))
			if ancho {
				p.pushAncho(b)
			} else {
				p.push(b)
			}
			p.sueltaPar(a)
			return
		}
		tresRegistros(b)
	default:
		r := p.tomaPar(in)
		if p.err != nil {
			return
		}
		tresRegistros(r)
	}
}

// negacion: `ineg`, `lneg`, `fneg` y `dneg` (0x74-0x77 del JVMS; medidos con `javac`, `d8` y
// `dexdump` sobre una sonda de los cuatro anchos, sin tocar `docs/`). Cada uno es un
// solo operando y sale en la forma 12x de DEX —`neg-int` 0x7b, `neg-long` 0x7d, `neg-float` 0x7f y
// `neg-double` 0x80, con el destino en el nibble bajo y la fuente en el alto—. Medido con `d8` y
// `dexdump` sobre `Neg.ni/nl/nf/nd`: los cuatro salen `7b00`, `7d00`, `7f00` y `8000`, o sea
// `neg-* v0, v0`, negando en el sitio del operando porque muere aquí. Si la fuente sigue viva por un
// `dup` se escribe en un temporal; un valor ancho viaja como par consecutivo y se suelta con
// `sueltaPar`, igual que en las cuentas.
func (p *traduce) negacion(in jvmInstr) {
	especificacion, ok := map[string]struct {
		op    byte
		ancho bool
	}{
		"ineg": {0x7b, false}, "lneg": {0x7d, true},
		"fneg": {0x7f, false}, "dneg": {0x80, true},
	}[in.name]
	if !ok {
		p.falla(in, "a negation this translator does not know")
		return
	}
	a := p.pop(in)
	if p.err != nil {
		return
	}
	vivo := func(r int) bool {
		for _, v := range p.enPila {
			if v == r || (especificacion.ancho && v+1 == r) {
				return true
			}
		}
		return p.vivoLocal(r, in.pc)
	}
	destino := a // en su sitio: pop ya lo sacó de la pila y nadie más lo nombra
	if vivo(a) {
		if especificacion.ancho {
			destino = p.tomaPar(in)
		} else {
			destino = p.toma(in)
		}
		if p.err != nil {
			return
		}
	}
	if !p.nibble(destino, in) || !p.nibble(a, in) {
		return
	}
	p.palabra(unidad12x(especificacion.op, destino, a))
	if especificacion.ancho {
		p.pushAncho(destino)
	} else {
		p.push(destino)
	}
	if destino != a {
		if especificacion.ancho {
			p.sueltaPar(a)
		} else {
			p.suelta(a)
		}
	}
}

// monitor: `monitorenter` 0xc2 y `monitorexit` 0xc3 del JVMS salen como `monitor-enter` 0x1d y
// `monitor-exit` 0x1e de DEX (11x con la referencia del candado en vAA). Medido con `d8`/`dexdump`
// sobre `Moni`: `synchronized` deja `1d01` al entrar y `1e01` al salir, y en el cuerpo nace un
// `monitorexit` de más en la salida normal que comparte la referencia guardada en un local. Las dos
// formas consumen la referencia y no dejan valor; solo cambia el opcode.
func (p *traduce) monitor(in jvmInstr, op byte) {
	r := p.pop(in)
	if p.err != nil {
		return
	}
	if !p.octeto(r, in) {
		return
	}
	p.palabra(unidad11x(op, r))
	p.suelta(r)
}

// comparaAncha: `lcmp`, `fcmpl`, `fcmpg`, `dcmpl` y `dcmpg` (párrafo 81). Consume las dos parejas
// —el largo o el flotante de cada lado— y deja el entero -1/0/1 en un temporal suelto, porque los
// dos operandos pueden seguir vivos por un `dup`. La rama que lo consume es la `if-*z` de siempre.
func (p *traduce) comparaAncha(in jvmInstr) {
	op, ok := map[string]byte{
		"fcmpl": opFcmplDex, "fcmpg": opFcmpgDex,
		"dcmpl": opDcmplDex, "dcmpg": opDcmpgDex,
		"lcmp": opLcmpDex,
	}[in.name]
	if !ok {
		p.falla(in, "a wide comparison this translator does not know")
		return
	}
	b := p.pop(in)
	a := p.pop(in)
	if p.err != nil {
		return
	}
	r := p.toma(in)
	if p.err != nil {
		return
	}
	if !p.octeto(r, in) || !p.octeto(a, in) || !p.octeto(b, in) {
		return
	}
	u1, u2 := unidad23x(op, r, a, b)
	p.palabra(u1)
	p.palabra(u2)
	p.sueltaPar(b)
	p.sueltaPar(a)
	p.push(r)
}

// conviertePalabra: una conversion que no cambia el numero de palabras (`int-to-float` 0x82 y
// `float-to-int` 0x87, parrafo 80): un registro dentro y otro fuera.
func (p *traduce) conviertePalabra(in jvmInstr, op byte) {
	r := p.pop(in)
	if p.err != nil {
		return
	}
	// la 12x nombra los dos registros en cuatro bits: la fuente se copia si no cabe y el destino
	// se pide bajo. En el caso normal los dos ya caben y sale el mismo `unidad12x` de siempre.
	fuente, copia := p.aseguraRegistro(in, r, 15, opMueve, false)
	if p.err != nil {
		return
	}
	d := p.tomaBajo(in, 15)
	if p.err != nil {
		return
	}
	p.palabra(unidad12x(op, d, fuente))
	if copia {
		p.suelta(fuente)
	}
	p.suelta(r)
	p.push(d)
}

// cargaFlotante: un `float` en un temporal. Lo que va en el registro son los **bits** de 32, no el
// numero: `0.0f` sale `const/4 v0, #0` —asi lo escribe `d8` en `FyD.constanteCorta`— y `1.0f` es
// `const v0, #+0x3F800000` (parrafo 80).
func (p *traduce) cargaFlotante(in jvmInstr, v float64) {
	// `const/4` (11n) nombra el registro en cuatro bits; las otras formas de constante, en ocho.
	// Si se pide uno bajo, el caso normal devuelve el mismo y el `const/4` sale igual.
	r := p.tomaBajo(in, 15)
	if p.err != nil {
		return
	}
	p.palabraFlotante(r, v, in)
	p.push(r)
	p.ponMoveCima(opMueve)
}

// palabraFlotante: la instruccion de constante que cabe, con el destino ya elegido.
func (p *traduce) palabraFlotante(r int, v float64, in jvmInstr) {
	if !p.cabeOcteto(r) {
		p.falla(in, "a float constant register that does not fit eight bits")
		return
	}
	bits := uint32(math.Float32bits(float32(v)))
	switch {
	case p.cabeNibble(r) && bits == uint32(uint32(int8(bits))):
		p.palabra(unidad11n(opConst4, r, int(int8(bits))))
	case bits == uint32(uint32(int16(bits))):
		p.palabra(uint16(opConst16) | uint16(r&0xff)<<8)
		p.palabra(uint16(int16(bits)))
	default:
		// `const vAA, #+BBBBBBBB` (31u): dos unidades de literal
		p.palabra(uint16(opConst) | uint16(r&0xff)<<8)
		p.palabra(uint16(bits))
		p.palabra(uint16(bits >> 16))
	}
}

// cargaDoble: un `double` en un par de registros, con los bits de 64. `d8` escribe `1.0` como
// `const-wide/high16 v2, #+0x3FF0` (dos unidades) y `3.14159` como `const-wide` de cinco (parrafo 80);
// la eleccion es del emisor, no del formato, así que basta con que la forma sea valida.
func (p *traduce) cargaDoble(in jvmInstr, v float64) {
	r := p.tomaParBajo(in, 0xfe)
	if p.err != nil {
		return
	}
	if !p.octeto(r, in) {
		return
	}
	bits := math.Float64bits(v)
	switch {
	case bits == uint64(uint64(int64(int16(bits)))):
		p.palabra(uint16(opConstWide16) | uint16(r&0xff)<<8)
		p.palabra(uint16(int16(bits)))
	case bits<<16 == 0:
		// los dieciseis bits altos con signo y el resto ceros: `const-wide/high16` (0x19), dos
		// unidades —asi escribe `d8` el `1.0` de `deEntero` y el `-2.5` de `negativo` (parrafo 80)—
		p.palabra(uint16(opConstWideAlto16) | uint16(r&0xff)<<8)
		p.palabra(uint16(bits >> 48))
	case bits == uint64(uint64(int64(int32(bits)))):
		p.palabra(uint16(opConstWide32) | uint16(r&0xff)<<8)
		p.palabra(uint16(uint32(bits)))
		p.palabra(uint16(uint32(bits) >> 16))
	default:
		p.palabra(uint16(opConstWide) | uint16(r&0xff)<<8)
		for i := 0; i < 4; i++ {
			p.palabra(uint16(bits >> uint(16*i)))
		}
	}
	p.pushAncho(r)
}

// convierteEnAncho: `i2l` sale `int-to-long vA, vB` (`8120` para v0, v2), un registro suelto dentro de
// un par (parrafo 74).
func (p *traduce) convierteEnAncho(in jvmInstr, op byte) {
	r := p.pop(in)
	if p.err != nil {
		return
	}
	// la fuente es ancha solo en `l2d`/`d2l`; en el resto es un `int`/`float` suelto
	if in.name[0] == 'l' || in.name[0] == 'd' {
		fuente, copia := p.aseguraRegistro(in, r, 14, opMueveWide, true)
		if p.err != nil {
			return
		}
		d := p.tomaParBajo(in, 14)
		if p.err != nil {
			return
		}
		p.palabra(unidad12x(op, d, fuente))
		if copia {
			p.sueltaPar(fuente)
		}
		p.sueltaPar(r)
		p.pushAncho(d)
		return
	}
	fuente, copia := p.aseguraRegistro(in, r, 15, opMueve, false)
	if p.err != nil {
		return
	}
	// `int-to-long vA, vA`: el destino puede reutilizar el registro del int si su vecino está libre,
	// que es lo que hace d8 y evita pedir un par cuando solo quedan sueltos bajos. Pero el vecino
	// tiene que EXISTIR: `ocupado` indexa rejillas dispersas y contesta «libre» para cualquier
	// registro fuera de `registers_size`, así que un `fuente` en el último registro del marco daba
	// `int-to-long v1, v1` sobre un par (v1,v2) inexistente. ART lo corta entero con
	// `wide register index out of range (1+1 >= 2)` (medido con `Ancho.id(int)` de javac 17); d8
	// reserva el par bajo y deja `registers=4` con `int-to-long v0, v3`.
	vecinoDentro := fuente >= 0 && fuente+1 < p.base+p.locales
	enSitio := fuente >= 0 && fuente <= 14 && vecinoDentro && !p.ocupado(fuente+1)
	if !enSitio && fuente >= 0 && fuente <= 14 && vecinoDentro {
		// el vecino del par lo ocupa un valor que se puede mover (pila o local atado): se libera
		if p.liberaRegistro(in, fuente+1) {
			enSitio = !p.ocupado(fuente + 1)
		}
	}
	var d int
	if enSitio {
		d = fuente
		// `int-to-long vA, vA` deja un par vivo (vA, vA+1): la mitad alta se marca y se saca de la
		// bolsa. `toma` devuelve de `libres` sin mirar `altos`, así que si no se quita la reutiliza
		// y corrompe el `long`; `sueltaPar` devuelve las dos mitades cuando el par muere.
		p.marcaPar(d)
		for i, v := range p.libres {
			if v == d+1 {
				p.libres = append(p.libres[:i], p.libres[i+1:]...)
				break
			}
		}
	} else {
		d = p.tomaParBajo(in, 14)
		if p.err != nil {
			return
		}
	}
	p.palabra(unidad12x(op, d, fuente))
	if copia && !enSitio {
		p.suelta(fuente)
	}
	// el int original muere; si es el propio destino (en el sitio, sin copia) no se suelta
	if !enSitio || copia {
		p.suelta(r)
	}
	p.pushAncho(d)
}

// convierteDeAncho: `l2i` sale `long-to-int v1, v0` (`8401`).
func (p *traduce) convierteDeAncho(in jvmInstr, op byte) {
	r := p.pop(in)
	if p.err != nil {
		return
	}
	// la fuente es un par ancho; el destino, una palabra. Los dos van en cuatro bits en la 12x.
	fuente, copia := p.aseguraRegistro(in, r, 14, opMueveWide, true)
	if p.err != nil {
		return
	}
	p.sueltaPar(r)
	d := p.tomaBajo(in, 15)
	if p.err != nil {
		return
	}
	p.palabra(unidad12x(op, d, fuente))
	if copia {
		p.sueltaPar(fuente)
	}
	p.push(d)
}

// typeIdxDe: el `type_id` de un descriptor, con rechazo con nombre si la pasada de colecta no lo
// internó. Leer el mapa a secas devuelve cero para una clave ausente, y un cero mal escrito es un dex
// que `dexdump` traga y ART corta en ejecución: medido con `p.W2.dos` después del §79, donde la clase
// del `instanceof CharSequence` no se volvía a nombrar en todo el fichero y la instrucción salía
// `instance-of v5, v4, I` («instance-of on unexpected class Integer»).
func (p *traduce) typeIdxDe(desc string, in jvmInstr) int {
	i, ok := p.t.typeIdx[desc]
	if !ok {
		p.falla(in, "the type_id "+desc+" was never interned (the collector does not follow this operand)")
		return 0
	}
	return i
}

// suelta: devuelve un temporal solo si ninguna otra entrada de la pila lo está usando. Comprobarlo
// cada vez cuesta un recorrido corto y es lo que impide que un dup pierda un valor por escribir dos
// vivos en el mismo registro. Y un local nunca se suelta: por debajo de base solo hay temporales, y
// el registro de un argumento se vuelve a leer en la llamada siguiente.
func (p *traduce) suelta(r int) {
	if r >= p.base {
		return
	}
	if p.fijos[r] {
		// atado a un local: vive mientras viva el método
		return
	}
	for _, vivo := range p.enPila {
		if vivo == r {
			return
		}
	}
	// `altos`: r es la mitad ALTA de un par que sigue vivo. La pila guarda solo el registro bajo, así
	// que sin esta marca la mitad alta se liberaba con el par vivo y el plan la reutilizaba (medido en
	// ART con `ArrMain`: `mul-double/2addr v7, v8` con los pares v7,v8 y v8,v9 solapados,
	// `wide register v7 has type Double (Low Half)`).
	if p.altos[r] {
		return
	}
	p.libres = append(p.libres, r)
}

func (p *traduce) pop(in jvmInstr) int {
	if len(p.enPila) == 0 {
		p.falla(in, "the JVM stack is empty: there is nothing to drop")
		return 0
	}
	r := p.enPila[len(p.enPila)-1]
	p.enPila = p.enPila[:len(p.enPila)-1]
	if n := len(p.pilaTipo); n > 0 {
		p.pilaTipo = p.pilaTipo[:n-1]
	}
	if n := len(p.pilaAncho); n > 0 {
		p.pilaAncho = p.pilaAncho[:n-1]
	}
	if n := len(p.pilaMove); n > 0 {
		p.pilaMove = p.pilaMove[:n-1]
	}
	return r
}

func (p *traduce) push(r int) { p.pushValor(r, 0, false) }

// pushTipo apila un registro con el tipo de arreglo primitivo que lleva, si es uno: 'B', 'Z', 'C' o
// 'S', o 0 cuando no es un arreglo de esos. Es lo que permite elegir entre `aget-byte` 0x48 y
// `aget-boolean` 0x47 para el `baload` y el `bastore` del JVMS, que no distinguen `[B` de `[Z`.
func (p *traduce) pushTipo(r int, tipo byte) { p.pushValor(r, tipo, false) }

// pushAncho apila un valor de dos palabras (`long` o `double`), que es una sola entrada de la pila
// JVM pero dos ranuras: lo que necesitan `dup2`, `dup2_x1`, `dup2_x2` y `swap` para no confundir una
// pareja ancha con dos valores sueltos.
func (p *traduce) pushAncho(r int) { p.pushValor(r, 0, true) }

func (p *traduce) pushValor(r int, tipo byte, ancho bool) {
	p.enPila = append(p.enPila, r)
	p.pilaTipo = append(p.pilaTipo, tipo)
	p.pilaAncho = append(p.pilaAncho, ancho)
	// por defecto, el valor es de una palabra y se copia con `move` (entero o flotante); las
	// referencias y los anchos lo cambian con `ponMoveCima`
	p.pilaMove = append(p.pilaMove, opMueve)
}

// ponMoveCima fija cómo se copia la entrada de arriba si hay que desalojarla: `move-object/from16`
// para una referencia, `move-wide/from16` para un ancho. Los enteros y flotantes no se marcan y no se
// desalojan (un `move` sobre una referencia sería otro tipo y el verificador lo rechazaría).
func (p *traduce) ponMoveCima(mv byte) {
	if n := len(p.pilaMove); n > 0 {
		p.pilaMove[n-1] = mv
	}
}

// anchoCima: la entrada de arriba ocupa dos palabras.
func (p *traduce) anchoCima() bool {
	if n := len(p.pilaAncho); n > 0 {
		return p.pilaAncho[n-1]
	}
	return false
}

// ponAnchoCima fija si la entrada de arriba ocupa dos palabras, después de apilarla.
func (p *traduce) ponAnchoCima(ancho bool) {
	if n := len(p.pilaAncho); n > 0 {
		p.pilaAncho[n-1] = ancho
	}
}

// tipoCima: el tipo de arreglo de la entrada de arriba de la pila, 0 si no se sabe.
func (p *traduce) tipoCima() byte {
	if n := len(p.pilaTipo); n > 0 {
		return p.pilaTipo[n-1]
	}
	return 0
}

// ponTipoCima fija el tipo de arreglo de la entrada de arriba, después de apilarla.
func (p *traduce) ponTipoCima(tipo byte) {
	if n := len(p.pilaTipo); n > 0 {
		p.pilaTipo[n-1] = tipo
	}
}

// valorPila es una entrada de la pila JVM con lo que hace falta para permutarla: el registro, el
// tipo de arreglo que lleva y si ocupa dos palabras. Las permutaciones del JVMS (`dup*`, `swap`) no
// emiten instrucción en DEX —los valores comparten registro—, pero la pila virtual tiene que quedar
// con la forma del JVMS para que la instrucción siguiente consuma los registros correctos.
type valorPila struct {
	r     int
	tipo  byte
	ancho bool
	move  byte
}

// saca desapila una entrada con su tipo y su ancho.
func (p *traduce) saca(in jvmInstr) valorPila {
	if len(p.enPila) == 0 {
		p.falla(in, "the JVM stack is empty: there is nothing to drop")
		return valorPila{}
	}
	n := len(p.enPila)
	v := valorPila{r: p.enPila[n-1], tipo: p.pilaTipo[n-1], ancho: p.pilaAncho[n-1], move: p.pilaMove[n-1]}
	p.enPila = p.enPila[:n-1]
	p.pilaTipo = p.pilaTipo[:n-1]
	p.pilaAncho = p.pilaAncho[:n-1]
	p.pilaMove = p.pilaMove[:n-1]
	return v
}

// mete apila una entrada con su tipo, su ancho y cómo se copia.
func (p *traduce) mete(v valorPila) {
	p.pushValor(v.r, v.tipo, v.ancho)
	p.ponMoveCima(v.move)
}

// bloqueDos saca las dos ranuras de arriba como una lista en orden de abajo a arriba: un valor ancho
// ocupa las dos, o dos valores de una palabra. Es lo que distingue las cuatro formas del `dup2_x2`.
func (p *traduce) bloqueDos(in jvmInstr) []valorPila {
	if p.anchoCima() {
		return []valorPila{p.saca(in)}
	}
	v1 := p.saca(in)
	v2 := p.saca(in)
	return []valorPila{v2, v1}
}

// permutaPila: las siete permutaciones de pila del JVMS (`dup`, `dup_x1`, `dup_x2`, `dup2`,
// `dup2_x1`, `dup2_x2`, `swap`) sobre la pila virtual. Duplicar o intercambiar valores que ya están
// en sus registros no escribe ninguna palabra; solo se reordena `enPila` (con tipo y ancho) para que
// la siguiente instrucción encuentre lo que espera. Medido con `javac`/`d8`/`dexdump` sobre `Pila`:
// `oa[0] = oa[1] = null` deja `dup_x2` forma 1 y `la[0] = la[1] = 7L` deja `dup2_x2` con el tope
// ancho; en DEX los dos desaparecen y d8 solo reutiliza registros.
func (p *traduce) permutaPila(in jvmInstr) {
	switch in.name {
	case "dup":
		v := p.saca(in)
		p.mete(v)
		p.mete(v)
	case "dup_x1":
		v1 := p.saca(in)
		v2 := p.saca(in)
		p.mete(v1)
		p.mete(v2)
		p.mete(v1)
	case "dup_x2":
		// [.., v3, v2, v1] -> [.., v1, v3, v2, v1]  (o [.., V2, v1] -> [.., v1, V2, v1])
		v1 := p.saca(in)
		n := p.bloqueDos(in)
		p.mete(v1)
		for _, v := range n {
			p.mete(v)
		}
		p.mete(v1)
	case "dup2":
		// [.., V1] -> [.., V1, V1]  o  [.., v2, v1] -> [.., v2, v1, v2, v1]
		t := p.bloqueDos(in)
		for _, v := range t {
			p.mete(v)
		}
		for _, v := range t {
			p.mete(v)
		}
	case "dup2_x1":
		// [.., v3, V1] -> [.., V1, v3, V1]  o  [.., v3, v2, v1] -> [.., v2, v1, v3, v2, v1]
		t := p.bloqueDos(in)
		v := p.saca(in)
		for _, x := range t {
			p.mete(x)
		}
		p.mete(v)
		for _, x := range t {
			p.mete(x)
		}
	case "dup2_x2":
		// [.., next2, T] -> [.., T, next2, T], con T y next2 de una o dos ranuras cada uno
		t := p.bloqueDos(in)
		n := p.bloqueDos(in)
		for _, v := range t {
			p.mete(v)
		}
		for _, v := range n {
			p.mete(v)
		}
		for _, v := range t {
			p.mete(v)
		}
	case "swap":
		v1 := p.saca(in)
		v2 := p.saca(in)
		p.mete(v1)
		p.mete(v2)
	}
}

// vaciaPila deja la pila JVM vacía (tras un `athrow`), también la de tipos.
func (p *traduce) vaciaPila() {
	p.enPila = p.enPila[:0]
	p.pilaTipo = p.pilaTipo[:0]
	p.pilaAncho = p.pilaAncho[:0]
	p.pilaMove = p.pilaMove[:0]
}

// tipoDeArregloPrimitivo: el tipo de elemento de un descriptor `[B`, `[Z`, `[C` o `[S`, que son los
// que el DEX distingue con opcode propio en el acceso; 0 para cualquier otro descriptor.
func tipoDeArregloPrimitivo(desc string) byte {
	if len(desc) == 2 && desc[0] == '[' {
		switch desc[1] {
		case 'Z', 'B', 'C', 'S':
			return desc[1]
		}
	}
	return 0
}

// guardaLocal: `istore`/`astore`. d8 no copia: funde el registro del valor con el del local, como
// midió la sonda del parrafo 50 con `int x = a; x = x + 1; return x`, que sale en una sola
// instrucción. Al atar un temporal a un local hay que sacarlo de la bolsa de reutilización, porque
// si no el siguiente `toma` escribiría encima de una variable viva.
func (p *traduce) guardaLocal(in jvmInstr, n int) {
	p.guardaLocalEn(in, n, false)
}

// guardaLocalEn: `istore`/`astore`, y con `ancho` los `lstore` (parrafo 74). Un valor ancho vive en un
// PAR de registros consecutivos, así que la fusion y el `move-wide` atizan los dos.
func (p *traduce) guardaLocalEn(in jvmInstr, n int, ancho bool) {
	// el tipo de arreglo del valor, antes de sacarlo de la pila, queda anotado en la ranura del
	// local: `byte[] b = a; b[i]` tiene que seguir sabiendo que el arreglo es `[B`
	tipoValor := p.tipoCima()
	r := p.pop(in)
	if p.tipoLocal == nil {
		p.tipoLocal = map[int]byte{}
	}
	p.tipoLocal[n] = tipoValor
	destino := p.local(n)
	if r == destino {
		return
	}
	if p.renom == nil {
		p.renom = map[int]int{}
	}
	// La fusión (el local es el registro del valor, sin instrucción) solo vale en la PRIMERA
	// escritura de un local que no es argumento y cuando el valor viene de un temporal. Las demás
	// escrituras sueltan un `move`/`move-object` al registro del local: el registro de un argumento
	// puede seguir vivo, y dos asignaciones en ramas distintas tienen que caer en el mismo registro
	// (§71; `atrapa` daba `VerifyError` sin esto). d8 mueve cuando el valor viene de un local o de un
	// argumento vivo, medido en `Mv2.dos` (`0110`) y `Mv3.usa` (`0730`, `0720`).
	op := byte(opMueve)
	switch {
	case ancho:
		op = opMueveWide
	case in.name == "astore" || (len(in.name) == 8 && in.name[:6] == "astore"):
		op = opMueveObjeto
	}
	if p.localesCanonicos {
		// No atar un local al temporal que lo produjo: cada predecesor,
		// incluyendo catch y bucles, escribe en la misma ranura.
		if !p.mueveRegistro(destino, r, ancho, op == opMueveObjeto, in) {
			return
		}
		if ancho {
			p.sueltaPar(r)
		} else {
			p.suelta(r)
		}
		return
	}
	_, yaAtado := p.renom[n]
	// Dentro de un tramo protegido no se funde: el `catch` del mismo `try` entra con otro marco y el
	// registro de casa de un local fusionado solo existe en la rama que lo escribió. El caso medido
	// en Droidloom es `MainActivity.onCreate` de este banco, con `salida` asignada en el `try` y en
	// el `catch`: la fusión dejaba la del `try` en un temporal y el `catch` movía el local a su hueco
	// en plena rama (`move-object/from16 v9, v59`), y ART cortaba con `copy-reference v9<-v59
	// type=Undefined`.
	if !yaAtado && n >= p.m.ArgCount && r < p.base && !p.protegido(in.pc) {
		p.renom[n] = r
		if p.fijos == nil {
			p.fijos = map[int]bool{}
		}
		if p.kindFijo == nil {
			p.kindFijo = map[int]byte{}
		}
		quitar := []int{r}
		if ancho {
			quitar = append(quitar, r+1)
		}
		for _, q := range quitar {
			p.fijos[q] = true
			p.kindFijo[q] = op
			for i, vivo := range p.libres {
				if vivo == q {
					p.libres = append(p.libres[:i], p.libres[i+1:]...)
					break
				}
			}
		}
		return
	}
	// El destino de la escritura es el registro del local; si es inalcanzable para cuatro bits se baja el
	// hueco a un temporal (parrafo 86) y el valor se copia sobre ese bajo. La otra dirección —escribir
	// SOBRE un registro alto— no la emite `d8` nunca: renombra (medido en `D16d.reasignaEntero`).
	destino = p.bajaAltoGuardar(in, n, op)
	if p.err != nil {
		return
	}
	if r > 15 {
		p.palabra(unidad22v(mueveFrom16(op), destino))
		p.palabra(uint16(r))
	} else {
		if !p.nibble(r, in) {
			return
		}
		p.palabra(unidad12x(op, destino, r))
	}
	if ancho {
		p.sueltaPar(r)
		return
	}
	p.suelta(r)
}

// cargaLocal: leer un hueco JVM que no es ancho. Con el registro del local por debajo de v16 se empuja
// el suyo propio, sin instrucción (la fusión que midió el parrafo 50); con v16 o más hay que bajarlo,
// porque las formas de cuatro bits no lo alcanzan y `d8` lo copia a un temporal con la forma 22v
// (medido en `D16.junta`, parrafo 86: `0202 1200` = `move/from16 v2, v18`, y de ahí `int-to-double v2,
// v2`). `op` es el move de cuatro bits que habría que emitir, y su pareja en 22v sale sola.
func (p *traduce) cargaLocal(in jvmInstr, n int, op byte) {
	var r int
	if p.localesCanonicos {
		// Una carga es una instantánea: JVM puede reasignar el local antes
		// de consumir el valor que quedó en la pila.
		ancho := op == opMueveWide
		if ancho {
			r = p.tomaParBajo(in, 14)
		} else {
			r = p.tomaBajo(in, 15)
		}
		if p.err != nil || !p.mueveRegistro(r, p.local(n), ancho, op == opMueveObjeto, in) {
			return
		}
	} else {
		r = p.bajaAlto(in, n, op)
	}
	if p.err != nil {
		return
	}
	if op == opMueveWide {
		// un `lload`/`dload` apila un valor de dos palabras
		p.pushAncho(r)
		p.ponMoveCima(opMueveWide)
	} else {
		p.push(r)
		// el tipo de arreglo del local viaja con la entrada que se apila: es lo que decide, más
		// lejos, entre `aget-byte` y `aget-boolean` para el mismo `baload`
		p.ponTipoCima(p.tipoLocal[n])
		if op == opMueveObjeto {
			p.ponMoveCima(opMueveObjeto)
		}
	}
}

// cargaLocalPar: lo mismo para un `long` o un `double`, cuyo valor ocupa DOS registros: la pareja de
// destino tiene que caber entera en cuatro bits, así que el techo es v14. Medido el
// `move-wide/from16` en `D16c.guardaLargo` (`0501 1300`, parrafo 86).
func (p *traduce) cargaLocalPar(in jvmInstr, n int) {
	p.cargaLocal(in, n, opMueveWide)
}

// mueveFrom16: la forma 22v del move que se habría emitido en 12x.
func mueveFrom16(op byte) byte {
	switch op {
	case opMueveObjeto:
		return opMueveObjetoFrom16
	case opMueveWide:
		return opMueveWideFrom16
	}
	return opMueveFrom16
}

// tomaBajo: un temporal que quepa en cuatro bits. `toma` devuelve el último libre, que con muchos
// temporales vivos puede pasar de v15; si el que tocó no cabe, se devuelve a la bolsa y se busca el
// más bajo que quepa. El caso normal —el que tocó ya cabía— no cambia, así que los planes de registro
// ya medidos siguen siendo los mismos.
func (p *traduce) tomaBajo(in jvmInstr, techo int) int {
	r := p.toma(in)
	if p.err != nil {
		return 0
	}
	if r <= techo {
		return r
	}
	p.libres = append(p.libres, r)
	if v, ok := p.tomaLibreBajo(techo); ok {
		return v
	}
	// no queda bajo libre: se desaloja un local atado (vuelve a su hueco alto) o un valor de la pila
	if p.desalojaBajo(in, techo) < 0 {
		p.desalojaPila(in)
	}
	if v, ok := p.tomaLibreBajo(techo); ok {
		return v
	}
	p.falla(in, "no low register is free to carry a high slot down")
	return 0
}

// tomaLibreBajo saca de la bolsa el registro más bajo que quepa; `ok` dice si lo encontró.
func (p *traduce) tomaLibreBajo(techo int) (int, bool) {
	mejor := -1
	for i, v := range p.libres {
		if v <= techo && (mejor < 0 || v < p.libres[mejor]) {
			mejor = i
		}
	}
	if mejor < 0 {
		return 0, false
	}
	v := p.libres[mejor]
	p.libres = append(p.libres[:mejor], p.libres[mejor+1:]...)
	return v, true
}

// enPila: el registro está en algún sitio de la pila JVM (vivo).
func (p *traduce) estaEnPila(r int) bool {
	for _, v := range p.enPila {
		if v == r {
			return true
		}
	}
	return false
}

// destinoDeFijo elige el menor hueco canónico utilizable de todos los
// locales que comparten un registro fijo. El orden de iteración de renom
// no debe alterar el registro escrito en un DEX ni descartar un hueco
// válido porque se examinó antes otro que estaba ocupado.
func (p *traduce) destinoDeFijo(t int) int {
	mejor := -1
	for n, r := range p.renom {
		if r != t {
			continue
		}
		d := p.canonico(n)
		if d < 0 || d > 0xff || d == t || p.ocupado(d) {
			continue
		}
		if mejor < 0 || d < mejor {
			mejor = d
		}
	}
	return mejor
}

// canonico: el registro de un hueco sin contar `renom`, que es su sitio natural en la frame. Es
// inyectivo: los argumentos van al final y los locales detrás, sin solaparse.
func (p *traduce) canonico(n int) int {
	if n < p.m.ArgCount {
		return p.base + p.locales - p.m.ArgCount + n
	}
	return p.base + n - p.m.ArgCount
}

// liberaRegistro: libera un registro bajo concreto para que otro lo use. Si es un local atado
// (`fijos`) y su valor no está además en la pila, lo devuelve a su hueco canónico con el
// `move*/from16` de su tipo. Si es un valor de la pila que no es local y tiene move anotado
// (referencia o ancho), lo mueve a un temporal alto. d8 hace lo mismo cuando necesita un bajo.
func (p *traduce) liberaRegistro(in jvmInstr, r int) bool {
	nVeces, pos := 0, -1
	for i, v := range p.enPila {
		if v == r {
			nVeces++
			pos = i
		}
	}
	if p.fijos[r] {
		// el valor del local también está en la pila: mover una copia no libera el registro
		if nVeces > 0 || p.altos[r] {
			return false
		}
		kind, ok := p.kindFijo[r]
		if !ok || kind == opMueveWide {
			return false
		}
		destino := p.destinoDeFijo(r)
		if destino < 0 {
			return false
		}
		p.palabra(unidad22v(mueveFrom16(kind), destino))
		p.palabra(uint16(r))
		// una asignación `y = x` fusiona los dos locales al mismo registro: todos los que
		// comparten `r` tienen el mismo valor y pasan juntos al nuevo. Cambiar solo uno dejaría al
		// otro nombrando un registro que se va a reutilizar.
		for n2, r2 := range p.renom {
			if r2 == r {
				p.renom[n2] = destino
			}
		}
		delete(p.fijos, r)
		delete(p.kindFijo, r)
		p.libres = append(p.libres, r)
		return true
	}
	if nVeces == 0 {
		return false
	}
	mv := p.pilaMove[pos]
	if p.pilaAncho[pos] {
		// un par ancho duplicado necesita mover las dos mitades; se deja para otro paso
		return false
	}
	if mv != opMueve && mv != opMueveObjeto && mv != opMueveWide {
		return false
	}
	t := p.toma(in)
	if p.err != nil {
		return false
	}
	if t <= 15 {
		p.libres = append(p.libres, t)
		return false
	}
	p.palabra(unidad22v(mueveFrom16(mv), t))
	p.palabra(uint16(r))
	// todas las entradas que comparten el registro (un `dup`) pasan al temporal
	for i, v := range p.enPila {
		if v == r {
			p.enPila[i] = t
			p.pilaMove[i] = mv
		}
	}
	p.libres = append(p.libres, r)
	return true
}

// desalojaBajo: el primer local atado de la banda que se pueda liberar, o -1.
func (p *traduce) desalojaBajo(in jvmInstr, techo int) int {
	for t := 0; t <= techo; t++ {
		if p.fijos[t] && p.liberaRegistro(in, t) {
			return t
		}
	}
	return -1
}

// desalojaPila: libera el primer valor de la pila (en un bajo) que tenga move anotado.
func (p *traduce) desalojaPila(in jvmInstr) bool {
	for _, r := range p.enPila {
		if r >= 0 && r <= 15 && p.liberaRegistro(in, r) {
			return true
		}
	}
	return false
}

// tomaParBajo: un par consecutivo que quepa en el formato: `techo` es el mayor registro BAJO del par
// (14 para cuatro bits, 0xfe para ocho, de modo que la mitad alta no se salga). Busca el par más bajo
// en la bolsa; si no hay, cae en `tomaPar`.
func (p *traduce) tomaParBajo(in jvmInstr, techo int) int {
	indice := func(r int) int {
		for i, v := range p.libres {
			if v == r {
				return i
			}
		}
		return -1
	}
	for t := 0; t <= techo; t++ {
		i, j := indice(t), indice(t+1)
		if i >= 0 && j >= 0 {
			if i > j {
				i, j = j, i
			}
			p.libres = append(p.libres[:j], p.libres[j+1:]...)
			p.libres = append(p.libres[:i], p.libres[i+1:]...)
			p.marcaPar(t)
			return t
		}
	}
	t := p.tomaPar(in)
	if p.err != nil {
		return 0
	}
	if t > techo {
		p.falla(in, "no low register pair is free to carry a high wide slot down")
		return 0
	}
	return t
}

// aseguraRegistro: un registro que quepa en el formato. `techo` es el mayor registro que el formato
// admite (15 o 0xff para uno suelto; 14 o 0xfe para el bajo de un par). Si el registro no cabe, se
// copia a un temporal bajo con la forma 22v del move de su tipo y se devuelve el temporal; el segundo
// valor dice si hubo copia, para soltarla cuando el consumidor termine. El original no se suelta aquí.
func (p *traduce) aseguraRegistro(in jvmInstr, r, techo int, opMueve byte, par bool) (int, bool) {
	if r >= 0 && r <= techo {
		return r, false
	}
	if r < 0 || r > 0xffff {
		p.falla(in, "a register that does not fit sixteen bits")
		return 0, false
	}
	var t int
	if par {
		t = p.tomaParBajo(in, techo)
	} else {
		t = p.tomaBajo(in, techo)
	}
	if p.err != nil {
		return 0, false
	}
	p.palabra(unidad22v(mueveFrom16(opMueve), t))
	p.palabra(uint16(r))
	return t, true
}

// bajaAlto: atar a un temporal bajo un hueco cuyo registro no cabe en cuatro bits, y devolver ese
// registro. `d8` resuelve esto renombrando el local (medido en `D16d.reasignaEntero`, donde el `k` del
// argumento v16 se va a v4); aquí no hace falta ningún análisis de viveza: el hueco queda atado al
// temporal con el mismo mecanismo con el que `guardaLocal` ata la primera escritura, así que el
// registro alto no se vuelve a nombrar nunca. La copia se emite UNA sola vez por hueco, no por lectura:
// copiar en cada lectura costaba un temporal más por uso y el marco de `Ver.compara` se salía de v15.
// bajaAltoGuardar: como `bajaAlto`, pero para una ESCRITURA. El local va a recibir un valor nuevo,
// así que no hay que copiar el viejo al registro bajo; copiarlo, si el local aún no se había
// asignado, es leer un registro indefinido y el verificador lo corta (`copy-reference v2<-v71
// type=Undefined`, medido en Droidloom con el `try` de este banco). Lo que sí hay que hacer es
// bajar el hueco: el registro de casa pasa a ser el bajo.
func (p *traduce) bajaAltoGuardar(in jvmInstr, n int, op byte) int {
	ancho := op == opMueveWide
	techo := 15
	if ancho {
		techo = 14
	}
	r := p.local(n)
	if r <= techo {
		return r
	}
	if p.requiereAliasCanonico(in) {
		return 0
	}
	var t int
	if ancho {
		t = p.tomaPar(in)
	} else {
		t = p.tomaBajo(in, techo)
	}
	if p.err != nil {
		return 0
	}
	if ancho && t > techo {
		p.falla(in, "no low register is free to carry a high slot down")
		return 0
	}
	if p.renom == nil {
		p.renom = map[int]int{}
	}
	if _, ok := p.renom[n]; !ok {
	}
	p.renom[n] = t
	if p.fijos == nil {
		p.fijos = map[int]bool{}
	}
	if p.kindFijo == nil {
		p.kindFijo = map[int]byte{}
	}
	quitar := []int{t}
	if ancho {
		quitar = append(quitar, t+1)
	}
	for _, q := range quitar {
		p.fijos[q] = true
		p.kindFijo[q] = op
		for i, vivo := range p.libres {
			if vivo == q {
				p.libres = append(p.libres[:i], p.libres[i+1:]...)
				break
			}
		}
	}
	return t
}

// protegido: el pc cae dentro de un tramo con `catch`.
func (p *traduce) protegido(pc int) bool {
	for _, tr := range p.m.Tries {
		if pc >= tr.start && pc < tr.end {
			return true
		}
	}
	return false
}

func (p *traduce) bajaAlto(in jvmInstr, n int, op byte) int {
	ancho := op == opMueveWide
	techo := 15
	if ancho {
		techo = 14
	}
	r := p.local(n)
	if r <= techo {
		return r
	}
	if p.requiereAliasCanonico(in) {
		return 0
	}
	var t int
	if ancho {
		t = p.tomaPar(in)
		if p.err != nil {
			return 0
		}
		if t > techo {
			p.falla(in, "no low register is free to carry a high slot down")
			return 0
		}
	} else {
		t = p.tomaBajo(in, techo)
		if p.err != nil {
			return 0
		}
	}
	p.palabra(unidad22v(mueveFrom16(op), t))
	p.palabra(uint16(r))
	if p.renom == nil {
		p.renom = map[int]int{}
	}
	if _, ok := p.renom[n]; !ok {
	}
	p.renom[n] = t
	if p.fijos == nil {
		p.fijos = map[int]bool{}
	}
	if p.kindFijo == nil {
		p.kindFijo = map[int]byte{}
	}
	quitar := []int{t}
	if ancho {
		quitar = append(quitar, t+1)
	}
	for _, q := range quitar {
		p.fijos[q] = true
		p.kindFijo[q] = op
		for i, vivo := range p.libres {
			if vivo == q {
				p.libres = append(p.libres[:i], p.libres[i+1:]...)
				break
			}
		}
	}
	return t
}

// local: el registro dalvik del enésimo hueco JVM. Un long o un double ocupa dos huecos aquí y dos
// registros allá, así que el número de hueco se pasa tal cual. Si el hueco quedó atado a otro
// registro (guardaLocal), ese es su registro ahora.
//
// Los argumentos van al FINAL de la frame, no al principio como en el `.class`: lo exige el formato
// y lo comprueba ART. Medido en el aparato (2026-11-01, §56) con un método de cuatro huecos y dos
// argumentos: nuestro `code_item` decía `registers=10`, `ins=2` y usaba `v6` para `this`, y el
// verificador cortaba con `instance field access on object that has non-reference type Undefined` —
// para ART `v6` era un local sin tipo. Con `d8` el mismo cuerpo sale `registers=3`, `ins=2` y
// `this` en `v1`, o sea los dos últimos registros. Mientras el método no tiene más locales que
// argumentos las dos cuentas coinciden, y por eso el subconjunto medido hasta aquí salía bien.
// esHandler: el pc es el destino de un `catch` de la tabla del `.class`.
func (p *traduce) esHandler(pc int) bool {
	for _, tr := range p.m.Tries {
		if tr.handler == pc {
			return true
		}
	}
	return false
}

// indiceDeStore: el hueco que escribe un `astore`/`astore_N`.
func indiceDeStore(nombre string, in jvmInstr) (int, bool) {
	switch nombre {
	case "astore":
		return int(in.ops[0]), true
	case "astore_0", "astore_1", "astore_2", "astore_3":
		return int(nombre[len(nombre)-1]) - '0', true
	}
	return 0, false
}

// indiceDeLoad: el hueco que lee cualquiera de las cuatro familias de carga. Dame el pc de la
// última lectura de cada local para decidir si un registro sigue vivo cuando se emite una cuenta.
func indiceDeLoad(nombre string, in jvmInstr) (int, bool) {
	for _, familia := range []string{"iload", "fload", "aload", "lload", "dload"} {
		if nombre == familia {
			return int(in.ops[0]), true
		}
		if len(nombre) == len(familia)+2 && nombre[:len(familia)] == familia &&
			nombre[len(familia)] == '_' && nombre[len(familia)+1] >= '0' && nombre[len(familia)+1] <= '3' {
			return int(nombre[len(familia)+1]) - '0', true
		}
	}
	return 0, false
}

// vivoLocal: el registro guarda un local JVM que se volverá a leer después de este pc. Los
// argumentos no están en la pila entre dos lecturas, así que mirar solo `enPila` deja creer
// que el registro está muerto y `/2addr` borra el valor que la lectura posterior necesita:
// medido en `lienzo`, `cy` se lee en `cy - 180` y en `cy + 180`, y la resta daba y2=320.
func (p *traduce) vivoLocal(r int, pc int) bool {
	for n, ultimo := range p.ultimaLectura {
		if ultimo > pc && p.local(n) == r {
			return true
		}
	}
	return false
}

// destinosDeSalto: los pc a los que puede ir una branquia JVM. Es la misma partición que usa
// `comienzosDe`, pero conservando el origen para decidir si el salto vuelve hacia atrás.
func destinosDeSalto(in jvmInstr) ([]int, error) {
	switch {
	case esCondicional(in.op), in.op == 0xa7:
		return []int{salto16(in)}, nil
	case in.op == 0xc8:
		return []int{salto32(in)}, nil
	case in.op == 0xaa || in.op == 0xab:
		return destinosDeSwitch(in)
	}
	return nil, nil
}

// vivoTrasSaltoAtras: el registro guarda un local JVM que se leyó ANTES de esta cuenta y se leerá
// otra vez porque una branquia vuelve a un pc anterior a esa lectura. `ultimaLectura` guarda un solo
// pc por ranura, así que en `for (int i = 0; i < n; i++) t += i` la lectura de `i`
// en la condición tapa la del cuerpo y `vivoLocal` creía que `i` estaba muerto: el `iadd` pisaba el
// índice y la ejecución daba `suma 7` en vez de `suma 10`.
func (p *traduce) vivoTrasSaltoAtras(r int, pc int) bool {
	for n, lecturas := range p.lecturas {
		if p.local(n) != r {
			continue
		}
		for _, q := range lecturas {
			if q > pc {
				continue // `vivoLocal` ya lo ve; aquí solo importan las lecturas ya pasadas
			}
			for _, salto := range p.retrocesos {
				if salto.origen >= pc && salto.destino <= q {
					return true
				}
			}
		}
	}
	return false
}

func (p *traduce) local(n int) int {
	if r, ok := p.renom[n]; ok {
		return r
	}
	if n < p.m.ArgCount {
		return p.base + p.locales - p.m.ArgCount + n
	}
	return p.base + n - p.m.ArgCount
}

func (p *traduce) palabra(u uint16) { p.w = append(p.w, u) }

// nibble: los formatos 11n, 12x y 35c guardan el registro en CUATRO bits. Pasar de v15 no se
// recorta: se rechaza, porque un v16 mal codificado es otra instrucción. Los 11x y 21c usan un byte
// entero y sí llegan a 255.
func (p *traduce) nibble(r int, in jvmInstr) bool {
	if r < 0 || r > 15 {
		// la pasada de medida trabaja con una conjetura de base: los números de registro que ve son
		// provisionales y el marco definitivo sale más abajo, así que el techo lo pone solo la pasada
		// que escribe las palabras
		if !p.techo {
			return true
		}
		p.falla(in, "register v"+itoa(r)+" does not fit a four-bit format (the /range or /from16 form is not measured here)")
		return false
	}
	return true
}

// octeto: los registros de una 23x van en ocho bits cada uno.
func (p *traduce) octeto(r int, in jvmInstr) bool {
	if r < 0 || r > 0xff {
		if !p.techo {
			return true
		}
		p.falla(in, "register v"+itoa(r)+" does not fit the eight-bit registers of the three-register form")
		return false
	}
	return true
}

// cabeNibble y cabeOcteto preguntan si el registro cabe en el formato SIN fallar: la pasada de
// medida los acepta todos (sus números son provisionales) y solo la final decide. Sirven para elegir
// entre dos formas (12x o 23x) sin dejar un error puesto.
func (p *traduce) cabeNibble(r int) bool { return !p.techo || (r >= 0 && r <= 15) }
func (p *traduce) cabeOcteto(r int) bool { return !p.techo || (r >= 0 && r <= 0xff) }

// unidad11x: op en la mitad baja, registro en la alta. Medido con 0x030f (return v3) y 0x020c
// (move-result-object v2) de d8.
func unidad11x(op byte, a int) uint16 {
	return uint16(op) | uint16(a&0xff)<<8
}

// unidad11n: op abajo, y arriba el valor de cuatro bits junto al registro. Medido con 0x1312
// (const/4 v3, 1) y 0x0112 (const/4 v1, 0).
func unidad11n(op byte, a, b int) uint16 {
	return uint16(op) | uint16((b&0xf)<<4|a&0xf)<<8
}

// unidad12x: op abajo y dos registros de cuatro bits arriba. Medido en 0x2354 (iget-object v3, v2)
// y en 0x015b (iput-object v1, v0): el destino en el nibble bajo, la fuente en el alto.
func unidad12x(op byte, a, b int) uint16 {
	return uint16(op) | uint16((b&0xf)<<4|a&0xf)<<8
}

// unidad22v: el opcode y el destino de OCHO bits en la primera palabra; la fuente de DIECISÉIS va en la
// unidad siguiente, que el llamante escribe despues. Medido en `0202 1200` = `move/from16 v2, v18`
// (parrafo 86).
func unidad22v(op byte, destino int) uint16 {
	return uint16(op) | uint16(destino&0xff)<<8
}

// unidad23x: el opcode y el primer registro (OCHO bits) en una unidad, y los otros dos en la siguiente,
// cada uno en su byte. Medido en `4402 0301` (aget v2, v3, v1) y `4b02 0001` (aput v2, v0, v1); los dos
// campos de la segunda unidad son de ocho bits, no de cuatro, así que un v16 no se recorta.
func unidad23x(op byte, a, b, c int) (uint16, uint16) {
	return uint16(op) | uint16(a&0xff)<<8, uint16(b&0xff) | uint16(c&0xff)<<8
}

// tiposNewArray: el atype del JVMS 4.9 para `newarray` y el array que nombra. Los ocho son la tabla
// entera; el subconjunto medido solo escribe `int` desde el fuente, y los demás se aceptan si un
// `.class` los trae porque la traducción es la misma.
var tiposNewArray = map[byte]string{
	4: "[Z", 5: "[C", 6: "[F", 7: "[D", 8: "[B", 9: "[S", 10: "[I", 11: "[J",
}

// indice: la segunda unidad de un 21c, de un 22c y de un 35c. Un índice fuera de u16 no se recorta:
// se rechaza, porque recortarlo es escribir un dex que apunta a otra cosa.
func (p *traduce) indice(n int, in jvmInstr, qué string) bool {
	if n < 0 || n > 0xffff {
		p.falla(in, qué+" does not fit a 16-bit index")
		return false
	}
	p.palabra(uint16(n))
	return true
}

// accesoEstatico: `getstatic` y `putstatic`. Son 21c —opcode, registro e índice— y no llevan
// receptor: la sonda del parrafo 50 midió `sget v0, field@0` (0x0060 + 0x0000) al leer el campo y
// `const/16 v0, 9` seguido de `sput v0, field@0` (0x0067) al escribirlo. Para una referencia es la
// misma forma con el opcode de objeto, medido sobre `System.out.println` en el parrafo 62.
func (p *traduce) accesoEstatico(in jvmInstr, escribe bool) {
	owner, nombre, desc, _ := p.x.refOf(dexU16(in.ops))
	tipo := byte(0)
	if len(desc) > 0 {
		tipo = desc[0]
	}
	estrecho, esEstrecho := opcodesDeCampoEstatico[tipo]
	if !esEstrecho && !esObjeto(desc) && !esAncho(desc) {
		p.falla(in, "a static access of type "+string(tipo)+": se midieron el entero, el flotante, la referencia, el char, el boolean, el byte, el short y los anchos; lo demas no")
		return
	}
	campo, ok := p.t.fieldIdx[fieldKey{owner: owner, typeOf: desc, name: nombre}]
	if !ok {
		p.falla(in, "a field that was never interned ("+owner+"."+nombre+" "+desc+")")
		return
	}
	op := byte(opSget)
	if escribe {
		op = opSput
	}
	if esObjeto(desc) {
		if escribe {
			op = opSputObject
		} else {
			op = opSgetObject
		}
	}
	if esAncho(desc) {
		// `sget-wide v2, field@0` es `6102 0000` y `sput-wide v2, field@0` `6802 0000`: la misma forma
		// 21c con el par de registros en vAA (parrafo 74)
		if escribe {
			op = opSPutWide
		} else {
			op = opSGetWide
		}
	}
	if esEstrecho {
		// cada tipo de una palabra tiene su opcode estático (medidos en `Ang`): el `char` ya salía
		// `6500`/`6c00` en `Letras.fijo` (parrafo 87), y el `boolean`, el `byte` y el `short` son
		// 0x63/0x6a, 0x64/0x6b y 0x66/0x6d. El `int` y el `float` comparten 0x60/0x67.
		if escribe {
			op = estrecho[1]
		} else {
			op = estrecho[0]
		}
	}
	// al escribir el registro sale de la pila, y **no** se pide uno nuevo: pedirlo antes de sacarlo
	// dejaba un temporal asignado y perdido por cada `putstatic`, y con dos en un método el marco se
	// quedaba sin temporales —lo destapó el banco al añadir un `println` con concatenación (§62)—
	// la 21c nombra el registro en OCHO bits; uno más alto no se recorta: se copia a un temporal.
	var r int
	var copia bool
	var original int
	switch {
	case escribe:
		original = p.pop(in)
		move := byte(opMueve)
		if esObjeto(desc) {
			move = opMueveObjeto
		}
		if esAncho(desc) {
			move = opMueveWide
			r, copia = p.aseguraRegistro(in, original, 0xfe, move, true)
		} else {
			r, copia = p.aseguraRegistro(in, original, 0xff, move, false)
		}
	case esAncho(desc):
		r = p.tomaParBajo(in, 0xfe)
	default:
		r = p.tomaBajo(in, 0xff)
	}
	if p.err != nil {
		return
	}
	p.palabra(uint16(op) | uint16(r&0xff)<<8)
	if !p.indice(campo, in, "the field_id of the static access") {
		return
	}
	if escribe {
		if copia {
			if esAncho(desc) {
				p.sueltaPar(r)
			} else {
				p.suelta(r)
			}
		}
		if esAncho(desc) {
			p.sueltaPar(original)
		} else {
			p.suelta(original)
		}
		return
	}
	p.pushValor(r, tipoDeArregloPrimitivo(desc), esAncho(desc))
	if esObjeto(desc) {
		p.ponMoveCima(opMueveObjeto)
	}
}

// las formas de salto que se abren en un parche: la de 10t, con los ocho bits dentro de la propia
// unidad; la de 16 bits de `goto/16` y de las condicionales 21t/22t, en la unidad siguiente; y la de
// 32 bits de `goto/32` 0x2a (30t), repartida en las dos unidades siguientes.
const (
	forma10 byte = iota // goto 10t
	forma16             // goto/16 0x29 y if-* 21t/22t
	forma30             // goto/32 0x2a
)

// los escalones de la promoción. El `goto` 10t sube a `goto/16` cuando no cabe en +-127 unidades, y
// `goto/16` (o el `goto_w` de JVM) sube a `goto/32` cuando no cabe en +-32767. La condicional no
// tiene forma larga en dalvik: se invierte y salta encima de un `goto/32`, así que es un escalón
// propio. Los valores van en orden de crecimiento para que una promoción posterior nunca baje.
const (
	promocion16     byte = 1 // goto 10t -> goto/16 0x29
	promocion32     byte = 2 // goto/16 o goto_w -> goto/32 0x2a
	promocionCond32 byte = 3 // if-* -> if invertido + goto/32 0x2a
)

// parcheDEX: una branquia cuyo desplazamiento todavía no se conoce. `desde` es la unidad donde
// empieza la instrucción —el desplazamiento dalvik se cuenta desde ahí, en unidades de código, y no
// desde el operando—, `en` la unidad donde va a escribirse, y `destino` el pc JVM al que se salta.
// `forma` dice cuántas unidades ocupa el desplazamiento y dónde va; `condicional` marca el if-*,
// cuya forma larga no es un desplazamiento mayor sino la condición invertida delante de un goto/32.
type parcheDEX struct {
	desde, en, destino int
	origen             int  // pc JVM de la instrucción de salto, para poder promoverla
	forma              byte // forma10, forma16 o forma30
	condicional        bool // 21t/22t de un if-*: su forma larga es invertirse y saltar un goto/32
	pad                int  // bloque de reconciliación al que salta, o -1 si va derecho al destino
}

// necesitaPromocion: la branquia de `pc` no cabe en la forma que se le dio y hay que rehacer la
// pasada con la siguiente —`goto/16`, `goto/32` o la condicional invertida con `goto/32`—. No es un
// fallo del método: el bucle de `codeItemConPc` lo apunta en `promover` y vuelve a traducir, porque
// la instrucción crece y cambia los desplazamientos de todos los saltos que la cruzan.
type necesitaPromocion struct {
	pc    int
	forma byte
}

func (e *necesitaPromocion) Error() string {
	return "a branch that needs a long form at pc " + itoa(e.pc)
}

// esPromocion separa el aviso de promoción de los demás errores del traductor y dice a qué escalón
// hay que subir.
func esPromocion(err error) (int, byte, bool) {
	if e, ok := err.(*necesitaPromocion); ok {
		return e.pc, e.forma, true
	}
	return 0, 0, false
}

// salto emite la branquia con el desplazamiento en blanco y la deja apuntada al pc destino. `consume`
// dice cuántos registros baja: dos en la familia de dos operandos, uno en las formas contra cero y
// contra null, ninguno en el `goto`. Las unidades que escribe cada forma son las que midió `d8` sobre
// la sonda del parrafo 52: if-ne v1, v2 es 0x2133 con el desplazamiento en la unidad siguiente;
// if-nez v1 es 0x0139 igual; y el goto de d8 es 0x0228, con el dos en la mitad alta de su propia
// unidad (y 0x0528 cuando el hueco llega a cinco).
// salto16 escribe un goto/16 (21t): el opcode en el byte bajo de la primera palabra y el
// desplazamiento de 16 bits en la segunda, como el `2900 e32e` que d8 escribe para un goto_w.
func (p *traduce) salto16(op byte, destino int, in jvmInstr) {
	if !p.reconciliaAntesDeSaltar(destino, in) {
		return
	}
	desde := len(p.w)
	p.palabra(uint16(op))
	p.palabra(0)
	p.abreSalto(desde, len(p.w)-1, destino, forma16, false, in)
}

// salto32 escribe un goto/32 (30t): el opcode 0x2a en el byte bajo de la primera palabra y el
// desplazamiento de 32 bits con signo en las dos unidades siguientes, contado desde la primera.
// Medido con d8 sobre un método de 40010 unidades: `2a00 6586 0000` para +34405.
func (p *traduce) salto32(destino int, in jvmInstr) {
	if !p.reconciliaAntesDeSaltar(destino, in) {
		return
	}
	desde := len(p.w)
	p.palabra(uint16(opGoto32))
	p.palabra(0)
	p.palabra(0)
	p.abreSalto(desde, len(p.w)-2, destino, forma30, false, in)
}

func (p *traduce) salto(op byte, destino int, consume int, in jvmInstr) {
	desde, ok := p.escribeBranquia(op, consume, destino, in)
	if !ok {
		return
	}
	forma := forma16
	if consume == 0 {
		forma = forma10
	}
	p.abreSalto(desde, len(p.w)-1, destino, forma, consume > 0, in)
}

// condicional emite un if-*: la forma corta de siempre o, si la promoción lo pidió, la invertida con
// el salto real en un goto/32.
func (p *traduce) condicional(op byte, destino int, consume int, in jvmInstr) {
	if p.promover[in.pc] == promocionCond32 {
		p.saltoCondicionalLargo(op, destino, consume, in)
		return
	}
	p.salto(op, destino, consume, in)
}

// saltoCondicionalLargo: dalvik no tiene un if-* de 32 bits, así que la condición se invierte para
// saltar por encima de un goto/32 que lleva el destino de verdad. Es lo que hace d8; medido sobre
// `condi`: `3c02 0500` (if-gtz v2, +5) y detrás `2a00 6586 0000` (goto/32 +34405).
// El +5 sale de las dos unidades del if y las tres del goto/32 que se saltan.
func (p *traduce) saltoCondicionalLargo(op byte, destino int, consume int, in jvmInstr) {
	inv, ok := inversaBranquia[op]
	if !ok {
		p.falla(in, "a conditional branch with no inverted form for goto/32")
		return
	}
	desde, ok := p.escribeBranquia(inv, consume, destino, in)
	if !ok {
		return
	}
	p.w[desde+1] = 5 // las tres unidades del goto/32 más las dos de este if
	p.salto32(destino, in)
}

// escribeBranquia emite la instrucción con el hueco del desplazamiento y devuelve la unidad donde
// empieza. No abre el parche: el if invertido de la forma larga reutiliza esta emisión pero no
// apunta el salto, porque su desplazamiento es fijo (el que salta el goto/32).
func (p *traduce) escribeBranquia(op byte, consume int, destino int, in jvmInstr) (int, bool) {
	var desde int
	switch consume {
	case 2:
		b := p.pop(in)
		a := p.pop(in)
		// la comparación de dos registros es 22t: los dos van en cuatro bits. Si uno no cabe, se
		// copia a un temporal bajo antes de la comparación (`if_icmp*` con `move`, `if_acmp*` con
		// `move-object`); el desplazamiento se mide desde la comparación, no desde las copias.
		mv := byte(opMueve)
		if strings.HasPrefix(in.name, "if_acmp") {
			mv = opMueveObjeto
		}
		ua, copiaA := p.aseguraRegistro(in, a, 15, mv, false)
		if p.err != nil {
			return 0, false
		}
		ub, copiaB := p.aseguraRegistro(in, b, 15, mv, false)
		if p.err != nil {
			return 0, false
		}
		if !p.reconciliaAntesDeSaltar(destino, in) {
			return 0, false
		}
		desde = len(p.w)
		p.palabra(unidad12x(op, ua, ub))
		p.palabra(0)
		if copiaA {
			p.suelta(ua)
		}
		if copiaB {
			p.suelta(ub)
		}
		p.suelta(a)
		p.suelta(b)
	case 1:
		a := p.pop(in)
		// la comparación contra cero es 21t: el registro va en OCHO bits
		if !p.octeto(a, in) {
			return 0, false
		}
		if !p.reconciliaAntesDeSaltar(destino, in) {
			return 0, false
		}
		desde = len(p.w)
		p.palabra(unidad11x(op, a))
		p.palabra(0)
		p.suelta(a)
	default:
		if !p.reconciliaAntesDeSaltar(destino, in) {
			return 0, false
		}
		desde = len(p.w)
		p.palabra(uint16(op)) // el goto 10t: la mitad alta queda en blanco hasta el parche
	}
	return desde, true
}

func (p *traduce) abreSalto(desde, en, destino int, forma byte, condicional bool, in jvmInstr) {
	if destino < 0 || destino > len(p.m.Code) {
		p.falla(in, "a branch to pc "+itoa(destino)+", outside the code of the method")
		return
	}
	p.saltos = append(p.saltos, parcheDEX{desde: desde, en: en, destino: destino, origen: in.pc,
		forma: forma, condicional: condicional, pad: -1})
	// el camino que salta, con la pila que lleva: si el destino acaba con otro reparto, este salto
	// pasa por un bloque que lo iguala (dexunion.go)
	if destino < len(p.m.Code) {
		p.sitios = append(p.sitios, puntoDeUnion{pila: p.pilaActual(), destino: destino,
			origen: in.pc, salto: len(p.saltos) - 1, carga: -1, hueco: -1})
		p.union[destino] = append(p.union[destino], len(p.sitios)-1)
	}
}

// parchaSaltos completa los desplazamientos al final del método, cuando ya se escribió hasta el
// último destino. Un pc que no es el principio de ninguna instrucción no se inventa: se rechaza,
// porque llegar ahí significa que el salto entra en medio de un operando. Cuando una branquia no
// cabe en su forma, se devuelve la promoción al escalón siguiente y `codeItemConPc` vuelve a
// traducir: el desplazamiento se recalcula desde la posición nueva de cada instrucción, no desde la
// vieja, y el crecimiento puede destapar otra branquia fuera de rango (el bucle es un fixpoint).
func (p *traduce) parchaSaltos() error {
	for _, s := range p.saltos {
		var donde int
		if s.pad >= 0 {
			// el salto va al bloque de reconciliación, que está detrás del cuerpo
			donde = p.pads[s.pad].desde
		} else {
			d, ok := p.pcs[s.destino]
			if !ok {
				if s.destino != len(p.m.Code) {
					return &traduceError{pc: s.destino, nombre: p.m.Name,
						motivo: "a branch that does not land on the start of an instruction"}
				}
				d = len(p.w) // se salta al hueco que hay despues de la ultima instruccion
			}
			donde = d
		}
		rel := donde - s.desde
		// Las ramas hacia atrás son bucles, y están medidas: `d8` escribe el cuerpo del bucle con un
		// `goto` 10t de desplazamiento negativo —`28f7`, o sea -9 unidades, medido en el §63 sobre un
		// `while` de javac— y la salida con un 22t hacia adelante. El reparto de registros no cambia
		// porque los locales van clavados (`guardaLocal`) y en la cabecera del bucle la pila JVM está
		// vacía, que es lo que exige el verificador para los dos caminos. Lo que no cabe en el formato
		// se promueve a la forma siguiente, no se rechaza.
		if s.forma == forma30 {
			// el goto/32 aguanta todo el método; el tope es defensivo, no una medida
			if rel < -(1<<31) || rel > (1<<31)-1 {
				return &traduceError{nombre: p.m.Name, motivo: "a goto/32 whose offset does not fit thirty-two bits"}
			}
			p.w[s.en] = uint16(rel)
			p.w[s.en+1] = uint16(uint32(rel) >> 16)
			continue
		}
		if s.forma == forma10 {
			if rel < -128 || rel > 127 {
				// el `goto` 10t no llega: se promueve a `goto/16` 0x29 y la pasada se repite
				return &necesitaPromocion{pc: s.origen, forma: promocion16}
			}
			p.w[s.en] |= uint16(rel&0xff) << 8
			continue
		}
		if rel < -32768 || rel > 32767 {
			if s.condicional {
				// un if-* no tiene forma de 32 bits: se invierte y salta un goto/32
				return &necesitaPromocion{pc: s.origen, forma: promocionCond32}
			}
			return &necesitaPromocion{pc: s.origen, forma: promocion32}
		}
		p.w[s.en] = uint16(rel)
	}
	return nil
}

// cuentaEntera: iadd, isub, imul, idiv, irem. Dalvik los escribe sobre el primer operando
// (`/2addr`), que es lo que salió de la sonda: `add(a,b)` es 0x21b0 = add-int/2addr v1, v2 y
// `sub(a,b)` 0x21b1, con el resultado quedándose en v1, de donde sale el `return v1` (0x010f).
//
// Pero `/2addr` escribe sobre un registro que la pila puede estar usando más abajo, y eso no se vio
// hasta ejecutar `v[i] = i + 1` en ART: el índice y el sumando eran el mismo registro y el `iadd`
// pisaba el índice. Medido en el parrafo 66 con `Vivo`/`Vivo2`, `d8` tiene tres formas:
//
//   - la izquierda muere: `/2addr` sobre ella (lo de siempre);
//   - la izquierda vive y la operación conmuta (suma, producto): `/2addr` sobre la DERECHA
//     (`add-int/2addr v2, v1` para `i + j`, con v1 vivo como índice);
//   - la izquierda vive y no conmuta (resta, división, residuo): la forma de tres registros
//     (`sub-int v2, v1, v2` = `9102 0102`, `div-int` = `9302 0102`, `rem-int` = `9402 0102`).
func (p *traduce) cuentaEntera(in jvmInstr) {
	dos := map[string]byte{"iadd": opSumaInt2, "isub": opRestaInt2, "imul": opMultiplica2,
		"idiv": opDivide2, "irem": opResiduo2,
		// and/or/xor y los tres desplazamientos, con la forma /2addr medida en el párrafo 157
		"iand": 0xb5, "ior": 0xb6, "ixor": 0xb7,
		"ishl": 0xb8, "ishr": 0xb9, "iushr": 0xba}
	tres := map[string]byte{"iadd": 0x90, "isub": 0x91, "imul": 0x92, "idiv": 0x93, "irem": 0x94,
		// la forma de tres registros de and/or/xor (0x95-0x97), medidos con `d8`/`dexdump` sobre
		// `Bits2` con los argumentos altos: `9500 0102`, `9600 090a`, `9700 1112`
		"iand": 0x95, "ior": 0x96, "ixor": 0x97,
		// la forma de tres registros para un desplazamiento no conmutativo con el izquierdo vivo
		"ishl": 0x98, "ishr": 0x99, "iushr": 0x9a}
	op, ok := dos[in.name]
	if !ok {
		p.falla(in, "an arithmetic opcode this translator does not know")
		return
	}
	conmuta := in.name == "iadd" || in.name == "imul" || in.name == "iand" ||
		in.name == "ior" || in.name == "ixor"
	b := p.pop(in)
	a := p.pop(in)
	vivo := func(r int) bool {
		for _, v := range p.enPila {
			if v == r {
				return true
			}
		}
		return p.vivoLocal(r, in.pc)
	}
	switch {
	case !vivo(a) && p.cabeNibble(a) && p.cabeNibble(b):
		p.palabra(unidad12x(op, a, b))
		p.push(a)
		p.suelta(b)
	case conmuta && !vivo(b) && !p.vivoTrasSaltoAtras(b, in.pc) && p.cabeNibble(b) && p.cabeNibble(a):
		p.palabra(unidad12x(op, b, a))
		p.push(b)
		p.suelta(a)
	default:
		// 23x: tres registros de ocho bits. El destino puede ser el operando muerto (la forma
		// de tres registros conserva el orden a op b), así que no hace falta un temporal.
		tresOp, hayTres := tres[in.name]
		if !hayTres {
			p.falla(in, "an arithmetic opcode with a high operand and no measured three-register form")
			return
		}
		// solo se reutiliza un operando si es un temporal MUERTO: un local que no está en la pila
		// puede leerse más tarde y pisarlo cambiaría el programa (y las palabras de d8).
		temporalMuerto := func(r int) bool {
			return r >= 0 && r < p.base && !p.fijos[r] && !vivo(r)
		}
		destino := -1
		switch {
		case temporalMuerto(a):
			destino = a
		case temporalMuerto(b):
			destino = b
		default:
			destino = p.toma(in)
			if p.err != nil {
				return
			}
		}
		if !p.octeto(destino, in) || !p.octeto(a, in) || !p.octeto(b, in) {
			return
		}
		u1, u2 := unidad23x(tresOp, destino, a, b)
		p.palabra(u1)
		p.palabra(u2)
		p.push(destino)
		p.suelta(a)
		p.suelta(b)
	}
}

// incrementa: `iinc` (0x84) de un local sale `add-int/lit8 vA, vB, #+C` (0xd8), medido en el
// parrafo 67 sobre `Inc.local` (`d800 0001` para `i++` y `d800 00ff` para `i--`). Es la forma 22b:
// el opcode con el destino en el byte alto, y el registro fuente con la constante al lado.
func (p *traduce) incrementa(in jvmInstr) {
	// La forma `wide` (0xc4) del `.class` lleva el índice y la constante en dos bytes cada uno, y
	// javac la usa en cuanto la constante no cabe en un byte con signo. Medido con javac 21 sobre
	// `iinc 1, 1000` (`iinc_w 1, 1000` en `javap -c`): `d8` la traduce a `add-int/lit16 v0, v0,
	// #int 1000` —`d000 e803`—, que es la 22s con el registro en el byte bajo y el literal de 16
	// bits con signo detrás. El `add-int/lit8` (0xd8) sigue siendo el de la forma corta.
	var n, c int
	if in.ancho {
		n = int(uint16(in.ops[0])<<8 | uint16(in.ops[1]))
		c = int(int16(uint16(in.ops[2])<<8 | uint16(in.ops[3])))
	} else {
		n = int(in.ops[0])
		c = int(int8(in.ops[1]))
	}
	r := p.local(n)
	if !p.octeto(r, in) {
		return
	}
	if c < -128 || c > 127 {
		p.palabra(uint16(0xd0) | uint16(r&0xff)<<8)
		p.palabra(uint16(c) & 0xffff)
		return
	}
	p.palabra(uint16(0xd8) | uint16(r&0xff)<<8)
	p.palabra(uint16(r&0xff) | uint16(byte(c))<<8)
}

// longitudArreglo: `array-length` (12x). Sale el alto en un temporal y la referencia se libera; `d8`
// a veces reusa el registro de la referencia como destino (`array-length v0, v0`), pero eso es una
// decisión de vivos y el resultado ejecuta igual.
func (p *traduce) longitudArreglo(in jvmInstr) {
	a := p.pop(in)
	r := p.toma(in)
	if !p.nibble(a, in) || !p.nibble(r, in) {
		return
	}
	p.palabra(unidad12x(opLongitudArreglo, r, a))
	p.push(r)
	p.suelta(a)
}

// nuevoArreglo: `newarray` (primitivo, atype) y `anewarray` (de referencia) salen como `new-array`
// 22c con el type_id del arreglo: `[I` para `new int[n]` y `[Ljava/lang/String;` para `new
// String[n]`. Medido en `Arreglos` (§66).
func (p *traduce) nuevoArreglo(in jvmInstr) {
	var desc string
	if in.name == "newarray" {
		d, ok := tiposNewArray[in.ops[0]]
		if !ok {
			p.falla(in, "a newarray of atype "+itoa(int(in.ops[0]))+", which is not one of the eight")
			return
		}
		desc = d
	} else {
		clase := p.x.classDescriptor(dexU16(in.ops))
		if clase == "" {
			p.falla(in, "an anewarray of a class that is not in the pool")
			return
		}
		desc = "[" + clase
	}
	largo := p.pop(in)
	// El 22c reparte tamaño y destino en cuatro bits cada uno (es la forma que emite `d8` y la que
	// está medida en `Arreglos`). Con muchas entradas vivas el tamaño puede caer por encima de v15:
	// se baja a un temporal con `move/from16`, que es la misma salida que usa `bajaAlto` para un
	// hueco alto. Medido en Droidloom con `com.ejemplo.artver.arreglos.MainActivity.onCreate`: antes
	// de esto el dexer se negaba («anewarray: register v16 does not fit a four-bit format») en un
	// arreglo de nuevo tipos, que es una app legal.
	if largo > 15 {
		t := p.tomaBajo(in, 15)
		if p.err != nil {
			return
		}
		p.palabra(unidad22v(opMueveFrom16, t))
		p.palabra(uint16(largo))
		p.suelta(largo)
		largo = t
	}
	r := p.tomaBajo(in, 15)
	if !p.nibble(largo, in) || !p.nibble(r, in) {
		return
	}
	p.palabra(uint16(opNuevoArreglo) | uint16((largo&0xf)<<4|r&0xf)<<8)
	if !p.indice(p.typeIdxDe(desc, in), in, "the type_id of new-array") {
		return
	}
	p.pushValor(r, tipoDeArregloPrimitivo(desc), esAncho(desc))
	if esObjeto(desc) {
		// el arreglo recién creado es una referencia
		p.ponMoveCima(opMueveObjeto)
	}
	p.suelta(largo)
}

// leeArreglo: `iaload`/`aaload` y las formas estrechas (23x). La pila JVM trae el arreglo y detrás
// el índice. El `baload` del JVMS vale igual para `byte[]` que para `boolean[]`: el tipo del arreglo
// —rastreado sobre la pila— decide entre `aget-byte` 0x48 y `aget-boolean` 0x47, medidos en `Arre`.
func (p *traduce) leeArreglo(in jvmInstr) {
	op := byte(opAget)
	ancho := false
	// el índice sale primero; debajo queda la entrada del arreglo, con su tipo
	indice := p.pop(in)
	tipoArreglo := p.tipoCima()
	switch in.name {
	case "aaload":
		op = opAgetObjeto
	case "caload":
		// `aget-char` 0x49, medido en `Letras.lee` (parrafo 87) y en `Arre.lc`: una palabra.
		op = opAgetChar
	case "saload":
		op = opAgetShort
	case "baload":
		switch tipoArreglo {
		case 'Z':
			op = opAgetBoolean
		case 'B':
			op = opAgetByte
		default:
			p.falla(in, "a baload on an array whose element type (byte or boolean) the fork could not trace")
			return
		}
	case "laload", "daload":
		// `aget-wide` 0x45: el destino es un PAR y las dos palabras se leen del arreglo (parrafo 84)
		op = opAgetAncho
		ancho = true
	}
	arreglo := p.pop(in)
	r := 0
	if ancho {
		r = p.tomaPar(in)
	} else {
		r = p.toma(in)
	}
	if p.err != nil {
		return
	}
	a, b := unidad23x(op, r, arreglo, indice)
	p.palabra(a)
	p.palabra(b)
	if ancho {
		// `laload`/`daload` dejan una pareja de dos palabras
		p.pushAncho(r)
		p.ponMoveCima(opMueveWide)
	} else {
		p.push(r)
		if op == opAgetObjeto {
			p.ponMoveCima(opMueveObjeto)
		}
	}
	p.suelta(arreglo)
	p.suelta(indice)
}

// escribeArreglo: `iastore`/`aastore` y las formas estrechas (23x). La pila JVM trae el arreglo, el
// índice y el valor; el primer registro de la instrucción es el valor (medido: `aput v2, v0, v1` para
// `v[i] = x`). Un valor ancho se escribe con `aput-wide` 0x4c y se suelta como par. El `bastore` del
// JVMS elige entre `aput-byte` 0x4f y `aput-boolean` 0x4e por el tipo del arreglo, igual que el
// `baload`.
func (p *traduce) escribeArreglo(in jvmInstr) {
	op := byte(opAput)
	ancho := false
	valor := p.pop(in)
	indice := p.pop(in)
	tipoArreglo := p.tipoCima()
	switch in.name {
	case "aastore":
		op = opAputObjeto
	case "castore":
		// `aput-char` 0x50: medido `5002 0001` en `Letras.escribe` (parrafo 87) y en `Arre.sc`
		op = opAputChar
	case "sastore":
		op = opAputShort
	case "bastore":
		switch tipoArreglo {
		case 'Z':
			op = opAputBoolean
		case 'B':
			op = opAputByte
		default:
			p.falla(in, "a bastore on an array whose element type (byte or boolean) the fork could not trace")
			return
		}
	case "lastore", "dastore":
		op = opAputAncho
		ancho = true
	}
	arreglo := p.pop(in)
	a, b := unidad23x(op, valor, arreglo, indice)
	p.palabra(a)
	p.palabra(b)
	p.suelta(arreglo)
	p.suelta(indice)
	if ancho {
		p.sueltaPar(valor)
	} else {
		p.suelta(valor)
	}
}

// invoca escribe un 35c: primera unidad con el opcode, el recuento de argumentos en los bits 4..7 y
// el quinto registro en los 0..3; segunda unidad con el índice del método; tercera con los
// registros en nibbles, el primero en los bits bajos. Así están las nueve llamadas del fixture
// (§21): invoke-direct {v0}, method@16 sale 1070 0010 0000 y invoke-interface {v2, v0}, method@3
// sale 2072 0003 0002. Con **cero** argumentos también vale 35c, medido el 2026-11-01 sobre
// `invoke-static {}` de un `main` llamado desde javac: d8 escribe `7100 0600 0000`, o sea el recuento
// a cero en el byte alto, el índice del método detras y la tercera unidad en cero.
func (p *traduce) invoca(op byte, regs []int, anchos, refs []bool, metodo int, in jvmInstr) {
	n := len(regs)
	// Las formas `/range` (3rc) son para más de cinco palabras o para un registro que no cabe en un
	// nibble. Medido en la sonda `Seis` del parrafo 90: `7706 0600 0000` es invoke-static/range con
	// seis palabras desde v0, `7407 0200 0000` invoke-virtual/range con siete y `7708 0100 0000` el
	// estático con dos `long` (ocho palabras). El bloque tiene que ser contiguo; cuando no lo es, se
	// rechaza por nombre en vez de inventar movimientos.
	rango := n > 5
	if !rango {
		for _, r := range regs {
			if r > 15 {
				rango = true
				break
			}
		}
	}
	if rango {
		p.invocaRango(op, regs, anchos, refs, metodo, in)
		return
	}
	for _, r := range regs {
		if !p.nibble(r, in) {
			return
		}
	}
	g := 0
	if n == 5 {
		g = regs[4]
	}
	p.palabra(uint16(op) | uint16((n&0xf)<<4|g&0xf)<<8)
	if !p.indice(metodo, in, "the method index") {
		return
	}
	if n == 0 {
		p.palabra(0)
		return
	}
	unidadRegs := uint16(regs[0] & 0xf)
	if n > 1 {
		unidadRegs |= uint16(regs[1]&0xf) << 4
	}
	if n > 2 {
		unidadRegs |= uint16(regs[2]&0xf) << 8
	}
	if n > 3 {
		unidadRegs |= uint16(regs[3]&0xf) << 12
	}
	p.palabra(unidadRegs)
}

// invocaRango escribe el 3rc de `invoke-*/range`: la primera unidad lleva el opcode y el número de
// PALABRAS en el byte alto, la segunda el índice del método y la tercera el primer registro del bloque
// contiguo. Medido en `Seis` (parrafo 90): `7706 0600 0000` (estático, seis palabras), `7407 0200 0000`
// (virtual, siete) y `7708 0100 0000` (estático con dos `long`, ocho).
func (p *traduce) invocaRango(op byte, regs []int, anchos, refs []bool, metodo int, in jvmInstr) {
	if op < opInvocaVirtual || op > opInvocaInterfaz {
		p.falla(in, "an invoke/range of an opcode that is not an invoke")
		return
	}
	n := len(regs)
	if n == 0 || n > 0xff {
		p.falla(in, "a call of "+itoa(n)+" words: invoke/range counts them in one byte")
		return
	}
	contiguos := func(rs []int) bool {
		for i, r := range rs {
			if r != rs[0]+i {
				return false
			}
		}
		return true
	}
	if !contiguos(regs) {
		// El 3rc exige un bloque contiguo con el orden de los argumentos. Se pide un bloque nuevo por
		// encima de todo lo vivo y se copian los valores en orden; así el receptor de una llamada de
		// instancia queda el primero, como pide el formato (medido en `llamaInst`, parrafo 90). La
		// pasada de medida crece `pico` con el bloque y la final lo deja por debajo de `base`.
		inicio := p.tomaBloque(n, in)
		if p.err != nil {
			return
		}
		for k := 0; k < n; k++ {
			if k > 0 && anchos[k] && anchos[k-1] {
				continue // la mitad alta viaja con el move-wide de la baja
			}
			if !p.mueveRegistro(inicio+k, regs[k], anchos[k], refs[k], in) {
				return
			}
		}
		for i := 0; i < n; i++ {
			p.suelta(inicio + i)
		}
		regs = make([]int, n)
		for i := range regs {
			regs[i] = inicio + i
		}
	}
	primero := regs[0]
	if primero < 0 || primero > 0xffff {
		p.falla(in, "a call whose first register does not fit sixteen bits")
		return
	}
	p.palabra(uint16(op+0x06) | uint16(n)<<8)
	if !p.indice(metodo, in, "the method index") {
		return
	}
	p.palabra(uint16(primero))
}

// tomaBloque: n registros temporales consecutivos y libres para el 3rc. No reutiliza la bolsa de
// `libres` a proposito: un bloque partido en trozos no sirve para el formato, y moverlo despues sería
// otra permutacion sin medir. Crece `siguiente`/`pico`, asi que la pasada final le da sitio debajo de
// `base`.
func (p *traduce) tomaBloque(n int, in jvmInstr) int {
	inicio := p.siguiente
	for {
		libre := true
		for i := 0; i < n; i++ {
			if p.ocupado(inicio + i) {
				libre = false
				inicio = inicio + i + 1
				break
			}
		}
		if libre {
			break
		}
	}
	if p.techo && inicio+n > p.base {
		// el bloque no cabe en la base: se anota el tamaño que pide para que `codeItemConPc` suba
		// la base y repita la pasada (el error va clasificado como presupuesto)
		if inicio+n > p.pico {
			p.pico = inicio + n
		}
		p.falla(in, "the /range block needs more temporaries than the max stack javap measured")
		return 0
	}
	if inicio+n > p.pico {
		p.pico = inicio + n
	}
	if inicio+n > p.siguiente {
		p.siguiente = inicio + n
	}
	return inicio
}

// mueveRegistro copia una palabra o un par ancho a un registro del bloque. Usa 12x mientras los dos
// caben en un nibble y 22v (`move*/from16`, ya medido en el parrafo 86) cuando el destino pasa de v15.
func (p *traduce) mueveRegistro(destino, origen int, ancho, ref bool, in jvmInstr) bool {
	if destino == origen {
		return true
	}
	if destino < 0 || origen < 0 {
		p.falla(in, "a negative register in a /range move")
		return false
	}
	if destino <= 15 && origen <= 15 {
		op := byte(opMueve)
		switch {
		case ancho:
			op = opMueveWide
		case ref:
			op = opMueveObjeto
		}
		p.palabra(unidad12x(op, destino, origen))
		return true
	}
	if destino > 0xff || origen > 0xffff {
		p.falla(in, "a /range move whose destination or source does not fit")
		return false
	}
	op := byte(0x02) // move/from16
	switch {
	case ancho:
		op = 0x05 // move-wide/from16
	case ref:
		op = 0x08 // move-object/from16
	}
	p.palabra(unidad22v(op, destino))
	p.palabra(uint16(origen))
	return true
}

// siembraLocales: el tipo de arreglo de los parámetros del método, por ranura de local JVM, para que
// un `baload`/`bastore` sobre `byte[]` o `boolean[]` que llega como argumento sepa cuál de los dos
// es. Las ranuras de `long`/`double` ocupan dos y `this` va en la 0 de un método de instancia.
func (p *traduce) siembraLocales() {
	if p.tipoLocal == nil {
		p.tipoLocal = map[int]byte{}
	}
	ranura := 0
	if p.m.Access&accStatic == 0 {
		ranura = 1
	}
	_, _, params := splitDescriptor(p.m.Desc)
	for _, prm := range params {
		p.tipoLocal[ranura] = tipoDeArregloPrimitivo(prm)
		if prm == "J" || prm == "D" {
			ranura += 2
		} else {
			ranura++
		}
	}
}

// recorre traduce todo el Code del método. Se usa dos veces seguidas, con bases distintas.
func (p *traduce) recorre() error {
	p.siembraLocales()
	lista, err := walkJvmCode(p.m.Code)
	if err != nil {
		return err
	}
	// La última lectura de cada local se mide sobre el Code entero, antes de escribir nada:
	// decide si un registro puede usarse como destino de `/2addr` sin borrar un valor vivo.
	// Junto a ella se guardan TODAS las cargas y los saltos hacia atrás: un bucle lee el local
	// antes y después de la cuenta, y quedarse solo con el último pc lo declaraba muerto.
	p.ultimaLectura = map[int]int{}
	p.lecturas = map[int][]int{}
	p.retrocesos = nil
	for _, in := range lista {
		if n, ok := indiceDeLoad(in.name, in); ok {
			p.ultimaLectura[n] = in.pc
			p.lecturas[n] = append(p.lecturas[n], in.pc)
		}
		ds, err := destinosDeSalto(in)
		if err != nil {
			return err
		}
		for _, destino := range ds {
			if destino <= in.pc {
				p.retrocesos = append(p.retrocesos, saltoAtras{destino: destino, origen: in.pc})
			}
		}
	}
	// los puntos de unión y los pc a los que se llega cayendo: son los mismos que usa el
	// StackMapTable (§65) y los que necesita la reconciliación del reparto (dexunion.go)
	p.comienzos, err = comienzosDe(lista)
	if err != nil {
		return err
	}
	p.caidas = map[int]bool{}
	for k := 1; k < len(lista); k++ {
		if caeDespues(lista[k-1].name) {
			p.caidas[lista[k].pc] = true
		}
	}
	p.pilaEn = map[int]estadoPila{}
	p.union = map[int][]int{}
	for k := 0; k < len(lista); k++ {
		in := lista[k]
		// donde cae cada instruccion en unidades de codigo: es lo que hace falta para responder un
		// salto, porque el desplazamiento dalvik se mide desde el principio de la branquia
		if p.pcs == nil {
			p.pcs = map[int]int{}
		}
		// el handler de un try empieza con el `astore` de la excepcion (o con un `pop` si no se
		// usa): en DEX eso es `move-exception` (medido en el parrafo 71)
		if p.esHandler(in.pc) {
			p.pcs[in.pc] = len(p.w)
			if n, ok := indiceDeStore(in.name, in); ok {
				r := p.local(n)
				if !p.octeto(r, in) {
					return p.err
				}
				p.palabra(unidad11x(opMueveExcepcion, r))
				continue
			}
			if in.name == "pop" {
				continue
			}
			p.falla(in, "a handler whose first instruction is "+in.name+", and none of those is measured")
			return p.err
		}
		// un comienzo de bloque iguala el reparto de registros de la pila antes de escribir nada; el
		// resto de pc caen aquí tal cual
		if p.comienzos[in.pc] {
			if !p.reconcilia(in) {
				return p.err
			}
		} else {
			p.pcs[in.pc] = len(p.w)
		}
		// mira: la siguiente instruccion JVM. Se usa para saber si el resultado de una llamada se
		// va a tirar: d8 no emite move-result-object cuando el pop lo consume, y las palabras del
		// listener del studio lo dejan ver (§21)
		seTira := k+1 < len(lista) && (lista[k+1].name == "pop" || lista[k+1].name == "pop2")
		switch in.name {
		case "aconst_null", "iconst_0", "iconst_1":
			// d8 baja `aconst_null` a `const/4 vAA, #0`, la misma palabra que `iconst_0` (medido al
			// dexar el constructor sintetico de Capa$Hija con javac 17 --release 8)
			v := 0
			if in.name == "iconst_1" {
				v = 1
			}
			// `const/4` (11n) nombra el registro en cuatro bits: se pide uno bajo, que en el caso
			// normal es el mismo que daría `toma`
			r := p.tomaBajo(in, 15)
			if p.err != nil {
				return p.err
			}
			p.palabra(unidad11n(opConst4, r, v))
			p.push(r)
			if in.name == "aconst_null" {
				p.ponMoveCima(opMueveObjeto)
			}
		case "ldc":
			p.ldc(in)
		case "aload_0":
			// por el mismo camino que el `aload` genérico: si el local 0 (`this` o el primer
			// argumento) cae por encima de v15, `bajaAlto` lo copia a un temporal con
			// `move-object/from16` en vez de fallar en el nibble
			p.cargaLocal(in, 0, opMueveObjeto)
		case "aload_1":
			p.cargaLocal(in, 1, opMueveObjeto)
		case "pop":
			p.suelta(p.pop(in))
		case "pop2":
			// un valor de dos palabras: el `pop2` que javac pone tras el `access$` de un campo ancho
			// (`D$1.run` es `invokestatic access$002:(LD;J)J; pop2`, párrafo 83). d8 no escribe nada.
			r := p.pop(in)
			if p.err != nil {
				return p.err
			}
			p.sueltaPar(r)
		case "dup", "dup_x1", "dup_x2", "dup2", "dup2_x1", "dup2_x2", "swap":
			// las permutaciones de pila no emiten nada en DEX: solo reordenan la pila virtual, con el
			// ancho de cada valor para no confundir una pareja ancha con dos valores sueltos
			p.permutaPila(in)
		case "return":
			p.palabra(uint16(opRetornaV))
		case "ireturn", "freturn":
			r := p.pop(in)
			// 11x nombra el registro en OCHO bits: un v16-v255 es válido y no se recorta
			if !p.octeto(r, in) {
				return p.err
			}
			p.palabra(unidad11x(opRetorna, r))
		case "getfield":
			p.accesoCampo(in, false)
		case "putfield":
			p.accesoCampo(in, true)
		case "new":
			desc := p.x.classDescriptor(dexU16(in.ops))
			r := p.toma(in)
			p.palabra(uint16(opNuevaInstancia) | uint16(r&0xff)<<8)
			if !p.indice(p.typeIdxDe(desc, in), in, "the type_id of new") {
				return p.err
			}
			p.push(r)
			p.ponMoveCima(opMueveObjeto)
		case "invokedynamic":
			if _, ok := p.clase.Concats[claveSitio(p.m, in.pc)]; ok {
				p.concat(in)
			} else if _, ok := p.clase.Records[claveSitio(p.m, in.pc)]; ok {
				p.record(in)
			} else {
				p.lambda(in)
			}
		case "invokevirtual", "invokespecial", "invokestatic", "invokeinterface":
			p.invocaMetodo(in, seTira)
			if seTira && p.err == nil {
				// el pop se absorbio con la llamada: ni move-result ni descarga, como en las
				// palabras de d8 sobre el listener del studio (§21)
				k++
			}
		case "getstatic", "putstatic":
			p.accesoEstatico(in, in.name == "putstatic")
		case "iadd", "isub", "imul", "idiv", "irem",
			"ishl", "ishr", "iushr", "iand", "ior", "ixor":
			p.cuentaEntera(in)
		case "ladd", "lsub", "lmul", "ldiv", "lrem",
			"land", "lor", "lxor", "lshl", "lshr", "lushr",
			"fadd", "fsub", "fmul", "fdiv", "frem",
			"dadd", "dsub", "dmul", "ddiv", "drem":
			p.cuentaAncha(in)
		case "ineg", "lneg", "fneg", "dneg":
			p.negacion(in)
		case "monitorenter":
			p.monitor(in, opMonitorEntra)
		case "monitorexit":
			p.monitor(in, opMonitorSale)
		case "lcmp", "fcmpl", "fcmpg", "dcmpl", "dcmpg":
			p.comparaAncha(in)
		case "lconst_0", "lconst_1":
			v := int64(0)
			if in.name == "lconst_1" {
				v = 1
			}
			p.cargaLargo(in, v)
		case "fconst_0", "fconst_1", "fconst_2", "dconst_0", "dconst_1":
			// `0.0f` cabe en `const/4 v0, #0` y `1.0` en `const-wide/high16 #+0x3FF0`, igual que hace
			// `d8` en `FyD.constanteCorta` y `FyD.deEntero` (parrafo 80)
			if in.name[0] == 'f' {
				p.cargaFlotante(in, float64(int(in.name[len(in.name)-1]-'0')))
			} else {
				p.cargaDoble(in, float64(int(in.name[len(in.name)-1]-'0')))
			}
		case "ldc2_w":
			idx := int(dexU16(in.ops))
			switch p.x.tagOf(idx) {
			case cpLong:
				p.cargaLargo(in, p.x.longOf(idx))
			case cpDouble:
				// `ldc2_w #7 // double 3.14159d` sale en `d8` como `const-wide` con los ocho bytes
				// en little-endian (parrafos 77 y 80)
				p.cargaDoble(in, math.Float64frombits(uint64(p.x.longOf(idx))))
			default:
				p.falla(in, "a ldc2_w whose pool entry is neither a Long nor a Double")
				return p.err
			}
		case "lload", "lload_0", "lload_1", "lload_2", "lload_3",
			"dload", "dload_0", "dload_1", "dload_2", "dload_3":
			n := 0
			if in.name == "lload" || in.name == "dload" {
				n = int(in.ops[0])
			} else {
				n = int(in.name[len(in.name)-1]) - '0'
			}
			p.cargaLocalPar(in, n)
		case "lstore", "lstore_0", "lstore_1", "lstore_2", "lstore_3",
			"dstore", "dstore_0", "dstore_1", "dstore_2", "dstore_3":
			n := 0
			if in.name == "lstore" || in.name == "dstore" {
				n = int(in.ops[0])
			} else {
				n = int(in.name[len(in.name)-1]) - '0'
			}
			p.guardaLocalEn(in, n, true)
		case "i2l", "i2f", "i2d", "l2i", "l2f", "l2d", "f2i", "f2l", "f2d", "d2i", "d2l", "d2f", "i2b", "i2c", "i2s":
			// la rejilla de conversiones, medida en `FyD` con `d8` en el parrafo 80: `int-to-double`
			// 0x83 (`divide`, `deEntero`), `float-to-double` 0x89 (`por`, `aDoble`, `campoEstatico`),
			// `double-to-int` 0x8A (`aEntero`) y `double-to-float` 0x8C (`aFlotante`). Las demas salen
			// del mismo paso —el bloque es la rejilla del `.class` menos cuatro, anclada en `int-to-long`
			// 0x81 y `long-to-int` 0x84 del parrafo 74— y `l2f`, `l2d`, `f2l` y `d2l` no los escribio
			// todavia ninguna sonda.
			op, medida := map[string]byte{
				"i2l": opIntALargo, "i2f": 0x82, "i2d": 0x83,
				"l2i": opLargoAInt, "l2f": 0x85, "l2d": 0x86,
				"f2i": 0x87, "f2l": 0x88, "f2d": 0x89,
				"d2i": 0x8a, "d2l": 0x8b, "d2f": 0x8c,
				// `int-to-char` 0x8e, medido en `Letras.deEntero` sobre el fichero de `d8 --debug`:
				// `8e00` = `int-to-char v0, v0` (parrafo 87). `int-to-byte` 0x8d y `int-to-short`
				// 0x8f salen de la misma rejilla, con la sonda javac 17 de `Estrecha` (§87).
				"i2b": 0x8d, "i2c": 0x8e, "i2s": 0x8f,
			}[in.name]
			if !medida {
				p.falla(in, "a numeric conversion outside the measured grid")
				break
			}
			switch in.name {
			case "i2f", "f2i", "i2b", "i2c", "i2s":
				p.conviertePalabra(in, op) // una palabra dentro y una fuera
			case "i2l", "i2d", "f2d", "l2d", "d2l":
				p.convierteEnAncho(in, op) // un registro suelto dentro de un par, o el par entero
			case "l2i", "l2f", "d2i", "d2f":
				p.convierteDeAncho(in, op)
			case "f2l":
				p.convierteEnAncho(in, op)
			}
		case "lreturn", "dreturn":
			r := p.pop(in)
			if p.err != nil {
				return p.err
			}
			if !p.octeto(r, in) {
				return p.err
			}
			p.palabra(unidad11x(opRetornaWide, r))
			p.sueltaPar(r)
		case "arraylength":
			p.longitudArreglo(in)
		case "athrow":
			r := p.pop(in)
			if !p.octeto(r, in) {
				return p.err
			}
			p.palabra(unidad11x(opLanza, r))
			p.vaciaPila()
		case "iinc", "iinc_w":
			p.incrementa(in)
		case "newarray", "anewarray":
			p.nuevoArreglo(in)
		case "iaload", "aaload", "laload", "faload", "daload", "caload", "baload", "saload":
			p.leeArreglo(in)
		case "iastore", "aastore", "lastore", "fastore", "dastore", "castore", "bastore", "sastore":
			p.escribeArreglo(in)
		case "checkcast":
			desc := p.x.classDescriptor(dexU16(in.ops))
			r := p.pop(in)
			p.palabra(uint16(opCheckcastDex) | uint16(r&0xff)<<8)
			if !p.indice(p.typeIdxDe(desc, in), in, "the type_id of check-cast") {
				return p.err
			}
			p.push(r)
			p.ponMoveCima(opMueveObjeto)
			// un `checkcast` a `[B`, `[Z`, `[C` o `[S` fija el tipo del arreglo para el `baload`/`bastore`
			p.ponTipoCima(tipoDeArregloPrimitivo(desc))
		case "instanceof":
			// medido en el parrafo 79 con `Ins2.f` dexada por `d8`: `4128 2` es
			// `instance-of v0, v1, type@2` —opcode 0x20, el hueco entre `check-cast` 0x1f (parrafo 50)
			// y `array-length` 0x21 (parrafo 66), en la forma 22c de siempre: `op|BA` con el destino en
			// el nibble bajo del byte alto—. El destino es un temporal: la referencia que se prueba
			// puede seguir viva despues de la condicion.
			desc := p.x.classDescriptor(dexU16(in.ops))
			objeto := p.pop(in)
			if !p.nibble(objeto, in) {
				return p.err
			}
			r := p.toma(in)
			if !p.nibble(r, in) {
				return p.err
			}
			p.palabra(unidad12x(opInstanceDex, r, objeto))
			if !p.indice(p.typeIdxDe(desc, in), in, "the type_id of instance-of") {
				return p.err
			}
			p.suelta(objeto)
			p.push(r)
		case "areturn":
			r := p.pop(in)
			if !p.octeto(r, in) {
				return p.err
			}
			p.palabra(unidad11x(opRetornaObjeto, r))
		case "ldc_w":
			p.ldc(in)
		case "iconst_2", "iconst_3", "iconst_4", "iconst_5", "iconst_m1", "bipush", "sipush":
			valores := map[string]int{"iconst_m1": -1, "iconst_2": 2, "iconst_3": 3, "iconst_4": 4, "iconst_5": 5}
			v, esConst := valores[in.name]
			if !esConst {
				if in.name == "bipush" {
					v = int(int8(in.ops[0]))
				} else {
					v = int(int16(dexU16(in.ops)))
				}
			}
			r := p.tomaBajo(in, 15)
			if p.err != nil {
				return p.err
			}
			if !p.entero(r, v, in) {
				return p.err
			}
			p.push(r)
		case "iload", "aload", "fload", "iload_0", "iload_1", "iload_2", "iload_3", "aload_2", "aload_3",
			"fload_0", "fload_1", "fload_2", "fload_3":
			n := 0
			switch in.name {
			case "iload", "aload", "fload":
				n = int(in.ops[0])
			default:
				n = int(in.name[len(in.name)-1]) - '0'
			}
			// la lectura del local: con el registro alto, `move*/from16` lo baja a un temporal
			// (parrafo 86); con v15 o menos se empuja el del local, sin instrucción
			if in.name[0] == 'a' {
				p.cargaLocal(in, n, opMueveObjeto)
			} else {
				p.cargaLocal(in, n, opMueve)
			}
		case "istore", "astore", "fstore", "istore_0", "istore_1", "istore_2", "istore_3", "astore_0", "astore_1", "astore_2", "astore_3",
			"fstore_0", "fstore_1", "fstore_2", "fstore_3":
			n := 0
			switch in.name {
			case "istore", "astore", "fstore":
				n = int(in.ops[0])
			default:
				n = int(in.name[len(in.name)-1]) - '0'
			}
			p.guardaLocal(in, n)
		case "ifeq", "ifne", "iflt", "ifge", "ifgt", "ifle", "ifnull", "ifnonnull":
			p.condicional(ifContraCero[in.name], destinoDe(in), 1, in)
		case "if_icmpeq", "if_icmpne", "if_icmplt", "if_icmpge", "if_icmpgt", "if_icmple",
			"if_acmpeq", "if_acmpne":
			p.condicional(ifEntreDos[in.name], destinoDe(in), 2, in)
		case "goto":
			switch p.promover[in.pc] {
			case promocion32:
				// el `goto/16` tampoco llegaba: `goto/32` 0x2a, tres unidades
				p.salto32(destinoDe(in), in)
			case promocion16:
				// el 10t no llegaba a este destino: `goto/16` 0x29, dos unidades, medido por d8
				p.salto16(opGoto16, destinoDe(in), in)
			default:
				p.salto(opSalto, destinoDe(in), 0, in)
			}
		case "goto_w":
			// d8 baja el goto_w de JVM a goto/16 de Dalvik (0x29): dos palabras, la segunda con
			// el desplazamiento en unidades de 16 bits. Si ni esas alcanzan, a goto/32 0x2a.
			if p.promover[in.pc] >= promocion32 {
				p.salto32(destinoDe(in), in)
			} else {
				p.salto16(opGoto16, destinoDe(in), in)
			}
		case "tableswitch", "lookupswitch":
			p.saltoTabla(in)
		default:
			p.falla(in, "outside the measured subset")
		}
		if p.err != nil {
			return p.err
		}
	}
	if err := p.escribePads(); err != nil {
		return err
	}
	if err := p.parchaSaltos(); err != nil {
		return err
	}
	return p.cierraCargas()
}

// cargaSwitch: el payload de un switch, que se escribe al final del método —`d8` lo deja detrás de
// todos los cuerpos— cuando ya se sabe en qué unidad cayó cada destino.
type cargaSwitch struct {
	desde     int        // unidad de la instrucción de switch, desde donde se cuenta el desplazamiento
	datos     []uint16   // ident, tamaño y claves (o first_key); los destinos van a cero hasta el parcheo
	destinos  []int      // pcs JVM de los destinos, en el orden de los pares
	enDestino []int      // unidad de `datos` donde va cada destino
	pila      estadoPila // reparto de la pila al saltar, para reconciliar cada destino
	pads      []int      // por destino: bloque de reconciliación, o -1
}

// saltoTabla: `tableswitch`/`lookupswitch` del `.class` a `packed-switch`/`sparse-switch`. La clave
// sale de la pila JVM y queda en el registro del switch; el payload se encola y se escribe al final,
// y el defecto se emite como un `goto` detrás del switch porque en DEX el «ninguna clave casa» es el
// pase de lista y en el `.class` es un destino explícito.
func (p *traduce) saltoTabla(in jvmInstr) {
	r := p.pop(in)
	if !p.nibble(r, in) {
		return
	}
	be := func(b []byte) int32 {
		return int32(uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]))
	}
	empaquetado := in.op == 0xaa
	c := cargaSwitch{desde: len(p.w)}
	op := byte(opCambioEmpaquetado)
	if !empaquetado {
		op = opCambioDisperso
	}
	p.palabra(uint16(op) | uint16(r&0xff)<<8)
	p.palabra(0) // desplazamiento al payload, que se conoce en cierraCargas
	p.palabra(0)
	defecto := in.pc + int(be(in.ops[0:4]))
	if empaquetado {
		bajo, alto := be(in.ops[4:8]), be(in.ops[8:12])
		n := int(alto-bajo) + 1
		if n <= 0 || 12+4*n > len(in.ops) {
			p.falla(in, "a tableswitch whose key range does not match its operands")
			return
		}
		c.datos = []uint16{identEmpaquetado, uint16(n), uint16(uint32(bajo)), uint16(uint32(bajo) >> 16)}
		for k := 0; k < n; k++ {
			c.destinos = append(c.destinos, in.pc+int(be(in.ops[12+4*k:])))
			c.enDestino = append(c.enDestino, len(c.datos))
			c.datos = append(c.datos, 0, 0)
		}
	} else {
		n := int(be(in.ops[4:8]))
		if n < 0 || 8+8*n > len(in.ops) {
			p.falla(in, "a lookupswitch whose pair count does not match its operands")
			return
		}
		// `sparse-switch-payload` lleva **todas las claves y después todos los destinos**, no pares
		// intercalados: medido en el volcado de `d8` del §64, 26 unidades = ident + tamaño + 6 claves +
		// 6 destinos. Intercalarlos hace que ART lea una clave como destino y corte con
		// `invalid target offset 1000`.
		c.datos = []uint16{identDisperso, uint16(n)}
		destinos := make([]int, 0, n)
		for k := 0; k < n; k++ {
			clave := be(in.ops[8+8*k:])
			c.datos = append(c.datos, uint16(uint32(clave)), uint16(uint32(clave)>>16))
			destinos = append(destinos, in.pc+int(be(in.ops[12+8*k:])))
		}
		for _, pc := range destinos {
			c.destinos = append(c.destinos, pc)
			c.enDestino = append(c.enDestino, len(c.datos))
			c.datos = append(c.datos, 0, 0)
		}
	}
	p.cargas = append(p.cargas, c)
	// cada destino del switch es un punto de unión con la pila que queda tras sacar la clave; si el
	// destino acaba con otro reparto, el payload apuntará al bloque que lo iguala (dexunion.go)
	idxCarga := len(p.cargas) - 1
	p.cargas[idxCarga].pila = p.pilaActual()
	p.cargas[idxCarga].pads = make([]int, len(c.destinos))
	for k, pc := range c.destinos {
		p.cargas[idxCarga].pads[k] = -1
		if pc < 0 || pc >= len(p.m.Code) {
			continue
		}
		p.sitios = append(p.sitios, puntoDeUnion{pila: p.cargas[idxCarga].pila, destino: pc,
			origen: in.pc, salto: -1, carga: idxCarga, hueco: k})
		p.union[pc] = append(p.union[pc], len(p.sitios)-1)
	}
	// el «ninguna clave casa» es un `goto` detrás del switch; si el bloque es largo, ese `goto`
	// tampoco cabe en 10t y se promueve a `goto/16`, con el pc del switch como clave; y si ni 16
	// bits alcanzan, a `goto/32`
	switch p.promover[in.pc] {
	case promocion32:
		p.salto32(defecto, in)
	case promocion16:
		p.salto16(opGoto16, defecto, in)
	default:
		p.salto(opSalto, defecto, 0, in)
	}
}

// cierraCargas escribe los payloads detrás del último cuerpo, alineados a cuatro bytes como los deja
// `d8`, y parchea con la distancia en unidades el operando de cada switch y cada destino.
func (p *traduce) cierraCargas() error {
	for _, c := range p.cargas {
		for len(p.w)%2 != 0 {
			p.w = append(p.w, 0)
		}
		inicio := len(p.w)
		datos := append([]uint16(nil), c.datos...)
		for k, pc := range c.destinos {
			unidad, ok := p.pcs[pc]
			if !ok {
				return &traduceError{pc: pc, nombre: p.m.Name,
					motivo: "a switch that points at a pc which is not the start of an instruction"}
			}
			if k < len(c.pads) && c.pads[k] >= 0 {
				unidad = p.pads[c.pads[k]].desde
			}
			rel := int32(unidad - c.desde)
			datos[c.enDestino[k]] = uint16(rel)
			datos[c.enDestino[k]+1] = uint16(uint32(rel) >> 16)
		}
		p.w = append(p.w, datos...)
		rel := int32(inicio - c.desde)
		p.w[c.desde+1] = uint16(rel)
		p.w[c.desde+2] = uint16(uint32(rel) >> 16)
	}
	return nil
}

func (p *traduce) ldc(in jvmInstr) {
	i := int(in.ops[0])
	if len(in.ops) == 2 {
		i = int(dexU16(in.ops))
	}
	// `const-string`/`const-class` y las constantes grandes nombran el registro en ocho bits; la
	// forma `const/4` solo se usa si el valor es pequeño y el registro cabe en cuatro (lo decide
	// `entero`/`palabraFlotante`)
	r := p.tomaBajo(in, 0xff)
	if p.err != nil {
		return
	}
	mv := byte(opMueve)
	switch p.x.tagOf(i) {
	case cpString:
		mv = opMueveObjeto
		s := p.x.stringValue(i)
		p.palabra(uint16(opConstString) | uint16(r&0xff)<<8)
		if !p.indice(p.t.stringIdx[s], in, "the string_id of ldc") {
			return
		}
	case cpClass:
		mv = opMueveObjeto
		// `String.class` es `ldc` de una CONSTANT_Class y en el dex es `const-class` 0x1c (21c),
		// medido en `Clase.deCadena` del parrafo 89: `1c00 0700` con el type_id en la segunda unidad.
		desc := p.x.classDescriptor(i)
		p.palabra(uint16(opConstClase) | uint16(r&0xff)<<8)
		if !p.indice(p.typeIdxDe(desc, in), in, "the type_id of const-class") {
			return
		}
	case cpInteger:
		if !p.entero(r, int(p.x.intOf(i)), in) {
			return
		}
	case cpFloat:
		// `ldc #25 // float 1.5f` del parrafo 77: en el dex son los bits de 32, no el numero
		p.palabraFlotante(r, float64(math.Float32frombits(uint32(p.x.intOf(i)))), in)
	default:
		p.falla(in, "an ldc of a pool type that is neither string nor int (tag "+itoa(int(p.x.tagOf(i)))+", index "+itoa(i)+")")
		return
	}
	p.push(r)
	p.ponMoveCima(mv)
}

// entero: la misma elección de formato que d8 tomó sobre la sonda — const/4 para el valor chico
// (medido con el 1, 2, 3, 4 y 6 del <init>), const/16 para lo que cabe en dieciseis bits (medido
// con `const/16 v0, 12`) y const/high16 cuando los bits bajos son cero (medido con la id de
// recurso 0x7f010000 del onCreate). Lo que no cabe en ninguno de los tres se rechaza por nombre.
func (p *traduce) entero(r int, v int, in jvmInstr) bool {
	if !p.cabeOcteto(r) {
		p.falla(in, "a constant register that does not fit eight bits")
		return false
	}
	switch {
	case v >= -8 && v <= 7 && p.cabeNibble(r):
		p.palabra(unidad11n(opConst4, r, v))
	case v >= -32768 && v <= 32767:
		p.palabra(uint16(opConst16) | uint16(r&0xff)<<8)
		p.palabra(uint16(v))
	case v&0xffff == 0 && v>>16 >= -32768 && v>>16 <= 32767:
		p.palabra(uint16(opConstAlto16) | uint16(r&0xff)<<8)
		p.palabra(uint16(v >> 16))
	default:
		// `const` 0x14 (31i): opcode + registro, y las dos unidades del entero little-endian. Lo
		// estrenan las ids de recurso de `R.styleable` (0x7f010000), que no caben en high16.
		p.palabra(uint16(opConst) | uint16(r&0xff)<<8)
		p.palabra(uint16(uint32(v)))
		p.palabra(uint16(uint32(v) >> 16))
	}
	return true
}

// opcodesDeCampoInstancia y opcodesDeCampoEstatico: el par [lee, escribe] del descriptor de una
// palabra que no es referencia ni ancho. Comparten la forma 22c/21c y solo cambia el opcode; el
// `int` y el `float` van por la genérica, y el `boolean`, el `byte`, el `char` y el `short` por su
// forma propia. Medidos en `Ang` con `d8` y `dexdump`.
var opcodesDeCampoInstancia = map[byte][2]byte{
	'I': {opIget, opIput}, 'F': {opIget, opIput},
	'Z': {opIgetBoolean, opIputBoolean}, 'B': {opIgetByte, opIputByte},
	'C': {opIgetChar, opIputChar}, 'S': {opIgetShort, opIputShort},
}

var opcodesDeCampoEstatico = map[byte][2]byte{
	'I': {opSget, opSput}, 'F': {opSget, opSput},
	'Z': {opSgetBoolean, opSputBoolean}, 'B': {opSgetByte, opSputByte},
	'C': {opSgetChar, opSputChar}, 'S': {opSgetShort, opSputShort},
}

func (p *traduce) accesoCampo(in jvmInstr, escribe bool) {
	owner, nombre, desc, _ := p.x.refOf(dexU16(in.ops))
	if desc == "" {
		p.falla(in, "a field without a descriptor")
		return
	}
	campo, ok := p.t.fieldIdx[fieldKey{owner: owner, typeOf: desc, name: nombre}]
	if !ok {
		p.falla(in, "a field that was never interned ("+owner+"."+nombre+" "+desc+")")
		return
	}
	var op byte
	switch {
	case escribe && esAncho(desc):
		op = opIPutWide
	case !escribe && esAncho(desc):
		op = opIGetWide
	case escribe && esObjeto(desc):
		op = opIputObject
	case !escribe && esObjeto(desc):
		op = opIgetObject
	default:
		variantes, medida := opcodesDeCampoInstancia[desc[0]]
		if !medida {
			p.falla(in, "a field access of type "+string(desc[0])+": only int, float, object, wide and the narrow boolean, byte, char and short were measured")
			return
		}
		// medido en el <init> de la sonda (parrafo 50): seis putfields salen como iput 0x59,
		// `iput v0, v1, field@1`, con el valor en el primer registro y el objeto en el segundo. El
		// `float` comparte forma con el `int`, y el `boolean`, el `byte`, el `char` y el `short`
		// cambian solo el opcode (parrafo medido en `Ang`).
		if escribe {
			op = variantes[1]
		} else {
			op = variantes[0]
		}
	}
	if escribe {
		// orden JVM: objeto, valor; el 22c escribe primero el valor y después el objeto, que es
		// como d8 dejó el this$0: iput-object v1, v0. El valor y el objeto van en cuatro bits, así
		// que un registro alto se copia antes a un temporal bajo con la forma 22v de su move.
		valor := p.pop(in)
		objeto := p.pop(in)
		moveValor := byte(opMueve)
		if esObjeto(desc) {
			moveValor = opMueveObjeto
		}
		if esAncho(desc) {
			moveValor = opMueveWide
		}
		var valorUso int
		var copiaValor bool
		if esAncho(desc) {
			valorUso, copiaValor = p.aseguraRegistro(in, valor, 14, moveValor, true)
		} else {
			valorUso, copiaValor = p.aseguraRegistro(in, valor, 15, moveValor, false)
		}
		if p.err != nil {
			return
		}
		objetoUso, copiaObjeto := p.aseguraRegistro(in, objeto, 15, opMueveObjeto, false)
		if p.err != nil {
			return
		}
		p.palabra(unidad12x(op, valorUso, objetoUso))
		// los dos murieron con el almacenamiento: sin soltarlos, un <init> con seis putfields
		// pide seis temporales y revienta contra la pila máxima que midió javap
		if copiaValor {
			if esAncho(desc) {
				p.sueltaPar(valorUso)
			} else {
				p.suelta(valorUso)
			}
		}
		if copiaObjeto {
			p.suelta(objetoUso)
		}
		if esAncho(desc) {
			p.sueltaPar(valor)
		} else {
			p.suelta(valor)
		}
		p.suelta(objeto)
	} else {
		objeto := p.pop(in)
		// el destino también tiene que caber en cuatro bits: se pide uno bajo en vez de tomarlo
		var r int
		if esAncho(desc) {
			r = p.tomaParBajo(in, 14)
		} else {
			r = p.tomaBajo(in, 15)
		}
		if p.err != nil {
			return
		}
		objetoUso, copiaObjeto := p.aseguraRegistro(in, objeto, 15, opMueveObjeto, false)
		if p.err != nil {
			return
		}
		p.palabra(unidad12x(op, r, objetoUso))
		if copiaObjeto {
			p.suelta(objetoUso)
		}
		p.suelta(objeto)
		p.pushValor(r, tipoDeArregloPrimitivo(desc), esAncho(desc))
		if esObjeto(desc) {
			p.ponMoveCima(opMueveObjeto)
		}
	}
	p.indice(campo, in, "the field_id of the access")
}

func esObjeto(desc string) bool {
	return desc != "" && (desc[0] == 'L' || desc[0] == '[')
}

// metodoPrivado: la clase que se traduce declara ese metodo con ACC_PRIVATE. Es lo que distingue un
// `invokespecial` de un metodo privado (que d8 baja a `invoke-direct`) de una llamada a un constructor o
// a un padre, que la propia instruccion no separa.
func (p *traduce) metodoPrivado(nombre, desc string) bool {
	for _, m := range p.clase.Methods {
		if m.Name == nombre && m.Desc == desc {
			return m.Access&accPrivate != 0
		}
	}
	return false
}

// lambda: un `invokedynamic` de lambda ya desugrado en lambda.go. El objeto se crea con
// `new-instance`, se pasan las capturas que el sitio tenía en la pila y se construye con
// `invoke-direct {v, capturas…}, <init>`. El valor que queda es el mismo registro.
func (p *traduce) lambda(in jvmInstr) {
	sitio, ok := p.clase.Lambdas[claveSitio(p.m, in.pc)]
	if !ok {
		p.falla(in, "an invokedynamic that the lambda expansion did not cover")
		return
	}
	metodo, ok := p.t.methodIdx[methodKey{owner: sitio.clase, proto: protoKeyOf(sitio.ctorDesc), desc: sitio.ctorDesc, name: "<init>"}]
	if !ok {
		p.falla(in, "the constructor "+sitio.ctorDesc+" of the synthetic lambda class "+sitio.clase+" was never interned")
		return
	}
	r := p.toma(in)
	p.palabra(uint16(opNuevaInstancia) | uint16(r&0xff)<<8)
	if !p.indice(p.typeIdxDe(sitio.clase, in), in, "the type_id of the synthetic lambda class") {
		return
	}
	// las capturas están en la pila JVM, en el orden del descriptor del sitio
	valores := make([]int, len(sitio.capturas))
	for i := len(valores) - 1; i >= 0; i-- {
		valores[i] = p.pop(in)
	}
	if p.err != nil {
		return
	}
	regs := []int{r}
	anchos := []bool{false}
	refs := []bool{true}
	for i, cap := range sitio.capturas {
		regs = append(regs, valores[i])
		anchos = append(anchos, esAncho(cap))
		refs = append(refs, esObjeto(cap))
		if esAncho(cap) {
			regs = append(regs, valores[i]+1)
		}
	}
	p.invoca(opInvocaDirecto, regs, anchos, refs, metodo, in)
	if p.err != nil {
		return
	}
	if len(regs) > p.outs {
		p.outs = len(regs)
	}
	p.push(r)
	p.ponMoveCima(opMueveObjeto)
}

func (p *traduce) invocaMetodo(in jvmInstr, seTira bool) {
	owner, nombre, desc, _ := p.x.refOf(dexU16(in.ops))
	metodo, ok := p.t.methodIdx[methodKey{owner: owner, proto: protoKeyOf(desc), desc: desc, name: nombre}]
	if !ok {
		p.falla(in, "a method that was never interned ("+owner+"."+nombre+" "+desc+")")
		return
	}
	estatico := in.name == "invokestatic"
	total := countArgs(desc)
	if !estatico {
		total++
	}
	op := map[string]byte{
		"invokevirtual":   opInvocaVirtual,
		"invokeinterface": opInvocaInterfaz,
		"invokestatic":    opInvocaEstatico,
	}[in.name]
	if in.name == "invokespecial" {
		switch {
		case nombre == "<init>":
			op = opInvocaDirecto
		case owner == p.clase.Super:
			// medido: el super.onCreate del fixture sale como invoke-super (0x6f), no como
			// invoke-direct, así que el reparto de invokespecial depende del destino
			op = opInvocaSuper
		case owner == p.clase.Name && p.metodoPrivado(nombre, desc):
			// un metodo privado de la propia clase es invoke-direct (0x70), medido en el parrafo 72
			// sobre el access$100 de javac: `7010 0f00 0000` contra `Lp/Fuera;.oculto:()V`
			op = opInvocaDirecto
		default:
			p.falla(in, "an invokespecial that is neither a constructor, a super call nor a private method of this class, not measured here")
			return
		}
	}
	_, ret, params := splitDescriptor(desc)
	// La pila JVM tiene UNA entrada por valor, pero la lista del 35c cuenta PALABRAS: un argumento
	// ancho aporta los dos registros del par (medido: `println:(J)V` sale `6e20 ... 0300` con
	// {v3, v0, v1} y `imprime:(J)V` con {v0, v1}, parrafo 74).
	valores := make([]int, len(params))
	if !estatico {
		valores = append([]int{0}, valores...)
	}
	for i := len(valores) - 1; i >= 0; i-- {
		valores[i] = p.pop(in)
	}
	if p.err != nil {
		return
	}
	ancho := func(i int) bool {
		if estatico {
			return esAncho(params[i])
		}
		return i > 0 && esAncho(params[i-1])
	}
	regs := make([]int, 0, total)
	anchos := make([]bool, 0, total)
	refs := make([]bool, 0, total)
	for i, v := range valores {
		regs = append(regs, v)
		ref := false
		if i == 0 && !estatico {
			ref = true
		} else if estatico {
			ref = i < len(params) && esObjeto(params[i])
		} else {
			ref = i-1 < len(params) && esObjeto(params[i-1])
		}
		anchos = append(anchos, ancho(i))
		refs = append(refs, ref)
		if ancho(i) {
			regs = append(regs, v+1)
			anchos = append(anchos, true)
			refs = append(refs, false)
		}
	}
	for i, v := range valores {
		if ancho(i) {
			p.sueltaPar(v)
			continue
		}
		p.suelta(v)
	}
	if total > p.outs {
		p.outs = total
	}
	p.invoca(op, regs, anchos, refs, metodo, in)
	if p.err != nil {
		return
	}
	switch {
	case ret == "V" || ret == "":
	case seTira:
		// el resultado se tira justo despues: ni move-result ni descarga, que es lo que hizo d8
		// con el MenuItem del listener (§21). Tampoco hace falta saber el tipo devuelto
	case esAncho(ret):
		// `move-result-wide v0` es `0b00` (parrafo 74)
		r := p.tomaPar(in)
		if p.err != nil {
			return
		}
		if !p.octeto(r, in) {
			return
		}
		p.palabra(unidad11x(opMueveResultWide, r))
		p.pushAncho(r)
	case esObjeto(ret):
		r := p.toma(in)
		p.palabra(unidad11x(opMueveResultObj, r))
		// un método que devuelve `[B`/`[Z`/`[C`/`[S` deja el tipo en la entrada del resultado
		p.pushTipo(r, tipoDeArregloPrimitivo(ret))
		p.ponMoveCima(opMueveObjeto)
	case ret[0] == 'I' || ret[0] == 'B' || ret[0] == 'C' || ret[0] == 'S' || ret[0] == 'Z' || ret[0] == 'F':
		r := p.toma(in)
		// `move-result` es 11x: OCHO bits, no cuatro
		if !p.octeto(r, in) {
			return
		}
		p.palabra(unidad11x(opMueveResult, r))
		p.push(r)
	default:
		p.falla(in, "a call returning "+string(ret[0])+": move-result-wide (0x0b) is not measured in this fork")
	}
}

// codeItemDe traduce el cuerpo de un método y devuelve el code_item con las palabras que este
// traductor emite, más lo que el §20 obliga a poner en la cabecera: ins_size son los huecos que
// toman los argumentos, outs_size la llamada más ancha y registers_size temporales más locales.
func (t *dexTables) codeItemDe(clase classFull, m classMethod) (codeItem, error) {
	ci, _, err := t.codeItemConPc(clase, m)
	return ci, err
}

// codeItemConPc es codeItemDe devolviendo ademas la correspondencia pc JVM -> unidad dalvik: el
// debug_info_item del §56 la necesita, porque las lineas del `.class` estan indexadas por pc JVM y
// el dex las nombra por unidad propia.
func (t *dexTables) codeItemConPc(clase classFull, m classMethod) (codeItem, map[int]int, error) {
	if !m.HasCode {
		return codeItem{}, nil, nil
	}
	x := poolIndex{p: clase.p}
	// La conjetura de la pasada de medida es la pila máxima que midió javap más el número de huecos,
	// porque desde el párrafo 50 un temporal puede quedar *atado* a un local (`int v = ...`) y esos
	// registros ya no son reutilizables. Con los valores anchos la conjetura se queda corta a veces:
	// un `double` vivo ocupa DOS registros y la pila JVM los cuenta como dos palabras, pero dos
	// temporales muertos sueltos no forman un par (`tomaPar` pide consecutivos), así que el pico
	// medido puede pasar de la base. La medida no es un rechazo —solo la pasada que escribe las
	// palabras tiene techo—; si esa pasada pide más que el pico (visto con `Ver.compara` después del
	// §81), se sube la base a lo que pidió y se repite **sola ella**: volver a medir rebotaba entre
	// dos picos. Cada vuelta sube al menos un registro y los formatos llegan a 255, así que el bucle
	// termina.
	// `promover` es el escalón de cada branquia que no cabe en la forma que se le dio: el `goto`
	// 10t que se emite como `goto/16` 0x29, el `goto/16` o el `goto_w` que no llegan y se emiten
	// como `goto/32` 0x2a, y el if-* que se invierte para saltar un `goto/32`. Como cada forma
	// larga crece y cambia los desplazamientos, se vuelve a medir y a traducir hasta que ninguna
	// promoción nueva haga falta; cada vuelta sube al menos un escalón uno de los pc, así que el
	// bucle termina.
	var promover map[int]byte
	var final *traduce
	localesCanonicos := false
medir:
	for {
		prueba := &traduce{t: t, x: x, clase: clase, m: m, locales: m.LocalCount,
			base: m.MaxStack + m.LocalCount + 1, promover: promover, localesCanonicos: localesCanonicos}
		if err := prueba.recorre(); err != nil {
			if !localesCanonicos && requiereLocalesCanonicos(err) {
				localesCanonicos = true
				continue
			}
			if pc, forma, ok := esPromocion(err); ok {
				if promover[pc] >= forma {
					return codeItem{}, nil, err
				}
				if promover == nil {
					promover = map[int]byte{}
				}
				promover[pc] = forma
				continue
			}
			return codeItem{}, nil, err
		}
		base := prueba.pico
		for {
			final = &traduce{t: t, x: x, clase: clase, m: m, locales: m.LocalCount,
				base: base, techo: true, promover: promover, localesCanonicos: localesCanonicos}
			err := final.recorre()
			if err == nil {
				break
			}
			if pc, forma, ok := esPromocion(err); ok {
				if promover[pc] >= forma {
					return codeItem{}, nil, err
				}
				if promover == nil {
					promover = map[int]byte{}
				}
				promover[pc] = forma
				// la instrucción crece: hay que volver a medir con la nueva forma
				continue medir
			}
			if !localesCanonicos && requiereLocalesCanonicos(err) {
				localesCanonicos = true
				continue medir
			}
			if !esPresupuesto(err) {
				return codeItem{}, nil, err
			}
			if final.pico > 0xff {
				return codeItem{}, nil, &traduceError{nombre: m.Name,
					motivo: "the register plan does not fit the eight-bit registers of the three-register form"}
			}
			base = final.pico
		}
		break
	}
	tries, handlers, err := armaTries(final, m)
	if err != nil {
		return codeItem{}, nil, err
	}
	// las llegadas con otra altura de pila no abortan el método: se anotan para que quien integre
	// pueda verlas (fronteraUnion) en vez de que se pierdan
	if len(final.fronteras) > 0 {
		t.fronterasUnion = append(t.fronterasUnion, final.fronteras...)
	}
	return codeItem{
		registersSize: uint32(final.base + final.locales),
		insSize:       uint32(m.ArgCount),
		outsSize:      uint32(final.outs),
		triesSize:     uint32(len(tries)),
		debugInfoOff:  0,
		insnsSize:     uint32(len(final.w)),
		insns:         final.w,
		tries:         tries,
		handlers:      handlers,
	}, final.pcs, nil
}

// armaTries traduce la exception_table del `.class` a los try_item y la lista de handlers del dex.
// Las entradas que comparten rango se agrupan en un try_item (una por tipo atrapado), el fin del
// `.class` es **exclusivo** y en el dex es start+insn_count, y sin tipo (un `finally`) la lista lleva
// el handler de "cualquiera" con el tamaño en negativo (JVMS 4.7.3 / DEX `encoded_catch_handler`).
func armaTries(p *traduce, m classMethod) ([]tryItem, []byte, error) {
	if len(m.Tries) == 0 {
		return nil, nil, nil
	}
	// con `finally` anidados javac solapa rangos en la tabla (el `any` de dentro y el de fuera).
	// El dex exige try_item ordenados y sin solape, así que se corta por los extremos y en cada
	// tramo manda la primera fila que casa, que es la de dentro (§139)
	for i := range m.Tries {
		for j := i + 1; j < len(m.Tries); j++ {
			a, b := m.Tries[i], m.Tries[j]
			if a.start == b.start && a.end == b.end {
				continue
			}
			if a.start < b.end && b.start < a.end {
				return armaTriesSolapados(p, m)
			}
		}
	}
	type grupo struct {
		start, end int
		tipos      []classTry
	}
	var grupos []grupo
	indice := map[[2]int]int{}
	for _, tr := range m.Tries {
		k := [2]int{tr.start, tr.end}
		if i, ok := indice[k]; ok {
			grupos[i].tipos = append(grupos[i].tipos, tr)
			continue
		}
		indice[k] = len(grupos)
		grupos = append(grupos, grupo{start: tr.start, end: tr.end, tipos: []classTry{tr}})
	}
	lista := putUleb(nil, uint32(len(grupos)))
	items := make([]tryItem, 0, len(grupos))
	for _, g := range grupos {
		inicio, ok := p.pcs[g.start]
		if !ok {
			return nil, nil, &traduceError{nombre: m.Name,
				motivo: "a try that starts at a pc which is not an instruction"}
		}
		fin, ok := p.pcs[g.end]
		if !ok {
			return nil, nil, &traduceError{nombre: m.Name,
				motivo: "a try that ends at a pc which is not an instruction"}
		}
		off := len(lista)
		n := 0
		catchAll := -1
		for _, tr := range g.tipos {
			if tr.catchType == "" {
				catchAll = tr.handler
				continue
			}
			n++
		}
		if catchAll >= 0 {
			lista = putSleb(lista, int32(-n))
		} else {
			lista = putSleb(lista, int32(n))
		}
		for _, tr := range g.tipos {
			if tr.catchType == "" {
				continue
			}
			unidad, ok := p.pcs[tr.handler]
			if !ok {
				return nil, nil, &traduceError{nombre: m.Name,
					motivo: "a handler at a pc which is not an instruction"}
			}
			lista = putUleb(lista, uint32(p.t.typeIdx[tr.catchType]))
			lista = putUleb(lista, uint32(unidad))
		}
		if catchAll >= 0 {
			unidad, ok := p.pcs[catchAll]
			if !ok {
				return nil, nil, &traduceError{nombre: m.Name,
					motivo: "a catch-all handler at a pc which is not an instruction"}
			}
			lista = putUleb(lista, uint32(unidad))
		}
		items = append(items, tryItem{start: uint32(inicio), count: uint16(fin - inicio), handlerOff: uint16(off)})
	}
	// la `exception_table` del `.class` no tiene por qué venir ordenada por `start_pc`, y el DEX
	// exige los try_item en orden ascendente de `start_addr` (y sin solape). Los grupos ya son
	// disjuntos —los solapes se fueron a `armaTriesSolapados`—, así que basta ordenar.
	sort.Slice(items, func(i, j int) bool { return items[i].start < items[j].start })
	return items, lista, nil
}

// armaTriesSolapados normaliza una exception_table con rangos solapados. Corta por todos los
// extremos, y en cada tramo elige las filas que lo cubren en el orden de la tabla hasta la primera
// de tipo `any` (esa ya atrapa todo lo demás). Los tramos contiguos con la misma lista se funden.
func armaTriesSolapados(p *traduce, m classMethod) ([]tryItem, []byte, error) {
	cortes := map[int]bool{}
	for _, tr := range m.Tries {
		cortes[tr.start] = true
		cortes[tr.end] = true
	}
	puntos := make([]int, 0, len(cortes))
	for c := range cortes {
		puntos = append(puntos, c)
	}
	sort.Ints(puntos)
	type tramo struct {
		start, end int
		tipos      []classTry
	}
	tramos := []tramo{}
	for i := 0; i+1 < len(puntos); i++ {
		a, b := puntos[i], puntos[i+1]
		sel := []classTry{}
		for _, tr := range m.Tries {
			if tr.start <= a && b <= tr.end {
				sel = append(sel, tr)
				if tr.catchType == "" {
					break
				}
			}
		}
		if len(sel) == 0 {
			continue
		}
		if n := len(tramos); n > 0 && tramos[n-1].end == a && mismosTries(tramos[n-1].tipos, sel) {
			tramos[n-1].end = b
			continue
		}
		tramos = append(tramos, tramo{start: a, end: b, tipos: sel})
	}
	lista := putUleb(nil, uint32(len(tramos)))
	items := make([]tryItem, 0, len(tramos))
	for _, t := range tramos {
		inicio, ok := p.pcs[t.start]
		if !ok {
			return nil, nil, &traduceError{nombre: m.Name, motivo: "a try that starts at a pc which is not an instruction"}
		}
		fin, ok := p.pcs[t.end]
		if !ok {
			return nil, nil, &traduceError{nombre: m.Name, motivo: "a try that ends at a pc which is not an instruction"}
		}
		off := len(lista)
		n, catchAll := 0, -1
		for _, tr := range t.tipos {
			if tr.catchType == "" {
				catchAll = tr.handler
				continue
			}
			n++
		}
		if catchAll >= 0 {
			lista = putSleb(lista, int32(-n))
		} else {
			lista = putSleb(lista, int32(n))
		}
		for _, tr := range t.tipos {
			if tr.catchType == "" {
				continue
			}
			unidad, ok := p.pcs[tr.handler]
			if !ok {
				return nil, nil, &traduceError{nombre: m.Name, motivo: "a handler at a pc which is not an instruction"}
			}
			lista = putUleb(lista, uint32(p.t.typeIdx[tr.catchType]))
			lista = putUleb(lista, uint32(unidad))
		}
		if catchAll >= 0 {
			unidad, ok := p.pcs[catchAll]
			if !ok {
				return nil, nil, &traduceError{nombre: m.Name, motivo: "a catch-all handler at a pc which is not an instruction"}
			}
			lista = putUleb(lista, uint32(unidad))
		}
		items = append(items, tryItem{start: uint32(inicio), count: uint16(fin - inicio), handlerOff: uint16(off)})
	}
	// por construcción los tramos ya vienen ordenados por `puntos`, pero la garantía del DEX se deja
	// explícita también aquí
	sort.Slice(items, func(i, j int) bool { return items[i].start < items[j].start })
	return items, lista, nil
}

// mismosTries: dos tramos llevan la misma lista de handlers si coinciden tipo y destino en orden.
func mismosTries(a, b []classTry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].catchType != b[i].catchType || a[i].handler != b[i].handler {
			return false
		}
	}
	return true
}
