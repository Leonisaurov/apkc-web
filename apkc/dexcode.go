package main

// Reading what lives inside a dex: the class_data_item of each class and the code_item of
// each method.
//
// The index tables say *what* exists; these say what belongs to whom, and what the machine
// runs. They are the other half of the comparison the writer needs: when our classes.dex and
// d8's differ, the difference is either in a table (dextabla.go, checked already) or in a
// code_item's words, and only the second kind can hide a translation error that installs.
//
// The encodings here are the delta-coded ones of the format: an encoded_field and an
// encoded_method name their item by the difference from the previous one, and a code_item is
// 16 bytes of header followed by insns_size 16-bit words, with the handler table behind the
// code and padded back to four bytes.

import (
	"encoding/binary"
	"fmt"
)

// Los tipos de un encoded_value, con los valores del formato: VALUE_NULL es 0x1e, no 0x02 (que es
// VALUE_SHORT). Importa tenerlos bien porque el ancho del resto del valor depende del tipo.
const (
	valueByte       = 0x00
	valueShort      = 0x02
	valueChar       = 0x03
	valueInt        = 0x04
	valueLong       = 0x06
	valueFloat      = 0x10
	valueDouble     = 0x11
	valueMethodType = 0x15
	valueMethodHand = 0x16
	valueString     = 0x17
	valueType       = 0x18
	valueField      = 0x19
	valueMethod     = 0x1a
	valueEnum       = 0x1b
	valueArray      = 0x1c
	valueAnnotation = 0x1d
	valueNull       = 0x1e
	valueBool       = 0x1f
)

// anchoVariable marca los encoded_value que no tienen una anchura fija: VALUE_ARRAY y
// VALUE_ANNOTATION llevan su propia longitud por dentro y hay que recorrerlos (§355).
const anchoVariable = -2

// anchoValor: cuantos bytes llevan detras del byte de tipo. Los tipos cortos codifican su tamaño
// en los bits 5..7 como "size - 1"; VALUE_NULL y VALUE_BOOLEAN no llevan ninguno. Los índices de
// tabla (string, tipo, campo, método…) van en esos mismos bytes little-endian, que es como los
// escribe este fork (dexanota.go:243) y como los trae el dex de F-Droid medido en §354. Las dos
// estructuras variables devuelven anchoVariable; el resto de tipos desconocidos sigue siendo -1.
func anchoValor(vf byte) int {
	size := int(vf>>5&7) + 1
	switch vf & 0x1f {
	case valueByte:
		return 1
	case valueShort, valueChar, valueInt, valueLong, valueFloat, valueDouble,
		valueMethodType, valueMethodHand, valueString, valueType, valueField,
		valueMethod, valueEnum:
		return size
	case valueNull, valueBool:
		return 0
	case valueArray, valueAnnotation:
		return anchoVariable
	}
	return -1
}

// codeItem is a code_item: sixteen header bytes and the code words behind them. Every field here
// has a name because it was MEASURED on d8's file against `javap -v` on the same classes
// (docs/evidencia.md §20), not because a header file says so:
//
//	+0  u2  registers_size  never below ins_size nor below outs_size, and above javap's locals
//	                          exactly when the method needs temps
//	+2  u2  ins_size        equals javap's args_size in all nine methods of the fixture
//	+4  u2  outs_size       the widest call site; never above javap's max_stack, which has to
//	                          hold the same arguments on the operand stack
//	+6  u2  tries_size      zero in the nine, none of which carries an exception table
//	+8  u32 debug_info_off  always inside the debug_info_item area the map_list reports (1160..1192)
//	+12 u32 insns_size      16 + 2·this is the item, and it reaches the next one up to padding
//
// The twelve-byte reading that some text gives (size at +8, code at +12) contradicts the file: it
// would call the debug offsets a code length and start the instructions two words too early, where
// the constructors plainly do not begin with 0x70.
type codeItem struct {
	registersSize uint32 // +0
	insSize       uint32 // +2, el args_size de javap
	outsSize      uint32 // +4
	triesSize     uint32 // +6, cero sin tabla de excepciones
	debugInfoOff  uint32 // +8, cae dentro del area debug_info_item del mapa
	insnsSize     uint32 // +12
	insns         []uint16
	// la tabla de excepciones (parrafo 71): los try_item van detras de las insns, con un relleno de
	// una unidad si el cuerpo tiene un numero impar de palabras, y la lista de handlers detras
	tries    []tryItem
	handlers []byte
}

