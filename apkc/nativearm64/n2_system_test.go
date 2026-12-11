package nativearm64

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestN2SystemProvider(t *testing.T) {
	dir := os.Getenv("APKC_N2_FIXTURES")
	if dir == "" {
		t.Skip("set APKC_N2_FIXTURES to compiled namespace fixtures")
	}
	read := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	consumer, provider := read("libn2consumer.so"), read("libcamera2ndk.so")
	// A private APK resolver must not supply a protected platform SONAME.
	g, e := NewGuest(34)
	if e != nil {
		t.Fatal(e)
	}
	calls := 0
	resolver := func(name string) ([]byte, error) { calls++; return provider, nil }
	if _, _, e = g.LoadLibraryWithResolver("libcamera2ndk.so", provider, resolver); e == nil || !strings.Contains(e.Error(), "load Android system library") {
		t.Fatalf("root APK platform impersonation accepted: %v", e)
	}
	if _, _, e = g.LoadLibraryWithResolver("libn2consumer.so", consumer, resolver); e == nil || !strings.Contains(e.Error(), "requires Android system library libcamera2ndk.so") {
		t.Fatalf("missing platform: %v", e)
	}
	if calls != 0 || len(g.loaded) != 0 || g.imageBytes != 0 {
		t.Fatalf("missing system provider mutated state: calls=%d images=%d", calls, len(g.loaded))
	}
	t.Logf("absent system DSO: %v; APK resolver calls=%d; mapped=%d", e, calls, g.imageBytes)
	profile, e := NewAndroidGuestSystemProfileFromArchive(androidGuestSystemProfileArchiveForTest(t, 26, AndroidABIArm64V8A, map[string][]byte{"libcamera2ndk.so": provider}))
	if e != nil {
		t.Fatal(e)
	}
	g, e = NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.SetAndroidSystemProfile(profile); e != nil {
		t.Fatal(e)
	}
	// Supply bytes with the wrong SONAME as the root; the real source must be
	// the profile, not the bytes supplied by the caller.
	root, _, e := g.LoadLibraryWithResolver("libcamera2ndk.so", consumer, resolver)
	if e != nil || root.SONAME != "libcamera2ndk.so" {
		t.Fatalf("root profile load: %v", e)
	}
	g, e = NewGuest(26)
	if e != nil {
		t.Fatal(e)
	}
	if e = g.SetAndroidSystemProfile(profile); e != nil {
		t.Fatal(e)
	}

	image, version, e := g.LoadLibraryWithResolver("libn2consumer.so", consumer, resolver)
	if e != nil {
		t.Fatal(e)
	}
	result, e := g.Call(image.ExportedSymbols["Java_apkc_N2_probe"], nil, nil)
	if e != nil || result != 42 || version != 0x10006 || calls != 0 {
		t.Fatalf("profile probe=%d JNI=%#x calls=%d err=%v", result, version, calls, e)
	}
	if g.loaded["libcamera2ndk.so"] == nil || image.Relocations.Relative == 0 {
		t.Fatal("provider or APS2 relative relocations missing")
	}
	t.Logf("profile=%s libraries=%v APS2 relative=%d JNI=%#x probe=%d; APK resolver calls=%d mapped=%d", profile.Identity(), g.libraryOrder, image.Relocations.Relative, version, result, calls, g.imageBytes)
	if _, e = NewAndroidGuestSystemProfile(26, AndroidABIArm64V8A, map[string][]byte{"libcamera2ndk.so": consumer}); e == nil || !strings.Contains(e.Error(), "SONAME") {
		t.Fatalf("incorrect SONAME accepted: %v", e)
	}
	// OpenLibrary must remain an owned copy even though the internal loader reads immutable bytes.
	clone, e := profile.OpenLibrary("libcamera2ndk.so")
	if e != nil {
		t.Fatal(e)
	}
	clone[0] = 0
	again, _ := profile.OpenLibrary("libcamera2ndk.so")
	if !bytes.Equal(again, provider) {
		t.Fatal("profile bytes mutated")
	}
}

func TestN2APS2Malformed(t *testing.T) {
	// count=1, offset=0, group size=1, flags=3, delta=8, info=1, no addend.
	valid := append([]byte("APS2"), 1, 0, 1, 3, 8, 1)
	got, e := decodeAndroidAPS2(valid)
	if e != nil || len(got) != 24 || binary.LittleEndian.Uint64(got) != 8 || binary.LittleEndian.Uint64(got[8:]) != 1 {
		t.Fatalf("decode=%x err=%v", got, e)
	}
	for _, b := range [][]byte{[]byte("BAD!"), valid[:9], append(append([]byte(nil), valid...), 0), append([]byte("APS2"), 1, 0, 0, 3), append([]byte("APS2"), 1, 0, 1, 4), append([]byte("APS2"), 0xff, 0x7f), append([]byte("APS2"), 0x81, 0x80, 0x40, 0), append([]byte("APS2"), 1, 0, 1, 3, 0x7f, 1)} {
		if _, e = decodeAndroidAPS2(b); e == nil {
			t.Fatalf("invalid APS2 accepted %x", b)
		}
	}
}
