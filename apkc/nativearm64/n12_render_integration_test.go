//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestN12ActualGuestRender(t *testing.T) {
	elf, err := n12TestELF(t)
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 8, 6
	s := new(RenderSurface)
	if err = s.Attach(w, h); err != nil {
		t.Fatal(err)
	}
	b, err := newN12TestBackend(w, h)
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewRenderDevice(s, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer d.Close()
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	g.PrepareRenderBridge()
	if v, e := g.Call(g.stub("eglGetCurrentContext"), nil, nil); e != nil || v != 0 {
		t.Fatal("invented current context", v, e)
	}
	if err = g.SetRenderDevice(d); err != nil {
		t.Fatal(err)
	}
	if v, e := g.Call(g.stub("eglGetCurrentContext"), nil, nil); e != nil || v == 0 {
		t.Fatal("missing actual current context", v, e)
	}
	pVersion, e := g.Call(g.stub("glGetString"), []uint64{0x1f02}, nil)
	if e != nil {
		t.Fatal(e)
	}
	version, e := readCStringLimit(g.memory, pVersion, 4096)
	if e != nil || version == "" {
		t.Fatal(version, e)
	}
	pAgain, e := g.Call(g.stub("glGetString"), []uint64{0x1f02}, nil)
	if e != nil || pAgain != pVersion {
		t.Fatal("unstable GL string", pAgain, e)
	}
	pInt, e := g.allocate(4)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = g.Call(g.stub("glGetIntegerv"), []uint64{0x0d33, pInt}, nil); e != nil {
		t.Fatal(e)
	}
	maxTexture, e := g.memory.ReadUint(pInt, 4)
	if e != nil || maxTexture < 2048 {
		t.Fatal(maxTexture, e)
	}
	t.Logf("N12 actual driver version=%q max_texture=%d", version, maxTexture)
	if err = d.Present(); err == nil {
		t.Fatal("undrawn frame accepted")
	}
	img, err := g.LoadELF(elf)
	if err != nil {
		t.Fatal(err)
	}
	entry := img.ExportedSymbols["render_probe"]
	if entry == 0 {
		t.Fatal("fixture symbol absent")
	}
	args := []uint64{g.stub("glClearColor"), g.stub("glClear"), g.stub("glEnable"), g.stub("glScissor"), g.stub("glDisable"), g.stub("eglSwapBuffers"), renderDisplay, renderWindow}
	result, err := g.Call(entry, args, nil)
	if err != nil || result != 1 {
		t.Fatalf("guest draw: return=%d err=%v", result, err)
	}
	state, p := s.Snapshot()
	if state.Sequence != 1 || len(p) != w*h*4 {
		t.Fatal(state, len(p))
	}
	red, blue := 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			want := []byte{0, 0, 255, 255}
			if x < 4 && y >= 3 {
				want = []byte{255, 0, 0, 255}
				red++
			} else {
				blue++
			}
			off := (y*w + x) * 4
			if !bytes.Equal(p[off:off+4], want) {
				t.Fatalf("pixel (%d,%d) %v want %v", x, y, p[off:off+4], want)
			}
		}
	}
	t.Logf("N12 real guest frame %dx%d sequence=%d red=%d blue=%d", w, h, state.Sequence, red, blue)
	if out := os.Getenv("APKC_N12_RENDER_PNG"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, &image.NRGBA{Pix: p, Stride: w * 4, Rect: image.Rect(0, 0, w, h)})
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	if err = d.Present(); err == nil {
		t.Fatal("repeated presentation without draw accepted")
	}
	if err = s.Attach(9, 6); err != nil {
		t.Fatal(err)
	}
	if err = d.Present(); err == nil {
		t.Fatal("stale context accepted")
	}
	if _, p = s.Snapshot(); len(p) != 0 {
		t.Fatal("stale frame")
	}
}

