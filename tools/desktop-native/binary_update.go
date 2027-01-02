// Descarga sólo el prerelease inmutable de la rama de revisión. La identidad
// se comprueba por referencia Git, ascendencia, gitlinks y SHA-256 publicado.
// No ejecuta Git, Go, shell, instaladores del ZIP ni código del guest.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const binaryTagPrefix = "apkc-linux-review-"
const binaryArchive = "apkc-linux-x86_64.zip"
const binaryManifestName = "apkc-linux-x86_64.json"
const binaryInstallArchive = "apkc-linux-x86_64.tar.gz"
const maxBinaryArchive = 256 << 20
const maxOfferAge = 6 * time.Hour

type releaseAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type releaseManifest struct {
	Schema        int               `json:"schema"`
	Commit        string            `json:"commit"`
	Studio        string            `json:"studio"`
	Emulator      string            `json:"emulator"`
	OS            string            `json:"os"`
	Arch          string            `json:"arch"`
	ArchiveSHA256 string            `json:"archive_sha256"`
	ArchiveBytes  int64             `json:"archive_bytes"`
	Files         map[string]string `json:"sha256"`
}
type binaryOffer struct {
	Commit            string
	Archive, Manifest releaseAsset
	Metadata          releaseManifest
	verifiedFrom      string
	verifiedAt        time.Time
	seal              [32]byte
}

// La oferta vive únicamente en memoria tras validar ascendencia, pines y
// manifiesto. El sello detecta modificaciones accidentales de cualquier campo.
func (o *binaryOffer) fingerprint() [32]byte {
	b, _ := json.Marshal(struct {
		Offer *binaryOffer
		From  string
		At    time.Time
	}{o, o.verifiedFrom, o.verifiedAt})
	return sha256.Sum256(b)
}
func (o *binaryOffer) valid(from string, now time.Time) bool {
	return o != nil && o.verifiedFrom == from && !o.verifiedAt.IsZero() && !now.Before(o.verifiedAt) && now.Sub(o.verifiedAt) <= maxOfferAge && o.seal == o.fingerprint()
}

type binaryChannel struct {
	web, studio, download string
	api, fetch            *http.Client
}

func productionBinaryChannel() binaryChannel {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = updateProxy
	fetch := &http.Client{Transport: tr, Timeout: 4 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Port() != "" {
			return errors.New("redirección de paquete rechazada")
		}
		switch req.URL.Hostname() {
		case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
			return nil
		}
		return errors.New("servidor de paquete fuera de GitHub")
	}}
	return binaryChannel{"https://api.github.com/repos/Leonisaurov/apkc-web", "https://api.github.com/repos/Leonisaurov/apkc-studio", "https://github.com/Leonisaurov/apkc-web/releases/download", updateClient(), fetch}
}
func getBinaryJSON(ctx context.Context, c *http.Client, url string, v any, max int) (bool, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if e != nil {
		return false, e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "APKC-Emulator-Linux-review")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	r, e := c.Do(req)
	if e != nil {
		return false, e
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return false, nil
	}
	if r.StatusCode != 200 {
		return false, updateHTTPError(r)
	}
	b, e := readBounded(r.Body, max)
	if e != nil {
		return false, e
	}
	return true, json.Unmarshal(b, v)
}
func pinFromCommit(ctx context.Context, c binaryChannel, repo, commit, path string) (string, error) {
	var cm struct {
		SHA  string
		Tree struct{ SHA string }
	}
	ok, err := getBinaryJSON(ctx, c.api, repo+"/git/commits/"+commit, &cm, 1<<20)
	if err != nil {
		return "", err
	}
	if !ok || cm.SHA != commit || !updateSHA.MatchString(cm.Tree.SHA) {
		return "", errors.New("commit del manifiesto no verificable")
	}
	var tr struct {
		SHA       string
		Truncated bool
		Tree      []struct{ Path, Mode, Type, SHA string }
	}
	ok, err = getBinaryJSON(ctx, c.api, repo+"/git/trees/"+cm.Tree.SHA, &tr, 2<<20)
	if err != nil {
		return "", err
	}
	if !ok || tr.SHA != cm.Tree.SHA || tr.Truncated {
		return "", errors.New("árbol Git incompleto")
	}
	for _, e := range tr.Tree {
		if e.Path == path && e.Type == "commit" && e.Mode == "160000" && updateSHA.MatchString(e.SHA) {
			return e.SHA, nil
		}
	}
	return "", errors.New("pin de submódulo no verificable")
}
func validateAsset(a releaseAsset, name, prefix string, max int64) error {
	if a.Name != name || a.URL != prefix+"/"+name || a.Size <= 0 || a.Size > max || !strings.HasPrefix(a.Digest, "sha256:") || !hexPattern.MatchString(strings.TrimPrefix(a.Digest, "sha256:")) {
		return errors.New("asset de revisión sin digest/URL/tamaño válidos: " + name)
	}
	return nil
}
func fetchVerifiedAsset(ctx context.Context, c *http.Client, a releaseAsset, w io.Writer, max int64) error {
	if a.Size <= 0 || a.Size > max {
		return errors.New("tamaño de descarga fuera de límite")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "APKC-Emulator-Linux-review")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return updateHTTPError(resp)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != a.Size {
		return errors.New("tamaño publicado no coincide")
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(resp.Body, a.Size+1))
	if err != nil {
		return err
	}
	if n != a.Size || "sha256:"+hex.EncodeToString(h.Sum(nil)) != a.Digest {
		return errors.New("digest o longitud del asset no coincide")
	}
	return nil
}

