package nativearm64

import (
	"encoding/binary"
	"fmt"
)

// GLES mapping uses guest-owned staging memory. Never expose host addresses.
// Synchronization hints may be implemented conservatively (synchronous readback).
type mappedBufferBackend interface {
	BoundBuffer(target, binding uint32) (uint32, error)
	BoundBufferSize(target uint32) (uint64, error)
	ReadBoundBuffer(target uint32, off int, data []byte) error
	BufferSubData(target uint32, offset int, data []byte) error
}
type guestBufferMap struct {
	ptr, offset, length uint64
	access              uint32
}

func bufferBinding(target uint32) (uint32, bool) {
	switch target {
	case 0x8892:
		return 0x8894, true // ARRAY_BUFFER
	case 0x8893:
		return 0x8895, true // ELEMENT_ARRAY_BUFFER
	case 0x8f36, 0x8f37:
		return target, true // COPY_READ/WRITE_BUFFER
	case 0x88eb:
		return 0x88ed, true // PIXEL_PACK_BUFFER
	case 0x88ec:
		return 0x88ef, true // PIXEL_UNPACK_BUFFER
	case 0x8a11:
		return 0x8a28, true // UNIFORM_BUFFER
	case 0x8c8e:
		return 0x8c8f, true // TRANSFORM_FEEDBACK_BUFFER
	}
	return 0, false
}
func renderBufferMapImport(n string) bool {
	return n == "glMapBufferRange" || n == "glUnmapBuffer" || n == "glFlushMappedBufferRange"
}
func (d *RenderDevice) mappedBinding(target uint32) (mappedBufferBackend, uint32, error) {
	b, ok := d.backend.(mappedBufferBackend)
	if !ok {
		return nil, 0, fmt.Errorf("mapped buffer backend unavailable")
	}
	pname, ok := bufferBinding(target)
	if !ok {
		return nil, 0, fmt.Errorf("unsupported mapping target %#x", target)
	}
	id, e := b.BoundBuffer(target, pname)
	if e != nil {
		return nil, 0, e
	}
	if id == 0 {
		return nil, 0, fmt.Errorf("no buffer bound to %#x", target)
	}
	return b, id, nil
}
func (r *Guest) callBufferMap(c *CPU, n string) error {
	d := r.renderDevice
	target := uint32(c.X[0])
	b, id, e := d.mappedBinding(target)
	if e != nil {
		return e
	}
	m, exists := d.bufferMaps[id]
	switch n {
	case "glMapBufferRange":
		off, length, access := c.X[1], c.X[2], uint32(c.X[3])
		if exists {
			return fmt.Errorf("buffer %d already mapped", id)
		}
		if length == 0 || off > maxGuestMemoryOperation || length > maxGuestMemoryOperation || off+length > maxGuestMemoryOperation {
			return fmt.Errorf("invalid mapped buffer range")
		}
		// READ/WRITE, INVALIDATE_RANGE/BUFFER, FLUSH_EXPLICIT, UNSYNCHRONIZED.
		if access&^uint32(0x3f) != 0 || access&3 == 0 || access&1 != 0 && access&0x2c != 0 || access&0x10 != 0 && access&2 == 0 {
			return fmt.Errorf("invalid mapped buffer access %#x", access)
		}
		capacity, e := b.BoundBufferSize(target)
		if e != nil {
			return e
		}
		if off+length > capacity {
			return fmt.Errorf("mapped range exceeds buffer storage")
		}
		data := make([]byte, int(length))
		if access&0xc == 0 {
			if e = b.ReadBoundBuffer(target, int(off), data); e != nil {
				return e
			}
		}
		ptr, e := r.allocate(length)
		if e != nil {
			return e
		}
		if e = c.Memory.Write(ptr, data); e != nil {
			r.release(ptr)
			return e
		}
		if d.bufferMaps == nil {
			d.bufferMaps = map[uint32]guestBufferMap{}
		}
		d.bufferMaps[id] = guestBufferMap{ptr, off, length, access}
		c.X[0] = ptr
		return nil
	case "glFlushMappedBufferRange":
		if !exists || m.access&0x10 == 0 {
			return fmt.Errorf("buffer has no explicit flush mapping")
		}
		off, length := c.X[1], c.X[2]
		if off > m.length || length > m.length-off {
			return fmt.Errorf("flush exceeds mapped range")
		}
		if length == 0 {
			return nil
		}
		return flushGuestBuffer(c, b, target, m, off, length)
	case "glUnmapBuffer":
		if !exists {
			return fmt.Errorf("buffer is not mapped")
		}
		delete(d.bufferMaps, id)
		defer r.release(m.ptr)
		c.X[0] = 0
		if m.access&2 != 0 && m.access&0x10 == 0 {
			if e = flushGuestBuffer(c, b, target, m, 0, m.length); e != nil {
				return e
			}
		}
		c.X[0] = 1
		return nil
	}
	return fmt.Errorf("unknown mapped buffer call %s", n)
}
func flushGuestBuffer(c *CPU, b mappedBufferBackend, target uint32, m guestBufferMap, off, length uint64) error {
	data := make([]byte, int(length))
	if e := c.Memory.Read(m.ptr+off, data); e != nil {
		return e
	}
	return b.BufferSubData(target, int(m.offset+off), data)
}

// Buffer storage replacement/subdata must not bypass guest mapping state.
// Drawing while ANY buffer is mapped is conservatively unsupported until
// per-VAO/program resource tracking can distinguish unrelated mappings.
func (r *Guest) guardMappedBuffers(c *CPU, n string) error {
	d := r.renderDevice
	if len(d.bufferMaps) == 0 {
		return nil
	}
	switch n {
	case "glBufferData", "glBufferSubData":
		_, id, e := d.mappedBinding(uint32(c.X[0]))
		if e != nil {
			return e
		}
		if _, ok := d.bufferMaps[id]; ok {
			return fmt.Errorf("buffer storage is mapped")
		}
	case "glDrawArrays", "glDrawElements", "glDrawArraysInstanced", "glDrawElementsInstanced":
		return fmt.Errorf("drawing while guest buffer mappings exist is unsupported")
	}
	return nil
}

// Release each staging allocation after its real object is deleted, even if
// a later deletion in the same array fails.
func (r *Guest) deleteMappedBuffers(c *CPU, n int32) error {
	d := r.renderDevice
	b, ok := d.backend.(ProgramRenderBackend)
	if !ok {
		return fmt.Errorf("programmable graphics backend absent")
	}
	ids := make([]byte, int(n)*4)
	if e := c.Memory.Read(c.X[1], ids); e != nil {
		return e
	}
	for len(ids) >= 4 {
		id := binary.LittleEndian.Uint32(ids)
		ids = ids[4:]
		if e := b.DeleteBuffer(id); e != nil {
			return e
		}
		if m, ok := d.bufferMaps[id]; ok {
			r.release(m.ptr)
			delete(d.bufferMaps, id)
		}
	}
	return nil
}
