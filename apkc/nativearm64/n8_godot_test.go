package nativearm64

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"testing"
)

// Genuine engine load gate. The supplied corpus has no JNI_OnLoad, so load
// success requires every ELF constructor to finish; no Java hooks are supplied.
// The subsequent Android lifecycle call is separately tested by the DEX CLI.
func TestN8OriginalGodotNativeLoad(t *testing.T) {
	apk, profilePath := os.Getenv("APKC_N8_GODOT_APK"), os.Getenv("APKC_N3_REAL_PROFILE")
	if apk == "" || profilePath == "" {
		t.Skip("set original Godot APK and API26 profile")
	}
	raw, e := os.ReadFile(profilePath)
	if e != nil {
		t.Fatal(e)
	}
	profile, e := NewAndroidGuestSystemProfileFromArchive(raw)
	if e != nil {
		t.Fatal(e)
	}
	archive, e := zip.OpenReader(apk)
	if e != nil {
		t.Fatal(e)
	}
	defer archive.Close()
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		if !strings.HasPrefix(f.Name, "lib/arm64-v8a/") {
			continue
		}
		n := strings.TrimPrefix(f.Name, "lib/arm64-v8a/")
		if n != path.Base(n) || !strings.HasSuffix(n, ".so") {
			continue
		}
		if files[n] != nil {
			t.Fatalf("duplicate library %s", n)
		}
		files[n] = f
	}
	resolver := func(n string) ([]byte, error) {
		f := files[n]
		if f == nil {
			return nil, os.ErrNotExist
		}
		if f.UncompressedSize64 > maxGuestImageMemory {
			return nil, fmt.Errorf("fixture ELF too large: %s", n)
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		defer r.Close()
		b, e := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
		if e != nil {
			return nil, e
		}
		if uint64(len(b)) != f.UncompressedSize64 {
			return nil, fmt.Errorf("fixture size mismatch %s", n)
		}
		return b, nil
	}
	root, e := resolver("libgodot_android.so")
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
	type trace struct {
		pc         uint64
		word       uint32
		stub       bool
		x0, x1, x2 uint64
	}
	var ring [64]trace
	var seq uint64
	g.cpu.traceInstruction = func(c *CPU, w uint32, stub bool) { ring[seq%64] = trace{c.PC, w, stub, c.X[0], c.X[1], c.X[2]}; seq++ }
	img, ver, loadErr := g.LoadLibraryWithResolver("libgodot_android.so", root, resolver)
	count := 0
	for _, done := range g.initDone {
		if done {
			count++
		}
	}
	t.Logf("GODOT NATIVE GATE mapped=%d initialized=%d mapped_bytes=%d trace_events=%d version=%#x error=%v", len(g.loaded), count, g.imageBytes, seq, ver, loadErr)
	if loadErr != nil {
		start := uint64(0)
		if seq > 64 {
			start = seq - 64
		}
		for i := start; i < seq; i++ {
			r := ring[i%64]
			t.Logf("TRACE %d pc=%#x word=%08x stub=%v x0=%#x x1=%#x x2=%#x", i, r.pc, r.word, r.stub, r.x0, r.x1, r.x2)
		}
		t.Fatal(loadErr)
	}
	if count != len(g.loaded) || !g.initDone["libgodot_android.so"] || !g.jniLoaded["libgodot_android.so"] {
		t.Fatal("incomplete initializer state")
	}
	if img.ExportedSymbols["JNI_OnLoad"] != 0 || ver != 0 {
		t.Fatal("corpus changed: unexpected JNI_OnLoad")
	}
	const symbol = "Java_org_godotengine_godot_GodotLib_initialize"
	if img.ExportedSymbols[symbol] == 0 {
		t.Fatal("missing engine JNI export")
	}
	m := g.libraryInitializers["libgodot_android.so"]
	t.Logf("GODOT NATIVE GATE passed: init_array_entries=%d JNI_initialize=%#x (not invoked by this gate)", m.InitArraySize/8, img.ExportedSymbols[symbol])
}