type releaseNames struct{ archive, manifest, installer, display string }

func namesForArchitecture(arch string) (releaseNames, bool) {
	switch arch {
	case "amd64":
		return releaseNames{binaryArchive, binaryManifestName, binaryInstallArchive, "x86_64"}, true
	case "arm64":
		return releaseNames{"apkc-linux-aarch64.zip", "apkc-linux-aarch64.json", "apkc-linux-aarch64.tar.gz", "aarch64"}, true
	default:
		return releaseNames{}, false
	}
}

func loadReleaseAssets(ctx context.Context, c binaryChannel, target string) (*binaryOffer, error) {
	return loadReleaseAssetsForArch(ctx, c, target, runtime.GOARCH)
}

func loadReleaseAssetsForArch(ctx context.Context, c binaryChannel, target, arch string) (*binaryOffer, error) {
	names, supported := namesForArchitecture(arch)
	if !supported {
		return nil, errors.New("arquitectura del canal no admitida")
	}
	tag := binaryTagPrefix + target
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool
		Prerelease bool
		Assets     []releaseAsset
	}
	ok, err := getBinaryJSON(ctx, c.api, c.web+"/releases/tags/"+tag, &release, 256<<10)
	if err != nil {
		return nil, err
	}
	if !ok || release.Draft {
		return nil, nil
	}
	if release.Tag != tag || !release.Prerelease {
		return nil, errors.New("release no es el prerelease de revisión")
	}
	o := &binaryOffer{Commit: target}
	for _, a := range release.Assets {
		switch a.Name {
		case names.archive:
			if o.Archive.Name != "" {
				return nil, errors.New("asset duplicado")
			}
			o.Archive = a
		case names.manifest:
			if o.Manifest.Name != "" {
				return nil, errors.New("manifiesto duplicado")
			}
			o.Manifest = a
		}
	}
	// Existing amd64 incomplete release semantics are preserved. An ARM
	// client encountering a release with no ARM assets waits for publication.
	if arch == "arm64" && o.Archive.Name == "" && o.Manifest.Name == "" {
		return nil, nil
	}
	prefix := c.download + "/" + tag
	if err = validateAsset(o.Archive, names.archive, prefix, maxBinaryArchive); err != nil {
		return nil, err
	}
	if err = validateAsset(o.Manifest, names.manifest, prefix, 32<<10); err != nil {
		return nil, err
	}
	return o, nil
}
func verifyReleaseTag(ctx context.Context, c binaryChannel, target string) error {
	tag := binaryTagPrefix + target
	var ref struct {
		Ref    string
		Object struct{ SHA, Type string }
	}
	ok, err := getBinaryJSON(ctx, c.api, c.web+"/git/ref/tags/"+tag, &ref, 64<<10)
	if err != nil {
		return err
	}
	if !ok || ref.Ref != "refs/tags/"+tag || ref.Object.Type != "commit" || ref.Object.SHA != target {
		return errors.New("tag no apunta al SHA de revisión")
	}
	return nil
}

