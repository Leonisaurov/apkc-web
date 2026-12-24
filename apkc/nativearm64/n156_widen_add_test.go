package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"testing"
)

func TestN156SIMDWidenAddSub(t *testing.T) {
	// Fixed per-register patterns include both sign boundaries, max values,
	// upper/lower-half differences and carries in already-wide operands.
	patterns := [3]Vector{
		{255, 255, 255, 255, 255, 255, 255, 127, 0, 0, 0, 128, 255, 255, 255, 255},
		{128, 127, 255, 0, 1, 128, 0, 128, 127, 128, 0, 255, 0, 0, 0, 128},
		{1, 255, 128, 127, 255, 255, 255, 255, 255, 0, 128, 1, 255, 255, 255, 127},
	}
	// The reference uses big integers and independent byte conversion,
	// not the interpreter's lane/sign helpers. QEMU can additionally verify
	// every result using independently assembled mnemonics.
	read := func(p []byte, signed bool) *big.Int {
		b := append([]byte(nil), p...)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		v := new(big.Int).SetBytes(b)
		if signed && b[0]&128 != 0 {
			v.Sub(v, new(big.Int).Lsh(big.NewInt(1), uint(8*len(b))))
		}
		return v
	}
	var got []byte
	for form := 0; form < 4; form++ {
		for u := 0; u < 2; u++ {
			for q := 0; q < 2; q++ {
				for size := 0; size < 3; size++ {
					for _, regs := range [][3]int{{0, 1, 2}, {0, 0, 1}, {0, 1, 0}, {0, 0, 0}, {2, 1, 1}} {
						rd, rn, rm := regs[0], regs[1], regs[2]
						word := uint32(0x0e200000 | form<<12 | u<<29 | q<<30 | size<<22 | rm<<16 | rn<<5 | rd)
						t.Run(fmt.Sprintf("%08x", word), func(t *testing.T) {
							m := NewMemory()
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], word)
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							for i, p := range patterns {
								c.V[i] = p
							}
							before := c.V
							width := 1 << size
							var want Vector
							for i := 0; i < 8/width; i++ {
								aoff, aw := q*8+i*width, width
								if form&1 != 0 {
									aoff, aw = i*width*2, width*2
								}
								boff := q*8 + i*width
								a := read(before[rn][aoff:aoff+aw], u == 0)
								b := read(before[rm][boff:boff+width], u == 0)
								if form&2 != 0 {
									a.Sub(a, b)
								} else {
									a.Add(a, b)
								}
								a.Mod(a, new(big.Int).Lsh(big.NewInt(1), uint(width*16)))
								for j := 0; j < width*2; j++ {
									want[i*width*2+j] = byte(a.Uint64())
									a.Rsh(a, 8)
								}
							}
							if e := c.step(); e != nil {
								t.Fatal(e)
							}
							if c.V[rd] != want {
								t.Fatalf("got %x want %x", c.V[rd], want)
							}
							for i, v := range before {
								if i != rd && c.V[i] != v {
									t.Fatalf("register %d modified", i)
								}
							}
							got = append(got, c.V[rd][:]...)
						})
					}
				}
			}
		}
	}
	if len(got) != 3840 {
		t.Fatalf("result bytes %d", len(got))
	}
	if path := os.Getenv("APKC_N156_WIDEN_ADD_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU output differs")
		}
	}
	c := NewCPU(NewMemory())
	c.V[0] = patterns[0]
	before := c.V
	if ok, e := c.execSIMDWidenAddSub(0x2ee11000, 0, 0, 1); !ok || e == nil || c.V != before {
		t.Fatal("reserved size did not reject without mutation", ok, e)
	}
}