func TestN12ActualGuestRenderProgram(t *testing.T) {
	elf, e := n12TestELF(t)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	const w, h = 8, 6
	if e = s.Attach(w, h); e != nil {
		t.Fatal(e)
	}
	b, e := newN12TestBackend(w, h)
	if e != nil {
		t.Fatal(e)
	}
	d, e := NewRenderDevice(s, b)
	if e != nil {
		b.Close()
		t.Fatal(e)
	}
	defer d.Close()
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.SetRenderDevice(d); e != nil {
		t.Fatal(e)
	}
	im, e := g.LoadELF(elf)
	if e != nil {
		t.Fatal(e)
	}
	entry := im.ExportedSymbols["render_program_probe"]
	if entry == 0 {
		t.Fatal("missing program probe")
	}
	names := []string{"glCreateShader", "glShaderSource", "glCompileShader", "glGetShaderiv", "glCreateProgram", "glAttachShader", "glLinkProgram", "glGetProgramiv", "glUseProgram", "glGenBuffers", "glBindBuffer", "glBufferData", "glVertexAttribPointer", "glEnableVertexAttribArray", "glDrawArrays", "glClearColor", "glClear", "glDeleteBuffers", "glDeleteShader", "glDeleteProgram", "eglSwapBuffers"}
	table, e := g.allocate(uint64(len(names) * 8))
	if e != nil {
		t.Fatal(e)
	}
	for i, n := range names {
		if e = g.memory.WriteUint(table+uint64(i*8), 8, g.stub(n)); e != nil {
			t.Fatal(e)
		}
	}
	result, e := g.Call(entry, []uint64{table, renderDisplay, renderWindow}, nil)
	if e != nil || result != 1 {
		t.Fatalf("programmable draw: return=%d err=%v", result, e)
	}
	state, p := s.Snapshot()
	if state.Sequence != 1 || len(p) != w*h*4 {
		t.Fatal(state, len(p))
	}
	green, blue := 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			want := []byte{0, 0, 255, 255}
			if x < w/2 {
				want = []byte{0, 255, 0, 255}
				green++
			} else {
				blue++
			}
			i := (y*w + x) * 4
			if !bytes.Equal(p[i:i+4], want) {
				t.Fatalf("pixel %d,%d = %v want %v", x, y, p[i:i+4], want)
			}
		}
	}
	t.Logf("N12 programmable guest frame %dx%d sequence=%d green=%d blue=%d", w, h, state.Sequence, green, blue)
	if out := os.Getenv("APKC_N12_PROGRAM_PNG"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, &image.NRGBA{Pix: p, Stride: w * 4, Rect: image.Rect(0, 0, w, h)})
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	// An intentionally malformed shader must report the driver's actual failure.
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatal(name, e)
		}
		return v
	}
	id := call("glCreateShader", 0x8b31)
	src := []byte("#version 300 es\ninvalid shader;\x00")
	pSrc, e := g.allocate(uint64(len(src)))
	if e != nil {
		t.Fatal(e)
	}
	if e = g.memory.Write(pSrc, src); e != nil {
		t.Fatal(e)
	}
	if e = g.memory.WriteUint(table, 8, pSrc); e != nil {
		t.Fatal(e)
	}
	call("glShaderSource", id, 1, table, 0)
	call("glCompileShader", id)
	call("glGetShaderiv", id, 0x8b81, table+8)
	v, e := g.memory.ReadUint(table+8, 4)
	if e != nil || v != 0 {
		t.Fatal("invalid shader compiled", v, e)
	}
	call("glGetShaderInfoLog", id, 16, table+16, table+24)
	v, e = g.memory.ReadUint(table+16, 4)
	if e != nil || v == 0 || v > 15 {
		t.Fatal("incorrect truncated driver log", v, e)
	}
	if c, e := g.memory.ReadUint(table+24+v, 1); e != nil || c != 0 {
		t.Fatal("unterminated log", c, e)
	}
	call("glDeleteShader", id)
	if _, e = g.Call(g.stub("glBufferData"), []uint64{0x8892, maxGuestMemoryOperation + 1, 0, 0x88e4}, nil); e == nil {
		t.Fatal("oversized buffer accepted")
	}
}
