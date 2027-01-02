package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUpdateHTTPSRef(t *testing.T) {
	sha := strings.Repeat("a", 40)
	// TLS real, no lectura de un servidor del usuario ni de datos privados.
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != "APKC-Emulator-Linux-review" {
			t.Error("consulta no autorizada")
		}
		switch r.URL.Path {
		case "/ok":
			fmt.Fprintf(w, `{"ref":"refs/heads/%s","object":{"sha":"%s","type":"commit"}}`, updateBranch, sha)
		case "/wrong":
			fmt.Fprintf(w, `{"ref":"refs/heads/main","object":{"sha":"%s","type":"commit"}}`, sha)
		case "/bad":
			fmt.Fprintf(w, `{"ref":"refs/heads/%s","object":{"sha":"../../host","type":"commit"}}`, updateBranch)
		case "/large":
			fmt.Fprint(w, strings.Repeat("X", 65<<10))
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := server.Client()
	c.CheckRedirect = updateClient().CheckRedirect
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	got, err := checkUpdate(ctx, c, server.URL+"/ok", updateBranch)
	if err != nil || got != sha {
		t.Fatalf("SHA HTTPS: %s %v", got, err)
	}
	for _, path := range []string{"/wrong", "/bad", "/large", "/redirect", "/404"} {
		if _, err := checkUpdate(ctx, c, server.URL+path, updateBranch); err == nil {
			t.Errorf("aceptado %s", path)
		}
	}
}

// No usa APK ni código del usuario: tres repositorios Git temporales con
// gitlinks reales y dos programas Go mínimos. El instalador NO es un mock.
func TestUpdateBuildPinnedGitAndGo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	createDir := func(path string) {
		t.Helper()
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, content string) {
		t.Helper()
		createDir(filepath.Dir(path))
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "core.hooksPath=/dev/null"}, args...)...)
		c.Dir = dir
		o, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s %v", args, o, err)
		}
		return strings.TrimSpace(string(o))
	}
	initRepo := func(name string) string {
		dir := filepath.Join(root, name)
		createDir(dir)
		git(dir, "init", "--quiet", "--initial-branch=fixture")
		return dir
	}
	commit := func(dir, msg string) string {
		git(dir, "commit", "--quiet", "-m", msg)
		return git(dir, "rev-parse", "HEAD")
	}
	emu := initRepo("emu")
	icon, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jR0cAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(emu, "assets", updateFiles[2]), string(icon))
	git(emu, "add", ".")
	emuSHA := commit(emu, "fixture emulator")
	studio := initRepo("studio")
	git(studio, "update-index", "--add", "--cacheinfo", "160000,"+emuSHA+",apkc-emulador")
	studioSHA := commit(studio, "pin emulator")
	repo := initRepo("repo")
	for _, d := range []string{"apkc", "tools/desktop-native"} {
		write(filepath.Join(repo, d, "go.mod"), "module fixture/"+filepath.Base(d)+"\n\ngo 1.24\n")
		write(filepath.Join(repo, d, "main.go"), "package main\nvar releaseCommit string\nfunc main(){println(releaseCommit)}\n")
	}
	write(filepath.Join(repo, "tools/materializar-emulador.sh"), "#!/bin/sh\nset -eu\ntest -f \"$1/studio/apkc-emulador/assets/android-default-app-icon-api34.png\"\n")
	git(repo, "add", ".")
	git(repo, "update-index", "--add", "--cacheinfo", "160000,"+studioSHA+",studio")
	from := commit(repo, "old")
	write(filepath.Join(repo, "version.txt"), "new")
	git(repo, "add", "version.txt")
	target := commit(repo, "new")
	data := filepath.Join(root, "data")
	createDir(data)
	write(filepath.Join(data, "apps.json"), "[]")
	source := updateSource{repo, studio, emu, "fixture"}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if _, err := prepareUpdateFrom(ctx, data, from, strings.Repeat("f", 40), source); err == nil {
		t.Fatal("aceptó SHA distinto al HEAD")
	}
	if _, err := os.Stat(filepath.Join(data, "updates", "current")); !os.IsNotExist(err) {
		t.Fatal("cambió puntero por rechazo", err)
	}
	dir, err := prepareUpdateFrom(ctx, data, from, target, source)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := selectInstalledUpdate(data, from)
	if err != nil || selected != dir {
		t.Fatalf("selección de actualización %q %v", selected, err)
	}
	if selected, err := selectInstalledUpdate(data, target); err != nil || selected != "" {
		t.Fatalf("bucle de arranque: %q %v", selected, err)
	}
	m, err := readUpdateManifest(data, target)
	if err != nil || m.Studio != studioSHA || m.Emulator != emuSHA {
		t.Fatalf("pins no conservados: %+v %v", m, err)
	}
	// Ejecutable compilado, no simplemente un fichero prefabricado.
	out, err := exec.Command(filepath.Join(dir, "apkc-gtk")).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != target {
		t.Fatalf("ELF no ejecutó SHA: %q %v", out, err)
	}
	raw, err := os.ReadFile(filepath.Join(data, "apps.json"))
	if err != nil || string(raw) != "[]" {
		t.Fatal("el registro cambió", err)
	}
	// Alteración local del artefacto, no se selecciona ni ejecuta.
	path := filepath.Join(dir, "apkc-gtk")
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = atomic(path, append(old, []byte("tamper")...)); err != nil {
		t.Fatal(err)
	}
	if _, err := selectInstalledUpdate(data, from); err == nil {
		t.Fatal("seleccionó ELF alterado")
	}
}