// tryItem: 8 bytes, con las direcciones en unidades de codigo y el handler como desplazamiento en
// bytes desde el principio de la lista de handlers.
type tryItem struct {
	start      uint32
	count      uint16
	handlerOff uint16
}

// tamanoEnBytes: la cabecera mas sus palabras, mas la tabla de excepciones cuando la hay.
func (c codeItem) tamanoEnBytes() int {
	n := 16 + 2*int(c.insnsSize)
	if c.triesSize > 0 {
		if c.insnsSize%2 != 0 {
			n += 2
		}
		n += 8*int(c.triesSize) + len(c.handlers)
	}
	return n
}

// readCodeItem reads the item at off, words at +16 and the size as the u32 it is (+12, whose high
// half is zero in every method measured).
func (d *dexFile) readCodeItem(off uint32) (codeItem, error) {
	if off == 0 {
		return codeItem{}, nil
	}
	if int(off)+16 > len(d.raw) {
		return codeItem{}, fmt.Errorf("the code_item at %d does not fit a %d byte file", off, len(d.raw))
	}
	var c codeItem
	c.registersSize = uint32(binary.LittleEndian.Uint16(d.raw[off:]))
	c.insSize = uint32(binary.LittleEndian.Uint16(d.raw[off+2:]))
	c.outsSize = uint32(binary.LittleEndian.Uint16(d.raw[off+4:]))
	c.triesSize = uint32(binary.LittleEndian.Uint16(d.raw[off+6:]))
	c.debugInfoOff = dexLittleEndian.Uint32(d.raw[off+8:])
	c.insnsSize = dexLittleEndian.Uint32(d.raw[off+12:])
	if uint64(off)+16+uint64(c.insnsSize)*2 > uint64(len(d.raw)) {
		return c, fmt.Errorf("the code_item at %d claims %d words, past the end of the file", off, c.insnsSize)
	}
	c.insns = make([]uint16, c.insnsSize)
	for i := uint32(0); i < c.insnsSize; i++ {
		c.insns[i] = binary.LittleEndian.Uint16(d.raw[off+16+i*2:])
	}
	if err := d.readTries(&c, off); err != nil {
		return c, err
	}
	return c, nil
}

// readTries lee la tabla de excepciones que va detrás de las insns: los try_item y la lista de
// encoded_catch_handler. Los bytes de la lista se guardan tal cual porque el `handler_off` de cada
// try_item es un desplazamiento en bytes desde su principio, y la lista abre con su propio recuento.
func (d *dexFile) readTries(c *codeItem, off uint32) error {
	if c.triesSize == 0 {
		return nil
	}
	at := int(off) + 16 + 2*int(c.insnsSize)
	if c.insnsSize%2 != 0 {
		at += 2 // relleno de una unidad entre las insns y la tabla
	}
	fin := at + 8*int(c.triesSize)
	if fin > len(d.raw) {
		return fmt.Errorf("the code_item at %d claims %d try items, past the end of the file", off, c.triesSize)
	}
	c.tries = make([]tryItem, 0, c.triesSize)
	for i := 0; i < int(c.triesSize); i++ {
		b := d.raw[at+i*8:]
		c.tries = append(c.tries, tryItem{
			start:      binary.LittleEndian.Uint32(b),
			count:      binary.LittleEndian.Uint16(b[4:]),
			handlerOff: binary.LittleEndian.Uint16(b[6:]),
		})
	}
	cuantos, pos, err := d.uleb(uint32(fin))
	if err != nil {
		return fmt.Errorf("the handler list at %d: %w", fin, err)
	}
	for i := uint32(0); i < cuantos; i++ {
		if pos, err = d.saltaCatchHandler(pos); err != nil {
			return fmt.Errorf("handler #%d at %d: %w", i, pos, err)
		}
	}
	c.handlers = append([]byte(nil), d.raw[fin:pos]...)
	for _, tr := range c.tries {
		if uint64(tr.start)+uint64(tr.count) > uint64(c.insnsSize) {
			return fmt.Errorf("the try item at %d covers [%d,%d) and the code has %d words",
				off, tr.start, tr.start+uint32(tr.count), c.insnsSize)
		}
		if int(tr.handlerOff) >= len(c.handlers) {
			return fmt.Errorf("the try item at %d points to the handler at %d, past the %d byte list",
				off, tr.handlerOff, len(c.handlers))
		}
	}
	return nil
}

