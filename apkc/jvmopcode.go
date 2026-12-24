package main

// The JVM opcodes this fork knows, and the walker that counts instructions with them.
//
// The table is MEASURED, not recalled. Each entry came from the six classes of the studio
// project: for every instruction javap lists, the width is (next pc - this pc - 1) and the byte at
// that pc is the opcode of that name. The script that derives it is recorded in docs/evidencia.md
// §17, and it printed these sixteen pairs and nothing else. That matters because a width taken
// from memory is a claim nobody checked, and a wrong width does not merely miscount: it walks into
// the middle of the next instruction and reports a method that parses.
//
// Anything outside the measured table is refused by name. That includes tableswitch, lookupswitch and
// wide, whose widths are not fixed and were not needed by the subset: the day a project uses a
// switch, the entry gets added with its own measurement, not with a guess about padding.

// jvmOpcode is one measured instruction: the name javap gives it and how many operand bytes follow.
type jvmOpcode struct {
	name string
	ops  int
}

// jvmMeasured es toda la tabla. Las primeras dieciseis salieron del proyecto del studio (parrafo 17); las
// demas se midieron en el parrafo 50 sobre un fuente con campos, locales y cuentas enteras, y el ancho de
// cada una es la diferencia de desplazamientos que imprime `javap -c` (ningun numero de memoria). Son
// opcodes del JVMS: en DEX la cuenta entera vive en otra parte (0xb0..), y confundirlas fue el primer
// intento de esta tabla.
var jvmMeasured = map[byte]jvmOpcode{
	0x01: {"aconst_null", 0},
	0x02: {"iconst_m1", 0},
	0x03: {"iconst_0", 0},
	0x04: {"iconst_1", 0},
	0x05: {"iconst_2", 0},
	0x06: {"iconst_3", 0},
	0x07: {"iconst_4", 0},
	0x08: {"iconst_5", 0},
	0x10: {"bipush", 1},
	0x11: {"sipush", 2},
	0x12: {"ldc", 1},
	0x13: {"ldc_w", 2},
	0x15: {"iload", 1},
	0x16: {"lload", 1},
	0x19: {"aload", 1},
	0x1a: {"iload_0", 0},
	0x1b: {"iload_1", 0},
	0x1c: {"iload_2", 0},
	0x1d: {"iload_3", 0},
	0x2a: {"aload_0", 0},
	0x2b: {"aload_1", 0},
	0x2c: {"aload_2", 0},
	0x2d: {"aload_3", 0},
	0x36: {"istore", 1},
	0x37: {"lstore", 1},
	0x3a: {"astore", 1},
	0x3b: {"istore_0", 0},
	0x3c: {"istore_1", 0},
	0x3d: {"istore_2", 0},
	0x3e: {"istore_3", 0},
	0x4b: {"astore_0", 0},
	0x4c: {"astore_1", 0},
	0x4d: {"astore_2", 0},
	0x4e: {"astore_3", 0},
	0x57: {"pop", 0},
	0x58: {"pop2", 0},
	0x59: {"dup", 0},
	0x5a: {"dup_x1", 0},
	0x5b: {"dup_x2", 0},
	0x5c: {"dup2", 0},
	0x5d: {"dup2_x1", 0},
	0x5e: {"dup2_x2", 0},
	0x5f: {"swap", 0},
	0x60: {"iadd", 0},
	0x64: {"isub", 0},
	0x68: {"imul", 0},
	0x6c: {"idiv", 0},
	0x70: {"irem", 0},
	// desplazamientos y operadores de bits, medidos en el párrafo 157 (`Asig` y su dex de d8)
	0x78: {"ishl", 0},
	0x7a: {"ishr", 0},
	0x7c: {"iushr", 0},
	0x7e: {"iand", 0},
	0x80: {"ior", 0},
	0x82: {"ixor", 0},
	// los seis de `long` que cerraban la deuda del emisor: `javac 17 --release 8` sobre la sonda
	// `OpLargos` escribe `land` 0x7f, `lor` 0x81 y `lxor` 0x83 tras dos `lload`, y `lshl` 0x79,
	// `lshr` 0x7b y `lushr` 0x7d tras `lload; iload` (el desplazamiento sigue siendo `int`). `javap -c`
	// pone el `lreturn` en el pc siguiente al opcode en los seis casos, o sea un byte y ningún
	// operando; los bytes del `.class` lo confirman (`1e 20 7f ad`, `1e 1c 79 ad`, ...).
	0x79: {"lshl", 0},
	0x7b: {"lshr", 0},
	0x7d: {"lushr", 0},
	0x7f: {"land", 0},
	0x81: {"lor", 0},
	0x83: {"lxor", 0},
	// las negaciones unarias, medidas con `javac` y `javap` sobre una sonda con las cuatro: `javap -c` las pone
	// en el pc 1 de `ni`, `nl`, `nf` y `nd`, y el byte del `.class` es 0x74 `ineg`, 0x75 `lneg`,
	// 0x76 `fneg` y 0x77 `dneg`, un byte y ningun operando. El 0x76 que destapo el
	// `android-support-v4.jar` es este `fneg` del JVMS; el `invoke-direct/range` de DEX lleva el
	// mismo numero en OTRA tabla y no se camina aqui.
	0x74: {"ineg", 0},
	0x75: {"lneg", 0},
	0x76: {"fneg", 0},
	0x77: {"dneg", 0},
	// `iinc` (parrafo 67): index de local y constante de un byte con signo, medido en `Inc`
	// (`iinc 1, 1` y `iinc 1, -1`)
	0x84: {"iinc", 2},
	// `long` (parrafo 74): los numeros del JVMS, confirmados al caminar el `Code` que escribio javac
	// sobre la sonda `L` —`lload_0; lload_2; ldc2_w #7; lmul; ladd; lreturn`— y al ejecutarlo
	0x09: {"lconst_0", 0},
	0x0a: {"lconst_1", 0},
	0x14: {"ldc2_w", 2},
	0x1e: {"lload_0", 0},
	0x1f: {"lload_1", 0},
	0x20: {"lload_2", 0},
	0x21: {"lload_3", 0},
	0x3f: {"lstore_0", 0},
	0x40: {"lstore_1", 0},
	0x41: {"lstore_2", 0},
	0x42: {"lstore_3", 0},
	0x61: {"ladd", 0},
	0x65: {"lsub", 0},
	0x69: {"lmul", 0},
	0x6d: {"ldiv", 0},
	0x71: {"lrem", 0},
	0x85: {"i2l", 0},
	0x88: {"l2i", 0},
	0xad: {"lreturn", 0},
	// el `float` y el `double` (parrafo 77), leidos de `javap -c` sobre la sonda `FyD`: las constates
	// cortas, las cargas y guardas breves/indexadas, las cuentas, las conversiones y los retornos
	0x0b: {"fconst_0", 0},
	0x0c: {"fconst_1", 0},
	0x0d: {"fconst_2", 0},
	0x0e: {"dconst_0", 0},
	0x0f: {"dconst_1", 0},
	0x17: {"fload", 1},
	0x18: {"dload", 1},
	0x22: {"fload_0", 0},
	0x23: {"fload_1", 0},
	0x24: {"fload_2", 0},
	0x25: {"fload_3", 0},
	0x26: {"dload_0", 0},
	0x27: {"dload_1", 0},
	0x28: {"dload_2", 0},
	0x29: {"dload_3", 0},
	0x38: {"fstore", 1},
	0x39: {"dstore", 1},
	0x43: {"fstore_0", 0},
	0x44: {"fstore_1", 0},
	0x45: {"fstore_2", 0},
	0x46: {"fstore_3", 0},
	0x47: {"dstore_0", 0},
	0x48: {"dstore_1", 0},
	0x49: {"dstore_2", 0},
	0x4a: {"dstore_3", 0},
	0x62: {"fadd", 0},
	0x63: {"dadd", 0},
	0x66: {"fsub", 0},
	0x67: {"dsub", 0},
	0x6a: {"fmul", 0},
	0x6b: {"dmul", 0},
	0x6e: {"fdiv", 0},
	0x6f: {"ddiv", 0},
	0x72: {"frem", 0},
	0x73: {"drem", 0},
	0x86: {"i2f", 0},
	0x87: {"i2d", 0},
	0x89: {"l2f", 0},
	0x8a: {"l2d", 0},
	0x8b: {"f2i", 0},
	0x8c: {"f2l", 0},
	0x8d: {"f2d", 0},
	0x8e: {"d2i", 0},
	0x8f: {"d2l", 0},
	0x90: {"d2f", 0},
	// comparaciones anchas (parrafo 81): `lcmp` y las cuatro de NaN, un byte y sin operandos. El
	// resultado en la pila es un entero, y la branquia que lo consume ya estaba medida (parrafo 52)
	0x94: {"lcmp", 0},
	0x95: {"fcmpl", 0},
	0x96: {"fcmpg", 0},
	0x97: {"dcmpl", 0},
	0x98: {"dcmpg", 0},
	0xae: {"freturn", 0},
	0xaf: {"dreturn", 0},
	// arreglos (parrafo 66): el ancho sale de `javap -c` de la sonda `Arreglos`, donde
	// `newarray int` va de 1 a 3, `anewarray #7` de 1 a 4 y `arraylength` de 1 a 2. Las formas de
	// `long`, `float` y `double` son las del JVMS y se midieron en el parrafo 84 sobre `Arr`
	0x2e: {"iaload", 0},
	0x34: {"caload", 0},
	0x2f: {"laload", 0},
	0x30: {"faload", 0},
	0x31: {"daload", 0},
	0x32: {"aaload", 0},
	// los arreglos estrechos que faltaban, medidos con `javac` y `javap` sobre `Arre`: `baload`
	// 0x33, `saload` 0x35, `bastore` 0x54 y `sastore` 0x56, todos de un byte y sin operandos. El
	// `baload`/`bastore` los comparte el `byte[]` y el `boolean[]`; el `caload`/`castore` ya estaban.
	0x33: {"baload", 0},
	0x35: {"saload", 0},
	0x54: {"bastore", 0},
	0x56: {"sastore", 0},
	0x4f: {"iastore", 0},
	0x55: {"castore", 0},
	0x50: {"lastore", 0},
	0x51: {"fastore", 0},
	0x52: {"dastore", 0},
	0x53: {"aastore", 0},
	// el `char` en el `.class` (parrafo 87, sonda `Letras`): `caload` 0x34 y `castore` 0x55 son los
	// opcodes propios del JVMS, y estrechar a `char` es `i2c` **0x92**. El 0x91 es `i2b` y el 0x93
	// `i2s`, medidos con la sonda javac 17 de `Estrecha`. Una palabra dentro, una fuera. No hay `c2i`:
	// ensanchar un `char` a `int` no escribe nada.
	0x91: {"i2b", 0},
	0x92: {"i2c", 0},
	0x93: {"i2s", 0},
	0xbc: {"newarray", 1},
	0xbd: {"anewarray", 2},
	0xbe: {"arraylength", 0},
	0xac: {"ireturn", 0},
	0xb0: {"areturn", 0}, // visto en la sonda del parrafo 53: `2: areturn` con el siguiente
	// desplazamiento en 3, o sea un byte y ningun operando. El traductor ya lo escribia desde el
	// parrafo 50, pero la tabla del caminante no lo tenia y el dexer se paraba en el 0xb0.
	0xbf: {"athrow", 0}, // medido en el parrafo 71: `13: athrow` con el siguiente desplazamiento en 14
	0xb1: {"return", 0},
	0xb2: {"getstatic", 2},
	0xb3: {"putstatic", 2},
	0xb4: {"getfield", 2},
	0xb5: {"putfield", 2},
	0xb6: {"invokevirtual", 2},
	0xb7: {"invokespecial", 2},
	0xb8: {"invokestatic", 2},
	0xb9: {"invokeinterface", 4}, // index u16, then count u8 and a reserved u8
	0xba: {"invokedynamic", 4},   // index u16, then two reserved bytes (medido en el §109)
	0xbb: {"new", 2},
	0xc0: {"checkcast", 2},
	0xc1: {"instanceof", 2}, // medido en `Ins.esCadena` (parrafo 79): indice de dos bytes con la clase
	// los monitores, medidos con `javac` y `javap` sobre `Moni`: `monitorenter` 0xc2 y `monitorexit`
	// 0xc3, un byte cada uno y ningun operando (el `synchronized` de la sonda deja uno de cada)
	0xc2: {"monitorenter", 0},
	0xc3: {"monitorexit", 0},
	// las branquias, con el ancho de dos bytes que mide `javap -c` en el parrafo 52: el numero que
	// imprime detras del mnemonic es el desplazamiento, y el siguiente desplazamiento de la lista
	// esta tres bytes mas adelante que el de la branquia
	0x99: {"ifeq", 2},
	0x9a: {"ifne", 2},
	0x9b: {"iflt", 2},
	0x9c: {"ifge", 2},
	0x9d: {"ifgt", 2},
	0x9e: {"ifle", 2},
	0x9f: {"if_icmpeq", 2},
	0xa0: {"if_icmpne", 2},
	0xa1: {"if_icmplt", 2},
	0xa2: {"if_icmpge", 2},
	0xa3: {"if_icmpgt", 2},
	0xa4: {"if_icmple", 2},
	0xa5: {"if_acmpeq", 2},
	0xa6: {"if_acmpne", 2},
	0xa7: {"goto", 2},
	0xc8: {"goto_w", 4}, // §169: desplazamiento de 32 bits para métodos de más de 32 KB
	0xc6: {"ifnull", 2},
	0xc7: {"ifnonnull", 2},
}

