package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"strings"
	"testing"
)

// Unmodified FreeType popcount block: four vector loads, CNT, twelve
// UADDLPs, UZP1, ADD, ADDV, and the final store and scalar move.
func TestN156OriginalPopcount(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x3f818cc
	const end = 0x3f81934
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[0x3f818ec-entry:]) != 0x6e202800 {
		t.Fatal("original UADDLP offset changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,objects\n")
	for i := 0; i < 32; i++ {
		obj := bytes.Repeat([]byte{0xa5}, 88)
		for j := 0; j < 64; j++ {
			switch i {
			case 0:
				obj[8+j] = 0
			case 1:
				obj[8+j] = 255
			default:
				obj[8+j] = byte(i*37 + j*13 + j*j)
			}
		}
		fmt.Fprint(&data, " .byte ")
		for j, v := range obj {
			if j > 0 {
				fmt.Fprint(&data, ",")
			}
			fmt.Fprint(&data, v)
		}
		data.WriteByte('\n')
		t.Run(fmt.Sprintf("case%d", i), func(t *testing.T) {
			want := append([]byte(nil), obj...)
			count := 0
			for _, v := range want[8:72] {
				count += bits.OnesCount8(v)
			}
			binary.LittleEndian.PutUint32(want[:4], uint32(count))
			binary.LittleEndian.PutUint64(want[80:], uint64(count))
			m := NewMemory()
			if e := m.Map(entry, code); e != nil {
				t.Fatal(e)
			}
			if e := m.Map(0x10000, obj); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			c.PC, c.X[11] = entry, 0x10000
			for j := 0; j < len(code)/4; j++ {
				if e := c.step(); e != nil {
					t.Fatal(e)
				}
			}
			if c.PC != end || c.X[11] != uint64(count) {
				t.Fatal("scalar count", c.X[11], count)
			}
			binary.LittleEndian.PutUint64(obj[80:], c.X[11])
			if !bytes.Equal(obj, want) {
				t.Fatal("original popcount output differs", obj, want)
			}
			got = append(got, obj...)
		})
		asm.WriteString(" mov x11,x19\n bl original\n str x11,[x19,#80]\n add x19,x19,#88\n")
	}
	t.Logf("original popcount block %#x..%#x sha256=%x, %d cases, %d instructions", entry, end, sha256.Sum256(code), len(got)/88, len(got)/88*len(code)/4)
	if len(got) != 2816 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_POPCOUNT_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_POPCOUNT_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,objects\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal:\n", len(got))
		for _, v := range code {
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, " ret\n.data\n.balign 16\nobjects:\n%s", data.String())
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
