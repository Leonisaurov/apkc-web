package nativearm64

import "fmt"

// GLES3 indexed bindings keep buffer objects in the same backend/context as
// the shaders. Offsets and sizes are guest GLintptr/GLsizeiptr, never pointers.
type indexedBufferBackend interface {
	BindBufferBase(target, index, buffer uint32) error
	BindBufferRange(target, index, buffer uint32, offset, size uint64) error
	IndexedBufferSize(target, buffer uint32) (uint64, error)
}

func renderBufferBindingImport(n string) bool {
	return n == "glBindBufferBase" || n == "glBindBufferRange"
}
func (d *RenderDevice) callBufferBinding(c *CPU, n string) error {
	b, ok := d.backend.(indexedBufferBackend)
	if !ok {
		return fmt.Errorf("indexed buffer backend unavailable")
	}
	target, index, buffer := uint32(c.X[0]), uint32(c.X[1]), uint32(c.X[2])
	if target != 0x8a11 && target != 0x8c8e {
		return fmt.Errorf("unsupported indexed buffer target %#x", target)
	}
	if n == "glBindBufferBase" {
		return b.BindBufferBase(target, index, buffer)
	}
	if buffer == 0 {
		return b.BindBufferBase(target, index, 0)
	} // zero unbinds; offset and size ignored.
	off, size := c.X[3], c.X[4]
	if off > maxGuestMemoryOperation || size == 0 || size > maxGuestMemoryOperation || off+size > maxGuestMemoryOperation {
		return fmt.Errorf("indexed buffer range exceeds guest transfer limit")
	}
	capacity, e := b.IndexedBufferSize(target, buffer)
	if e != nil {
		return e
	}
	if off+size > capacity {
		return fmt.Errorf("indexed range exceeds buffer storage")
	}
	return b.BindBufferRange(target, index, buffer, off, size)
}