// saltaCatchHandler recorre un encoded_catch_handler y devuelve la posición siguiente: su tamaño en
// sleb (negativo cuando lleva catch-all), los pares (tipo, dirección) y la dirección del catch-all,
// que va al final y existe cuando el tamaño es negativo o cero.
func (d *dexFile) saltaCatchHandler(at uint32) (uint32, error) {
	n, pos, err := d.sleb(at)
	if err != nil {
		return 0, err
	}
	pares := n
	if pares < 0 {
		pares = -pares
	}
	for i := int32(0); i < pares; i++ {
		if _, pos, err = d.uleb(pos); err != nil {
			return 0, err
		}
		if _, pos, err = d.uleb(pos); err != nil {
			return 0, err
		}
	}
	if n <= 0 {
		if _, pos, err = d.uleb(pos); err != nil {
			return 0, err
		}
	}
	return pos, nil
}

// classData is what a class declares about itself: which fields and methods belong to it, named by
// the delta encodings of the format.
type classData struct {
	staticFields   []encodedField
	instanceFields []encodedField
	directs        []encodedMethod
	virtuals       []encodedMethod
}

type encodedField struct {
	fieldIdx    uint32
	accessFlags uint32
	// la constante de un campo estatico no vive aqui: viaja en el encoded_array_item que anuncia
	// class_defs.static_values_off (medido en §22). El par (valueType, value) lo llena
	// valoresEstaticos, no el recorrido del class_data.
	valueType  byte
	value      uint64
	valueWidth byte
}

type encodedMethod struct {
	methodIdx   uint32
	accessFlags uint32
	codeOff     uint32
}

// readClassData reads the class_data_item at off. The delta coding is why this keeps a running
// previous index: reading one item without the ones before it is not possible.
func (d *dexFile) readClassData(off uint32) (classData, error) {
	var cd classData
	if off == 0 {
		return cd, nil
	}
	at := off
	n, at, err := d.uleb(at)
	if err != nil {
		return cd, fmt.Errorf("static field count: %w", err)
	}
	statics := n
	if n, at, err = d.uleb(at); err != nil {
		return cd, fmt.Errorf("instance field count: %w", err)
	}
	instances := n
	if n, at, err = d.uleb(at); err != nil {
		return cd, fmt.Errorf("direct method count: %w", err)
	}
	directs := n
	if n, at, err = d.uleb(at); err != nil {
		return cd, fmt.Errorf("virtual method count: %w", err)
	}
	virtuals := n

	prev := uint32(0)
	for i := uint32(0); i < statics; i++ {
		f, next, err := d.readEncodedField(at, prev)
		if err != nil {
			return cd, fmt.Errorf("static field #%d: %w", i, err)
		}
		prev = f.fieldIdx
		at = next
		cd.staticFields = append(cd.staticFields, f)
	}
	prev = 0
	for i := uint32(0); i < instances; i++ {
		f, next, err := d.readEncodedField(at, prev)
		if err != nil {
			return cd, fmt.Errorf("instance field #%d: %w", i, err)
		}
		prev = f.fieldIdx
		at = next
		cd.instanceFields = append(cd.instanceFields, f)
	}
	prev = 0
	for i := uint32(0); i < directs; i++ {
		m, next, err := d.readEncodedMethod(at, prev)
		if err != nil {
			return cd, fmt.Errorf("direct method #%d: %w", i, err)
		}
		prev = m.methodIdx
		at = next
		cd.directs = append(cd.directs, m)
	}
	prev = 0
	for i := uint32(0); i < virtuals; i++ {
		m, next, err := d.readEncodedMethod(at, prev)
		if err != nil {
			return cd, fmt.Errorf("virtual method #%d: %w", i, err)
		}
		prev = m.methodIdx
		at = next
		cd.virtuals = append(cd.virtuals, m)
	}
	return cd, nil
}