// jvmInstr is one instruction of a Code array: where it starts, what it is, its operand bytes.
type jvmInstr struct {
	pc   int
	op   byte
	name string
	ops  []byte
	// relleno: los bytes de alineación que van entre el opcode y los operandos en `tableswitch` y
	// `lookupswitch`, contados desde el principio del Code (medido en el parrafo 64: la tabla de la
	// sonda está en el pc 1 y sus operandos empiezan en el 4, o sea tres bytes de relleno).
	relleno int
	// ancho marca la forma `wide` (0xc4): el opcode que queda en `op` es el modificado y el índice
	// de local ocupa dos bytes donde la forma corta pone uno.
	ancho bool
}

var jvmSwitch = map[byte]string{0xaa: "tableswitch", 0xab: "lookupswitch"}

// jvmWide: los opcodes que `wide` modifica (JVMS 6.5) y cuántos bytes llevan sus operandos detrás
// del propio opcode. `iinc` es el único con cuatro (índice de dos y constante de dos); las cargas,
// los almacenes y `ret` llevan solo el índice, de dos bytes. El resto no aparece en `wide`.
var jvmWide = map[byte]struct {
	name string
	ops  int
}{
	0x15: {"iload", 2}, 0x16: {"lload", 2}, 0x17: {"fload", 2}, 0x18: {"dload", 2},
	0x19: {"aload", 2}, 0x36: {"istore", 2}, 0x37: {"lstore", 2}, 0x38: {"fstore", 2},
	0x39: {"dstore", 2}, 0x3a: {"astore", 2}, 0x84: {"iinc", 4}, 0xa9: {"ret", 2},
}

