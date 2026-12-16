package nativearm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

// Exact signed and unsigned arithmetic supplies an independent reference.
func TestN156CarryArithmetic(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19, inputs\n adr x20, outputs\n")
	for _, width := range []int{32, 64} {
		modulus := new(big.Int).Lsh(big.NewInt(1), uint(width))
		half := new(big.Int).Rsh(new(big.Int).Set(modulus), 1)
		mask := new(big.Int).Sub(new(big.Int).Set(modulus), big.NewInt(1)).Uint64()
		sign := half.Uint64()
		signed := func(v uint64) *big.Int {
			r := new(big.Int).SetUint64(v & mask)
			if v&sign != 0 {
				r.Sub(r, modulus)
			}
			return r
		}
		pairs := [][2]uint64{{0, 0}, {0, 1}, {1, 0}, {mask, 0}, {mask, mask}, {sign - 1, 0}, {sign - 1, 1}, {sign, sign}, {sign, 1}, {sign, mask}, {sign - 1, mask}, {0, mask}}
		for op, name := range []string{"adc", "adcs", "sbc", "sbcs"} {
			for carry := 0; carry < 2; carry++ {
				for i, p := range pairs {
					for _, r := range [][3]int{{9, 11, 10}, {0, 0, 1}, {1, 0, 1}, {31, 0, 1}, {3, 31, 1}, {3, 0, 31}} {
						rd, rn, rm := r[0], r[1], r[2]
						word := uint32(0x1a000000 | op<<29 | rd | rn<<5 | rm<<16)
						if width == 64 {
							word |= 1 << 31
						}
						a, b := p[0], p[1]
						if rn == 31 {
							a = 0
						}
						if rm == 31 {
							b = 0
						}
						u, v := new(big.Int).SetUint64(a), new(big.Int).SetUint64(b)
						s1, s2 := signed(a), signed(b)
						if op >= 2 {
							u.Sub(u, v)
							u.Sub(u, big.NewInt(int64(1-carry)))
							s1.Sub(s1, s2)
							s1.Sub(s1, big.NewInt(int64(1-carry)))
						} else {
							u.Add(u, v)
							u.Add(u, big.NewInt(int64(carry)))
							s1.Add(s1, s2)
							s1.Add(s1, big.NewInt(int64(carry)))
						}
						result := new(big.Int).Mod(new(big.Int).Set(u), modulus).Uint64()
						// CMP XZR,XZR => NZCV=0110; ADDS XZR,XZR,XZR => 0100.
						flags := uint64(4 + 2*carry)
						if op&1 != 0 {
							flags = 0
							if result&sign != 0 {
								flags |= 8
							}
							if result == 0 {
								flags |= 4
							}
							if op < 2 && u.Cmp(modulus) >= 0 || op >= 2 && u.Sign() >= 0 {
								flags |= 2
							}
							if s1.Cmp(half) >= 0 || s1.Cmp(new(big.Int).Neg(half)) < 0 {
								flags |= 1
							}
						}
						if rd == 31 {
							result = 0
						}
						t.Run(fmt.Sprintf("%08x/c%d/%d", word, carry, i), func(t *testing.T) {
							m := NewMemory()
							var code [4]byte
							binary.LittleEndian.PutUint32(code[:], word)
							if e := m.Map(0x1000, code[:]); e != nil {
								t.Fatal(e)
							}
							c := NewCPU(m)
							c.PC = 0x1000
							c.SP = 0x9876543210
							for j := range c.X {
								c.X[j] = uint64(j) + 0x1234567800000000
							}
							if rn != 31 {
								c.X[rn] = a
								if width == 32 {
									c.X[rn] |= 0xfedcba9800000000
								}
							}
							if rm != 31 {
								c.X[rm] = b
								if width == 32 {
									c.X[rm] |= 0x1234567800000000
								}
							}
							before := c.X
							c.Z = true
							c.C = carry != 0
							if e := c.step(); e != nil {
								t.Fatal(e)
							}
							actual := uint64(0)
							if rd != 31 {
								actual = c.X[rd]
							}
							f := uint64(0)
							if c.N {
								f |= 8
							}
							if c.Z {
								f |= 4
							}
							if c.C {
								f |= 2
							}
							if c.VFlag {
								f |= 1
							}
							if actual != result || f != flags {
								t.Fatalf("got %x NZCV=%x want %x NZCV=%x", actual, f, result, flags)
							}
							for j, x := range before {
								if j != rd && x != c.X[j] {
									t.Fatalf("X%d modified", j)
								}
							}
							if c.SP != 0x9876543210 {
								t.Fatal("SP modified")
							}
							var out [16]byte
							binary.LittleEndian.PutUint64(out[:8], actual)
							binary.LittleEndian.PutUint64(out[8:], f)
							got = append(got, out[:]...)
						})
						// Load through scratch registers even when an architectural operand is ZR.
						fmt.Fprintln(&asm, " ldp x24,x25,[x19],#16")
						if rn != 31 {
							fmt.Fprintf(&asm, " mov x%d,x24\n", rn)
						}
						if rm != 31 {
							fmt.Fprintf(&asm, " mov x%d,x25\n", rm)
						}
						if carry == 1 {
							fmt.Fprintln(&asm, " cmp xzr,xzr")
						} else {
							fmt.Fprintln(&asm, " adds xzr,xzr,xzr")
						}
						reg := func(n int) string {
							prefix := "x"
							if width == 32 {
								prefix = "w"
							}
							if n == 31 {
								return prefix + "zr"
							}
							return fmt.Sprintf("%s%d", prefix, n)
						}
						fmt.Fprintf(&asm, " %s %s,%s,%s\n", name, reg(rd), reg(rn), reg(rm))
						dst := fmt.Sprintf("x%d", rd)
						if rd == 31 {
							dst = "xzr"
						}
						fmt.Fprintf(&asm, " mrs x26,nzcv\n lsr x26,x26,#28\n stp %s,x26,[x20],#16\n", dst)
						fmt.Fprintf(&data, " .quad %#x,%#x\n", a, b)
					}
				}
			}
		}
	}
	if len(got) != 18432 {
		t.Fatalf("result bytes %d", len(got))
	}
	if p := os.Getenv("APKC_N156_CARRY_ORACLE"); p != "" {
		want, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got, want) {
			for i := range got {
				if i >= len(want) || got[i] != want[i] {
					t.Fatalf("QEMU differs at byte %d (case %d)", i, i/16)
				}
			}
			t.Fatal("length mismatch")
		}
	}
	if p := os.Getenv("APKC_N156_CARRY_ASM"); p != "" {
		fmt.Fprintf(&asm, " mov x0,#1\n adr x1,outputs\n mov x2,#%d\n mov x8,#64\n svc #0\n mov x0,#0\n mov x8,#93\n svc #0\n.section .rodata\n.balign 16\ninputs:\n%s.bss\n.balign 16\noutputs: .skip %d\n", len(got), data.String(), len(got))
		if e := os.WriteFile(p, []byte(asm.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