func (d *dexFile) readEncodedField(at, prev uint32) (encodedField, uint32, error) {
	var f encodedField
	diff, next, err := d.uleb(at)
	if err != nil {
		return f, at, err
	}
	at = next
	if f.accessFlags, at, err = d.uleb(at); err != nil {
		return f, at, err
	}
	f.fieldIdx = prev + diff
	// El encoded_field NO lleva el valor en este dex. Medido sobre el fichero de d8 (§22): el campo
	// estatico de R$id son los dos bytes `01 19` (diff y access_flags) y la constante esta en el
	// encoded_array_item que anuncia class_defs.static_values_off. La lectura que plegaba el byte
	// del valor en los bits 16 de access_flags era un artefacto de como escribiamos nosotros, y
	// hacia crecer access_flags cinco ordenes de magnitud.
	return f, at, nil
}

func (d *dexFile) readEncodedMethod(at, prev uint32) (encodedMethod, uint32, error) {
	var m encodedMethod
	diff, next, err := d.uleb(at)
	if err != nil {
		return m, at, err
	}
	at = next
	if m.accessFlags, at, err = d.uleb(at); err != nil {
		return m, at, err
	}
	m.methodIdx = prev + diff
	if m.codeOff, at, err = d.uleb(at); err != nil {
		return m, at, err
	}
	return m, at, nil
}

// methodsDeCadaClase ata cada class_data_item con la clase que lo declara, que es lo que un
// diff necesita: "a MainActivity le falta un virtual" no se puede decir sin esa relacion.
func (d *dexFile) methodsDeCadaClase() (map[string]classData, error) {
	out := map[string]classData{}
	for _, c := range d.classes {
		cd, err := d.readClassData(c.dataOff)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.name, err)
		}
		if c.staticValuesOff != 0 {
			valores, err := d.valoresEstaticos(c.staticValuesOff)
			if err != nil {
				return nil, fmt.Errorf("%s: static values: %w", c.name, err)
			}
			valores, err = completaValoresEstaticos(valores, len(cd.staticFields))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", c.name, err)
			}
			for i := range cd.staticFields {
				cd.staticFields[i].valueType = valores[i].valueType
				cd.staticFields[i].value = valores[i].value
				cd.staticFields[i].valueWidth = valores[i].valueWidth
			}
		}
		out[c.name] = cd
	}
	return out, nil
}

// completaValoresEstaticos alinea el encoded_array_item con la lista de campos estaticos. R8
// recorta la cola de valores cuando todos son null (§354: SpacerKt declara 8 campos y trae 4
// valores); esa cola equivale a VALUE_NULL, así que se rellena en vez de rechazar el dex. Si sobran
// valores, el fichero sí está roto y se dice.
func completaValoresEstaticos(valores []encodedField, campos int) ([]encodedField, error) {
	if len(valores) > campos {
		return nil, fmt.Errorf("%d static values for %d static fields", len(valores), campos)
	}
	out := make([]encodedField, campos)
	copy(out, valores)
	for i := len(valores); i < campos; i++ {
		out[i].valueType = valueNull
	}
	return out, nil
}

