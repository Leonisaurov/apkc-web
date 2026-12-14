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

// Original FreeType block reached by Godot. It saves NZCV across a second
// comparison and restores it before CSEL. Only the enclosing object's
// memory and entry registers are supplied by the diagnostic.
func TestN156OriginalNZCV(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const entry = 0x3f711c4
	const end = 0x3f71248
	code := b[entry-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[0x3f711d0-entry:]) != 0xd53b420a || binary.LittleEndian.Uint32(code[0x3f7123c-entry:]) != 0xd51b420a {
		t.Fatal("original NZCV offsets changed")
	}
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,state\n adr x20,objects\n")
	for _, mode := range []uint64{0, 1, 2} {
		for _, flag := range []uint64{0, 1, 127, 255} {
			t.Run(fmt.Sprintf("%d/%d", mode, flag), func(t *testing.T) {
				m := NewMemory()
				obj := bytes.Repeat([]byte{0xa5}, 320)
				obj[0x12d], obj[0x12e] = 3, 0x77
				state := make([]byte, 256)
				state[0x60] = 23
				for addr, v := range map[uint64][]byte{entry: code, 0x10000: obj, 0x11000: state} {
					if e := m.Map(addr, v); e != nil {
						t.Fatal(e)
					}
				}
				c := NewCPU(m)
				c.PC = entry
				c.X[19], c.X[21] = 0x11000, 0x10000
				c.X[8], c.X[9], c.X[10], c.X[11], c.X[12] = 0x1234, 42, 55, mode, flag
				for i := 0; i < len(code)/4; i++ {
					if e := c.step(); e != nil {
						t.Fatal(e)
					}
				}
				wantFlags := uint64(4)
				if mode == 0 {
					wantFlags = 2
					if flag == 0 {
						wantFlags |= 4
					}
				}
				wantSelect := byte(0)
				if mode == 0 && flag != 0 {
					wantSelect = 1
				}
				wantMode := byte(0)
				if mode == 1 {
					wantMode = 1
				}
				if c.PC != end || c.X[10] != wantFlags<<28 || c.N || c.Z != (wantFlags&4 != 0) || c.C != (wantFlags&2 != 0) || c.VFlag || obj[0x23] != wantSelect || obj[0x63] != wantSelect || obj[0x22] != wantMode || binary.LittleEndian.Uint64(obj[0x50:]) != 0x10000 {
					t.Fatalf("original state mismatch flags=%#x bytes=%x", c.X[10], obj[0x20:0x24])
				}
				// Normalize only the self-pointer, which differs by load address.
				binary.LittleEndian.PutUint64(obj[0x50:], 0)
				binary.LittleEndian.PutUint64(obj[0x130:], c.X[10])
				binary.LittleEndian.PutUint64(obj[0x138:], wantFlags<<28)
				got = append(got, obj...)
			})
			fmt.Fprintf(&asm, " mov x21,x20\n mov w8,#0x1234\n mov w9,#42\n mov w10,#55\n mov w11,#%d\n mov w12,#%d\n bl original\n str xzr,[x21,#0x50]\n str x10,[x21,#0x130]\n mrs x26,nzcv\n str x26,[x21,#0x138]\n add x20,x20,#320\n", mode, flag)
			data.WriteString(" .fill 301,1,0xa5\n .byte 3,0x77\n .fill 17,1,0xa5\n")
		}
	}
	t.Logf("original NZCV block %#x..%#x sha256=%x, %d cases, %d instructions", entry, end, sha256.Sum256(code), len(got)/320, len(got)/320*len(code)/4)
	if len(got) != 3840 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_NZCV_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			for i := range got {
				if i >= len(want) || got[i] != want[i] {
					t.Fatalf("QEMU mismatch byte %d", i)
				}
			}
			t.Fatal("QEMU length mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_NZCV_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,objects\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal:\n", len(got))
		for _, v := range code {
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, " ret\n.data\n.balign 16\nstate: .zero 96\n .byte 23\n .zero 159\nobjects:\n%s", data.String())
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
