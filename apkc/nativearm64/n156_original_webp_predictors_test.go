package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

// Two neighboring original WebP predictor loops, including their register
// setup, vector loads, dependent pixels, loop branches and stores. We stop
// before the indirect dispatch to the scalar tail, using a multiple of four.
func TestN156OriginalWebPPredictors(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	var got []byte
	var asm, data strings.Builder
	asm.WriteString(".text\n.global _start\n_start:\n adr x19,inputs\n adr x20,outputs\n")
	const pixels = 8
	for _, spec := range []struct {
		mode       int
		entry, end uint64
		first      uint32
	}{{11, 0x1ec54dc, 0x1ec55a8, 0xd1001068}, {12, 0x1ec55dc, 0x1ec5684, 0xd1001068}} {
		code := elf[spec.entry-0x4000 : spec.end-0x4000]
		if binary.LittleEndian.Uint32(code) != spec.first {
			t.Fatal("original loop changed")
		}
		t.Logf("mode %d original %#x..%#x sha256=%x", spec.mode, spec.entry, spec.end, sha256.Sum256(code))
		for sample := 0; sample < 64; sample++ {
			residual := make([]byte, pixels*4)
			top := make([]byte, (pixels+1)*4)
			want := make([]byte, (pixels+1)*4)
			// Mix extremes, patterned and pseudo-random pixels (stable across runs).
			state := uint32(sample + 1)
			for _, v := range [][]byte{residual, top, want[:4]} {
				for i := range v {
					state = 1664525*state + 1013904223
					v[i] = byte(state >> 24)
					if sample < 8 {
						v[i] = []byte{0, 1, 127, 128, 254, 255}[(i+sample)%6]
					}
				}
			}
			abs := func(x int) int {
				if x < 0 {
					return -x
				}
				return x
			}
			for p := 0; p < pixels; p++ {
				left, above, diag := want[p*4:p*4+4], top[(p+1)*4:(p+2)*4], top[p*4:p*4+4]
				chooseTop := false
				if spec.mode == 11 {
					a, b := 0, 0
					for j := 0; j < 4; j++ {
						a += abs(int(above[j]) - int(diag[j]))
						b += abs(int(left[j]) - int(diag[j]))
					}
					chooseTop = a >= b
				}
				for j := 0; j < 4; j++ {
					pred := int(left[j])
					if spec.mode == 11 {
						if chooseTop {
							pred = int(above[j])
						}
					} else {
						pred += int(above[j]) - int(diag[j])
						if pred < 0 {
							pred = 0
						}
						if pred > 255 {
							pred = 255
						}
					}
					want[(p+1)*4+j] = byte(pred) + residual[p*4+j]
				}
			}
			t.Run(fmt.Sprintf("mode%d/%d", spec.mode, sample), func(t *testing.T) {
				m := NewMemory()
				out := make([]byte, len(want))
				copy(out, want[:4])
				for addr, b := range map[uint64][]byte{spec.entry: code, 0x1000: residual, 0x2000: top, 0x3000: out} {
					if e := m.Map(addr, b); e != nil {
						t.Fatal(e)
					}
				}
				c := NewCPU(m)
				c.PC = spec.entry
				c.X[0] = 0x1000
				c.X[1] = 0x2004
				c.X[2] = pixels
				c.X[3] = 0x3004
				for i := 0; c.PC != spec.end; i++ {
					if i > 1000 {
						t.Fatal("loop did not terminate")
					}
					if e := c.step(); e != nil {
						t.Fatal(e)
					}
				}
				if !bytes.Equal(out, want) {
					t.Fatalf("got %x want %x", out, want)
				}
				got = append(got, out...)
			})
			asm.WriteString(" mov x0,x19\n add x1,x19,#36\n mov x2,#8\n ldr w9,[x19,#68]\n str w9,[x20]\n add x3,x20,#4\n add x19,x19,#72\n")
			for i := 0; i < len(code); i += 4 {
				fmt.Fprintf(&asm, " .inst %#08x\n", binary.LittleEndian.Uint32(code[i:]))
			}
			asm.WriteString(" add x20,x20,#36\n")
			for _, v := range [][]byte{residual, top, want[:4]} {
				for j := 0; j < len(v); j += 4 {
					fmt.Fprintf(&data, " .word %#x\n", binary.LittleEndian.Uint32(v[j:]))
				}
			}
		}
	}
	if len(got) != 4608 {
		t.Fatalf("expected 128 cases, got %d bytes", len(got))
	}
	checkHalvingOracle(t, "ORIGINAL_WEBP_PREDICTORS", got, &asm, &data)
}
