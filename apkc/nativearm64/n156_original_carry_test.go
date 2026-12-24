package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

// Run the complete original 128-bit addition, subtraction and fixed-point multiplication leaf routines.
func TestN156OriginalWideArithmetic(t *testing.T) {
	b := loadN156OriginalGodot(t)
	const sub = 0x37782dc
	const add = 0x37782fc
	const mul = 0x3778314
	const end = 0x37783c4
	code := b[sub-0x4000 : end-0x4000]
	if binary.LittleEndian.Uint32(code[0x3778308-sub:]) != 0x9a0a0169 {
		t.Fatal("original ADC offset changed")
	}
	m := NewMemory()
	if e := m.Map(sub, code); e != nil {
		t.Fatal(e)
	}
	if e := m.Map(0x10000, make([]byte, 4096)); e != nil {
		t.Fatal(e)
	}
	vals := [][2]uint64{{0, 0}, {1, 0}, {^uint64(0), 0}, {^uint64(0), ^uint64(0)}, {0, 1}, {0, 1 << 63}, {^uint64(0), 1<<63 - 1}, {0x1234567890abcdef, 0xfedcba9876543210}}
	bigVal := func(v [2]uint64) *big.Int {
		return new(big.Int).Or(new(big.Int).Lsh(new(big.Int).SetUint64(v[1]), 64), new(big.Int).SetUint64(v[0]))
	}
	mod := new(big.Int).Lsh(big.NewInt(1), 128)
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	var steps uint64
	for _, op := range []struct {
		name  string
		entry uint64
	}{{"sub", sub}, {"add", add}, {"mul", mul}} {
		for i, a := range vals {
			for j, b := range vals {
				t.Run(fmt.Sprintf("%s/%d/%d", op.name, i, j), func(t *testing.T) {
					var raw [32]byte
					binary.LittleEndian.PutUint64(raw[:8], a[0])
					binary.LittleEndian.PutUint64(raw[8:16], a[1])
					binary.LittleEndian.PutUint64(raw[16:24], b[0])
					binary.LittleEndian.PutUint64(raw[24:], b[1])
					if e := m.Write(0x10010, raw[:]); e != nil {
						t.Fatal(e)
					}
					c := NewCPU(m)
					c.MaxSteps = 64
					if _, e := c.Call(op.entry, 0x4000000, 0x11000, []uint64{0x10000, 0x10010, 0x10020}, nil); e != nil {
						t.Fatal(e)
					}
					var out [16]byte
					if e := m.Read(0x10000, out[:]); e != nil {
						t.Fatal(e)
					}
					want := bigVal(a)
					switch op.name {
					case "add":
						want.Add(want, bigVal(b))
					case "sub":
						want.Sub(want, bigVal(b))
					case "mul":
						other := bigVal(b)
						if a[1]>>63 != 0 {
							want.Sub(want, mod)
						}
						if b[1]>>63 != 0 {
							other.Sub(other, mod)
						}
						negative := want.Sign()*other.Sign() < 0
						want.Mul(want.Abs(want), other.Abs(other))
						want.Add(want, new(big.Int).Lsh(big.NewInt(1), 63))
						want.Rsh(want, 64)
						if negative {
							want.Neg(want)
						}
					}
					want.Mod(want, mod)
					if binary.LittleEndian.Uint64(out[:8]) != want.Uint64() || binary.LittleEndian.Uint64(out[8:]) != want.Rsh(want, 64).Uint64() {
						t.Fatalf("wrong 128-bit result %x", out)
					}
					got = append(got, out[:]...)
					steps += c.Steps
				})
				fmt.Fprintf(&asm, " mov x0,x20\n mov x1,x19\n add x2,x19,#16\n bl original_%s\n add x19,x19,#32\n add x20,x20,#16\n", op.name)
				fmt.Fprintf(&data, " .quad %#x,%#x,%#x,%#x\n", a[0], a[1], b[0], b[1])
			}
		}
	}
	t.Logf("original routines %#x..%#x sha256=%x, %d cases, %d instructions", sub, end, sha256.Sum256(code), len(got)/16, steps)
	if len(got) != 3072 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_WIDE_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("QEMU mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_ORIGINAL_WIDE_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.balign 4\noriginal_sub:\n", len(got))
		for i, v := range code {
			if i == add-sub {
				asm.WriteString("original_add:\n")
			}
			if i == mul-sub {
				asm.WriteString("original_mul:\n")
			}
			fmt.Fprintf(&asm, " .byte %d\n", v)
		}
		fmt.Fprintf(&asm, ".section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
