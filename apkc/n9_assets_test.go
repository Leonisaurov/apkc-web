package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"io/fs"
	"os"
	"testing"
)

func TestN9APKAssetProvider(t *testing.T) {
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, e := w.Create("assets/fixture.bin")
	if e != nil {
		t.Fatal(e)
	}
	_, _ = f.Write([]byte("actual ZIP payload"))
	f, _ = w.Create("classes.dex")
	_, _ = f.Write([]byte("not an asset"))
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	apk, e := zip.NewReader(bytes.NewReader(z.Bytes()), int64(z.Len()))
	if e != nil {
		t.Fatal(e)
	}
	m := &maquinaDalvik{apk: apk}
	manager := &objetoDalvik{clase: "Landroid/content/res/AssetManager;"}
	data, e := m.ReadJNIAsset(manager, "fixture.bin", 1024)
	if e != nil || string(data) != "actual ZIP payload" {
		t.Fatalf("asset %q %v", data, e)
	}
	for _, p := range []string{"../classes.dex", "/fixture.bin", "a/../fixture.bin"} {
		if _, e = m.ReadJNIAsset(manager, p, 1024); e != fs.ErrInvalid {
			t.Fatalf("path %s: %v", p, e)
		}
	}
	if _, e = m.ReadJNIAsset(manager, "classes.dex", 1024); e != fs.ErrNotExist {
		t.Fatalf("non-asset %v", e)
	}
	if _, e = m.ReadJNIAsset(manager, "fixture.bin", 2); e != fs.ErrInvalid {
		t.Fatalf("limit %v", e)
	}
	if _, e = m.ReadJNIAsset(&objetoDalvik{clase: "Ljava/lang/String;"}, "fixture.bin", 1024); e != fs.ErrInvalid {
		t.Fatalf("class %v", e)
	}
}
func TestN9OriginalGodotAssets(t *testing.T) {
	p := os.Getenv("APKC_N8_GODOT_APK")
	if p == "" {
		t.Skip("original Godot APK not supplied")
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	m := &maquinaDalvik{apk: &z.Reader}
	manager := &objetoDalvik{clase: "Landroid/content/res/AssetManager;"}
	var bytesRead uint64
	count := 0
	for _, f := range z.File {
		if f.FileInfo().IsDir() || len(f.Name) < 7 || f.Name[:7] != "assets/" || f.UncompressedSize64 > 1<<20 {
			continue
		}
		data, e := m.ReadJNIAsset(manager, f.Name[7:], 1<<20)
		if e != nil {
			t.Fatal(e)
		}
		if uint64(len(data)) != f.UncompressedSize64 {
			t.Fatalf("size %s", f.Name)
		}
		bytesRead += uint64(len(data))
		count++
		if count <= 3 {
			t.Logf("%s bytes=%d sha256=%x", f.Name, len(data), sha256.Sum256(data))
		}
	}
	if count < 10 {
		t.Fatalf("insufficient original assets: %d", count)
	}
	t.Logf("original Godot asset corpus: %d entries, %d bytes", count, bytesRead)
}