// valoresEstaticos lee un encoded_array_item. El tamaño está medido como uleb128, no como u32:
// las tres áreas de R empiezan en 2465, 2471 y 2477, seis bytes cada una, y un `uint size` de
// cuatro más el VALUE_INT de cuatro ocuparían nueve. Con el u32 el primer item diría que tiene
// 25601 valores, que es la señal de que la lectura es otra (§22).
func (d *dexFile) valoresEstaticos(off uint32) ([]encodedField, error) {
	n, at, err := d.uleb(off)
	if err != nil {
		return nil, fmt.Errorf("array size: %w", err)
	}
	out := []encodedField{}
	for i := uint32(0); i < n; i++ {
		f, next, err := d.leeValorEstatico(at)
		if err != nil {
			return nil, fmt.Errorf("value #%d: %w", i, err)
		}
		out = append(out, f)
		at = next
	}
	return out, nil
}

// leeValorEstatico lee un encoded_value y devuelve el campo junto con la posición siguiente.
// Los arrays y las anotaciones se recorren de forma recursiva: el intérprete no necesita su
// contenido, pero sí saber dónde acaban para no perder el siguiente valor del array (§355).
func (d *dexFile) leeValorEstatico(at uint32) (encodedField, uint32, error) {
	var f encodedField
	if int(at) >= len(d.raw) {
		return f, at, fmt.Errorf("runs past the end of the file")
	}
	vf := d.raw[at]
	at++
	f.valueType = vf & 0x1f
	ancho := anchoValor(vf)
	switch ancho {
	case anchoVariable:
		switch f.valueType {
		case valueArray:
			n, next, err := d.uleb(at)
			if err != nil {
				return f, at, fmt.Errorf("array size: %w", err)
			}
			at = next
			for i := uint32(0); i < n; i++ {
				_, next, err = d.leeValorEstatico(at)
				if err != nil {
					return f, at, fmt.Errorf("array value #%d: %w", i, err)
				}
				at = next
			}
		case valueAnnotation:
			_, next, err := d.uleb(at) // type_idx
			if err != nil {
				return f, at, fmt.Errorf("annotation type: %w", err)
			}
			at = next
			n, next, err := d.uleb(at)
			if err != nil {
				return f, at, fmt.Errorf("annotation size: %w", err)
			}
			at = next
			for i := uint32(0); i < n; i++ {
				_, next, err = d.uleb(at) // name_idx
				if err != nil {
					return f, at, fmt.Errorf("annotation name #%d: %w", i, err)
				}
				at = next
				_, at, err = d.leeValorEstatico(at)
				if err != nil {
					return f, at, fmt.Errorf("annotation value #%d: %w", i, err)
				}
			}
		}
	default:
		if ancho < 0 {
			return f, at, fmt.Errorf("type %#x is not read by this fork yet", f.valueType)
		}
		if f.valueType == valueBool {
			// VALUE_BOOLEAN lleva su único bit en value_arg; no hay bytes de payload.
			// Los valores 2..7 son inválidos según encoded_value.
			arg := vf >> 5
			if arg > 1 {
				return f, at, fmt.Errorf("VALUE_BOOLEAN has invalid value_arg %d", arg)
			}
			f.value = uint64(arg)
		}
		if int(at)+ancho > len(d.raw) {
			return f, at, fmt.Errorf("claims %d bytes past the end of the file", ancho)
		}
		for k := 0; k < ancho; k++ {
			f.value |= uint64(d.raw[at]) << (8 * k) // little endian, truncado como el formato
			at++
		}
		f.valueWidth = byte(ancho)
	}
	return f, at, nil
}

