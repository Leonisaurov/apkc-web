package nativearm64

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

func androidGuestSystemProfileArchiveForTest(t *testing.T, apiLevel int, abi string, libraries map[string][]byte) []byte {
	t.Helper()
	names := make([]string, 0, len(libraries))
	for name := range libraries {
		names = append(names, name)
	}
	sort.Strings(names)
	manifest, err := json.Marshal(androidGuestSystemProfileArchiveManifest{
		Version: 1, APILevel: apiLevel, ABI: abi, Libraries: names,
	})
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	write := func(name string, data []byte) {
		t.Helper()
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	write("profile.json", manifest)
	for _, name := range names {
		write("lib/"+name, libraries[name])
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestAndroidGuestSystemProfileArchiveLoadsRealBionicLibrary(t *testing.T) {
	path := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if path == "" {
		t.Skip("set APKC_ANDROID_BIONIC_LIBC_FIXTURE to load the real Android Bionic libc fixture")
	}
	libc, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := NewAndroidGuestSystemProfileFromArchive(androidGuestSystemProfileArchiveForTest(t,
		26, AndroidABIArm64V8A, map[string][]byte{"libc.so": libc}))
	if err != nil {
		t.Fatalf("load Android system profile archive: %v", err)
	}
	if profile.Identity() != "android-api26-arm64-v8a" || !profile.HasLibrary("libc.so") {
		t.Fatalf("loaded profile identity=%q libraries=%v", profile.Identity(), profile.LibraryNames())
	}
	loaded, err := profile.OpenLibrary("libc.so")
	if err != nil || !bytes.Equal(loaded, libc) {
		t.Fatalf("archive libc bytes differ from fixture: loaded=%d fixture=%d error=%v", len(loaded), len(libc), err)
	}
	t.Logf("loaded %s from a bounded profile ZIP: libc=%d bytes", profile.Identity(), len(loaded))
}

func TestAndroidGuestSystemProfileArchiveRejectsAmbiguousAndUndeclaredEntries(t *testing.T) {
	manifest := []byte(`{"version":1,"apiLevel":26,"abi":"arm64-v8a","libraries":["libc.so"]}`)
	tests := []struct {
		name    string
		entries [][2]string
		want    string
	}{
		{name: "undeclared", entries: [][2]string{{"profile.json", string(manifest)}, {"lib/libc.so", "elf"}, {"readme", "x"}}, want: "files for"},
		{name: "traversal", entries: [][2]string{{"profile.json", string(manifest)}, {"../libc.so", "elf"}}, want: "unsafe entry"},
		{name: "duplicate", entries: [][2]string{{"profile.json", string(manifest)}, {"profile.json", string(manifest)}}, want: "repeats entry"},
		{name: "unknown-manifest-field", entries: [][2]string{{"profile.json", `{"version":1,"apiLevel":26,"abi":"arm64-v8a","libraries":["libc.so"],"root":"/system"}`}}, want: "unknown field"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var archive bytes.Buffer
			writer := zip.NewWriter(&archive)
			for _, entry := range test.entries {
				file, err := writer.Create(entry[0])
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.Write([]byte(entry[1])); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			_, err := NewAndroidGuestSystemProfileFromArchive(archive.Bytes())
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("archive error=%v; want an error containing %q (archive bytes=%d)", err, test.want, archive.Len())
			}
		})
	}
}

func TestAndroidGuestSystemProfileArchiveRejectsOversizedInput(t *testing.T) {
	err := validateAndroidSystemProfileArchiveSize(MaxAndroidGuestSystemProfileArchiveBytes + 1)
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("exceeds %d bytes", MaxAndroidGuestSystemProfileArchiveBytes)) {
		t.Fatalf("oversized profile archive size error=%v", err)
	}
}
