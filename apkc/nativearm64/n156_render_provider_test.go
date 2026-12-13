package nativearm64

import (
	"debug/elf"
	"strings"
	"testing"
)

func TestN156UnsupportedGraphicsProvider(t *testing.T) {
	for _, strict := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "strict"}[strict], func(t *testing.T) {
			g, e := NewGuest(26)
			if e != nil {
				t.Fatal(e)
			}
			const name = "glBeginTransformFeedback"
			const provider = "libGLESv3.so"
			const addr = 0x15100000
			// Real mapped instruction sequence distinguishes accidental execution from explicit trap.
			if e = g.memory.Map(addr, []byte{0x20, 0, 0x80, 0xd2, 0xc0, 3, 0x5f, 0xd6}); e != nil {
				t.Fatal(e)
			}
			image := func(lib string) *Image {
				return &Image{SONAME: lib, Base: addr, MaxVAddr: 0x1000, ExportedSymbols: map[string]uint64{name: addr}, DynamicSymbols: map[SymbolVersion]DynamicSymbol{{Name: name}: {Address: addr, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL}}}
			}
			g.loaded[provider] = image(provider)
			if strict {
				g.systemProfile = &AndroidGuestSystemProfile{version: 2, libraries: map[string][]byte{provider: {1}}}
			}
			current := &pendingGuestLibrary{name: "libclient.so", needed: []string{provider}}
			req := ImportRequirement{Name: name, Type: elf.STT_FUNC, Library: provider}
			resolve := func() uint64 {
				t.Helper()
				v, ok, e := g.resolveLibraryImport(current, req, nil)
				if e != nil || !ok {
					t.Fatal(v, ok, e)
				}
				return v
			}
			if v := resolve(); v != addr {
				t.Fatal("non-bridge binding changed", v)
			}
			g.PrepareRenderBridge()
			v := resolve()
			if v == addr {
				t.Fatal("unavailable graphics fell through")
			}
			if _, e = g.Call(v, nil, nil); e == nil || !strings.Contains(e.Error(), provider+":"+name) {
				t.Fatal(e)
			}
			p, e := g.allocate(64)
			if e != nil {
				t.Fatal(e)
			}
			if e = g.memory.Write(p, append([]byte(name), 0)); e != nil {
				t.Fatal(e)
			}
			g.globalLibraries = []string{provider}
			got, e := g.Call(g.stub("dlsym"), []uint64{0, p}, nil)
			if e != nil || got != v {
				t.Fatal(got, v, e)
			}
			// Same symbol in an unrelated application ELF must keep the real definition.
			other := "libexample.so"
			g.loaded[other] = image(other)
			current.needed = []string{other}
			req.Library = other
			if v := resolve(); v != addr {
				t.Fatal("non-graphics provider intercepted", v)
			}
			g.globalLibraries = []string{other}
			got, e = g.Call(g.stub("dlsym"), []uint64{0, p}, nil)
			if e != nil || got != addr {
				t.Fatal(got, e)
			}
		})
	}
}
