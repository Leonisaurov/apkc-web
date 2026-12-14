package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Original worker block containing four scalar CMGT instructions, EXT,
// BIT/BIF/BSL and lane insertions. Its entry registers are supplied by the
// diagnostic, rather than executing the enclosing resource-loading function.
func TestN156OriginalCompareSelect(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x13e0774
	const end = 0x13e07b0
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[8:]) != 0x5ee43410 {
		t.Fatal("original CMGT offset changed")
	}
	m := NewMemory()
	if e := m.Map(entry, code); e != nil {
		t.Fatal(e)
	}
	inputs := [][2]int64{{-1, 0}, {0, -1}, {1, 1}, {-9223372036854775808, 9223372036854775807}, {9223372036854775807, -9223372036854775808}, {-2, -1}, {-1, -2}, {0, 0}, {5, 3}, {3, 5}, {-9223372036854775808, -9223372036854775808}, {9223372036854775807, 9223372036854775807}}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for i := range inputs {
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			c := NewCPU(m)
			c.PC = entry
			var in [5]Vector
			var p [4][2]int64
			for j := 0; j < 4; j++ {
				p[j] = inputs[(i+j*3)%len(inputs)]
				binary.LittleEndian.PutUint64(in[j][:8], uint64(p[j][0]))
				binary.LittleEndian.PutUint64(in[j][8:], uint64(p[j][1]))
			}
			copy(in[4][:8], in[0][8:])
			copy(in[4][8:], in[0][:8])
			for j, v := range in {
				c.V[j] = v
				fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[:8]), binary.LittleEndian.Uint64(v[8:]))
			}
			c.N, c.Z, c.C, c.VFlag = true, false, true, false
			for j := 0; j < len(code)/4; j++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if c.PC != end {
				t.Fatal("unexpected PC", c.PC)
			}
			if !c.N || c.Z || !c.C || c.VFlag {
				t.Fatal("NZCV changed")
			}
			want := [2]Vector{}
			binary.LittleEndian.PutUint64(want[0][:8], uint64(max(p[1][0], p[1][1])))
			binary.LittleEndian.PutUint64(want[0][8:], uint64(max(p[0][0], p[0][1])))
			binary.LittleEndian.PutUint64(want[1][:8], uint64(min(p[3][0], p[3][1])))
			binary.LittleEndian.PutUint64(want[1][8:], uint64(min(p[2][0], p[2][1])))
			if c.V[0] != want[0] || c.V[1] != want[1] {
				t.Fatalf("got %x %x want %x", c.V[0], c.V[1], want)
			}
			got = append(got, c.V[0][:]...)
			got = append(got, c.V[1][:]...)
		})
		asm.WriteString(" ldp q0,q1,[x19],#32\n ldp q2,q3,[x19],#32\n ldr q4,[x19],#16\n bl original\n stp q0,q1,[x20],#32\n")
	}
	t.Logf("original worker block %#x..%#x sha256=%x, %d cases, %d instructions", entry, end, sha256.Sum256(code), len(inputs), len(inputs)*len(code)/4)
	if len(got) != 384 {
		t.Fatalf("result length %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_SELECT_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("QEMU mismatch: %x != %x", got, want)
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_SELECT_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal:\n", len(got))
		for _, v := range code {
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, " ret\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
