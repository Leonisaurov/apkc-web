// Actualizador del anfitrión, separado del guest. Sólo consulta un canal de revisión
// fijo por HTTPS. Instala exclusivamente binarios publicados y consentidos;
// ninguna APK ni estado del emulador entra en la operación.
package main

import (
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
)

const updateBranch = "review/linux-native-parity-20270102"
const updateEndpoint = "https://api.github.com/repos/Leonisaurov/apkc-web/git/ref/heads/" + updateBranch

var releaseCommit string // -ldflags "-X main.releaseCommit=<sha>"
var updateSHA = regexp.MustCompile(`^[a-f0-9]{40}$`)
var updateFiles = []string{"apkc", "apkc-gtk", "android-default-app-icon-api34.png"}

func runningCommit() string {
	if updateSHA.MatchString(releaseCommit) {
		return releaseCommit
	}
	// Sólo las compilaciones inscritas explícitamente en el canal de revisión.
	return ""
}

func checkUpdate(ctx context.Context, client *http.Client, url, branch string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "APKC-Emulator-Linux-review")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("consulta HTTPS: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", updateHTTPError(resp)
	}
	raw, err := readBounded(resp.Body, 64<<10)
	if err != nil {
		return "", err
	}
	var ref struct {
		Ref    string
		Object struct{ SHA, Type string }
	}
	if err = json.Unmarshal(raw, &ref); err != nil {
		return "", err
	}
	if ref.Ref != "refs/heads/"+branch || ref.Object.Type != "commit" || !updateSHA.MatchString(ref.Object.SHA) {
		return "", errors.New("referencia de actualización no válida")
	}
	return ref.Object.SHA, nil
}

type updateRateLimitError struct{ retry time.Time }

func (e *updateRateLimitError) Error() string {
	return fmt.Sprintf("Límite temporal de GitHub. Reintento a las %s (hora local).", e.retry.Local().Format("15:04"))
}
func updateHTTPError(resp *http.Response) error {
	if resp.StatusCode != http.StatusTooManyRequests && !(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != "")) {
		return fmt.Errorf("canal de revisión HTTP %d", resp.StatusCode)
	}
	now := time.Now()
	var retry time.Time
	if n, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil && n > now.Unix() {
		retry = time.Unix(n, 0).Add(5 * time.Second)
	}
	if h := resp.Header.Get("Retry-After"); h != "" {
		if n, err := strconv.Atoi(h); err == nil && n > 0 && n <= 86400 {
			if t := now.Add(time.Duration(n)*time.Second + 5*time.Second); t.After(retry) {
				retry = t
			}
		} else if t, err := http.ParseTime(h); err == nil && t.After(now) {
			if t = t.Add(5 * time.Second); t.After(retry) {
				retry = t
			}
		}
	}
	if retry.IsZero() {
		retry = now.Add(15 * time.Minute)
	}
	if retry.After(now.Add(24 * time.Hour)) {
		retry = now.Add(24 * time.Hour)
	}
	return &updateRateLimitError{retry}
}

// Se respeta un proxy configurado por el anfitrión sin extraer credenciales.
// El túnel HTTPS mantiene la validación TLS de GitHub; no se envía registro.
func validUpdateProxy(p *url.URL) bool {
	return p != nil && p.Host != "" && p.User == nil && p.RawQuery == "" && p.Fragment == "" && (p.Path == "" || p.Path == "/") && (p.Scheme == "http" || p.Scheme == "https")
}
func updateProxy(req *http.Request) (*url.URL, error) {
	p, err := http.ProxyFromEnvironment(req)
	if err != nil {
		return nil, errors.New("proxy del host no válido")
	}
	if p != nil && !validUpdateProxy(p) {
		return nil, errors.New("proxy autenticado o no HTTPS/HTTP no admitido")
	}
	return p, nil
}
func updateClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = updateProxy
	return &http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return errors.New("redirección de actualización rechazada")
	}}
}

