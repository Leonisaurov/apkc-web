package nativearm64

import (
	"bytes"
	"debug/elf"
	"os"
	"strings"
	"testing"
)

func TestLargeELFRealFixture(t *testing.T) {
	path := os.Getenv("APKC_LARGE_ELF_FIXTURE")
	if path == "" {
		t.Skip("set APKC_LARGE_ELF_FIXTURE to the compiled AArch64 fixture")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= int(maxImageSpan) {
		t.Fatalf("fixture unexpectedly small: %d", len(data))
	}
	g, err := NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.SetImageMemoryLimit(maxImageSpan); err != nil {
		t.Fatal(err)
	}
	before := len(g.memory.regions)
	if _, _, err = g.LoadLibrary("liblarge.so", data); err == nil || !strings.Contains(err.Error(), "memory budget") {
		t.Fatalf("small budget accepted: %v", err)
	}
	if len(g.memory.regions) != before || g.imageBytes != 0 || g.loaded["liblarge.so"] != nil {
		t.Fatal("rejected load changed mapped state")
	}
	g, err = NewGuest(34)
	if err != nil {
		t.Fatal(err)
	}
	image, version, err := g.LoadLibrary("liblarge.so", data)
	if err != nil {
		t.Fatal(err)
	}
	if version != 0x10006 {
		t.Fatalf("JNI_OnLoad=%#x", version)
	}
	got, err := g.Call(image.ExportedSymbols["Java_apkc_Large_probe"], nil, nil)
	if err != nil || got != 42 {
		t.Fatalf("constructor/JNI probe=%d, %v", got, err)
	}
	if uint64(len(image.Memory)) != g.imageBytes || g.imageBytes <= maxImageSpan {
		t.Fatalf("incorrect budget: %d", g.imageBytes)
	}
	second, version, err := g.LoadLibrary("liblarge.so", data)
	if err != nil || second != image || version != 0x10006 {
		t.Fatalf("repeat load: %v, %#x", err, version)
	}
	got, err = g.Call(image.ExportedSymbols["Java_apkc_Large_probe"], nil, nil)
	if err != nil || got != 42 {
		t.Fatalf("repeat initialization changed marker: %d, %v", got, err)
	}
	t.Logf("file=%d mapped=%d JNI=%#x probe=%d repeat=unchanged", len(data), g.imageBytes, version, got)
}

func TestLargeELFLayoutValidation(t *testing.T) {
	file := &elf.File{Progs: []*elf.Prog{{ProgHeader: elf.ProgHeader{Type: elf.PT_LOAD, Off: 0, Vaddr: 0, Filesz: 16, Memsz: 0x1000, Align: 0x1000}}}}
	p := file.Progs[0]
	for _, c := range []struct {
		name   string
		mutate func()
		want   string
	}{
		{"valid", func() {}, ""},
		{"filesz-memsz", func() { p.Filesz = 0x1001 }, "file range"},
		{"file-truncated", func() { p.Filesz = 65 }, "file range"},
		{"bad-align", func() { p.Align = 3 }, "alignment"},
		{"incongruent", func() { p.Vaddr = 1 }, "alignment"},
		{"overflow", func() { p.Vaddr = ^uint64(0) - 0xfff; p.Memsz = 0x1000 }, "overflows"},
		{"over-budget", func() { p.Memsz = 129 << 20 }, "memory budget"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p.ProgHeader = elf.ProgHeader{Type: elf.PT_LOAD, Filesz: 16, Memsz: 0x1000, Align: 0x1000}
			c.mutate()
			_, _, err := imageBounds(file, 64, imageBase, maxGuestImageMemory)
			if c.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q got %v", c.want, err)
			}
		})
	}
}

func TestLargeELFOriginalGodotLayout(t *testing.T) {
	path := os.Getenv("APKC_GODOT_ELF")
	if path == "" {
		t.Skip("set APKC_GODOT_ELF to original Godot ELF")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	low, high, err := imageBounds(f, uint64(len(data)), imageBase, maxGuestImageMemory)
	if err != nil {
		t.Fatal(err)
	}
	if high-low <= maxImageSpan {
		t.Fatalf("expected real image >64MiB: %d", high-low)
	}
	needed, err := neededLibraries(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("original file=%d mapped span=%d dependencies=%v", len(data), high-low, needed)
	// Strict resolution: no fabricated addresses or success for unavailable libraries.
	if _, err = loadAtVersionedWithLimit(data, imageBase, maxGuestImageMemory, nil); err == nil {
		t.Fatal("unexpected success with no resolver for original imports")
	} else {
		t.Logf("strict link stops: %v", err)
	}
}
