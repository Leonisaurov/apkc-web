package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestUpdateHTTPSRef(t *testing.T) {
	sha := strings.Repeat("a", 40)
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

func TestUpdateRateLimitHeaders(t *testing.T) {
	for _, code := range []int{403, 429} {
		r := &http.Response{StatusCode: code, Header: http.Header{"Retry-After": []string{"60"}}}
		var limited *updateRateLimitError
		if err := updateHTTPError(r); !errors.As(err, &limited) || time.Until(limited.retry) < time.Minute || time.Until(limited.retry) > 70*time.Second {
			t.Fatalf("rate limit %v", err)
		}
	}
	r := &http.Response{StatusCode: 403, Header: make(http.Header)}
	var limited *updateRateLimitError
	if err := updateHTTPError(r); errors.As(err, &limited) || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("403 no es rate limit %v", err)
	}
}

type binaryFixture struct {
	channel                        binaryChannel
	server                         *httptest.Server
	base, target, studio, emulator string
	manifest                       releaseManifest
	archive                        []byte
	mode                           string
	archiveRequests                int
	apiRequests, metadataRequests  int
	mu                             sync.Mutex
}

func (f *binaryFixture) setMode(mode string) { f.mu.Lock(); defer f.mu.Unlock(); f.mode = mode }
func (f *binaryFixture) counts() (int, int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.apiRequests, f.metadataRequests, f.archiveRequests
}
func otherArch(arch string) string {
	if arch == "arm64" {
		return "amd64"
	}
	return "arm64"
}

