//go:build (js && wasm) || (linux && cgo && apkc_egl_lab)

package nativearm64

import "testing"

func TestN15ActualQueryObjects(t *testing.T) {
	if _, e := n12TestELF(t); e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	s := new(RenderSurface)
	if e = s.Attach(2, 2); e != nil {
		t.Fatal(e)
	}
	if e = g.OpenRenderSurface(s, newN12TestBackend); e != nil {
		t.Fatal(e)
	}
	defer g.CloseRenderSurface(s)
	p, e := g.allocate(1040)
	if e != nil {
		t.Fatal(e)
	}
	call := func(n string, a ...uint64) {
		t.Helper()
		if _, e := g.Call(g.stub(n), a, nil); e != nil {
			t.Fatal(n, e)
		}
	}
	write := func(a, v uint64) {
		t.Helper()
		if e := g.memory.WriteUint(a, 4, v); e != nil {
			t.Fatal(e)
		}
	}
	read := func(a uint64) uint64 {
		t.Helper()
		v, e := g.memory.ReadUint(a, 4)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	write(p, 0x12345678)
	write(p+1028, 0x87654321)
	for j := 0; j < 2; j++ {
		call("glGenQueries", 256, p+4)
		seen := map[uint64]bool{}
		for i := uint64(0); i < 256; i++ {
			v := read(p + 4 + i*4)
			if v == 0 || seen[v] {
				t.Fatal("invalid query name", i, v)
			}
			seen[v] = true
		}
		if read(p) != 0x12345678 || read(p+1028) != 0x87654321 {
			t.Fatal("query write corrupted guards")
		}
		call("glDeleteQueries", 256, p+4)
		call("glDeleteQueries", 256, p+4)
	}
	call("glGenQueries", 0, 0)
	call("glDeleteQueries", 0, 0)
	for _, args := range [][]uint64{{0xffffffff, p}, {4097, p}, {1, 0xfffffffffffffff0}} {
		if _, e := g.Call(g.stub("glGenQueries"), args, nil); e == nil {
			t.Fatal("invalid generation accepted", args)
		}
	}
	t.Log("N156 query objects: two actual batches of 256, unique nonzero names, deletion and memory guards passed")
}
