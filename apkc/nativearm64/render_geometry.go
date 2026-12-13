package nativearm64

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ProgramRenderBackend is an optional, real programmable ES3 raster pipeline.
// Numeric names are context-local GL objects, never guest or host pointers.
// The base clear/readback device remains usable without this extension.
type ProgramRenderBackend interface {
	CreateShader(kind uint32) (uint32, error)
	ShaderSource(shader uint32, source string) error
	CompileShader(shader uint32) error
	ShaderParameter(shader, pname uint32) (int32, error)
	ShaderLog(shader uint32) (string, error)
	DeleteShader(shader uint32) error
	CreateProgram() (uint32, error)
	AttachShader(program, shader uint32) error
	LinkProgram(program uint32) error
	ProgramParameter(program, pname uint32) (int32, error)
	ProgramLog(program uint32) (string, error)
	UseProgram(program uint32) error
	DeleteProgram(program uint32) error
	CreateBuffer() (uint32, error)
	BindBuffer(target, buffer uint32) error
	BufferData(target uint32, size int, data []byte, usage uint32) error
	DeleteBuffer(buffer uint32) error
	EnableVertexAttrib(index uint32, enabled bool) error
	VertexAttribPointer(index uint32, size int32, kind uint32, normalized bool, stride int32, offset uint32) error
	DrawArrays(mode uint32, first, count int32) error
}

const maxShaderSource = 1 << 20
const maxGeometryObjects = 4096

func renderGeometryImport(name string) bool {
	switch name {
	case "glCreateShader", "glShaderSource", "glCompileShader", "glGetShaderiv", "glGetShaderInfoLog", "glDeleteShader", "glCreateProgram", "glAttachShader", "glLinkProgram", "glGetProgramiv", "glGetProgramInfoLog", "glUseProgram", "glDeleteProgram", "glGenBuffers", "glBindBuffer", "glBufferData", "glDeleteBuffers", "glEnableVertexAttribArray", "glDisableVertexAttribArray", "glVertexAttribPointer", "glDrawArrays":
		return true
	}
	return false
}

// Bound all shader source reads; signed lengths <0 select NUL termination.
func guestShaderSource(m *Memory, count int32, stringsPtr, lengthsPtr uint64) (string, error) {
	if count < 0 || count > 256 {
		return "", fmt.Errorf("invalid shader string count %d", count)
	}
	var s strings.Builder
	for i := int32(0); i < count; i++ {
		p, err := m.ReadUint(stringsPtr+uint64(i)*8, 8)
		if err != nil {
			return "", err
		}
		n := int32(-1)
		if lengthsPtr != 0 {
			v, e := m.ReadUint(lengthsPtr+uint64(i)*4, 4)
			if e != nil {
				return "", e
			}
			n = int32(v)
		}
		remaining := maxShaderSource - s.Len()
		if n < 0 {
			part, e := readCStringLimit(m, p, remaining+1)
			if e != nil {
				return "", e
			}
			if len(part) > remaining {
				return "", fmt.Errorf("shader source too large")
			}
			s.WriteString(part)
			continue
		}
		if int(n) > remaining {
			return "", fmt.Errorf("shader source too large")
		}
		if n > 0 {
			buf := make([]byte, int(n))
			if e := m.Read(p, buf); e != nil {
				return "", e
			}
			s.Write(buf)
		}
	}
	source := s.String()
	if !utf8.ValidString(source) {
		return "", fmt.Errorf("shader source is not valid UTF-8")
	}
	return source, nil
}

func writeGuestGLLog(m *Memory, log string, size int32, lengthPtr, buf uint64) error {
	if size < 0 || size > maxShaderSource {
		return fmt.Errorf("invalid GL log capacity %d", size)
	}
	n := len(log)
	if size == 0 {
		n = 0
	} else if n >= int(size) {
		n = int(size) - 1
	}
	if size > 0 {
		if err := m.Write(buf, append([]byte(log[:n]), 0)); err != nil {
			return err
		}
	}
	if lengthPtr != 0 {
		return m.WriteUint(lengthPtr, 4, uint64(n))
	}
	return nil
}