// anchoDeSwitch: cuántos bytes de operandos tiene un switch empezando en `base` (ya sin el relleno).
func anchoDeSwitch(op byte, code []byte, base int) (int, error) {
	if op == 0xaa {
		if base+12 > len(code) {
			return 0, &jvmWalkError{pc: base, op: op, what: "the switch header runs past the end of the code"}
		}
		alto := int(int32(uint32(code[base+8])<<24 | uint32(code[base+9])<<16 |
			uint32(code[base+10])<<8 | uint32(code[base+11])))
		bajo := int(int32(uint32(code[base+4])<<24 | uint32(code[base+5])<<16 |
			uint32(code[base+6])<<8 | uint32(code[base+7])))
		if alto < bajo-1 || alto-bajo > 1<<16 {
			return 0, &jvmWalkError{pc: base, op: op, what: "a tableswitch with a key range that makes no sense"}
		}
		return 12 + 4*(alto-bajo+1), nil
	}
	if base+8 > len(code) {
		return 0, &jvmWalkError{pc: base, op: op, what: "the switch header runs past the end of the code"}
	}
	n := int(int32(uint32(code[base+4])<<24 | uint32(code[base+5])<<16 |
		uint32(code[base+6])<<8 | uint32(code[base+7])))
	if n < 0 || n > 1<<16 {
		return 0, &jvmWalkError{pc: base, op: op, what: "a lookupswitch with a pair count that makes no sense"}
	}
	return 8 + 8*n, nil
}

