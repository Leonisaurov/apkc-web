package nativearm64

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// LDPSW sign extends both 32-bit loads to 64-bit registers. Exercise each
// addressing mode, signed displacement, SP base and discarded destination.
func TestN156LDPSW(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n mov x23,sp\n")
	values := []uint32{0, 1, 0x7fffffff, 0x80000000, 0x80000001, 0xfffffffe, 0xffffffff}
	for _, mode := range []uint32{1, 2, 3} {
		for _, disp := range []int{-16, 0, 16} {
			for _, rn := range []int{10, 31} {
				for _, rt2 := range []int{6, 31} {
					for _, a := range values {
						for _, b := range values {
							const base = 0x2040
							addr := base
							if mode != 1 {
								addr += disp
							}
							memory := make([]byte, 128)
							binary.LittleEndian.PutUint32(memory[addr-0x2000:], a)
							binary.LittleEndian.PutUint32(memory[addr-0x2000+4:], b)
							w := uint32(0x68400000) | mode<<23 | uint32(disp/4&127)<<15 | uint32(rt2)<<10 | uint32(rn)<<5 | 5
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], w)
							m := NewMemory()
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							if e := m.Map(0x2000, memory); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.X[10] = base
							c.SP = base
							c.X[5] = 0x123456789abcdef
							c.X[6] = 0xfedcba987654321
							c.N = true
							c.C = true
							c.QC = true
							if e := c.step(); e != nil {
								t.Fatalf("%08x: %v", w, e)
							}
							wantA, wantB := uint64(int64(int32(a))), uint64(int64(int32(b)))
							if rt2 == 31 {
								wantB = 0xfedcba987654321
							}
							wantDelta := 0
							if mode != 2 {
								wantDelta = disp
							}
							baseAfter := c.X[10]
							if rn == 31 {
								baseAfter = c.SP
							}
							if c.X[5] != wantA || c.X[6] != wantB || baseAfter != uint64(base+wantDelta) || !c.N || !c.C || !c.QC || c.Z || c.VFlag {
								t.Fatalf("%08x values %08x,%08x got %016x,%016x base=%#x want %016x,%016x base=%#x", w, a, b, c.X[5], c.X[6], baseAfter, wantA, wantB, base+wantDelta)
							}
							for _, v := range []uint64{c.X[5], c.X[6], baseAfter - base} {
								var q [8]byte
								binary.LittleEndian.PutUint64(q[:], v)
								got = append(got, q[:]...)
							}
							// The input occupies the effective address. For pre/signed offset modes
							// set the base to input-disp; post-index begins at input.
							asm.WriteString(" mov x24,x19\n")
							if mode != 1 && disp != 0 {
								if disp > 0 {
									fmt.Fprintf(&asm, " sub x24,x24,#%d\n", disp)
								} else {
									fmt.Fprintf(&asm, " add x24,x24,#%d\n", -disp)
								}
							}
							asm.WriteString(" ldr x6,=0xfedcba987654321\n")
							if rn == 31 {
								asm.WriteString(" mov sp,x24\n")
							} else {
								asm.WriteString(" mov x10,x24\n")
							}
							fmt.Fprintf(&asm, " .inst %#08x\n", w)
							if rn == 31 {
								asm.WriteString(" mov x25,sp\n mov sp,x23\n")
							} else {
								asm.WriteString(" mov x25,x10\n")
							}
							asm.WriteString(" sub x25,x25,x24\n stp x5,x6,[x20],#16\n str x25,[x20],#8\n add x19,x19,#16\n")
							fmt.Fprintf(&data, " .word %#x,%#x,0,0\n", a, b)
						}
					}
				}
			}
		}
	}
	// Use a literal pool within reach by emitting a single constant construction
	// instead of thousands of literal references in the generated oracle.
	text := strings.ReplaceAll(asm.String(), " ldr x6,=0xfedcba987654321\n", " movz x6,#0x4321\n movk x6,#0x8765,lsl #16\n movk x6,#0xcba9,lsl #32\n movk x6,#0x0fed,lsl #48\n")
	asm.Reset()
	asm.WriteString(text)
	t.Logf("%d cases, %d bytes", len(got)/24, len(got))
	checkHalvingOracle(t, "LDPSW", got, &asm, &data)
}