// desmontaPalabras convierte las palabras de un code_item en instrucciones legibles. Nace de la
// misma medicion que el traductor (docs/evidencia.md §21, §50 y §52): solo conoce los formatos que
// d8 escribio sobre las sondas, y un opcode fuera de esa lista es un error con nombre,
// no un misterio. Es lo que permite decir "nuestras palabras y las de d8 son las mismas
// instrucciones sobre los mismos ids" sin comparar registros, que es donde un asignador distinto
// separa (documentado en el plan 2G.4).
func desmontaPalabras(palabras []uint16) ([]string, error) {
	out := []string{}
	for i := 0; i < len(palabras); {
		u := palabras[i]
		op := byte(u)
		alta := uint8(u >> 8)
		nombre, formato, ok := formatoDalvik(op)
		if !ok {
			return nil, fmt.Errorf("at word %d: opcode %#02x is outside the formats measured on d8's files", i, op)
		}
		switch formato {
		case '0': // 10x: sin operandos
			out = append(out, nombre)
			i++
		case 'x': // 11x: vAA
			out = append(out, fmt.Sprintf("%s v%d", nombre, alta))
			i++
		case 'n': // 11n: vAA, #+B (el registro en el nibble bajo, el valor con signo en el alto)
			out = append(out, fmt.Sprintf("%s v%d, %d", nombre, alta&0xf, int(int8(alta)>>4)))
			i++
		case '2': // 12x: vA, vB
			out = append(out, fmt.Sprintf("%s v%d, v%d", nombre, alta&0xf, alta>>4))
			i++
		case 'c': // 21c: vAA, indice
			if i+1 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants its index word and the item ends", i, nombre)
			}
			out = append(out, fmt.Sprintf("%s v%d, %d", nombre, alta, palabras[i+1]))
			i += 2
		case 'u': // 21t: vAA, desplazamiento en unidades de codigo desde esta instruccion
			if i+1 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants its offset word and the item ends", i, nombre)
			}
			out = append(out, fmt.Sprintf("%s v%d, +%d", nombre, alta, int(int16(palabras[i+1]))))
			i += 2
		case 'f': // 22c: vA, vB, indice
			if i+1 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants its index word and the item ends", i, nombre)
			}
			out = append(out, fmt.Sprintf("%s v%d, v%d, %d", nombre, alta&0xf, alta>>4, palabras[i+1]))
			i += 2
		case 't': // 22t: vA, vB, desplazamiento — la misma primera unidad que el 22c, y la segunda
			// es un entero con signo en vez de un indice (medido en el parrafo 52)
			if i+1 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants its offset word and the item ends", i, nombre)
			}
			out = append(out, fmt.Sprintf("%s v%d, v%d, +%d", nombre, alta&0xf, alta>>4, int(int16(palabras[i+1]))))
			i += 2
		case 'b': // 10t: goto, con el desplazamiento de ocho bits en la mitad alta de su propia unidad
			out = append(out, fmt.Sprintf("%s +%d", nombre, int(int8(alta))))
			i++
		case 'i': // 35c: conteo y registros repartidos, con el indice en medio
			if i+2 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants three words and the item ends", i, nombre)
			}
			n := int(alta >> 4)
			regs := []int{}
			u2 := palabras[i+2]
			for k := 0; k < n && k < 4; k++ {
				regs = append(regs, int((u2>>(4*k))&0xf))
			}
			if n == 5 {
				regs = append(regs, int(alta&0xf))
			}
			texto := ""
			for k, r := range regs {
				if k > 0 {
					texto += ", "
				}
				texto += fmt.Sprintf("v%d", r)
			}
			out = append(out, fmt.Sprintf("%s {%s}, %d", nombre, texto, palabras[i+1]))
			i += 3
		case 's': // 22s: vAA, vBB, #+CCCC. Medido en las palabras de d8 del parrafo 52: `add-int/lit8`
			// sobre el campo sale 00d8 0100 —el registro de un byte en el alto de la primera unidad,
			// y en la segunda el literal con signo en el byte alto, con vBB en el nibble bajo—, y
			// `mul-int/lit8` con el 2 sale 00da 0200. No es el reparto de nibbles del 22c.
			if i+1 >= len(palabras) {
				return nil, fmt.Errorf("at word %d: %s wants its literal word and the item ends", i, nombre)
			}
			u := palabras[i+1]
			out = append(out, fmt.Sprintf("%s v%d, v%d, %d", nombre, alta, u&0xf, int(int8(u>>8))))
			i += 2
		default:
			return nil, fmt.Errorf("at word %d: %s has format %q, which this reader has no case for", i, nombre, formato)
		}
	}
	return out, nil
}