func newBinaryFixture(t *testing.T) *binaryFixture {
	t.Helper()
	f := &binaryFixture{base: strings.Repeat("a", 40), target: strings.Repeat("b", 40), studio: strings.Repeat("c", 40), emulator: strings.Repeat("d", 40)}
	// Dos ELF Go de fixture ya compilados (el binario de prueba); no compila
	// ni ejecuta herramientas el instalador. El gate live usa APKC real.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	icon, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jR0cAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	fileHashes := map[string]string{}
	for _, name := range updateFiles {
		data := b
		if name == updateFiles[2] {
			data = icon
		}
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0600)
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(data); err != nil {
			t.Fatal(err)
		}
		fileHashes[name] = digest(data)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	f.archive = archive.Bytes()
	f.manifest = releaseManifest{Schema: 1, Commit: f.target, Studio: f.studio, Emulator: f.emulator, OS: "linux", Arch: runtime.GOARCH, ArchiveSHA256: digest(f.archive), ArchiveBytes: int64(len(f.archive)), Files: fileHashes}
	f.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		path := r.URL.Path
		if strings.HasPrefix(path, "/web/") || strings.HasPrefix(path, "/studio/") {
			f.apiRequests++
		}
		tag := binaryTagPrefix + f.target
		manifest := f.manifest
		if f.mode == "wrong-pin" {
			manifest.Studio = strings.Repeat("e", 40)
		}
		if f.mode == "wrong-arch" {
			manifest.Arch = otherArch(runtime.GOARCH)
		}
		metadata, _ := json.Marshal(manifest)
		prefix := f.server.URL + "/download/" + tag
		names, _ := namesForArchitecture(runtime.GOARCH)
		jsonOut := func(v any) { w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(v) }
		switch path {
		case "/web/git/ref/heads/" + updateBranch:
			if f.mode == "rate-limited" {
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprint(time.Now().Add(3*time.Minute).Unix()))
				w.WriteHeader(403)
				return
			}
			sha := f.target
			if f.mode == "changed-head" {
				sha = f.base
			}
			jsonOut(map[string]any{"ref": "refs/heads/" + updateBranch, "object": map[string]string{"sha": sha, "type": "commit"}})
		case "/web/releases/tags/" + tag:
			if f.mode == "missing" {
				http.NotFound(w, r)
				return
			}
			d := digest(f.archive)
			if f.mode == "wrong-digest" {
				d = strings.Repeat("f", 64)
			}
			u := prefix + "/" + names.archive
			if f.mode == "bad-url" {
				u = "https://untrusted.example.invalid/x.zip"
			}
			assets := []releaseAsset{{names.archive, u, "sha256:" + d, int64(len(f.archive))}, {names.manifest, prefix + "/" + names.manifest, "sha256:" + digest(metadata), int64(len(metadata))}}
			foreign, _ := namesForArchitecture(otherArch(runtime.GOARCH))
			foreignAssets := []releaseAsset{{foreign.archive, prefix + "/" + foreign.archive, "sha256:" + d, int64(len(f.archive))}, {foreign.manifest, prefix + "/" + foreign.manifest, "sha256:" + digest(metadata), int64(len(metadata))}}
			switch f.mode {
			case "both-architectures":
				assets = append(assets, foreignAssets...)
			case "foreign-only":
				assets = foreignAssets
			case "mixed-architecture":
				assets = []releaseAsset{assets[0], foreignAssets[1]}
			case "duplicate-native":
				assets = append(assets, assets[0])
			}
			jsonOut(map[string]any{"tag_name": tag, "draft": false, "prerelease": true, "assets": assets})
		case "/web/git/ref/tags/" + tag:
			sha := f.target
			if f.mode == "wrong-tag" {
				sha = f.base
			}
			jsonOut(map[string]any{"ref": "refs/tags/" + tag, "object": map[string]string{"sha": sha, "type": "commit"}})
		case "/web/compare/" + f.base + "..." + f.target:
			status := "ahead"
			if f.mode == "diverged" {
				status = "diverged"
			}
			jsonOut(map[string]any{"status": status, "merge_base_commit": map[string]string{"sha": f.base}})
		case "/web/git/commits/" + f.target:
			jsonOut(map[string]any{"sha": f.target, "tree": map[string]string{"sha": f.target}})
		case "/web/git/trees/" + f.target:
			jsonOut(map[string]any{"sha": f.target, "truncated": false, "tree": []map[string]string{{"path": "studio", "mode": "160000", "type": "commit", "sha": f.studio}}})
		case "/studio/git/commits/" + f.studio:
			jsonOut(map[string]any{"sha": f.studio, "tree": map[string]string{"sha": f.studio}})
		case "/studio/git/trees/" + f.studio:
			jsonOut(map[string]any{"sha": f.studio, "truncated": false, "tree": []map[string]string{{"path": "apkc-emulador", "mode": "160000", "type": "commit", "sha": f.emulator}}})
		case "/download/" + tag + "/" + names.manifest:
			f.metadataRequests++
			_, _ = w.Write(metadata)
		case "/download/" + tag + "/" + names.archive:
			f.archiveRequests++
			b := f.archive
			if f.mode == "tamper-download" {
				b = append([]byte(nil), b...)
				b[0] ^= 1
			}
			_, _ = w.Write(b)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.server.Close)
	c := f.server.Client()
	f.channel = binaryChannel{f.server.URL + "/web", f.server.URL + "/studio", f.server.URL + "/download", c, c}
	return f
}
func TestBinaryUpdateInstallWithoutGitOrGo(t *testing.T) {
	f := newBinaryFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	sha, offer, err := discoverBinaryUpdate(ctx, f.channel, f.base)
	if err != nil || sha != f.target || offer == nil {
		t.Fatalf("oferta %q %v", sha, err)
	}
	if a, m, z := f.counts(); a != 8 || m != 1 || z != 0 {
		t.Fatalf("presupuesto inicial api=%d manifest=%d zip=%d", a, m, z)
	}
	root := t.TempDir()
	if err = os.WriteFile(filepath.Join(root, "apps.json"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "empty-PATH"))
	for _, bin := range []string{"git", "go"} {
		if _, err := exec.LookPath(bin); err == nil {
			t.Fatalf("PATH no vacío: %s", bin)
		}
	}
	dir, err := installBinaryUpdate(ctx, f.channel, root, f.base, offer)
	if err != nil {
		t.Fatal(err)
	}
	if a, m, z := f.counts(); a != 11 || m != 1 || z != 1 {
		t.Fatalf("presupuesto total api=%d manifest=%d zip=%d", a, m, z)
	}
	selected, err := selectInstalledUpdate(root, f.base)
	if err != nil || selected != dir {
		t.Fatalf("selección %q %v", selected, err)
	}
	if selected, err := selectInstalledUpdate(root, f.target); err != nil || selected != "" {
		t.Fatalf("bucle %q %v", selected, err)
	}
	m, err := readUpdateManifest(root, f.target)
	if err != nil || m.Studio != f.studio || m.Emulator != f.emulator {
		t.Fatalf("pins %+v %v", m, err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "apps.json")); err != nil || string(got) != "[]" {
		t.Fatal("registro cambió")
	}
	staging, _ := filepath.Glob(filepath.Join(updateRoot(root), ".download-*"))
	if len(staging) > 0 {
		t.Fatal("staging huérfano")
	}
	path := filepath.Join(dir, "apkc-gtk")
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = atomic(path, append(old, []byte("tamper")...)); err != nil {
		t.Fatal(err)
	}
	if _, err := selectInstalledUpdate(root, f.base); err == nil {
		t.Fatal("activó ELF alterado")
	}
}
func TestBinaryUpdateRejectsWrongRelease(t *testing.T) {
	f := newBinaryFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, mode := range []string{"wrong-tag", "diverged", "bad-url", "wrong-pin", "wrong-digest", "wrong-arch", "mixed-architecture", "duplicate-native"} {
		f.setMode(mode)
		if _, o, e := discoverBinaryUpdate(ctx, f.channel, f.base); e == nil || o != nil {
			t.Errorf("aceptó %s", mode)
		}
	}
	f.setMode("missing")
	if sha, o, e := discoverBinaryUpdate(ctx, f.channel, f.base); e != nil || o != nil || sha != f.target {
		t.Fatalf("release pendiente %s %v %v", sha, o, e)
	}
	f.setMode("")
	_, o, e := discoverBinaryUpdate(ctx, f.channel, f.base)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	f.setMode("tamper-download")
	if _, e = installBinaryUpdate(ctx, f.channel, root, f.base, o); e == nil {
		t.Fatal("aceptó descarga alterada")
	}
	if _, e = os.Stat(filepath.Join(updateRoot(root), "current")); !os.IsNotExist(e) {
		t.Fatal("activó fallida")
	}
}
func TestBinaryUpdateRevalidatesMutableRelease(t *testing.T) {
	f := newBinaryFixture(t)
	ctx := context.Background()
	_, o, err := discoverBinaryUpdate(ctx, f.channel, f.base)
	if err != nil || o == nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, mode := range []string{"changed-head", "wrong-tag", "wrong-digest", "wrong-pin", "missing"} {
		f.setMode(mode)
		if _, err = installBinaryUpdate(ctx, f.channel, root, f.base, o); err == nil {
			t.Errorf("aceptó %s", mode)
		}
	}
	f.setMode("")
	before, _, z := f.counts()
	if z != 0 {
		t.Fatal("descargó antes de revalidar")
	}
	copyOffer := *o
	copyOffer.Metadata.Arch = otherArch(runtime.GOARCH)
	if _, err = installBinaryUpdate(ctx, f.channel, root, f.base, &copyOffer); err == nil {
		t.Fatal("oferta manipulada")
	}
	copyOffer = *o
	copyOffer.verifiedAt = time.Now().Add(-maxOfferAge - time.Minute)
	copyOffer.seal = copyOffer.fingerprint()
	if _, err = installBinaryUpdate(ctx, f.channel, root, f.base, &copyOffer); err == nil {
		t.Fatal("oferta caducada")
	}
	if after, _, _ := f.counts(); after != before {
		t.Fatal("consultó API con oferta no válida")
	}
	f.setMode("rate-limited")
	_, err = installBinaryUpdate(ctx, f.channel, root, f.base, o)
	var limited *updateRateLimitError
	if !errors.As(err, &limited) || !strings.Contains(err.Error(), "Límite temporal de GitHub") || !limited.retry.After(time.Now()) {
		t.Fatalf("rate limit %v", err)
	}
	if _, err = os.Stat(filepath.Join(updateRoot(root), "current")); !os.IsNotExist(err) {
		t.Fatal("activó fallida")
	}
}
func TestBinaryUpdateRejectZipTraversal(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "bad.zip")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(file)
	for _, name := range []string{"../../outside", "apkc", "apkc-gtk"} {
		p, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = p.Write([]byte("x"))
	}
	_ = w.Close()
	_ = file.Close()
	out := filepath.Join(root, "out")
	if err = os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	m := releaseManifest{OS: "linux", Arch: runtime.GOARCH, Files: map[string]string{"../../outside": digest([]byte("x")), "apkc": digest([]byte("x")), "apkc-gtk": digest([]byte("x"))}}
	if err = extractBinaryArchive(archive, out, m); err == nil {
		t.Fatal("aceptó traversal")
	}
}
func TestUpdateProxyWithoutCredentials(t *testing.T) {
	for _, raw := range []string{"http://proxy.example.invalid:3128", "https://proxy.example.invalid"} {
		u, err := url.Parse(raw)
		if err != nil || !validUpdateProxy(u) {
			t.Fatal("rechazó proxy válido")
		}
	}
	for _, raw := range []string{"https://user:secret@example.invalid", "https://example.invalid?secret=token", "https://example.invalid/secret", "socks5://example.invalid", "file:///tmp/socket"} {
		u, err := url.Parse(raw)
		if err != nil || validUpdateProxy(u) {
			t.Fatal("aceptó proxy no autorizado")
		}
	}
}

