package nativearm64

import (
	"encoding/binary"
	"fmt"
)

// GLES locations are signed, with -1 denoting an inactive uniform. The web
// adapter maps its opaque location objects to guest integers, not pointers.
type uniformRenderBackend interface {
	UniformLocation(uint32, string) (int32, error)
	UniformBlockIndex(uint32, string) (uint32, error)
	UniformBlockBinding(uint32, uint32, uint32) error
	SetUniform(int32, uniformSpec, int32, []uint32) error
}
type uniformSpec struct {
	name          string
	kind          byte
	width         int
	array, matrix bool
}

func uniformOperation(n string) (uniformSpec, bool) {
	for _, s := range []uniformSpec{
		{"glUniform1f", 'f', 1, false, false}, {"glUniform2f", 'f', 2, false, false}, {"glUniform4f", 'f', 4, false, false},
		{"glUniform1i", 'i', 1, false, false}, {"glUniform1ui", 'u', 1, false, false},
		{"glUniform1iv", 'i', 1, true, false}, {"glUniform2iv", 'i', 2, true, false}, {"glUniform1uiv", 'u', 1, true, false},
		{"glUniform2fv", 'f', 2, true, false}, {"glUniform3fv", 'f', 3, true, false}, {"glUniform4fv", 'f', 4, true, false},
		{"glUniformMatrix3fv", 'f', 9, true, true}, {"glUniformMatrix4fv", 'f', 16, true, true},
	} {
		if s.name == n {
			return s, true
		}
	}
	return uniformSpec{}, false
}
func (s uniformSpec) vectorName() string {
	if s.matrix {
		return s.name
	}
	k := string(s.kind)
	if s.kind == 'u' {
		k = "ui"
	}
	return fmt.Sprintf("glUniform%d%sv", s.width, k)
}
func renderUniformImport(n string) bool {
	switch n {
	case "glGetUniformLocation", "glGetUniformBlockIndex", "glUniformBlockBinding":
		return true
	}
	_, ok := uniformOperation(n)
	return ok
}
func (d *RenderDevice) callUniform(c *CPU, n string) error {
	b, ok := d.backend.(uniformRenderBackend)
	if !ok {
		return fmt.Errorf("uniform backend unavailable")
	}
	switch n {
	case "glGetUniformLocation", "glGetUniformBlockIndex":
		name, e := readCStringLimit(c.Memory, c.X[1], 4096)
		if e != nil {
			return e
		}
		if n == "glGetUniformLocation" {
			v, e := b.UniformLocation(uint32(c.X[0]), name)
			c.X[0] = uint64(uint32(v))
			return e
		}
		v, e := b.UniformBlockIndex(uint32(c.X[0]), name)
		c.X[0] = uint64(v)
		return e
	case "glUniformBlockBinding":
		return b.UniformBlockBinding(uint32(c.X[0]), uint32(c.X[1]), uint32(c.X[2]))
	}
	spec, ok := uniformOperation(n)
	if !ok {
		return fmt.Errorf("unsupported uniform %s", n)
	}
	loc := int32(c.X[0])
	count := int32(1)
	if spec.array {
		count = int32(c.X[1])
	}
	if count < 0 || uint64(count)*uint64(spec.width)*4 > maxGuestMemoryOperation {
		return fmt.Errorf("uniform count out of range")
	}
	if spec.matrix && uint8(c.X[2]) != 0 {
		return fmt.Errorf("GLES matrix transpose must be false")
	}
	// An inactive location is an API-defined no-op; never dereference its value pointer.
	if loc == -1 {
		return b.SetUniform(loc, spec, 0, nil)
	}
	if count == 0 {
		return b.SetUniform(loc, spec, 0, nil)
	}
	data := make([]uint32, int(count)*spec.width)
	if spec.array {
		ptr := c.X[2]
		if spec.matrix {
			ptr = c.X[3]
		}
		raw := make([]byte, len(data)*4)
		if e := c.Memory.Read(ptr, raw); e != nil {
			return e
		}
		for i := range data {
			data[i] = binary.LittleEndian.Uint32(raw[i*4:])
		}
	} else {
		for i := range data {
			if spec.kind == 'f' {
				data[i] = binary.LittleEndian.Uint32(c.V[i][:4])
			} else {
				data[i] = uint32(c.X[i+1])
			}
		}
	}
	return b.SetUniform(loc, spec, count, data)
}
