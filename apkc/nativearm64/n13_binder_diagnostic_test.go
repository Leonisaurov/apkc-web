package nativearm64

import (
	"strings"
	"testing"
)

func TestN13BinderWriteReadDiagnostic(t *testing.T) {
	g, err := NewGuest(26)
	if err != nil {
		t.Fatal(err)
	}
	header, commands := probeHeap+0x100, probeHeap+0x200
	for i, value := range []uint64{72, 0, commands, 256, 0, probeHeap + 0x400} {
		if err := g.memory.WriteUint(header+uint64(i*8), 8, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, field := range []struct{ off, val uint64 }{{0, 0x630c}, {4, 0x40406300}, {8, 7}, {24, 0x1234}, {28, 0x10}} {
		if err := g.memory.WriteUint(commands+field.off, 4, field.val); err != nil {
			t.Fatal(err)
		}
	}
	got := describeGuestBinderWriteRead(g.memory, header)
	for _, want := range []string{"write_size=72 write_consumed=0 read_size=256 read_consumed=0", "BC=0x630c", "BC=0x40406300 handle=7 code=0x1234 flags=0x10"} {
		if !strings.Contains(got, want) {
			t.Fatalf("diagnostic %q lacks %q", got, want)
		}
	}
	// The diagnostic cannot consume a transaction or mutate the header.
	if n, err := g.memory.ReadUint(header+8, 8); err != nil || n != 0 {
		t.Fatalf("write_consumed=%d err=%v", n, err)
	}
	if err := g.memory.WriteUint(header, 8, 8); err != nil {
		t.Fatal(err)
	}
	if got := describeGuestBinderWriteRead(g.memory, header); !strings.Contains(got, "invalid command") {
		t.Fatalf("truncated transaction: %s", got)
	}
	if err := g.memory.WriteUint(header+8, 8, 9); err != nil {
		t.Fatal(err)
	}
	if got := describeGuestBinderWriteRead(g.memory, header); !strings.Contains(got, "invalid bounds") {
		t.Fatalf("malformed consumed count: %s", got)
	}
	if got := describeGuestBinderWriteRead(g.memory, ^uint64(0)); !strings.Contains(got, "invalid header") {
		t.Fatalf("overflow header: %s", got)
	}
}