func TestUpdateRejectsUnrelatedVersion(t *testing.T) {
	root := t.TempDir()
	sha, from, unrelated := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	dir := updateDir(root, sha)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m := updateManifest{Commit: sha, From: from, Studio: from, Emulator: from, Files: map[string]string{"apkc": "a", "apkc-gtk": "b", updateFiles[2]: "c"}}
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "updates", "current"), []byte(sha), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := selectInstalledUpdate(root, unrelated); err == nil || got != "" {
		t.Fatalf("seleccionó rama ajena: %q %v", got, err)
	}
}

// Gate opt-in del canal autorizado. Descarga y compila el SHA real de GitHub
// y comprueba el pin/ELF/selección. No usa el registro real ni instala APK.
func TestUpdateProductionOptIn(t *testing.T) {
	from := os.Getenv("APKC_UPDATE_LIVE_BASE")
	if from == "" {
		t.Skip("APKC_UPDATE_LIVE_BASE no indicado: sin consulta externa")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	target, err := checkUpdate(ctx, updateClient(), updateEndpoint, updateBranch)
	if err != nil {
		t.Fatal(err)
	}
	if expected := os.Getenv("APKC_UPDATE_LIVE_TARGET"); expected != "" && expected != target {
		t.Fatalf("HEAD cambió: %s != %s", target, expected)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "apps.json"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("GitHub HTTPS: canal %s HEAD=%s; base=%s", updateBranch, target, from)
	dir, err := prepareUpdate(ctx, root, from, target)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := selectInstalledUpdate(root, from)
	if err != nil || selected != dir {
		t.Fatalf("selección %q: %v", selected, err)
	}
	manifest, err := readUpdateManifest(root, target)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("pins studio=%s emulator=%s", manifest.Studio, manifest.Emulator)
	for _, name := range updateFiles {
		t.Logf("SHA256 %s %s", name, manifest.Files[name])
	}
	exe := filepath.Join(dir, "apkc-gtk")
	out, err := exec.Command(exe, "--version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "APKC Emulator Linux "+target {
		t.Fatalf("ELF --version: %s %v; esperado %s", out, err, target)
	}
	t.Logf("ELF ejecutado: %s", strings.TrimSpace(string(out)))
	if got, err := os.ReadFile(filepath.Join(root, "apps.json")); err != nil || string(got) != "[]" {
		t.Fatal("registro alterado")
	}
	stale, err := filepath.Glob(filepath.Join(root, "updates", ".build-*"))
	if err != nil || len(stale) != 0 {
		t.Fatalf("staging no eliminado: %v %v", stale, err)
	}
	t.Log("PASS: actualización real descargada, compilada y seleccionada; registro intacto")
}

func TestUpdateProxyWithoutCredentials(t *testing.T) {
	for _, raw := range []string{"http://proxy.example.invalid:3128", "https://proxy.example.invalid"} {
		u, err := url.Parse(raw)
		if err != nil || !validUpdateProxy(u) {
			t.Fatal("rechazó proxy HTTPS/HTTP no autenticado")
		}
	}
	for _, raw := range []string{"https://user:secret@example.invalid", "https://example.invalid?secret=token", "https://example.invalid/secret", "socks5://example.invalid", "file:///tmp/socket"} {
		u, err := url.Parse(raw)
		if err != nil || validUpdateProxy(u) {
			t.Fatal("aceptó proxy no autorizado")
		}
	}
}
func TestUpdateProductionCheckOptIn(t *testing.T) {
	if os.Getenv("APKC_UPDATE_LIVE_CHECK") != "1" {
		t.Skip("sin consulta externa")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	target, err := checkUpdate(ctx, updateClient(), updateEndpoint, updateBranch)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PASS consulta HTTPS real del canal autorizado: %s", target)
}

func TestUpdateRemovesReadOnlyModuleCache(t *testing.T) {
	stage := filepath.Join(t.TempDir(), ".build-fixture")
	dir := filepath.Join(stage, "home", "go", "pkg", "mod", "fixture")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "readonly.go"), []byte("fixture"), 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	if err := cleanupUpdateStage(stage); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stage); !os.IsNotExist(err) {
		t.Fatalf("staging no retirado: %v", err)
	}
}
