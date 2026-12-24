//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"bytes"
	"testing"
)

func TestN15ActualTextureTransfers(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(3, 2); e != nil {
		t.Fatal(e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	defer g.CloseRenderSurface(s)
	p, e := g.allocate(256)
	if e != nil {
		t.Fatal(e)
	}
	call := func(n string, a ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(n), a, nil)
		if e != nil {
			t.Fatal(n, e)
		}
		return v
	}
	reject := func(n string, a ...uint64) {
		t.Helper()
		if _, e := g.Call(g.stub(n), a, nil); e == nil {
			t.Fatal("unexpected success", n, a)
		}
	}
	get := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	write := func(a uint64, b []byte) {
		t.Helper()
		if e := g.memory.Write(a, b); e != nil {
			t.Fatal(e)
		}
	}
	func() {
		const target = 0x8892
		call("glGenBuffers", 2, p)
		a, b := get(p), get(p+4)
		call("glBindBuffer", target, a)
		original := []byte{1, 2, 3, 4, 5, 6, 7, 8}
		write(p+32, original)
		call("glBufferData", target, 8, p+32, 0x88e8)
		reject("glMapBufferRange", target, 7, 2, 2)
		reject("glMapBufferRange", target, 0, 8, 0x21)
		mapped := call("glMapBufferRange", target, 1, 6, 0x22)
		if mapped == 0 || g.heapAllocs[mapped] == 0 {
			t.Fatal("map not guest allocation", mapped)
		}
		write(mapped+2, []byte{42, 43})
		reject("glMapBufferRange", target, 0, 2, 2)
		reject("glBufferSubData", target, 0, 1, p+32)
		reject("glBufferData", target, 8, p+32, 0x88e8)
		reject("glDrawArrays", 4, 0, 3)
		call("glBindBuffer", target, b)
		call("glBufferData", target, 8, p+32, 0x88e8)
		other := call("glMapBufferRange", target, 0, 8, 1)
		if other == mapped {
			t.Fatal("alias across buffer objects")
		}
		if call("glUnmapBuffer", target) != 1 {
			t.Fatal("read unmap")
		}
		call("glBindBuffer", target, a)
		if call("glUnmapBuffer", target) != 1 || g.heapAllocs[mapped] != 0 {
			t.Fatal("write unmap or staging leak")
		}
		check := func(want []byte) {
			t.Helper()
			actual := make([]byte, 8)
			if e := g.renderDevice.backend.(mappedBufferBackend).ReadBoundBuffer(target, 0, actual); e != nil || !bytes.Equal(actual, want) {
				t.Fatalf("real buffer %v, want %v: %v", actual, want, e)
			}
		}
		check([]byte{1, 2, 3, 42, 43, 6, 7, 8})
		mapped = call("glMapBufferRange", target, 2, 4, 0x12)
		write(mapped, []byte{90, 91, 92, 93})
		reject("glFlushMappedBufferRange", target, 3, 2)
		call("glFlushMappedBufferRange", target, 1, 2)
		if call("glUnmapBuffer", target) != 1 {
			t.Fatal("explicit flush unmap")
		}
		// Only flushed bytes are defined. The bridge preserves unflushed bytes.
		check([]byte{1, 2, 3, 91, 92, 6, 7, 8})
		mapped = call("glMapBufferRange", target, 0, 8, 1)
		actual := make([]byte, 8)
		if e := g.memory.Read(mapped, actual); e != nil || !bytes.Equal(actual, []byte{1, 2, 3, 91, 92, 6, 7, 8}) {
			t.Fatal("read map mismatch", actual, e)
		}
		write(p, []byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24), byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24)})
		call("glDeleteBuffers", 2, p)
		if g.heapAllocs[mapped] != 0 || len(g.renderDevice.bufferMaps) != 0 {
			t.Fatal("deletion leaked guest mapping")
		}
		reject("glMapBufferRange", target, 0, 8, 1)
		t.Log("actual write|unsynchronized, partial preservation, explicit flush, read, rebind, delete passed")
	}()
	call("glActiveTexture", 0x84c0)
	call("glGenTextures", 1, p)
	tex := get(p)
	call("glBindTexture", 0x0de1, tex)
	for i := uint64(0); i < 4; i++ {
		call("glTexParameteri", 0x0de1, 0x8e42+i, 0x1903+i)
	}
	call("glTexParameteri", 0x0de1, 0x2801, 0x2600)
	call("glTexParameteri", 0x0de1, 0x2800, 0x2600)
	call("glPixelStorei", 0x0cf5, 4)
	// RGB rows of 9 bytes have a 12-byte stride; no padding after the last row.
	write(p+32, []byte{255, 0, 0, 255, 0, 0, 255, 0, 0, 71, 72, 73, 0, 255, 0, 0, 255, 0, 0, 255, 0})
	call("glTexImage2D", 0x0de1, 0, 0x8051, 3, 2, 0, 0x1907, 0x1401, p+32)
	call("glGenerateMipmap", 0x0de1)
	call("glPixelStorei", 0x0cf5, 1)
	write(p+64, []byte{0, 0, 255})
	call("glTexSubImage2D", 0x0de1, 0, 1, 0, 1, 1, 0x1907, 0x1401, p+64)
	call("glGenFramebuffers", 1, p)
	fbo := get(p)
	call("glBindFramebuffer", 0x8d40, fbo)
	call("glFramebufferTexture2D", 0x8d40, 0x8ce0, 0x0de1, tex, 0)
	if v := call("glCheckFramebufferStatus", 0x8d40); v != 0x8cd5 {
		t.Fatal("incomplete texture FBO", v)
	}
	call("glBindFramebuffer", 0x8ca9, 0)
	call("glReadBuffer", 0x8ce0)
	call("glBlitFramebuffer", 0, 0, 3, 2, 0, 0, 3, 2, 0x4000, 0x2600)
	call("glPixelStorei", 0x0d05, 8)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	if v, e := g.renderDevice.backend.QueryInteger(0x0d05); e != nil || v != 8 {
		t.Fatal("pack alignment not restored", v, e)
	}
	st, rgba := s.Snapshot()
	want := []byte{0, 255, 0, 255, 0, 255, 0, 255, 0, 255, 0, 255, 255, 0, 0, 255, 0, 0, 255, 255, 255, 0, 0, 255}
	if st.Sequence != 1 || string(rgba) != string(want) {
		t.Fatal("2D upload", st, rgba)
	}
	// Actual array texture: allocate two layers, update the second using AAPCS64 stack args.
	call("glBindFramebuffer", 0x8d40, 0)
	call("glGenTextures", 1, p)
	arr := get(p)
	call("glBindTexture", 0x8c1a, arr)
	call("glTexParameteri", 0x8c1a, 0x2801, 0x2600)
	call("glTexParameteri", 0x8c1a, 0x2800, 0x2600)
	call("glTexImage3D", 0x8c1a, 0, 0x8058, 1, 1, 2, 0, 0x1908, 0x1401, 0)
	write(p+64, []byte{17, 99, 211, 255})
	call("glTexSubImage3D", 0x8c1a, 0, 0, 0, 1, 1, 1, 1, 0x1908, 0x1401, p+64)
	shader := func(k uint64, src string) uint64 {
		t.Helper()
		id := call("glCreateShader", k)
		a, e := g.allocate(uint64(len(src) + 1))
		if e != nil {
			t.Fatal(e)
		}
		write(a, append([]byte(src), 0))
		if e = g.memory.WriteUint(p, 8, a); e != nil {
			t.Fatal(e)
		}
		call("glShaderSource", id, 1, p, 0)
		call("glCompileShader", id)
		call("glGetShaderiv", id, 0x8b81, p+8)
		if get(p+8) != 1 {
			t.Fatal("shader compile failed")
		}
		return id
	}
	vs := shader(0x8b31, "#version 300 es\nvoid main(){ vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}")
	fs := shader(0x8b30, "#version 300 es\nprecision highp float;uniform highp sampler2DArray tex;out vec4 color;void main(){color=texelFetch(tex,ivec3(0,0,1),0);}")
	program := call("glCreateProgram")
	call("glAttachShader", program, vs)
	call("glAttachShader", program, fs)
	call("glLinkProgram", program)
	call("glGetProgramiv", program, 0x8b82, p)
	if get(p) != 1 {
		t.Fatal("program link failed")
	}
	call("glUseProgram", program)
	call("glGenVertexArrays", 1, p)
	call("glBindVertexArray", get(p))
	call("glViewport", 0, 0, 3, 2)
	call("glDrawArrays", 4, 0, 3)
	call("eglSwapBuffers", renderDisplay, renderWindow)
	st, rgba = s.Snapshot()
	if st.Sequence != 2 || len(rgba) != 24 {
		t.Fatal(st, len(rgba))
	}
	for i := 0; i < len(rgba); i += 4 {
		if [4]byte(rgba[i:i+4]) != [4]byte{17, 99, 211, 255} {
			t.Fatal("array layer sample", i, rgba)
		}
	}
	reject("glTexSubImage3D", 0x8c1a, 0, 0, 0, 1, 1, 1, 1, 0x1908, 0x1401, 0)
	reject("glPixelStorei", 0x0cf2, 2)
	reject("glTexImage2D", 0x0de1, 0, 0x8058, 1, 1, 0, 0x1908, 0x1401, 0xfffffffffffffff0)

	// Legacy GLES2 unsized formats remain valid for GLES3/WebGL2 2D transfers.
	// Sample the real texture, not a fabricated RGBA expansion or framebuffer.
	legacyFS := shader(0x8b30, "#version 300 es\nprecision highp float;uniform highp sampler2D tex;out vec4 color;void main(){color=texelFetch(tex,ivec2(gl_FragCoord.xy),0);}")
	legacyProgram := call("glCreateProgram")
	call("glAttachShader", legacyProgram, vs)
	call("glAttachShader", legacyProgram, legacyFS)
	call("glLinkProgram", legacyProgram)
	call("glGetProgramiv", legacyProgram, 0x8b82, p)
	if get(p) != 1 {
		t.Fatal("legacy texture program link failed")
	}
	call("glUseProgram", legacyProgram)
	for _, f := range []struct {
		format   uint64
		channels int
	}{{0x1906, 1}, {0x1909, 1}, {0x190a, 2}} {
		call("glGenTextures", 1, p)
		id := get(p)
		call("glBindTexture", 0x0de1, id)
		call("glTexParameteri", 0x0de1, 0x2801, 0x2600)
		call("glTexParameteri", 0x0de1, 0x2800, 0x2600)
		call("glPixelStorei", 0x0cf5, 4)
		// Odd-width rows, distinguish padding bytes from pixels.
		row := 3 * f.channels
		stride := (row + 3) &^ 3
		data := make([]byte, stride+row)
		for i := range data {
			data[i] = 231
		}
		var expected [6][4]byte
		for i := 0; i < 6; i++ {
			l, a := byte(19+i*21), byte(237-i*23)
			offset := (i/3)*stride + (i%3)*f.channels
			switch f.format {
			case 0x1906:
				data[offset] = a
				expected[i] = [4]byte{0, 0, 0, a}
			case 0x1909:
				data[offset] = l
				expected[i] = [4]byte{l, l, l, 255}
			case 0x190a:
				data[offset], data[offset+1] = l, a
				expected[i] = [4]byte{l, l, l, a}
			}
		}
		write(p+32, data)
		verify := func() {
			t.Helper()
			call("glDrawArrays", 4, 0, 3)
			call("eglSwapBuffers", renderDisplay, renderWindow)
			_, pixels := s.Snapshot()
			if len(pixels) != 24 {
				t.Fatal("legacy framebuffer length", len(pixels))
			}
			for i := 0; i < 6; i++ {
				// Surface snapshots are top-down, GLES texture coordinates bottom-up.
				if got := [4]byte(pixels[i*4 : i*4+4]); got != expected[(1-i/3)*3+i%3] {
					t.Fatalf("legacy %#x pixel %d: got %v expected %v", f.format, i, got, expected[(1-i/3)*3+i%3])
				}
			}
		}
		call("glTexImage2D", 0x0de1, 0, f.format, 3, 2, 0, f.format, 0x1401, p+32)
		verify()
		call("glTexImage2D", 0x0de1, 0, f.format, 3, 2, 0, f.format, 0x1401, 0)
		call("glTexSubImage2D", 0x0de1, 0, 0, 0, 3, 2, f.format, 0x1401, p+32)
		verify()
		// Change only one texel and confirm all surrounding pixels survive.
		update := []byte{73, 151}
		switch f.format {
		case 0x1906:
			expected[1] = [4]byte{0, 0, 0, 73}
		case 0x1909:
			expected[1] = [4]byte{73, 73, 73, 255}
		case 0x190a:
			expected[1] = [4]byte{73, 73, 73, 151}
		}
		write(p+64, update[:f.channels])
		call("glTexSubImage2D", 0x0de1, 0, 1, 0, 1, 1, f.format, 0x1401, p+64)
		verify()
		call("glDeleteTextures", 1, p)
	}
	t.Log("N15.6bc legacy textures: 54 exact sampled RGBA pixels across ALPHA, LUMINANCE, LUMINANCE_ALPHA")
	t.Log("N156 texture transfers: 6 exact 2D pixels, 6 exact sampled array-layer pixels, guard checks passed")
}