// Descubrir sólo obtiene metadata pública, no el ZIP. Si HEAD aún no tiene
// release publicado, no se ofrece ninguna actualización (nunca compila).
func discoverBinaryUpdate(ctx context.Context, c binaryChannel, from string) (string, *binaryOffer, error) {
	if _, supported := namesForArchitecture(runtime.GOARCH); runtime.GOOS != "linux" || !supported {
		return "", nil, errors.New("canal disponible sólo para Linux x86_64 y aarch64")
	}
	if !updateSHA.MatchString(from) {
		return "", nil, errors.New("base de actualización no válida")
	}
	target, err := checkUpdate(ctx, c.api, c.web+"/git/ref/heads/"+updateBranch, updateBranch)
	if err != nil || target == from {
		return target, nil, err
	}
	o, err := loadReleaseAssets(ctx, c, target)
	if err != nil || o == nil {
		return target, nil, err
	}
	if err = verifyReleaseTag(ctx, c, target); err != nil {
		return "", nil, err
	}
	// Compare GitHub sustituye git merge-base: sólo se instala un descendiente.
	var compare struct {
		Status    string
		MergeBase struct{ SHA string } `json:"merge_base_commit"`
	}
	ok, err := getBinaryJSON(ctx, c.api, c.web+"/compare/"+from+"..."+target+"?per_page=1&page=1", &compare, 8<<20)
	if err != nil {
		return "", nil, err
	}
	if !ok || compare.Status != "ahead" || compare.MergeBase.SHA != from {
		return "", nil, errors.New("release no desciende de la versión instalada")
	}
	var raw bytes.Buffer
	if err = fetchVerifiedAsset(ctx, c.fetch, o.Manifest, &raw, 32<<10); err != nil {
		return "", nil, err
	}
	if err = json.Unmarshal(raw.Bytes(), &o.Metadata); err != nil {
		return "", nil, err
	}
	m := o.Metadata
	if m.Schema != 1 || m.Commit != target || m.OS != "linux" || m.Arch != runtime.GOARCH ||
		!updateSHA.MatchString(m.Studio) || !updateSHA.MatchString(m.Emulator) ||
		m.ArchiveSHA256 != strings.TrimPrefix(o.Archive.Digest, "sha256:") || m.ArchiveBytes != o.Archive.Size || len(m.Files) != len(updateFiles) {
		return "", nil, errors.New("manifiesto incompatible con el release")
	}
	for _, name := range updateFiles {
		if !hexPattern.MatchString(m.Files[name]) {
			return "", nil, errors.New("hash de fichero de paquete inválido")
		}
	}
	studio, err := pinFromCommit(ctx, c, c.web, target, "studio")
	if err != nil {
		return "", nil, err
	}
	emulator, err := pinFromCommit(ctx, c, c.studio, studio, "apkc-emulador")
	if err != nil {
		return "", nil, err
	}
	if studio != m.Studio || emulator != m.Emulator {
		return "", nil, errors.New("pines del manifiesto no coinciden con commits Git")
	}
	o.verifiedFrom, o.verifiedAt = from, time.Now()
	o.seal = o.fingerprint()
	return target, o, nil
}
func extractBinaryArchive(path, out string, m releaseManifest) error {
	return extractBinaryArchiveForArch(path, out, m, runtime.GOARCH)
}
func extractBinaryArchiveForArch(path, out string, m releaseManifest, arch string) error {
	if _, ok := namesForArchitecture(arch); !ok || m.OS != "linux" || m.Arch != arch {
		return errors.New("manifiesto ZIP incompatible con arquitectura")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	if len(z.File) != len(updateFiles) {
		return errors.New("ZIP de binarios no tiene el inventario exacto")
	}
	seen := map[string]bool{}
	var total uint64
	for _, entry := range z.File {
		name := entry.Name
		if !hexPattern.MatchString(m.Files[name]) || seen[name] || filepath.Base(name) != name || !entry.Mode().IsRegular() ||
			entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > 256<<20 {
			return errors.New("entrada ZIP no permitida")
		}
		seen[name] = true
		total += entry.UncompressedSize64
		if total > 384<<20 {
			return errors.New("ZIP expandido demasiado grande")
		}
		r, err := entry.Open()
		if err != nil {
			return err
		}
		mode := os.FileMode(0600)
		if name == "apkc" || name == "apkc-gtk" {
			mode = 0700
		}
		f, err := os.OpenFile(filepath.Join(out, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			r.Close()
			return err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, int64(entry.UncompressedSize64)+1))
		r.Close()
		syncErr := f.Sync()
		closeErr := f.Close()
		if err != nil || syncErr != nil || closeErr != nil || n != int64(entry.UncompressedSize64) || hex.EncodeToString(h.Sum(nil)) != m.Files[name] {
			return fmt.Errorf("fichero de ZIP alterado (%s): bytes %d/%d; escritura %v; sync %v; cierre %v; hash coincide %t", name, n, entry.UncompressedSize64, err, syncErr, closeErr, hex.EncodeToString(h.Sum(nil)) == m.Files[name])
		}
		if name == "apkc" || name == "apkc-gtk" {
			if err = verifyELFForArch(filepath.Join(out, name), arch); err != nil {
				return err
			}
		}
	}
	icon, err := os.Open(filepath.Join(out, updateFiles[2]))
	if err != nil {
		return err
	}
	defer icon.Close()
	_, err = png.DecodeConfig(icon)
	return err
}
func installBinaryUpdate(ctx context.Context, c binaryChannel, root, from string, approved *binaryOffer) (string, error) {
	if !approved.valid(from, time.Now()) || approved.Metadata.Arch != runtime.GOARCH || approved.Metadata.OS != "linux" {
		return "", errors.New("oferta de actualización caducada o inválida; vuelve a comprobar")
	}
	// Sólo revalidamos refs mutables y assets. Ascendencia y árboles Git
	// están ligados al SHA exacto, y el manifiesto se liga a su digest.
	target, err := checkUpdate(ctx, c.api, c.web+"/git/ref/heads/"+updateBranch, updateBranch)
	if err != nil {
		return "", err
	}
	if target != approved.Commit {
		return "", errors.New("rama cambió desde el consentimiento; vuelve a comprobar")
	}
	if err = verifyReleaseTag(ctx, c, target); err != nil {
		return "", err
	}
	assets, err := loadReleaseAssets(ctx, c, target)
	if err != nil {
		return "", err
	}
	if assets == nil || assets.Archive != approved.Archive || assets.Manifest != approved.Manifest {
		return "", errors.New("release cambió desde el consentimiento; vuelve a comprobar")
	}
	fresh := approved
	dir := updateRoot(root)
	if err = privateDirectory(dir); err != nil {
		return "", err
	}
	if err = privateDirectory(filepath.Join(dir, "versions")); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(dir, ".download-")
	if err != nil {
		return "", err
	}
	defer func() { _ = cleanupUpdateStage(stage) }()
	archive := filepath.Join(stage, "package.zip")
	f, err := os.OpenFile(archive, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	err = fetchVerifiedAsset(ctx, c.fetch, fresh.Archive, f, maxBinaryArchive)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if syncErr != nil || closeErr != nil {
		return "", errors.New("no se pudo guardar descarga")
	}
	out := filepath.Join(stage, "artifacts")
	if err = os.Mkdir(out, 0700); err != nil {
		return "", err
	}
	if err = extractBinaryArchive(archive, out, fresh.Metadata); err != nil {
		return "", err
	}
	m := updateManifest{Arch: runtime.GOARCH, Commit: target, From: from, Studio: fresh.Metadata.Studio, Emulator: fresh.Metadata.Emulator, Files: fresh.Metadata.Files}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if err = atomic(filepath.Join(out, "manifest.json"), raw); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	dest := updateDir(root, target)
	if err = os.Rename(out, dest); err != nil {
		return "", err
	}
	rollback := func() { _ = os.RemoveAll(dest) }
	if err = cleanupUpdateStage(stage); err != nil {
		rollback()
		return "", err
	}
	if err = ctx.Err(); err != nil {
		rollback()
		return "", err
	}
	if err = atomic(filepath.Join(dir, "current"), []byte(target+"\n")); err != nil {
		rollback()
		return "", err
	}
	return dest, nil
}