type updateManifest struct {
	Arch     string            `json:"arch,omitempty"`
	Commit   string            `json:"commit"`
	From     string            `json:"from"`
	Studio   string            `json:"studio"`
	Emulator string            `json:"emulator"`
	Files    map[string]string `json:"sha256"`
}

func hashUpdateFile(path string) (string, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > 256<<20 {
		return "", errors.New("artefacto de actualización no válido")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, (256<<20)+1))
	if err != nil || n != st.Size() {
		return "", errors.New("artefacto cambiado al verificar")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func verifyELF(path string) error { return verifyELFForArch(path, runtime.GOARCH) }
func verifyELFForArch(path, arch string) error {
	f, err := elf.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	want := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[arch]
	if want == 0 || f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != want || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
		return errors.New("ELF inesperado para esta arquitectura")
	}
	// Evita instalar un artefacto que ni siquiera es un ejecutable Go.
	info, err := buildinfo.ReadFile(path)
	if err != nil {
		return fmt.Errorf("faltan metadatos Go en ELF: %w", err)
	}
	settings := map[string]string{}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if settings["GOOS"] != "linux" || settings["GOARCH"] != arch {
		return errors.New("metadatos Go de plataforma incompatibles")
	}
	return nil
}

// Preserve the legacy amd64 location; an ARM host sharing HOME with amd64
// uses a separate chain, stages and pointer. Registry remains rooted at root.
func updateRootForArch(root, arch string) string {
	switch arch {
	case "amd64":
		return filepath.Join(root, "updates")
	case "arm64":
		return filepath.Join(root, "updates-arm64")
	default:
		return ""
	}
}
func updateRoot(root string) string     { return updateRootForArch(root, runtime.GOARCH) }
func updateDir(root, sha string) string { return filepath.Join(updateRoot(root), "versions", sha) }

func installedManifestArchValid(m updateManifest, arch string) bool {
	// Legacy local amd64 manifests do not have an arch field.
	return (arch == "amd64" && m.Arch == "") || ((arch == "amd64" || arch == "arm64") && m.Arch == arch)
}
func readSmallRegular(path string, max int) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > int64(max) {
		return nil, errors.New("archivo de actualización no válido")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f, max)
}

func readUpdateManifest(root, sha string) (updateManifest, error) {
	var m updateManifest
	if updateRoot(root) == "" || !updateSHA.MatchString(sha) {
		return m, errors.New("SHA o arquitectura inválidos")
	}
	dir := updateDir(root, sha)
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return m, errors.New("directorio de versión no privado")
	}
	raw, err := readSmallRegular(filepath.Join(dir, "manifest.json"), 8<<10)
	if err != nil {
		return m, err
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		return m, err
	}
	if !installedManifestArchValid(m, runtime.GOARCH) || m.Commit != sha || !updateSHA.MatchString(m.From) || m.From == m.Commit ||
		!updateSHA.MatchString(m.Studio) || !updateSHA.MatchString(m.Emulator) || len(m.Files) != len(updateFiles) {
		return m, errors.New("manifiesto de actualización incoherente")
	}
	return m, nil
}

