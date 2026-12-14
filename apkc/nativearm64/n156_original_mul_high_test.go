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

// Actual WebP decode block reached by the worker while reading the main
// menu's background texture. Includes both SQDMULH instructions and store.
func TestN156OriginalMulHigh(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x1ec5968
	const end = 0x1ec5990
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code) != 0x4e61b4a4 || binary.LittleEndian.Uint32(code[16:]) != 0x4e60b485 || binary.LittleEndian.Uint32(code[len(code)-4:]) != 0x3c810583 {
		t.Fatal("original block identity changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for sample := 0; sample < 64; sample++ {
		var v [6]Vector
		for i := range v {
			for j := range v[i] {
				v[i][j] = byte(sample*37 + i*61 + j*19 + j*j)
			}
		}
		if sample == 0 {
			for i := range v {
				for j := 1; j < 16; j += 2 {
					v[i][j] = 128
					v[i][j-1] = 0
				}
			}
		}
		// Independently evaluate the sequence in lane types rather than calling
		// the emulator's SIMD arithmetic, shift or logical handlers.
		var product, shifted, high, expected Vector
		for j := 0; j < 16; j += 2 {
			a := int64(int16(binary.LittleEndian.Uint16(v[5][j:])))
			b := int64(int16(binary.LittleEndian.Uint16(v[1][j:])))
			p, _ := mulHighReference(a, b, 16, false)
			binary.LittleEndian.PutUint16(product[j:], uint16(p))
		}
		for j := 0; j < 16; j++ {
			product[j] += v[3][j]
		}
		for j := 0; j < 16; j += 2 {
			p := uint16(product[j]) << 8
			binary.LittleEndian.PutUint16(shifted[j:], p)
			a := int64(int16(p))
			b := int64(int16(binary.LittleEndian.Uint16(v[0][j:])))
			p2, _ := mulHighReference(a, b, 16, false)
			binary.LittleEndian.PutUint16(high[j:], uint16(p2))
		}
		for j := 0; j < 16; j += 4 {
			p := binary.LittleEndian.Uint32(high[j:]) >> 8
			binary.LittleEndian.PutUint32(high[j:], p)
		}
		for j := 0; j < 16; j++ {
			shifted[j] += high[j]
		}
		for j := 0; j < 16; j += 2 {
			expected[j] = shifted[j+1]
			expected[j+1] = v[3][j+1]
		}
		t.Run(fmt.Sprint(sample), func(t *testing.T) {
			m := NewMemory()
			if e := m.Map(entry, code); e != nil {
				t.Fatal(e)
			}
			output := make([]byte, 16)
			if e := m.Map(0x1000, output); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC = entry
			c.X[12] = 0x1000
			for i := range v {
				c.V[i] = v[i]
			}
			for j := 0; j < len(code)/4; j++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if c.PC != end || c.X[12] != 0x1010 || !bytes.Equal(output, expected[:]) || c.V[3] != expected {
				t.Fatalf("original output got %x want %x", output, expected)
			}
			got = append(got, output...)
		})
		for _, i := range []int{0, 1, 3, 5} {
			fmt.Fprintf(&asm, " ldr q%d,[x19],#16\n", i)
			fmt.Fprintf(&data, " .quad %#x,%#x\n", binary.LittleEndian.Uint64(v[i][:8]), binary.LittleEndian.Uint64(v[i][8:]))
		}
		asm.WriteString(" mov x12,x20\n msr fpsr,xzr\n")
		for j := 0; j < len(code); j += 4 {
			fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[j:]))
		}
		asm.WriteString(" mov x20,x12\n")
	}
	t.Logf("original WebP block %#x..%#x sha256=%x, %d cases, %d instructions", entry, end, sha256.Sum256(code), len(got)/16, len(got)/16*len(code)/4)
	if p := os.Getenv("APKC_N156_ORIGINAL_MUL_HIGH_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU mismatch in original WebP block")
		}
		t.Log("QEMU exact match")
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_MUL_HIGH_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