// Gate live opt-in: consume el prerelease real publicado, sin Git ni Go en PATH.
func TestBinaryUpdateProductionOptIn(t *testing.T) {
	from := os.Getenv("APKC_UPDATE_LIVE_BASE")
	if from == "" {
		t.Skip("sin consulta externa")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	target, offer, err := discoverBinaryUpdate(ctx, productionBinaryChannel(), from)
	if err != nil || offer == nil {
		t.Fatalf("oferta %s %v", target, err)
	}
	if expect := os.Getenv("APKC_UPDATE_LIVE_TARGET"); expect != "" && expect != target {
		t.Fatalf("HEAD cambió %s", target)
	}
	root := t.TempDir()
	if err = os.WriteFile(filepath.Join(root, "apps.json"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "empty-PATH"))
	dir, err := installBinaryUpdate(ctx, productionBinaryChannel(), root, from, offer)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := selectInstalledUpdate(root, from)
	if err != nil || selected != dir {
		t.Fatalf("selección %q %v", selected, err)
	}
	out, err := exec.Command(filepath.Join(dir, "apkc-gtk"), "--version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "APKC Emulator Linux "+target {
		t.Fatalf("ELF --version: %s %v", out, err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "apps.json")); err != nil || string(got) != "[]" {
		t.Fatal("registro alterado")
	}
	t.Logf("PASS descarga release %s y ELF --version %s, sin Git/Go en PATH", runtime.GOARCH, target)
}