// La versión descargada sólo se selecciona si pertenece a la cadena consentida
// que parte de la versión actual. No se degrada una instalación manual más nueva.
func selectInstalledUpdate(root, from string) (string, error) {
	if updateRoot(root) == "" || !updateSHA.MatchString(from) {
		return "", nil
	}
	data, err := readSmallRegular(filepath.Join(updateRoot(root), "current"), 128)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	for _, path := range []string{updateRoot(root), filepath.Join(updateRoot(root), "versions")} {
		st, e := os.Lstat(path)
		if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
			return "", errors.New("almacén de actualizaciones no privado")
		}
	}
	sha := strings.TrimSpace(string(data))
	if sha == from {
		return "", nil
	}
	if !updateSHA.MatchString(sha) {
		return "", errors.New("puntero de versión inválido")
	}
	current := sha
	for i := 0; i < 128; i++ {
		m, err := readUpdateManifest(root, current)
		if err != nil {
			return "", err
		}
		if m.From == from {
			target, err := readUpdateManifest(root, sha)
			if err != nil {
				return "", err
			}
			dir := updateDir(root, sha)
			for _, name := range updateFiles {
				if !hexPattern.MatchString(target.Files[name]) {
					return "", errors.New("hash de actualización inválido")
				}
				h, err := hashUpdateFile(filepath.Join(dir, name))
				if err != nil || h != target.Files[name] {
					return "", errors.New("artefacto de actualización alterado: " + name)
				}
			}
			for _, name := range updateFiles[:2] {
				if err := verifyELF(filepath.Join(dir, name)); err != nil {
					return "", err
				}
			}
			return dir, nil
		}
		current = m.From
	}
	return "", errors.New("cadena de actualización no autorizada para esta versión")
}

// Go deja módulos descargados en directorios 0555 por defecto. Limpiamos
// únicamente el staging privado creado por esta operación, sin seguir enlaces.
func cleanupUpdateStage(path string) error {
	if err := filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.Chmod(p, 0700)
		}
		return nil
	}); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.RemoveAll(path)
}

func privateDirectory(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("directorio de actualización no privado: %s", filepath.Base(path))
	}
	return nil
}

func execUpdate(dir, data string, args []string) error {
	selected, err := selectInstalledUpdate(data, runningCommit())
	if err != nil {
		return err
	}
	if selected == "" || selected != dir {
		return errors.New("versión no autorizada al reiniciar")
	}
	// Se mantiene el registro. Sesión/cancelaciones y flock se cierran antes.
	bin := filepath.Join(dir, "apkc-gtk")
	argv := []string{bin, "--apkc", filepath.Join(dir, "apkc"), "--data", data, "--default-icon", filepath.Join(dir, updateFiles[2])}
	argv = append(argv, args...)
	return syscall.Exec(bin, argv, os.Environ())
}

type updateResult struct {
	sha, dir  string
	err       error
	installed bool
	offer     *binaryOffer
}
type updaterUI struct {
	setButton              func(widget, string)
	parent, button, status widget
	current, restart       string
	available              *binaryOffer
	busy, disabled         bool
	next, rateUntil        time.Time
	results                chan updateResult
	cancel                 context.CancelFunc
	ctx                    context.Context
}

func createUpdaterUI(a *frontend, disabled bool) *updaterUI {
	u := &updaterUI{parent: a.window, current: runningCommit(), disabled: disabled, results: make(chan updateResult, 2)}
	u.ctx, u.cancel = context.WithCancel(context.Background())
	if disabled {
		return u
	}
	h, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return u
	}
	var packEnd func(widget, widget, int32, int32, uint32)
	purego.RegisterLibFunc(&packEnd, h, "gtk_box_pack_end")
	purego.RegisterLibFunc(&u.setButton, h, "gtk_button_set_label")
	u.button = button("Comprobar actualización", func() { u.clicked(a.reg.root) })
	u.status = label("Canal de revisión Linux")
	widgetSize(u.status, 260, -1)
	labelLineWrapMode(u.status, 2)
	packEnd(a.sidebar, u.button, 0, 0, 0)
	packEnd(a.sidebar, u.status, 0, 0, 0)
	if u.current == "" {
		labelText(u.status, "Compilación sin SHA; usa el lanzador oficial.")
		widgetSensitive(u.button, 0)
	} else {
		u.check()
	}
	return u
}

func (u *updaterUI) check() {
	if u.disabled || u.busy || u.current == "" || u.restart != "" || time.Now().Before(u.rateUntil) {
		return
	}
	u.busy = true
	u.available = nil
	u.next = time.Now().Add(6 * time.Hour)
	labelText(u.status, "Buscando actualización…")
	u.setButton(u.button, "Comprobar actualización")
	widgetSensitive(u.button, 0)
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, 40*time.Second)
		defer cancel()
		sha, offer, err := discoverBinaryUpdate(ctx, productionBinaryChannel(), u.current)
		u.results <- updateResult{sha: sha, offer: offer, err: err}
	}()
}

