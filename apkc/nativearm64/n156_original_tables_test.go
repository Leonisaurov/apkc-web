package nativearm64

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
)

// The original call sites 0x1427d44 and 0x1427d48 invoke these two routines
// without arguments. They generate adjacent global ASTC lookup tables.
// This runs the unmodified machine code, not a replacement for startup.
func TestN156OriginalPartitionTables(t *testing.T) {
	b := loadN156OriginalGodot(t)
	m := NewMemory()
	for _, r := range []struct {
		addr uint64
		data []byte
	}{
		{0x3cc000, b[0x3cc000:0x3d4000]},
		{0x1423000, b[0x141f000:0x1420000]},
		{0x41e5000, make([]byte, 0xc000)},
		{0x2000000, make([]byte, 0x10000)},
	} {
		if e := m.Map(r.addr, r.data); e != nil {
			t.Fatal(e)
		}
	}
	c := NewCPU(m)
	c.MaxSteps = 10_000_000
	var all []byte
	for _, r := range []struct {
		entry, output uint64
		size          int
	}{{0x14233a8, 0x41e50b0, 8192}, {0x14237ac, 0x41e70b0, 36864}} {
		if _, _, e := c.CallWithFP(r.entry, 0x1500000, 0x2010000, nil, nil); e != nil {
			t.Fatalf("entry=%x steps=%d: %v", r.entry, c.Steps, e)
		}
		d := make([]byte, r.size)
		if e := m.Read(r.output, d); e != nil {
			t.Fatal(e)
		}
		if bytes.Equal(d, make([]byte, len(d))) {
			t.Fatal("empty partition table")
		}
		all = append(all, d...)
		t.Logf("entry=%x steps=%d bytes=%d output=%x", r.entry, c.Steps, len(d), sha256.Sum256(d))
	}
	if path := os.Getenv("APKC_N156_PARTITION_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(all, want) {
			for i := 0; i < len(all) && i < len(want); i++ {
				if all[i] != want[i] {
					t.Fatalf("first difference at %d guest=%d QEMU=%d", i, all[i], want[i])
				}
			}
			t.Fatal("oracle size mismatch", len(all), len(want))
		}
		t.Logf("QEMU exact match %d bytes", len(want))
	}
	t.Logf("total output SHA256=%x", sha256.Sum256(all))
}

// Execute the final original weight table block starting with X8 set to the
// output base (the live register contract at the entry PC). No instruction
// inside the selected interval is changed. The test stops before the caller's
// epilogue, which belongs to the larger non-isolated function.
func TestN156OriginalWeightTable(t *testing.T) {
	b := loadN156OriginalGodot(t)
	m := NewMemory()
	for _, r := range []struct {
		addr uint64
		data []byte
	}{{0x3cc000, b[0x3cc000:0x3d4000]}, {0x1428de4, b[0x1424de4:0x1424ea4]}, {0x2200000, make([]byte, 4096)}} {
		if e := m.Map(r.addr, r.data); e != nil {
			t.Fatal(e)
		}
	}
	c := NewCPU(m)
	c.PC = 0x1428de4
	c.X[8] = 0x2200000
	for c.PC != 0x1428ea4 {
		if c.Steps >= 100000 {
			t.Fatal("isolated block instruction limit")
		}
		if e := c.step(); e != nil {
			t.Fatalf("step %d: %v", c.Steps, e)
		}
		c.Steps++
	}
	d := make([]byte, 512)
	if e := m.Read(0x2200cd0, d); e != nil {
		t.Fatal(e)
	}
	if flag, e := m.ReadUint(0x2200000, 1); e != nil || flag != 1 {
		t.Fatal("original flag", flag, e)
	}
	if bytes.Equal(d, make([]byte, len(d))) {
		t.Fatal("empty weight table")
	}
	if path := os.Getenv("APKC_N156_WEIGHT_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(d, want) {
			for i := 0; i < len(d) && i < len(want); i++ {
				if d[i] != want[i] {
					t.Fatalf("QEMU difference at %d: guest=%d qemu=%d", i, d[i], want[i])
				}
			}
			t.Fatal("weight table length mismatch")
		}
		t.Logf("QEMU exact match %d bytes", len(want))
	}
	t.Logf("weight table instructions=%d bytes=%d SHA256=%x", c.Steps, len(d), sha256.Sum256(d))
}
