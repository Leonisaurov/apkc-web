package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"
)

// Execute the complete straight-line block following the observed FMINNM
// failure. Inputs are deterministic finite binary fractions; all V registers
// and the complete written stack range are compared with a separate lane model.
// The generated standalone AArch64 program also supports a QEMU comparison.
func TestN156OriginalVectorLayout(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry, end = 0x2d16cbc, 0x2d16d5c
	code := elf[entry-0x4000 : end-0x4000]
	if len(code) != 160 || binary.LittleEndian.Uint32(code) != 0x0eb0c400 || binary.LittleEndian.Uint32(code[156:]) != 0x3c9a03a2 {
		t.Fatal("original block changed")
	}
	var got []byte
	var asm, data, arenas strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adrp x19,inputs\n add x19,x19,:lo12:inputs\n adrp x21,outputs\n add x21,x21,:lo12:outputs\n")
	for sample := 0; sample < 64; sample++ {
		var regs [32]Vector
		for r := range regs {
			for i := 0; i < 4; i++ {
				f := float32((sample*11+r*7+i*13)%65-32) / 4
				binary.LittleEndian.PutUint32(regs[r][i*4:], math.Float32bits(f))
			}
		}
		arena := make([]byte, 0x600)
		for i := range arena {
			arena[i] = 0xa5
		}
		for _, off := range []int{0x20, 0x40, 0x2c0} {
			for i := 0; i < 4; i++ {
				f := float32((sample*5+off+i*3)%31-15) / 2
				binary.LittleEndian.PutUint32(arena[off+i*4:], math.Float32bits(f))
			}
		}
		wantRegs := regs
		wantArena := append([]byte(nil), arena...)
		// This reference uses direct slice copies, float32 arithmetic and per-lane
		// masks, independent of the instruction decoder and memory implementation.
		fp := func(r, i int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(wantRegs[r][i*4:])) }
		arithmetic := func(rd, rn, rm, n int, op string) {
			var v Vector
			for i := 0; i < n; i++ {
				a, b := fp(rn, i), fp(rm, i)
				var f float32
				switch op {
				case "min":
					f = a
					if b < a {
						f = b
					}
				case "sub":
					f = a - b
				case "add":
					f = a + b
				case "mul":
					f = a * b
				case "gt":
					if a > b {
						binary.LittleEndian.PutUint32(v[i*4:], 0xffffffff)
					}
					continue
				}
				binary.LittleEndian.PutUint32(v[i*4:], math.Float32bits(f))
			}
			wantRegs[rd] = v
		}
		bif := func(rd, rn, rm, n int) {
			var v Vector
			for i := 0; i < n; i++ {
				v[i] = wantRegs[rd][i]&wantRegs[rm][i] | wantRegs[rn][i]&^wantRegs[rm][i]
			}
			wantRegs[rd] = v
		}
		rev := func(rd, rn int) {
			var v Vector
			for i := 0; i < 4; i++ {
				copy(v[i*4:i*4+4], wantRegs[rn][(i^1)*4:(i^1)*4+4])
			}
			wantRegs[rd] = v
		}
		zip := func(rd, rn, rm, n, high int) {
			var v Vector
			for i := 0; i < n/2; i++ {
				off := (i + high*n/2) * 4
				copy(v[i*8:i*8+4], wantRegs[rn][off:off+4])
				copy(v[i*8+4:i*8+8], wantRegs[rm][off:off+4])
			}
			wantRegs[rd] = v
		}
		load := func(rd, off, n int) { var v Vector; copy(v[:n], wantArena[off:off+n]); wantRegs[rd] = v }
		store := func(r, off, n int) { copy(wantArena[off:off+n], wantRegs[r][:n]) }
		arithmetic(0, 0, 16, 2, "min")
		arithmetic(1, 1, 16, 2, "min")
		arithmetic(17, 4, 2, 2, "gt")
		rev(18, 3)
		arithmetic(5, 5, 1, 2, "sub")
		bif(2, 4, 17, 8)
		arithmetic(4, 7, 0, 2, "sub")
		zip(3, 3, 18, 4, 0)
		rev(7, 5)
		zip(2, 2, 2, 4, 0)
		zip(4, 4, 4, 4, 0)
		arithmetic(3, 6, 3, 4, "mul")
		zip(5, 5, 7, 4, 0)
		zip(7, 1, 0, 2, 0)
		zip(0, 1, 0, 2, 1)
		arithmetic(2, 6, 2, 4, "mul")
		arithmetic(6, 4, 3, 4, "gt")
		var neg Vector
		for i := 0; i < 2; i++ {
			binary.LittleEndian.PutUint32(neg[i*4:], binary.LittleEndian.Uint32(wantRegs[7][i*4:])^0x80000000)
		}
		wantRegs[1] = neg
		bif(3, 4, 6, 16)
		arithmetic(4, 5, 2, 4, "gt")
		load(6, 0x2c0, 8)
		arithmetic(1, 1, 0, 2, "sub")
		arithmetic(0, 21, 0, 2, "add")
		store(6, 0x490, 8)
		wantRegs[6] = wantRegs[21]
		arithmetic(3, 3, 16, 4, "min")
		bif(2, 5, 4, 16)
		load(4, 0x2c8, 4)
		arithmetic(1, 20, 1, 2, "add")
		copy(wantRegs[6][8:], wantRegs[20][:8])
		store(4, 0x498, 4)
		load(4, 0x20, 16)
		arithmetic(5, 3, 2, 4, "gt")
		store(4, 0x480, 16)
		load(4, 0x40, 16)
		store(0, 0x460, 8)
		store(1, 0x468, 8)
		store(6, 0x450, 16)
		bif(2, 3, 5, 16)
		store(4, 0x470, 16)
		store(2, 0x4a0, 16)
		m := NewMemory()
		if e := m.Map(entry, code); e != nil {
			t.Fatal(e)
		}
		if e := m.Map(0x8000, arena); e != nil {
			t.Fatal(e)
		}
		c := NewCPU(m)
		c.PC = entry
		c.V = regs
		c.X[8], c.X[9], c.X[20], c.X[29] = 0x8020, 0x8040, 0x8100, 0x8500
		for c.PC < end {
			if e := c.step(); e != nil {
				t.Fatalf("sample %d: %v", sample, e)
			}
		}
		if c.PC != end {
			t.Fatalf("unexpected PC %#x", c.PC)
		}
		for r := range regs {
			if c.V[r] != wantRegs[r] {
				t.Fatalf("sample %d v%d got=%x want=%x", sample, r, c.V[r], wantRegs[r])
			}
			got = append(got, c.V[r][:]...)
		}
		actual := make([]byte, len(arena))
		if e := m.Read(0x8000, actual); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(actual, wantArena) {
			for i := range actual {
				if actual[i] != wantArena[i] {
					t.Fatalf("sample %d memory %#x got=%02x want=%02x", sample, i, actual[i], wantArena[i])
				}
			}
		}
		got = append(got, actual[0x450:0x4b0]...)
		for r, v := range regs {
			fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n", r)
			fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
		}
		fmt.Fprintf(&asm, " adrp x23,arena%d\n add x23,x23,:lo12:arena%d\n add x8,x23,#0x20\n add x9,x23,#0x40\n add x20,x23,#0x100\n add x29,x23,#0x500\n", sample, sample)
		for i := 0; i < len(code); i += 4 {
			fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[i:]))
		}
		for r := range regs {
			fmt.Fprintf(&asm, " str q%d,[x21],#16\n", r)
		}
		asm.WriteString(" add x23,x23,#0x400\n")
		for i := 0x450; i < 0x4b0; i += 16 {
			fmt.Fprintf(&asm, " ldp x10,x11,[x23,#%d]\n stp x10,x11,[x21],#16\n", i-0x400)
		}
		// The arena itself is distinct for each sample and initialized exactly.
		fmt.Fprintf(&arenas, ".balign 16\narena%d:\n", sample)
		for i := 0; i < len(arena); i += 16 {
			fmt.Fprintf(&arenas, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(arena[i:]), binary.LittleEndian.Uint64(arena[i+8:]))
		}
	}
	data.WriteString(".data\n")
	data.WriteString(arenas.String())
	t.Logf("64 original 40-instruction blocks; %d exact output bytes", len(got))
	checkHalvingOracle(t, "ORIGINAL_VECTOR_LAYOUT", got, &asm, &data)
}
