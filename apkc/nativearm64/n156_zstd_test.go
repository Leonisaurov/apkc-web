package nativearm64

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"io"
	"os"
	"sort"
	"strings"
	"testing"
)

// Isolated diagnostic of the exact original native decompressor. This does not
// replace the normal Android loader or perform the app's initialization.
func TestN156OriginalZstdResources(t *testing.T) {
	b := loadN156OriginalGodot(t)
	refPath := os.Getenv("APKC_N156_ZSTD_ORACLE")
	if refPath == "" {
		t.Skip("set host zstd reference for exact resource comparison")
	}
	ref, e := os.ReadFile(refPath)
	if e != nil {
		t.Fatal(e)
	}
	g, e := NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	g.PrepareRenderBridge()
	img, e := loadAtVersionedWithLimit(b, g.nextBase, g.remainingImageMemory(), func(req ImportRequirement) (uint64, bool) {
		if a, ok := platformDataSymbolAddress(req.Name); ok {
			return a, true
		}
		if req.Binding == elf.STB_WEAK {
			return 0, true
		}
		// Unimplemented imports remain explicit fail-on-use guest stubs.
		return g.stub(req.Name), true
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = g.memory.MapImage(img); e != nil {
		t.Fatal(e)
	}
	g.image = img
	entry := img.ExportedSymbols["ZSTD_decompress"]
	if entry == 0 {
		t.Fatal("original ZSTD_decompress export missing")
	}
	z, e := zip.OpenReader(os.Getenv("APKC_N156_QUANT_APK"))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	const bs = 4096
	sp, e := g.allocate(2 * bs)
	if e != nil {
		t.Fatal(e)
	}
	dp, e := g.allocate(bs + 32)
	if e != nil {
		t.Fatal(e)
	}
	var names []string
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "assets/") || f.UncompressedSize64 < 16 {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		var header [4]byte
		_, e = io.ReadFull(r, header[:])
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		if string(header[:]) == "RSCC" {
			names = append(names, f.Name)
		}
	}
	sort.Strings(names)
	if len(names) != 18 {
		t.Fatal("resource inventory changed", len(names))
	}

	var all []byte
	var steps uint64
	blocks := 0
	for _, name := range names {
		var d []byte
		for _, f := range z.File {
			if f.Name != name {
				continue
			}
			if d != nil {
				t.Fatal("duplicate resource", name)
			}
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			d, e = io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
		}
		if len(d) < 20 || string(d[:4]) != "RSCC" || string(d[len(d)-4:]) != "RSCC" || binary.LittleEndian.Uint32(d[4:]) != 2 || binary.LittleEndian.Uint32(d[8:]) != bs {
			t.Fatal("invalid resource header", name)
		}
		total := int(binary.LittleEndian.Uint32(d[12:]))
		if total <= 0 || total > 1024*1024 {
			t.Fatal("invalid resource size", total)
		}
		n := total/bs + 1
		off := 16 + 4*n
		if off > len(d)-4 {
			t.Fatal("truncated block table")
		}
		start := len(all)
		for i := 0; i < n; i++ {
			sz := int(binary.LittleEndian.Uint32(d[16+4*i:]))
			if sz <= 0 || sz > 2*bs || sz > len(d)-4-off {
				t.Fatal("invalid compressed size", i, sz)
			}
			src := d[off : off+sz]
			off += sz
			cap := bs
			if remaining := total - i*bs; remaining < cap {
				cap = remaining
			}
			if e = g.memory.Write(sp, src); e != nil {
				t.Fatal(e)
			}
			guard := bytes.Repeat([]byte{0xa5}, bs+32)
			if e = g.memory.Write(dp, guard); e != nil {
				t.Fatal(e)
			}
			v, e := g.Call(entry, []uint64{dp, uint64(cap), sp, uint64(sz)}, nil)
			if e != nil {
				t.Fatalf("%s block %d steps=%d: %v", name, i, g.cpu.Steps, e)
			}
			if v != uint64(cap) {
				t.Fatalf("%s block %d: length %d != %d", name, i, v, cap)
			}
			dst := make([]byte, bs+32)
			if e = g.memory.Read(dp, dst); e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(dst[cap:], guard[cap:]) {
				t.Fatal("output guard modified", name, i)
			}
			check := make([]byte, sz)
			if e = g.memory.Read(sp, check); e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(check, src) {
				t.Fatal("compressed source modified", name, i)
			}
			if len(all)+cap > len(ref) || !bytes.Equal(dst[:cap], ref[len(all):len(all)+cap]) {
				t.Fatalf("host zstd mismatch %s block %d", name, i)
			}
			all = append(all, dst[:cap]...)
			steps += g.cpu.Steps
			blocks++
		}
		if off != len(d)-4 || len(all)-start != total {
			t.Fatal("resource length mismatch", name)
		}
		t.Logf("%s: %d blocks, %d bytes, sha256=%x", name, n, total, sha256.Sum256(all[start:]))
	}
	if blocks != 730 || len(all) != 2950529 || !bytes.Equal(all, ref) {
		t.Fatal("reference coverage mismatch", blocks, len(all), len(ref))
	}
	t.Logf("Original ARM64 ZSTD_decompress: %d blocks, %d instructions, host zstd exact match %d bytes sha256=%x", blocks, steps, len(all), sha256.Sum256(all))
}
