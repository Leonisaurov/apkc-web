package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func TestN156SIMDMultipleStructures(t *testing.T) {
	type tc struct {
		word                                        uint32
		load                                        bool
		rn, rt, count, inter, width, elem, post, rm int
	}
	cases := []tc{}
	for _, load := range []bool{false, true} {
		for _, a := range [][3]int{{1, 1, 7}, {2, 1, 10}, {3, 1, 6}, {4, 1, 2}, {2, 2, 8}, {3, 3, 4}, {4, 4, 0}} {
			for q := 0; q < 2; q++ {
				for sz := 0; sz < 4; sz++ {
					if q == 0 && sz == 3 && a[1] != 1 {
						continue
					}
					for _, form := range [][3]int{{0, 8, 0}, {1, 31, 31}, {1, 9, 10}} {
						w := uint32(0x0c000000 | q<<30 | form[0]<<23 | form[2]<<16 | a[2]<<12 | sz<<10 | form[1]<<5 | 30)
						if load {
							w |= 1 << 22
						}
						cases = append(cases, tc{w, load, form[1], 30, a[0], a[1], 8 << q, 1 << sz, form[0], form[2]})
					}
				}
			}
		}
	}
	cases = append(cases, tc{0x4c008101, false, 8, 1, 2, 2, 16, 1, 0, 0})
	if len(cases) != 319 {
		t.Fatal(len(cases))
	}
	var results []byte
	for _, v := range cases {
		t.Run(fmt.Sprintf("%08x", v.word), func(t *testing.T) {
			m := NewMemory()
			var code [4]byte
			binary.LittleEndian.PutUint32(code[:], v.word)
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			const addr uint64 = 0x2010
			data := bytes.Repeat([]byte{0xa5}, 96)
			if v.load {
				for i := 0; i < 64; i++ {
					data[16+i] = byte(3*i + 11)
				}
			}
			if e := m.Map(addr-16, data); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = 0x1000
			c.SP = addr
			c.X[8] = addr
			c.X[9] = addr
			c.X[10] = 96
			c.N = true
			c.C = true
			for i := 0; i < 4; i++ {
				for j := 0; j < 16; j++ {
					c.V[(v.rt+i)&31][j] = byte(i*37 + j*7 + 9)
				}
			}
			before := c.V
			want := before
			expected := append([]byte(nil), data...)
			x := c.X
			for i := 0; i < v.count; i++ {
				if v.load {
					want[(v.rt+i)&31] = Vector{}
				}
				for j := 0; j < v.width; j += v.elem {
					off := i*v.width + j
					if v.inter != 1 {
						off = j*v.count + i*v.elem
					}
					if v.load {
						copy(want[(v.rt+i)&31][j:j+v.elem], data[16+off:16+off+v.elem])
					} else {
						copy(expected[16+off:16+off+v.elem], before[(v.rt+i)&31][j:j+v.elem])
					}
				}
			}
			delta := uint64(0)
			if v.post != 0 {
				delta = uint64(v.width * v.count)
				if v.rm != 31 {
					delta = 96
				}
			}
			wantSP := addr
			if v.rn == 31 {
				wantSP += delta
			} else {
				x[v.rn] += delta
			}
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
			if c.V != want || c.SP != wantSP || c.X != x || !c.N || c.Z || !c.C || c.VFlag {
				t.Fatal("register or flags mismatch", c.SP, wantSP)
			}
			got := make([]byte, 96)
			if e := m.Read(addr-16, got); e != nil || !bytes.Equal(got, expected) {
				t.Fatal("memory mismatch", e, got, expected)
			}
			if v.load {
				for i := 0; i < 4; i++ {
					results = append(results, c.V[(v.rt+i)&31][:]...)
				}
			} else {
				results = append(results, got[16:80]...)
			}
			var d [8]byte
			binary.LittleEndian.PutUint64(d[:], delta)
			results = append(results, d[:]...)
		})
	}
	if path := os.Getenv("APKC_N156_STRUCT_ORACLE"); path != "" {
		p, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(results, p) {
			for i := range results {
				if i >= len(p) || results[i] != p[i] {
					t.Fatalf("QEMU structure mismatch at case %d byte %d", i/72, i%72)
				}
			}
			t.Fatal("QEMU length mismatch", len(results), len(p))
		}
		t.Logf("QEMU full structure exact: %d bytes", len(results))
	}
}

func TestN156SIMDStructureMemoryProtection(t *testing.T) {
	// Store straddling adjacent mappings, with a fault in the second mapping.
	m := NewMemory()
	var code [4]byte
	binary.LittleEndian.PutUint32(code[:], 0x4c9f8101) // st2 {v1.16b,v2.16b},[x8],#32
	if e := m.Map(0x1000, code[:]); e != nil {
		t.Fatal(e)
	}
	if e := m.Map(0x2000, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := m.Map(0x3000, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	if e := m.Protect(0x3000, 4096, guestRead); e != nil {
		t.Fatal(e)
	}
	c := NewCPU(m)
	c.PC = 0x1000
	c.X[8] = 0x2ff0
	for i := 0; i < 16; i++ {
		c.V[1][i] = byte(i + 1)
		c.V[2][i] = byte(i + 17)
	}
	if e := c.step(); e == nil || c.X[8] != 0x2ff0 {
		t.Fatal("accepted protected store or updated base", e, c.X[8])
	}
	var b [16]byte
	if e := m.Read(0x2ff0, b[:]); e != nil || b != [16]byte{} {
		t.Fatal("partially mutated before protection fault", e, b)
	}
	if e := m.Protect(0x3000, 4096, guestAll); e != nil {
		t.Fatal(e)
	}
	c.PC = 0x1000
	if e := c.step(); e != nil || c.X[8] != 0x3010 {
		t.Fatal(e, c.X[8])
	}
	var p [16]byte
	if e := m.Read(0x2ff0, b[:]); e != nil {
		t.Fatal(e)
	}
	if e := m.Read(0x3000, p[:]); e != nil {
		t.Fatal(e)
	}
	all := append(b[:], p[:]...)
	for i := 0; i < 16; i++ {
		if all[2*i] != byte(i+1) || all[2*i+1] != byte(i+17) {
			t.Fatal("bad cross-region store", all)
		}
	}
}
