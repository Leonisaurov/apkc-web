package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"strings"
	"testing"
)

func TestN1NativeAPKExtraction(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	entry, err := w.CreateHeader(&zip.FileHeader{Name: "lib/arm64-v8a/libsample.so", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = entry.Write([]byte("ELF actual payload")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	data := b.Bytes()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := cargadorNativoARM64DeAPKConLimite(z, 18)("libsample.so")
	if err != nil || string(got) != "ELF actual payload" {
		t.Fatalf("extract %q %v", got, err)
	}
	if _, err = cargadorNativoARM64DeAPKConLimite(z, 17)("libsample.so"); err == nil {
		t.Fatal("accepted past configured limit")
	}
	off, err := z.File[0].DataOffset()
	if err != nil {
		t.Fatal(err)
	}
	data[off] ^= 1
	if _, err = cargadorNativoARM64DeAPK(z)("libsample.so"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("corrupt CRC accepted: %v", err)
	}
}

func TestN1NativeAPKOriginalGodot(t *testing.T) {
	path := os.Getenv("APKC_GODOT_APK")
	if path == "" {
		t.Skip("set APKC_GODOT_APK to original APK")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if _, err = cargadorNativoARM64DeAPKConLimite(&z.Reader, 64<<20)("libgodot_android.so"); err == nil {
		t.Fatal("original 64MiB limit accepted oversized file")
	}
	got, err := cargadorNativoARM64DeAPK(&z.Reader)("libgodot_android.so")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 69040816 {
		t.Fatalf("unexpected ELF size %d", len(got))
	}
	h := sha256.New()
	for _, f := range z.File {
		if f.Name == "lib/arm64-v8a/libgodot_android.so" {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = io.Copy(h, r); e != nil {
				t.Fatal(e)
			}
			r.Close()
			break
		}
	}
	digest := sha256.Sum256(got)
	if !bytes.Equal(digest[:], h.Sum(nil)) {
		t.Fatal("different bytes")
	}
	t.Logf("ELF bytes=%d sha256=%x", len(got), digest)
}
