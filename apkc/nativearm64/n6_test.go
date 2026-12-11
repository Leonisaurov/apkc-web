package nativearm64

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ajinasokan/apkc/internal/arm64asm"
)

// Keep a fixed-size trace only in the explicit diagnostic test. Log instruction
// addresses, registers, and guest import labels, not guest application data.
func TestN6RealProfileTrace(t *testing.T) {
	p := os.Getenv("APKC_N3_REAL_PROFILE")
	if p == "" {
		t.Skip("set official API26 system profile")
	}
	raw, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	profile, e := NewAndroidGuestSystemProfileFromArchive(raw)
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.SetAndroidSystemProfile(profile); e != nil {
		t.Fatal(e)
	}
	const capacity = 192
	var ring [capacity]string
	var seq uint64
	var prev [31]uint64
	var prevPC uint64
	g.cpu.traceInstruction = func(c *CPU, w uint32, stub bool) {
		var text strings.Builder
		fmt.Fprintf(&text, "pc=%#x ", c.PC)
		for name, img := range g.loaded {
			if c.PC >= img.Base+img.MinVAddr && c.PC < img.Base+img.MaxVAddr {
				fmt.Fprintf(&text, "%s+%#x ", name, c.PC-img.Base)
				break
			}
		}
		if stub {
			for name, a := range g.stubs {
				if a == c.PC {
					fmt.Fprintf(&text, "IMPORT %s ", name)
					break
				}
			}
			fmt.Fprintf(&text, "x0=%#x x1=%#x x2=%#x x3=%#x ", c.X[0], c.X[1], c.X[2], c.X[3])
		} else {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], w)
			i, e := arm64asm.Decode(b[:])
			if e == nil {
				fmt.Fprintf(&text, "%08x %s ", w, i.String())
			} else {
				fmt.Fprintf(&text, "%08x ", w)
			}
		}
		for i, v := range c.X {
			if v != prev[i] {
				fmt.Fprintf(&text, "x%d=%#x ", i, v)
			}
		}
		if c.PC == prevPC {
			fmt.Fprintf(&text, "repeat ")
		}
		prevPC = c.PC
		prev = c.X
		ring[seq%capacity] = text.String()
		seq++
	}
	data, e := profile.OpenLibrary("libOpenSLES.so")
	if e != nil {
		t.Fatal(e)
	}
	_, _, loadErr := g.LoadLibraryWithResolver("libOpenSLES.so", data, func(n string) ([]byte, error) { return nil, fmt.Errorf("unexpected APK dependency %s", n) })
	initialized := 0
	for _, done := range g.initDone {
		if done {
			initialized++
		}
	}
	t.Logf("N6 GRAPH mapped=%d initialized=%d bytes=%d instructions=%d error=%v", len(g.loaded), initialized, g.imageBytes, g.InstructionCount(), loadErr)
	start := uint64(0)
	if seq > capacity {
		start = seq - capacity
	}
	for i := start; i < seq; i++ {
		t.Logf("TRACE %d %s", i, ring[i%capacity])
	}
}

func TestN6HeapCABI(t *testing.T) {
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		v, e := g.Call(g.stub(name), args, nil)
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		return v
	}
	a, b := call("malloc", 0), call("calloc", 0, 32)
	if a == 0 || b == 0 || a == b || g.heapAllocs[a] < 16 || g.heapAllocs[b] < 16 {
		t.Fatalf("zero blocks %#x %#x", a, b)
	}
	call("free", a)
	call("free", b)
	p := call("malloc", 64)
	if e = g.memory.WriteUint(p, 8, 0x1122334455667788); e != nil {
		t.Fatal(e)
	}
	if q := call("realloc", p, ^uint64(0)); q != 0 {
		t.Fatalf("oversize realloc %#x", q)
	}
	if v, e := g.memory.ReadUint(p, 8); e != nil || v != 0x1122334455667788 || g.heapAllocs[p] != 64 {
		t.Fatalf("failed realloc lost payload %#x %v", v, e)
	}
	if n, e := g.memory.ReadUint(g.errnoAddress, 4); e != nil || n != 12 {
		t.Fatalf("errno %d %v", n, e)
	}
	if q := call("calloc", ^uint64(0), 2); q != 0 {
		t.Fatalf("overflow calloc %#x", q)
	}
	q := call("realloc", p, 2<<20)
	if q == 0 || g.heapAllocs[p] != 0 {
		t.Fatalf("realloc %#x", q)
	}
	if v, e := g.memory.ReadUint(q, 8); e != nil || v != 0x1122334455667788 {
		t.Fatalf("realloc lost payload %#x %v", v, e)
	}
	call("free", q)
	r := call("calloc", 2, 1<<20)
	if r == 0 {
		t.Fatal("calloc >1MiB failed")
	}
	for _, off := range []uint64{0, 4095, 4096, (2 << 20) - 8} {
		if v, e := g.memory.ReadUint(r+off, 8); e != nil || v != 0 {
			t.Fatalf("calloc not zero at %d: %#x %v", off, v, e)
		}
	}
	call("free", r)
	t.Log("zero-sized allocations unique; ENOMEM and overflow; failed realloc preserves contents; 2MiB calloc cleared reused data")
}

// Reproduce the exact UDIV/MSUB remainder from libandroidfw's hash table.
// MSUB X11,X13,X20,X11 yielded -4 instead of 4 on N5.
func TestN6MultiplySubtract(t *testing.T) {
	cases := []struct {
		name                   string
		word                   uint32
		left, right, acc, want uint64
	}{
		{"original MSUB", 0x9b008000, 0x1379cccc, 5, 0x61610000, 4},
		{"MSUB x", 0x9b008000, 7, 9, 100, 37},
		{"MSUB w", 0x1b008000, 7, 9, 100, 37},
		{"MSUB wraps", 0x9b008000, 7, 9, 2, ^uint64(60)},
		{"MSUB w wraps", 0x1b008000, 7, 9, 2, 0xffffffc3},
		{"MADD x", 0x9b000000, 7, 9, 100, 163},
		{"MADD w wraps", 0x1b000000, 0xffffffff, 2, 7, 5},
		{"SMSUBL signed", 0x9b208000, 0xffffffff, 5, 100, 105},
		{"SMADDL signed", 0x9b200000, 0xffffffff, 5, 100, 95},
		{"UMSUBL unsigned", 0x9ba08000, 0xffffffff, 5, 0x500000000, 5},
		{"UMADDL unsigned", 0x9ba00000, 0xffffffff, 5, 100, 0x50000005f},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// destination X0/W0, operand registers 1,2, accumulator 3
			var code [8]byte
			binary.LittleEndian.PutUint32(code[:4], tc.word|(2<<16)|(3<<10)|(1<<5))
			binary.LittleEndian.PutUint32(code[4:], 0xd65f03c0)
			m := NewMemory()
			if e := m.Map(0x1000, code[:]); e != nil {
				t.Fatal(e)
			}
			c := NewCPU(m)
			v, e := c.Call(0x1000, 0x1008, 0x8000, []uint64{0, tc.left, tc.right, tc.acc}, nil)
			if e != nil || v != tc.want {
				t.Fatalf("got %#x want %#x err %v", v, tc.want, e)
			}
		})
	}
}
