package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Generic attributes are context state; integer attributes must retain their
// integer type instead of taking the normalized floating-point pointer path.
type vertexValueBackend interface {
	VertexAttrib4f(index uint32, values [4]float32) error
	VertexAttribI4ui(index uint32, values [4]uint32) error
	VertexAttribIPointer(index uint32, size int32, kind uint32, stride int32, offset uint32) error
}

func renderVertexValueImport(n string) bool {
	switch n {
	case "glVertexAttrib4f", "glVertexAttribI4ui", "glVertexAttribIPointer":
		return true
	}
	return false
}
func (d *RenderDevice) callVertexValue(c *CPU, n string) error {
	b, ok := d.backend.(vertexValueBackend)
	if !ok {
		return fmt.Errorf("vertex value backend unavailable")
	}
	index := uint32(c.X[0])
	switch n {
	case "glVertexAttrib4f":
		var v [4]float32
		for i := range v {
			v[i] = math.Float32frombits(binary.LittleEndian.Uint32(c.V[i][:4]))
		}
		return b.VertexAttrib4f(index, v)
	case "glVertexAttribI4ui":
		return b.VertexAttribI4ui(index, [4]uint32{uint32(c.X[1]), uint32(c.X[2]), uint32(c.X[3]), uint32(c.X[4])})
	case "glVertexAttribIPointer":
		size, kind, stride, offset := int32(c.X[1]), uint32(c.X[2]), int32(c.X[3]), c.X[4]
		if size < 1 || size > 4 || stride < 0 || offset > maxGuestMemoryOperation || kind < 0x1400 || kind > 0x1405 {
			return fmt.Errorf("invalid integer vertex pointer")
		}
		return b.VertexAttribIPointer(index, size, kind, stride, uint32(offset))
	}
	return fmt.Errorf("unsupported vertex value %s", n)
}