// destinoDe: el pc al que salta una branquia JVM. El desplazamiento va en bytes desde el principio
// de la instruccion —desde su opcode, no desde sus operandos, que es como lo escribio el emisor y
// como lo lee javap: `2: if_icmpne 7` lleva por operandos `00 05`—, y son un entero con signo.
func destinoDe(in jvmInstr) int {
	if in.op == 0xc8 {
		return in.pc + int(int32(uint32(in.ops[0])<<24|uint32(in.ops[1])<<16|
			uint32(in.ops[2])<<8|uint32(in.ops[3])))
	}
	return in.pc + int(int16(uint16(in.ops[0])<<8|uint16(in.ops[1])))
}

// walkJvmCode reads a Code array as far as the measured table allows and stops at the first byte
// it does not know, naming it. An incomplete walk is an error, never a count: a method that
// half-parsed is exactly the kind of almost-right that reaches a device.
func walkJvmCode(code []byte) ([]jvmInstr, error) {
	out := []jvmInstr{}
	for i := 0; i < len(code); {
		op := code[i]
		if nombre, esSwitch := jvmSwitch[op]; esSwitch {
			relleno := (4 - (i+1)%4) % 4
			base := i + 1 + relleno
			ancho, err := anchoDeSwitch(op, code, base)
			if err != nil {
				return nil, err
			}
			if base+ancho > len(code) {
				return nil, &jvmWalkError{pc: i, op: op, what: "the switch runs past the end of the code"}
			}
			out = append(out, jvmInstr{pc: i, op: op, name: nombre, ops: code[base : base+ancho], relleno: relleno})
			i = base + ancho
			continue
		}
		if op == 0xc4 {
			// `wide` (JVMS 6.5): el opcode siguiente va con el índice de local en dos bytes y, en
			// `iinc`, la constante también en dos. Medido con javac 21 sobre `iinc 1, 1000`, que sale
			// como `iinc_w 1, 1000` en `javap -c` y como `c4 84 00 01 03 e8` en el `Code`.
			if i+1 >= len(code) {
				return nil, &jvmWalkError{pc: i, op: op, what: "el wide se corta antes del opcode"}
			}
			mod := code[i+1]
			k, ok := jvmWide[mod]
			if !ok {
				return nil, &jvmWalkError{pc: i, op: op,
					what: "wide de un opcode que no modifica el JVMS medido"}
			}
			instr := jvmInstr{pc: i, op: mod, name: k.name + "_w", ancho: true}
			i += 2
			if i+k.ops > len(code) {
				return nil, &jvmWalkError{pc: i, op: op, what: "los operandos del wide se salen del code"}
			}
			instr.ops = code[i : i+k.ops]
			i += k.ops
			out = append(out, instr)
			continue
		}
		k, ok := jvmMeasured[op]
		if !ok {
			return nil, &jvmWalkError{pc: i, op: op,
				what: "opcode outside the table this fork measured"}
		}
		instr := jvmInstr{pc: i, op: op, name: k.name}
		i++
		if i+k.ops > len(code) {
			return nil, &jvmWalkError{pc: i, op: op, what: "its operand runs past the end of the code"}
		}
		instr.ops = code[i : i+k.ops]
		i += k.ops
		out = append(out, instr)
	}
	return out, nil
}

// countJvmInstructions answers what javap lists, so the two can be compared method by method.
func countJvmInstructions(code []byte) (int, error) {
	list, err := walkJvmCode(code)
	if err != nil {
		return 0, err
	}
	return len(list), nil
}

type jvmWalkError struct {
	pc   int
	op   byte
	what string
}

func (e *jvmWalkError) Error() string {
	return "at pc " + itoa(e.pc) + ", byte " + hexByte(e.op) + ": " + e.what
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	signo := ""
	m := int64(n)
	if m < 0 {
		signo = "-"
		m = -m
	}
	digits := []byte{}
	for m > 0 {
		digits = append([]byte{byte('0' + int(m%10))}, digits...)
		m /= 10
	}
	return signo + string(digits)
}

func hexByte(b byte) string {
	const dig = "0123456789abcdef"
	return "0x" + string([]byte{dig[b>>4], dig[b&0x0f]})
}