func (d *RenderDevice) callGeometry(c *CPU, name string) error {
	b, ok := d.backend.(ProgramRenderBackend)
	if !ok {
		return fmt.Errorf("graphics backend lacks programmable pipeline: %s", name)
	}
	u := func(i int) uint32 { return uint32(c.X[i]) }
	x := func(i int) int32 { return int32(c.X[i]) }
	switch name {
	case "glCreateShader":
		v, e := b.CreateShader(u(0))
		c.X[0] = uint64(v)
		return e
	case "glShaderSource":
		s, e := guestShaderSource(c.Memory, x(1), c.X[2], c.X[3])
		if e != nil {
			return e
		}
		return b.ShaderSource(u(0), s)
	case "glCompileShader":
		return b.CompileShader(u(0))
	case "glGetShaderiv":
		switch u(1) {
		case 0x8b4f, 0x8b80, 0x8b81, 0x8b84:
		default:
			return fmt.Errorf("unsupported scalar shader query %#x", u(1))
		}
		v, e := b.ShaderParameter(u(0), u(1))
		if e != nil {
			return e
		}
		return c.Memory.WriteUint(c.X[2], 4, uint64(uint32(v)))
	case "glGetShaderInfoLog":
		s, e := b.ShaderLog(u(0))
		if e != nil {
			return e
		}
		return writeGuestGLLog(c.Memory, s, x(1), c.X[2], c.X[3])
	case "glDeleteShader":
		return b.DeleteShader(u(0))
	case "glCreateProgram":
		v, e := b.CreateProgram()
		c.X[0] = uint64(v)
		return e
	case "glAttachShader":
		return b.AttachShader(u(0), u(1))
	case "glLinkProgram":
		return b.LinkProgram(u(0))
	case "glGetProgramiv":
		switch u(1) {
		case 0x8b80, 0x8b82, 0x8b83, 0x8b84, 0x8b85, 0x8b86, 0x8b87, 0x8b89, 0x8b8a:
		default:
			return fmt.Errorf("unsupported scalar program query %#x", u(1))
		}
		v, e := b.ProgramParameter(u(0), u(1))
		if e != nil {
			return e
		}
		return c.Memory.WriteUint(c.X[2], 4, uint64(uint32(v)))
	case "glGetProgramInfoLog":
		s, e := b.ProgramLog(u(0))
		if e != nil {
			return e
		}
		return writeGuestGLLog(c.Memory, s, x(1), c.X[2], c.X[3])
	case "glUseProgram":
		return b.UseProgram(u(0))
	case "glDeleteProgram":
		return b.DeleteProgram(u(0))
	case "glGenBuffers", "glDeleteBuffers":
		n := x(0)
		if n < 0 || n > maxGeometryObjects {
			return fmt.Errorf("invalid buffer count %d", n)
		}
		if n == 0 {
			return nil
		}
		data := make([]byte, int(n)*4)
		if name == "glDeleteBuffers" {
			if e := c.Memory.Read(c.X[1], data); e != nil {
				return e
			}
			for i := int32(0); i < n; i++ {
				if e := b.DeleteBuffer(binary.LittleEndian.Uint32(data[int(i)*4:])); e != nil {
					return e
				}
			}
			return nil
		}
		ids := make([]uint32, 0, n)
		complete := false
		defer func() {
			if !complete {
				for _, id := range ids {
					_ = b.DeleteBuffer(id)
				}
			}
		}()
		for i := int32(0); i < n; i++ {
			id, e := b.CreateBuffer()
			if e != nil {
				return e
			}
			if id == 0 {
				return fmt.Errorf("zero buffer name")
			}
			ids = append(ids, id)
			binary.LittleEndian.PutUint32(data[int(i)*4:], id)
		}
		if e := c.Memory.Write(c.X[1], data); e != nil {
			return e
		}
		complete = true
		return nil
	case "glBindBuffer":
		return b.BindBuffer(u(0), u(1))
	case "glBufferData":
		size := c.X[1]
		if size > maxGuestMemoryOperation {
			return fmt.Errorf("buffer allocation exceeds guest transfer limit")
		}
		var data []byte
		if c.X[2] != 0 && size > 0 {
			data = make([]byte, int(size))
			if e := c.Memory.Read(c.X[2], data); e != nil {
				return e
			}
		}
		return b.BufferData(u(0), int(size), data, u(3))
	case "glEnableVertexAttribArray", "glDisableVertexAttribArray":
		return b.EnableVertexAttrib(u(0), name == "glEnableVertexAttribArray")
	case "glVertexAttribPointer":
		if c.X[5] > maxGuestMemoryOperation || x(4) < 0 {
			return fmt.Errorf("invalid vertex buffer offset or stride")
		}
		return b.VertexAttribPointer(u(0), x(1), u(2), u(3)&255 != 0, x(4), u(5))
	case "glDrawArrays":
		if x(1) < 0 || x(2) < 0 || x(2) > 1<<20 {
			return fmt.Errorf("invalid vertex draw range")
		}
		if e := b.DrawArrays(u(0), x(1), x(2)); e != nil {
			return e
		}
		if x(2) > 0 {
			d.markWindowDraw()
		}
		return nil
	}
	return fmt.Errorf("unsupported programmable import %s", name)
}
