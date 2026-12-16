package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestN156NZCV(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for f := uint64(0); f < 16; f++ {
		for _, reg := range []int{0, 10, 30, 31} {
			for _, msr := range []bool{false, true} {
				name, base := "mrs", uint32(0xd53b4200)
				if msr {
					name, base = "msr", 0xd51b4200
				}
				word := base | uint32(reg)
				input := uint64(0xabcdef0f0fffffff) | f<<28
				wantFlags := f << 28
				wantValue := wantFlags
				if msr {
					wantValue = input
					if reg == 31 {
						wantFlags = 0
					}
				}
				if reg == 31 {
					wantValue = 0
				}
				t.Run(fmt.Sprintf("%s/%d/%d", name, reg, f), func(t *testing.T) {
					m := NewMemory()
					var code [4]byte
					binary.LittleEndian.PutUint32(code[:], word)
					if e := m.Map(0x1000, code[:]); e != nil {
						t.Fatal(e)
					}
					c := NewCPU(m)
					c.PC, c.SP, c.TLS = 0x1000, 0x9876543210, 0x1234
					for i := range c.X {
						c.X[i] = uint64(i) + 0x8765432100000000
					}
					if reg != 31 {
						c.X[reg] = input
					}
					initial := f
					if msr {
						initial ^= 15
					}
					c.N, c.Z, c.C, c.VFlag = initial&8 != 0, initial&4 != 0, initial&2 != 0, initial&1 != 0
					before := c.X
					if e := c.step(); e != nil {
						t.Fatal(e)
					}
					v := uint64(0)
					if reg != 31 {
						v = c.X[reg]
					}
					flags := uint64(0)
					for i, b := range []bool{c.VFlag, c.C, c.Z, c.N} {
						if b {
							flags |= 1 << (28 + i)
						}
					}
					if v != wantValue || flags != wantFlags || c.SP != 0x9876543210 || c.TLS != 0x1234 || c.PC != 0x1004 {
						t.Fatalf("value=%#x flags=%#x want=%#x %#x", v, flags, wantValue, wantFlags)
					}
					for i, x := range before {
						if (i != reg || msr) && c.X[i] != x {
							t.Fatalf("unexpected X%d mutation", i)
						}
					}
					var row [16]byte
					binary.LittleEndian.PutUint64(row[:8], v)
					binary.LittleEndian.PutUint64(row[8:], flags)
					got = append(got, row[:]...)
				})
				regName := fmt.Sprintf("x%d", reg)
				if reg == 31 {
					regName = "xzr"
				}
				initial := f
				if msr {
					initial ^= 15
				}
				fmt.Fprintf(&asm, " ldp x24,x25,[x19],#16\n msr nzcv,x25\n mov %s,x24\n", regName)
				if msr {
					fmt.Fprintf(&asm, " msr nzcv,%s\n", regName)
				} else {
					fmt.Fprintf(&asm, " mrs %s,nzcv\n", regName)
				}
				fmt.Fprintf(&asm, " mrs x26,nzcv\n stp %s,x26,[x20],#16\n", regName)
				fmt.Fprintf(&data, " .quad %#x,%#x\n", input, initial<<28)
			}
		}
	}
	if len(got) != 2048 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_NZCV_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU result differs")
		}
	}
	if p := os.Getenv("APKC_N156_NZCV_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
