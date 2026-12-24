package nativearm64

import (
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// Independent per-bit oracle, covering every allocated immediate encoding.
func TestN156Bitfield(t *testing.T) {
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	for _, width := range []int{32, 64} {
		for opc, name := range []string{"SBFM", "BFM", "UBFM"} {
			t.Run(fmt.Sprintf("%d/%s", width, name), func(t *testing.T) {
				c := NewCPU(NewMemory())
				for r := 0; r < width; r++ {
					for s := 0; s < width; s++ {
						word := uint32(0x13000000) | uint32(opc)<<29 | uint32(r)<<16 | uint32(s)<<10 | 5<<5 | 4
						if width == 64 {
							word |= 0x80400000
						}
						for sample := 0; sample < 5; sample++ {
							src := []uint64{0, ^uint64(0), 0xaaaa5555cccc3333, 0x8000000080000000, uint64(r+1)*0x9e3779b97f4a7c15 ^ uint64(s+1)*0xbf58476d1ce4e5b9}[sample]
							old := uint64(0x123456789abcdef0) ^ uint64(sample)*0x1111111111111111
							var want uint64
							for j := 0; j < width; j++ {
								k := -1
								above := false
								if s >= r {
									if j <= s-r {
										k = j + r
									} else {
										above = true
									}
								} else {
									if j >= width-r && j <= width-r+s {
										k = j - (width - r)
									} else if j > width-r+s {
										above = true
									}
								}
								var bit uint64
								if k >= 0 {
									bit = (src >> k) & 1
								} else if opc == 1 {
									bit = (old >> j) & 1
								} else if opc == 0 && above {
									bit = (src >> s) & 1
								}
								want |= bit << j
							}
							c.X[4], c.X[5] = old, src
							c.N, c.Z, c.C, c.VFlag, c.QC = true, false, true, false, true
							handled, err := c.exec(word, name, 0)
							if err != nil || !handled || c.X[4] != want || c.X[5] != src || !c.N || c.Z || !c.C || c.VFlag || !c.QC {
								t.Fatalf("%08x sample %d got %016x want %016x handled=%v err=%v", word, sample, c.X[4], want, handled, err)
							}
							if sample == 4 {
								got = binary.LittleEndian.AppendUint64(got, c.X[4])
								fmt.Fprintf(&asm, " ldr x5,[x19],#8\n ldr x4,[x19],#8\n .inst %#x\n str x4,[x20],#8\n", word)
								fmt.Fprintf(&data, " .quad %#x,%#x\n", src, old)
							}
						}
					}
				}
			})
		}
	}
	if len(got) != 122880 {
		t.Fatalf("unexpected oracle size %d", len(got))
	}
	t.Logf("15360 encodings, 76800 source/destination cases")
	checkHalvingOracle(t, "BITFIELD", got, &asm, &data)
}