// formatoDalvik da el nombre y la forma de cada opcode medido en un fichero de d8: los quince del
// proyecto del studio (§21), los de cuentas, campos y casts de la sonda del parrafo 50 y las
// branquias de la del parrafo 52. El nombre es el que usa la herramienta, para que un diff se lea
// sin tabla al lado.
func formatoDalvik(op byte) (string, byte, bool) {
	switch op {
	case 0x01:
		return "move", '2', true
	case 0x07:
		return "move-object", '2', true
	case 0x0d:
		return "move-exception", 'x', true
	case 0x27:
		return "throw", 'x', true
	case 0x0e:
		return "return-void", '0', true
	case 0x0c:
		return "move-result-object", 'x', true
	case 0x0f:
		return "return", 'x', true
	case 0x11:
		return "return-object", 'x', true
	case 0x12:
		return "const/4", 'n', true
	case 0x13:
		return "const/16", 'c', true
	case 0x15:
		return "const/high16", 'c', true
	case 0x1a:
		return "const-string", 'c', true
	case 0x1f:
		return "check-cast", 'c', true
	case 0x22:
		return "new-instance", 'c', true
	case 0x28:
		return "goto", 'b', true
	case 0x32:
		return "if-eq", 't', true
	case 0x33:
		return "if-ne", 't', true
	case 0x34:
		return "if-lt", 't', true
	case 0x35:
		return "if-ge", 't', true
	case 0x36:
		return "if-gt", 't', true
	case 0x37:
		return "if-le", 't', true
	case 0x38:
		return "if-eqz", 'u', true
	case 0x39:
		return "if-nez", 'u', true
	case 0x3a:
		return "if-ltz", 'u', true
	case 0x3b:
		return "if-gez", 'u', true
	case 0x3c:
		return "if-gtz", 'u', true
	case 0x3d:
		return "if-lez", 'u', true
	case 0x52:
		return "iget", 'f', true
	case 0x54:
		return "iget-object", 'f', true
	case 0x59:
		return "iput", 'f', true
	case 0x5b:
		return "iput-object", 'f', true
	case 0x60:
		return "sget", 'c', true
	case 0x67:
		return "sput", 'c', true
	case 0x6e:
		return "invoke-virtual", 'i', true
	case 0x6f:
		return "invoke-super", 'i', true
	case 0x70:
		return "invoke-direct", 'i', true
	case 0x71:
		return "invoke-static", 'i', true
	case 0x72:
		return "invoke-interface", 'i', true
	case 0xb0:
		return "add-int/2addr", '2', true
	case 0xb1:
		return "sub-int/2addr", '2', true
	case 0xb2:
		return "mul-int/2addr", '2', true
	case 0xb3:
		return "div-int/2addr", '2', true
	case 0xb4:
		return "rem-int/2addr", '2', true
	case 0xd0:
		return "add-int/lit16", 's', true
	case 0xd8:
		return "add-int/lit8", 's', true
	case 0xd9:
		return "sub-int/lit8", 's', true
	case 0xda:
		return "mul-int/lit8", 's', true
	case 0xdb:
		return "div-int/lit8", 's', true
	case 0xdc:
		return "rem-int/lit8", 's', true
	}
	return "", 0, false
}
