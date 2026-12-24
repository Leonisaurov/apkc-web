package main

import (
	"encoding/binary"
	"fmt"
)

// campoProto conserva solo lo necesario para leer los mensajes de aapt2 del AAB. El parser
// acepta los wire types definidos por protobuf y rechaza longitudes y varints truncados antes
// de que un bundle no confiable pueda causar un panic.
type campoProto struct {
	numero int
	wire   int
	varint uint64
	bytes  []byte
}

func camposProto(b []byte) ([]campoProto, error) {
	var out []campoProto
	for off := 0; off < len(b); {
		clave, n, err := varintProto(b[off:])
		if err != nil {
			return nil, fmt.Errorf("clave protobuf en %d: %w", off, err)
		}
		off += n
		numero, wire := int(clave>>3), int(clave&7)
		if numero <= 0 {
			return nil, fmt.Errorf("número de campo protobuf inválido %d", numero)
		}
		c := campoProto{numero: numero, wire: wire}
		switch wire {
		case 0:
			v, n, err := varintProto(b[off:])
			if err != nil {
				return nil, fmt.Errorf("campo %d: %w", numero, err)
			}
			off += n
			c.varint = v
		case 1:
			if len(b)-off < 8 {
				return nil, fmt.Errorf("campo %d: fixed64 truncado", numero)
			}
			c.bytes = b[off : off+8]
			off += 8
		case 2:
			longitud, n, err := varintProto(b[off:])
			if err != nil {
				return nil, fmt.Errorf("longitud del campo %d: %w", numero, err)
			}
			off += n
			if longitud > uint64(len(b)-off) {
				return nil, fmt.Errorf("campo %d declara %d bytes, quedan %d", numero, longitud, len(b)-off)
			}
			c.bytes = b[off : off+int(longitud)]
			off += int(longitud)
		case 5:
			if len(b)-off < 4 {
				return nil, fmt.Errorf("campo %d: fixed32 truncado", numero)
			}
			c.bytes = b[off : off+4]
			off += 4
		default:
			return nil, fmt.Errorf("campo %d: wire type %d no soportado", numero, wire)
		}
		out = append(out, c)
	}
	return out, nil
}

func varintProto(b []byte) (uint64, int, error) {
	var n uint64
	for i := 0; i < len(b) && i < 10; i++ {
		c := b[i]
		if i == 9 && c > 1 {
			return 0, 0, fmt.Errorf("varint protobuf fuera de rango")
		}
		n |= uint64(c&0x7f) << uint(7*i)
		if c < 0x80 {
			return n, i + 1, nil
		}
	}
	return 0, 0, fmt.Errorf("varint protobuf truncado")
}

func camposProtoNumero(cs []campoProto, numero int) []campoProto {
	var out []campoProto
	for _, c := range cs {
		if c.numero == numero {
			out = append(out, c)
		}
	}
	return out
}

func campoProtoBytes(cs []campoProto, numero int) ([]byte, bool, error) {
	for _, c := range cs {
		if c.numero != numero {
			continue
		}
		if c.wire != 2 {
			return nil, false, fmt.Errorf("campo %d: se esperaba bytes, llegó wire type %d", numero, c.wire)
		}
		return c.bytes, true, nil
	}
	return nil, false, nil
}

func campoProtoU32(cs []campoProto, numero int) (uint32, bool, error) {
	for _, c := range cs {
		if c.numero != numero {
			continue
		}
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return 0, false, fmt.Errorf("campo %d: no es uint32", numero)
		}
		return uint32(c.varint), true, nil
	}
	return 0, false, nil
}

func campoProtoTexto(cs []campoProto, numero int) (string, bool, error) {
	b, ok, err := campoProtoBytes(cs, numero)
	if err != nil || !ok {
		return "", ok, err
	}
	return string(b), true, nil
}

func campoProtoFixed32(c campoProto) (uint32, error) {
	if c.wire != 5 || len(c.bytes) != 4 {
		return 0, fmt.Errorf("campo %d: no es fixed32", c.numero)
	}
	return binary.LittleEndian.Uint32(c.bytes), nil
}
