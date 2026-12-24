package nativearm64

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

// This diagnostic runs isolated original Godot code, not a substitute for app execution.
// The independent QEMU oracle is generated from the same pinned APK by n156-quant-oracle.py.
func loadN156OriginalGodot(t *testing.T) []byte {
	t.Helper()
	apk := os.Getenv("APKC_N156_QUANT_APK")
	if apk == "" {
		t.Skip("set original Godot APK for isolated quantization diagnostic")
	}
	f, e := os.Open(apk)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	_, e = io.Copy(h, f)
	f.Close()
	if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != "74220e46faec9517e49d4472720577904ed80152d6d757d83bfd66a8ed4801b9" {
		t.Fatal("APK identity mismatch", e)
	}
	z, e := zip.OpenReader(apk)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	var b []byte
	for _, f := range z.File {
		if f.Name == "lib/arm64-v8a/libgodot_android.so" {
			if b != nil || f.UncompressedSize64 != 69040816 {
				t.Fatal("unexpected Godot library")
			}
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e = io.ReadAll(io.LimitReader(r, 69040817))
			r.Close()
			if e != nil || len(b) != 69040816 {
				t.Fatal("library read", e)
			}
		}
	}
	if b == nil {
		t.Fatal("missing original library")
	}
	return b
}

func TestN156OriginalQuantization(t *testing.T) {
	b := loadN156OriginalGodot(t)
	var e error
	m := NewMemory()
	for a, d := range map[uint64][]byte{0x600000: b[0x600000:0x602000], 0x1422000: b[0x141e000:0x141f000], 0x2000000: make([]byte, 0x10000), 0x2100000: make([]byte, 0x1000), 0x2200000: make([]byte, 0x1000)} {
		if e = m.Map(a, d); e != nil {
			t.Fatal(e)
		}
	}
	c := NewCPU(m)
	c.TLS = 0x2100000
	c.MaxSteps = 10_000_000
	var sum uint64
	var all []byte
	for i := 4; i <= 20; i++ {
		p, q := uint64(0x2200000), uint64(0x2200200)
		if e = m.Write(p, make([]byte, 1024)); e != nil {
			t.Fatal(e)
		}
		_, _, e = c.CallWithFP(0x14226c8, 0x1500000, 0x2010000, []uint64{p, q, 0, 0, uint64(i), 0}, nil)
		if e != nil {
			t.Fatalf("mode=%d steps=%d pc=%x: %v", i, c.Steps, c.PC, e)
		}
		sum += c.Steps
		var d [1024]byte
		if e = m.Read(p, d[:]); e != nil {
			t.Fatal(e)
		}
		all = append(all, d[:]...)
		t.Logf("mode=%d steps=%d output=%x", i, c.Steps, sha256.Sum256(d[:]))
	}
	t.Logf("total instructions=%d output SHA256=%x", sum, sha256.Sum256(all))
	if path := os.Getenv("APKC_N156_QUANT_ORACLE"); path != "" {
		want, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(want, all) {
			for i := 0; i < len(all) && i < len(want); i++ {
				if all[i] != want[i] {
					t.Fatalf("QEMU mismatch mode=%d byte=%d guest=%d qemu=%d", i/1024+4, i%1024, all[i], want[i])
				}
			}
			t.Fatal("QEMU length mismatch", len(all), len(want))
		}
		t.Logf("QEMU exact match %d bytes", len(all))
	} else {
		t.Log("independent QEMU output not provided; completion diagnostic only")
	}
}
