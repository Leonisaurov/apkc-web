package nativearm64

import "testing"

// Model alternating instruction fetch and data accesses among many disjoint mappings.
// This benchmark measures lookup overhead, not game FPS.
func BenchmarkN156RegionLookup(b *testing.B) {
	for _, n := range []int{16, 128, 512} {
		name := map[int]string{16: "16", 128: "128", 512: "512"}[n]
		b.Run(name, func(b *testing.B) {
			m := NewMemory()
			for i := 0; i < n; i++ {
				if e := m.Map(0x100000+uint64(i)*0x2000, make([]byte, 4096)); e != nil {
					b.Fatal(e)
				}
			}
			code := uint64(0x100000 + (n-1)*0x2000)
			data := code - 0x2000
			var buf [4]byte
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				a := code + uint64(i&255)*4
				if i&7 == 0 {
					a = data + uint64(i&255)*4
				}
				if e := m.readWithProtection(a, buf[:], guestRead); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func TestN156RegionCacheSemantics(t *testing.T) {
	m := NewMemory()
	const a = uint64(0x10000)
	const b = a + 4096
	if e := m.Map(a, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := m.Map(b, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := m.WriteUint(b, 1, 0x34); e != nil {
		t.Fatal(e)
	}
	read := func(mem *Memory, p uint64, w uint64) {
		t.Helper()
		v, e := mem.ReadUint(p, 1)
		if e != nil || v != w {
			t.Fatal(p, v, e, w)
		}
	}
	read(m, b, 0x34)
	read(m, b|0xab00000000000000, 0x34)
	// A tagged alias cannot take precedence over a new direct mapping.
	const high = uint64(1) << 54
	read(m, b|high, 0x34)
	if e := m.Map(b|high, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := m.WriteUint(b|high, 1, 0x91); e != nil {
		t.Fatal(e)
	}
	read(m, b|high, 0x91)
	read(m, b, 0x34)
	// Adjacent zero-size access keeps the original first-match semantics.
	r, off, e := m.region(b, 0)
	if e != nil || r.base != a || off != 4096 {
		t.Fatal(r, off, e)
	}
	// Warm cache never bypasses read/write/execute protection.
	if e := m.Protect(b, 4096, guestRead); e != nil {
		t.Fatal(e)
	}
	read(m, b, 0x34)
	if e := m.WriteUint(b, 1, 0x42); e == nil {
		t.Fatal("write to read-only page")
	}
	var raw [4]byte
	if e := m.readWithProtection(b, raw[:], guestExecute); e == nil {
		t.Fatal("execute on non-executable page")
	}
	if e := m.Protect(b, 4096, guestAll); e != nil {
		t.Fatal(e)
	}
	clone, e := m.Clone()
	if e != nil {
		t.Fatal(e)
	}
	if e = clone.WriteUint(b, 1, 0x42); e != nil {
		t.Fatal(e)
	}
	read(clone, b, 0x42)
	read(m, b, 0x34)
	if e = m.Unmap(a, 4096); e != nil {
		t.Fatal(e)
	}
	read(m, b, 0x34)
	if e = m.Unmap(b, 4096); e != nil {
		t.Fatal(e)
	}
	if _, e = m.ReadUint(b, 1); e == nil {
		t.Fatal("unmapped stale cache hit")
	}
	if e = m.Map(b, make([]byte, 8192)); e != nil {
		t.Fatal(e)
	}
	read(m, b, 0)
	if e = m.WriteUint(b+4095, 1, 0x18); e != nil {
		t.Fatal(e)
	}
	read(m, b+4095, 0x18)
	if e = m.Protect(b+4096, 4096, 0); e != nil {
		t.Fatal(e)
	}
	if _, e = m.ReadUint(b+4095, 2); e == nil {
		t.Fatal("cross-page permission bypass")
	}
	if e = m.Unmap(b+4096, 4096); e != nil {
		t.Fatal(e)
	}
	if _, e = m.ReadUint(b+4095, 2); e == nil {
		t.Fatal("cross-mapping boundary bypass")
	}
	read(m, b+4095, 0x18)
}
