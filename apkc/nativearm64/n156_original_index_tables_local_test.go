package nativearm64

import (
	"encoding/binary"
	"math/rand"
	"testing"
)

// Entire original conversion and reordering block, including scalar tails.
func TestN156OriginalIndexTablesLocal(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry = 0x1406b38
	const end = 0x1406c40
	code := elf[entry-0x4000 : end-0x4000]
	for n := 1; n <= 64; n++ {
		for sample := 0; sample < 8; sample++ {
			rng := rand.New(rand.NewSource(int64(n*101 + sample)))
			perm := rng.Perm(n)
			ptrs := make([]byte, n*8)
			vals := make([]byte, n*4)
			table := make([]byte, 0x600)
			for i, p := range perm {
				binary.LittleEndian.PutUint64(ptrs[i*8:], 0x2000+uint64(p*4))
			}
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint32(vals[i*4:], rng.Uint32())
			}
			m := NewMemory()
			for a, b := range map[uint64][]byte{entry: code, 0x1000: ptrs, 0x2000: vals, 0x3000: table} {
				if e := m.Map(a, b); e != nil {
					t.Fatal(e)
				}
			}
			c := NewCPU(m)
			c.PC = entry
			c.X[19] = 0x3000
			c.X[22] = 0x2000
			c.X[24] = uint64(n)
			c.X[25] = uint64(n)
			c.X[26] = 0x1000
			for steps := 0; c.PC != end; steps++ {
				if steps > 10000 {
					t.Fatalf("n=%d timeout pc=%x", n, c.PC)
				}
				if e := c.step(); e != nil {
					t.Fatalf("n=%d sample=%d %v", n, sample, e)
				}
			}
			for i, p := range perm {
				if a := binary.LittleEndian.Uint32(table[0x104+4*i:]); a != uint32(p) {
					t.Fatalf("forward n=%d i=%d got=%d want=%d", n, i, a, p)
				}
				if a := binary.LittleEndian.Uint32(table[0x208+4*p:]); a != uint32(i) {
					t.Fatalf("inverse n=%d i=%d got=%d want=%d", n, i, a, i)
				}
				if a, b := binary.LittleEndian.Uint32(table[4*i:]), binary.LittleEndian.Uint32(vals[4*p:]); a != b {
					t.Fatalf("reordered n=%d i=%d got=%x want=%x", n, i, a, b)
				}
			}
		}
	}
	t.Log("512 cases: forward, inverse and sorted arrays exact for lengths 1..64")
}

// The immediately following predecessor/successor lookup, preserving the
// original branch and conditional-select instructions and signed comparisons.
func TestN156OriginalIndexNeighboursLocal(t *testing.T) {
	elf := loadN156OriginalGodot(t)
	const entry = 0x1406c60
	const end = 0x1406cf8
	code := elf[entry-0x4000 : end-0x4000]
	for n := 1; n <= 62; n++ {
		for sample := 0; sample < 8; sample++ {
			rng := rand.New(rand.NewSource(int64(n*103 + sample)))
			vals := make([]int32, n+2)
			data := make([]byte, (n+2)*4)
			table := make([]byte, 0x600)
			for i := range vals {
				vals[i] = int32(rng.Intn(256)) - 32
				binary.LittleEndian.PutUint32(data[i*4:], uint32(vals[i]))
			}
			limit := int32(180 + sample*7)
			binary.LittleEndian.PutUint32(table[0x508:], uint32(limit))
			m := NewMemory()
			for a, b := range map[uint64][]byte{entry: code, 0x2000: data, 0x3000: table} {
				if e := m.Map(a, b); e != nil {
					t.Fatal(e)
				}
			}
			c := NewCPU(m)
			c.PC = entry
			c.X[19] = 0x3000
			c.X[22] = 0x2000
			c.X[23] = uint64(n)
			for steps := 0; c.PC != end; steps++ {
				if steps > 100000 {
					t.Fatalf("n=%d timeout pc=%x", n, c.PC)
				}
				if e := c.step(); e != nil {
					t.Fatalf("n=%d sample=%d %v", n, sample, e)
				}
			}
			for i := 0; i < n; i++ {
				lower, upper := int32(0), limit
				lowIdx, highIdx := 0, 1
				cur := vals[i+2]
				for j, v := range vals[:i+2] {
					if v > lower && v < cur {
						lower = v
						lowIdx = j
					}
					if v < upper && v > cur {
						upper = v
						highIdx = j
					}
				}
				if a := binary.LittleEndian.Uint32(table[0x408+4*i:]); a != uint32(lowIdx) {
					t.Fatalf("n=%d i=%d low=%d want=%d", n, i, a, lowIdx)
				}
				if a := binary.LittleEndian.Uint32(table[0x30c+4*i:]); a != uint32(highIdx) {
					t.Fatalf("n=%d i=%d high=%d want=%d", n, i, a, highIdx)
				}
			}
		}
	}
	t.Log("496 cases: signed predecessor/successor tables exact for lengths 1..62")
}
