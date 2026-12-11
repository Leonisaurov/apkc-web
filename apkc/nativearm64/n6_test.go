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
