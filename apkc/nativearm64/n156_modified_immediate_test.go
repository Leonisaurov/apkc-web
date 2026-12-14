package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"
)

// All ordinary AdvSIMD modified immediate forms, including all immediate
// values, Q arrangements, logical read-modify-write and bitmask forms.
// FP16 (o2=1) is intentionally excluded from this architectural subset.
func TestN156ModifiedImmediate(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x20,outputs\n add x20,x20,:lo12:outputs\n")
	for q := 0; q < 2; q++ {
		for u := 0; u < 2; u++ {
			for cm := 0; cm < 16; cm++ {
				if q == 0 && u == 1 && cm == 15 {
					continue
				}
				for imm := 0; imm < 256; imm++ {
					var old, want Vector
					for i := range old {
						old[i] = byte(i*29 + imm*13)
					}
					n := 8 * (q + 1)
					width := 4
					var v uint64
					logical := cm < 12 && cm%2 == 1
					switch {
					case cm < 8:
						v = uint64(imm) << uint(cm/2*8)
					case cm < 12:
						width = 2
						v = uint64(imm) << uint((cm-8)/2*8)
					case cm < 14:
						v = (uint64(imm)+1)<<uint((cm-11)*8) - 1
					case cm == 14 && u == 0:
						width = 1
						v = uint64(imm)
					case cm == 14:
						width = 8
						for i := 0; i < 8; i++ {
							if imm>>i&1 != 0 {
								v |= 0xff << uint(i*8)
							}
						}
					case cm == 15:
						exp := 1 + (imm >> 4 & 3)
						if imm&64 != 0 {
							exp -= 4
						}
						f := math.Ldexp(1+float64(imm&15)/16, exp)
						if imm&128 != 0 {
							f = -f
						}
						if u == 0 {
							width = 4
							v = uint64(math.Float32bits(float32(f)))
						} else {
							width = 8
							v = math.Float64bits(f)
						}
					}
					for off := 0; off < n; off += width {
						value := v
						if logical {
							orig := readVectorLane(old, off, width)
							if u == 0 {
								value = orig | v
							} else {
								value = orig &^ v
							}
						} else if u == 1 && cm < 14 {
							value = ^v
						}
						writeVectorLane(&want, off, width, value)
					}
					w := uint32(0x0f000400 | q<<30 | u<<29 | cm<<12 | (imm>>5)<<16 | (imm&31)<<5 | 7)
					var code [4]byte
					binary.LittleEndian.PutUint32(code[:], w)
					m := NewMemory()
					if e := m.Map(0x1000, code[:]); e != nil {
						t.Fatal(e)
					}
					c := NewCPU(m)
					c.PC = 0x1000
					c.V[7] = old
					c.N = true
					c.C = true
					c.QC = true
					if e := c.step(); e != nil {
						t.Fatalf("word=%08x: %v", w, e)
					}
					if c.V[7] != want || !c.N || !c.C || !c.QC || c.Z || c.VFlag {
						t.Fatalf("word=%08x got=%x want=%x", w, c.V[7], want)
					}
					got = append(got, c.V[7][:]...)
					fmt.Fprintf(&asm, " ldr q7,[x19],#16\n .inst %#08x\n str q7,[x20],#16\n", w)
					fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(old[:8]), binary.LittleEndian.Uint64(old[8:]))
				}
			}
		}
	}
	t.Logf("%d cases, %d bytes", len(got)/16, len(got))
	checkHalvingOracle(t, "MODIFIED_IMM", got, &asm, &data)
}

func TestN156OriginalModifiedImmediate(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry = 0x186dc90
	const end = 0x186dcbc
	code := elf[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code) != 0x2f044400 || binary.LittleEndian.Uint32(code[4:]) != 0x2f07e601 {
		t.Fatal("original block identity changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n sub sp,sp,#64\n")
	for sample := 0; sample < 32; sample++ {
		output := bytes.Repeat([]byte{byte(sample + 0x40)}, 32)
		want := append([]byte(nil), output...)
		stack := make([]byte, 32)
		binary.LittleEndian.PutUint32(stack[4:], uint32(sample*0x1020304))
		binary.LittleEndian.PutUint64(want, 0x7f7fffff7f7fffff)
		binary.LittleEndian.PutUint64(want[8:], 0x7f7fffff7f7fffff)
		binary.LittleEndian.PutUint64(want[16:], 0xffffffff00000000)
		clear(want[28:32])
		m := NewMemory()
		for a, b := range map[uint64][]byte{entry: code, 0x1000: output, 0x2000: stack} {
			if e := m.Map(a, b); e != nil {
				t.Fatal(e)
			}
		}
		c := NewCPU(m)
		c.PC = entry
		c.X[0] = 0x1000
		c.X[29] = 0x2010
		for steps := 0; c.PC != end; steps++ {
			if steps >= 40 {
				t.Fatal("original block timeout")
			}
			if e := c.step(); e != nil {
				t.Fatal(e)
			}
		}
		if !bytes.Equal(output, want) || c.X[24] != 0x1000 || c.X[1] != 0x2000 || c.X[8] != uint64(uint32(sample*0x1020304)) {
			t.Fatalf("sample %d got=%x want=%x x8=%x", sample, output, want, c.X[8])
		}
		got = append(got, output...)
		fmt.Fprintf(&asm, " ldr q7,[x19],#16\n str q7,[x20]\n ldr q7,[x19],#16\n str q7,[x20,#16]\n ldr q7,[x19],#16\n str q7,[sp]\n mov x0,x20\n add x29,sp,#16\n")
		for i := 0; i < len(code); i += 4 {
			fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[i:]))
		}
		asm.WriteString(" add x20,x20,#32\n")
		for i := 0; i < 32; i += 16 {
			initial := bytes.Repeat([]byte{byte(sample + 0x40)}, 16)
			fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(initial[:8]), binary.LittleEndian.Uint64(initial[8:]))
		}
		fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(stack[:8]), binary.LittleEndian.Uint64(stack[8:16]))
	}
	t.Logf("32 cases, %d bytes, original block SHA256=%x", len(got), sha256.Sum256(code))
	checkHalvingOracle(t, "ORIGINAL_MODIFIED_IMM", got, &asm, &data)
}
