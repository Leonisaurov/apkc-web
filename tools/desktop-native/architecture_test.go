package main

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArchitectureAssetSelection(t *testing.T) {
	f := newBinaryFixture(t)
	ctx := context.Background()
	native, ok := namesForArchitecture(runtime.GOARCH)
	foreign, _ := namesForArchitecture(otherArch(runtime.GOARCH))
	if !ok || native == foreign {
		t.Fatal("arquitectura no reconocida")
	}
	amd, _ := namesForArchitecture("amd64")
	arm, _ := namesForArchitecture("arm64")
	if amd.archive != "apkc-linux-x86_64.zip" || amd.manifest != "apkc-linux-x86_64.json" || amd.installer != "apkc-linux-x86_64.tar.gz" ||
		arm.archive != "apkc-linux-aarch64.zip" || arm.manifest != "apkc-linux-aarch64.json" || arm.installer != "apkc-linux-aarch64.tar.gz" {
		t.Fatal("nombres de distribución cambiaron")
	}
	if _, ok := namesForArchitecture("../../arm64"); ok {
		t.Fatal("arquitectura arbitraria")
	}
	f.setMode("both-architectures")
	for _, arch := range []string{"amd64", "arm64"} {
		o, err := loadReleaseAssetsForArch(ctx, f.channel, f.target, arch)
		n, _ := namesForArchitecture(arch)
		if err != nil || o == nil || o.Archive.Name != n.archive || o.Manifest.Name != n.manifest {
			t.Fatalf("%s: %+v %v", arch, o, err)
		}
	}
	if _, o, err := discoverBinaryUpdate(ctx, f.channel, f.base); err != nil || o == nil {
		t.Fatalf("release multi-arquitectura no seleccionable: %+v %v", o, err)
	}
	f.setMode("foreign-only")
	// An AMD-only legacy release is not an offer for ARM and vice versa.
	for _, arch := range []string{"amd64", "arm64"} {
		if o, err := loadReleaseAssetsForArch(ctx, f.channel, f.target, arch); arch == runtime.GOARCH {
			if o != nil || (arch == "amd64" && err == nil) || (arch == "arm64" && err != nil) {
				t.Fatalf("release ajeno para %s: %+v %v", arch, o, err)
			}
		} else if o == nil || err != nil {
			t.Fatalf("release válido para %s: %+v %v", arch, o, err)
		}
	}
	f.setMode("mixed-architecture")
	if o, err := loadReleaseAssetsForArch(ctx, f.channel, f.target, runtime.GOARCH); o != nil || err == nil {
		t.Fatal("aceptó manifiesto de otra arquitectura")
	}
}

func TestArchitectureCacheAndManifest(t *testing.T) {
	root := t.TempDir()
	amd, arm := updateRootForArch(root, "amd64"), updateRootForArch(root, "arm64")
	if amd != filepath.Join(root, "updates") || arm != filepath.Join(root, "updates-arm64") || updateRootForArch(root, "../") != "" {
		t.Fatal("rutas no aisladas")
	}
	for _, test := range []struct {
		stored, host string
		valid        bool
	}{
		{"", "amd64", true}, {"amd64", "amd64", true}, {"arm64", "arm64", true},
		{"", "arm64", false}, {"amd64", "arm64", false}, {"arm64", "amd64", false}, {"x86", "x86", false},
	} {
		if got := installedManifestArchValid(updateManifest{Arch: test.stored}, test.host); got != test.valid {
			t.Fatalf("manifiesto %+v → %v", test, got)
		}
	}
	foreign := updateRootForArch(root, otherArch(runtime.GOARCH))
	if err := os.Mkdir(foreign, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(foreign, "current"), []byte(strings.Repeat("a", 40)), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := selectInstalledUpdate(root, strings.Repeat("b", 40)); err != nil || got != "" {
		t.Fatalf("leyó puntero de otra arquitectura: %q %v", got, err)
	}
	sha := strings.Repeat("a", 40)
	dir := updateDir(root, sha)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m := updateManifest{Arch: otherArch(runtime.GOARCH), Commit: sha, From: strings.Repeat("b", 40), Studio: strings.Repeat("c", 40), Emulator: strings.Repeat("d", 40), Files: map[string]string{"apkc": "", "apkc-gtk": "", "android-default-app-icon-api34.png": ""}}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readUpdateManifest(root, sha); err == nil {
		t.Fatal("manifiesto local de otra arquitectura aceptado")
	}
}

func TestArchitectureELFAndMixedArchive(t *testing.T) {
	// Compile a real foreign ELF solely to validate headers and build metadata.
	// Never execute it; this is NOT a runtime qualification.
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("Go absent: foreign ELF fixture needs cross compiler")
	}
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	foreignArch := otherArch(runtime.GOARCH)
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	if err := os.WriteFile(src, []byte("package main\nfunc main() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(dir, "foreign-elf")
	cmd := exec.Command(goBin, "build", "-o", foreign, src)
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+foreignArch, "CGO_ENABLED=0", "GOTOOLCHAIN=local")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cross compile: %v: %s", err, b)
	}
	if err := verifyELFForArch(own, runtime.GOARCH); err != nil {
		t.Fatal(err)
	}
	if err := verifyELFForArch(foreign, foreignArch); err != nil {
		t.Fatal(err)
	}
	if err := verifyELFForArch(own, foreignArch); err == nil {
		t.Fatal("ELF propio aceptado como ajeno")
	}
	if err := verifyELFForArch(foreign, runtime.GOARCH); err == nil {
		t.Fatal("ELF ajeno aceptado como propio")
	}
	// A modified e_machine header cannot obscure inconsistent Go build info.
	data, err := os.ReadFile(own)
	if err != nil {
		t.Fatal(err)
	}
	if foreignArch == "arm64" {
		data[18] = 183
	} else {
		data[18] = 62
	}
	fake := filepath.Join(dir, "wrong-build-info")
	if err := os.WriteFile(fake, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyELFForArch(fake, foreignArch); err == nil {
		t.Fatal("metadata falsa aceptada")
	}
	// Mixed archive has correct hashes and declared host architecture, but
	// the foreign core must still prevent activation.
	icon, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jR0cAAAAASUVORK5CYII=")
	iconPath := filepath.Join(dir, "icon")
	if err := os.WriteFile(iconPath, icon, 0600); err != nil {
		t.Fatal(err)
	}
	binaries := map[string]string{"apkc": foreign, "apkc-gtk": own, updateFiles[2]: iconPath}
	archive := filepath.Join(dir, "mixed.zip")
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	m := releaseManifest{OS: "linux", Arch: runtime.GOARCH, Files: map[string]string{}}
	for _, name := range updateFiles {
		b, e := os.ReadFile(binaries[name])
		if e != nil {
			t.Fatal(e)
		}
		entry, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = entry.Write(b); e != nil {
			t.Fatal(e)
		}
		m.Files[name] = digest(b)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err = extractBinaryArchive(archive, out, m); err == nil {
		t.Fatal("ZIP mixto aceptado")
	}
}
