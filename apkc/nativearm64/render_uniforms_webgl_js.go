//go:build js && wasm

package nativearm64

import (
	"encoding/binary"
	"fmt"
	"strings"
	"syscall/js"
)

type webUniformLocation struct {
	program uint32
	name    string
	value   js.Value
}

func (b *webGL2Backend) clearUniformLocations(program uint32) {
	for id, l := range b.uniformLocations {
		if l.program == program {
			delete(b.uniformLocations, id)
		}
	}
}
func (b *webGL2Backend) UniformLocation(program uint32, name string) (int32, error) {
	p, e := b.object("Program", program, false)
	if e != nil {
		return -1, e
	}
	v, e := b.result("getUniformLocation", p, name)
	if e != nil {
		return -1, e
	}
	if v.IsNull() || v.IsUndefined() {
		return -1, nil
	}
	// Active array names and their [0] aliases identify the same location.
	name = strings.TrimSuffix(name, "[0]")
	// Querying the same active name is stable until a successful relink.
	for id, l := range b.uniformLocations {
		if l.program == program && l.name == name {
			return id, nil
		}
	}
	if len(b.uniformLocations) >= 65536 || b.nextUniformLocation == 0x7fffffff {
		return -1, fmt.Errorf("uniform location limit")
	}
	b.nextUniformLocation++
	if b.uniformLocations == nil {
		b.uniformLocations = map[int32]webUniformLocation{}
	}
	b.uniformLocations[b.nextUniformLocation] = webUniformLocation{program, name, v}
	return b.nextUniformLocation, nil
}
func (b *webGL2Backend) UniformBlockIndex(program uint32, name string) (uint32, error) {
	p, e := b.object("Program", program, false)
	if e != nil {
		return ^uint32(0), e
	}
	v, e := b.result("getUniformBlockIndex", p, name)
	if e != nil {
		return ^uint32(0), e
	}
	return uint32(v.Float()), nil
}
func (b *webGL2Backend) UniformBlockBinding(program, index, binding uint32) error {
	p, e := b.object("Program", program, false)
	if e != nil {
		return e
	}
	return b.invoke("uniformBlockBinding", p, index, binding)
}
func (b *webGL2Backend) SetUniform(loc int32, s uniformSpec, count int32, data []uint32) (err error) {
	if loc == -1 {
		return nil
	}
	l, ok := b.uniformLocations[loc]
	if !ok {
		return fmt.Errorf("invalid or stale uniform location %d", loc)
	}
	if l.program != b.currentUniformProgram {
		return fmt.Errorf("uniform location belongs to a different program")
	}
	if count == 0 {
		return nil
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 uniform: %v", p)
		}
	}()
	bytes := make([]byte, len(data)*4)
	for i, v := range data {
		binary.LittleEndian.PutUint32(bytes[i*4:], v)
	}
	raw := js.Global().Get("Uint8Array").New(len(bytes))
	if js.CopyBytesToJS(raw, bytes) != len(bytes) {
		return fmt.Errorf("short uniform transfer")
	}
	kind := "Float32Array"
	if s.kind == 'i' {
		kind = "Int32Array"
	} else if s.kind == 'u' {
		kind = "Uint32Array"
	}
	values := js.Global().Get(kind).New(raw.Get("buffer"))
	n := strings.TrimPrefix(s.vectorName(), "gl")
	n = strings.ToLower(n[:1]) + n[1:]
	if s.matrix {
		return b.invoke(n, l.value, false, values)
	}
	return b.invoke(n, l.value, values)
}