func (u *updaterUI) clicked(root string) {
	if u.busy {
		return
	}
	if u.restart != "" {
		// El usuario eligió aplicar y luego reiniciar. Guardar/cancelar la
		// exportación pendiente antes de reiniciar si procede.
		mainQuit()
		return
	}
	if u.available == nil || !u.available.valid(u.current, time.Now()) {
		u.check()
		return
	}
	target := u.available
	u.busy = true // GTK ejecuta un bucle anidado mientras el diálogo está abierto.
	d := dialogNew()
	windowTitle(d, "Actualizar APKC Emulator (revisión)")
	windowTransient(d, u.parent)
	windowModal(d, 1)
	contents := dialogContent(d)
	borderWidth(contents, 12)
	names, _ := namesForArchitecture(runtime.GOARCH)
	message := label(fmt.Sprintf("Nueva revisión %s.\n\nPaquete compilado Linux %s (%d MiB).\nSe verificará SHA-256 y procedencia.\nNo necesitas Git ni Go.\nLas APK instaladas se conservan.\n\n¿Descargar e instalar ahora?", target.Commit[:12], names.display, (target.Archive.Size+(1<<20)-1)>>20))
	widgetSize(message, 390, -1)
	labelLineWrapMode(message, 2)
	pack(contents, message, false)
	dialogButtonNew(d, "Cancelar", 0)
	dialogButtonNew(d, "Descargar e instalar", 1)
	widgetShowAll(d)
	answer := dialogRun(d)
	widgetDestroy(d)
	if answer != 1 {
		u.busy = false
		return
	}
	widgetSensitive(u.button, 0)
	labelText(u.status, "Descargando binarios de revisión…")
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, 5*time.Minute)
		defer cancel()
		dir, err := installBinaryUpdate(ctx, productionBinaryChannel(), root, u.current, target)
		u.results <- updateResult{sha: target.Commit, dir: dir, err: err, installed: true}
	}()
}

func (u *updaterUI) tick() {
	if u == nil || u.disabled || u.button == 0 {
		return
	}
	select {
	case r := <-u.results:
		u.busy = false
		widgetSensitive(u.button, 1)
		switch {
		case r.err != nil:
			fmt.Println("Actualización:", r.err)
			msg := r.err.Error()
			if len([]rune(msg)) > 96 {
				msg = string([]rune(msg)[:96]) + "…"
			}
			labelText(u.status, "Actualización: "+msg)
			u.setButton(u.button, "Comprobar actualización")
			u.available = nil
			var limited *updateRateLimitError
			if errors.As(r.err, &limited) {
				u.rateUntil, u.next = limited.retry, limited.retry
				widgetSensitive(u.button, 0)
			} else if r.installed {
				u.next = time.Now().Add(6 * time.Hour)
			}
		case r.installed:
			u.restart = r.dir
			labelText(u.status, "Actualización instalada. APK conservadas al reiniciar.")
			u.setButton(u.button, "Reiniciar APKC")
		case r.sha == u.current:
			labelText(u.status, "Última revisión · "+u.current[:12])
			u.setButton(u.button, "Comprobar actualización")
			u.available = nil
		case r.offer == nil:
			u.available = nil
			labelText(u.status, "Revisión nueva: binarios aún no publicados.")
			u.setButton(u.button, "Comprobar actualización")
		default:
			u.available = r.offer
			labelText(u.status, "Nueva revisión "+r.sha[:12]+" disponible.")
			u.setButton(u.button, "Instalar actualización")
		}
	default:
		if !u.busy && u.restart == "" && u.current != "" && !u.next.IsZero() && time.Now().After(u.next) {
			u.check()
		}
	}
}
