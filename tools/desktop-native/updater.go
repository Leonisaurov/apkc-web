// Actualizador del anfitrión, separado del guest. Sólo consulta un canal de revisión
// fijo por HTTPS. La instalación es una compilación desde un commit consentido;
// ninguna APK ni estado del emulador entra en la operación.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
)

const updateBranch = "review/linux-native-parity-20270102"
const updateRepository = "https://github.com/Leonisaurov/apkc-web.git"
const updateStudio = "https://github.com/Leonisaurov/apkc-studio.git"
const updateEmulator = "https://github.com/Leonisaurov/apkc-emulador.git"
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
		return "", fmt.Errorf("canal de revisión HTTP %d", resp.StatusCode)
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
func safeUpdateProxyEnv() []string {
	var result []string
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
		val, ok := os.LookupEnv(name)
		if !ok || val == "" {
			continue
		}
		if strings.EqualFold(name, "no_proxy") {
			result = append(result, name+"="+val)
			continue
		}
		normalized := val
		if !strings.Contains(normalized, "://") {
			normalized = "http://" + normalized
		}
		p, err := url.Parse(normalized)
		if err == nil && validUpdateProxy(p) {
			result = append(result, name+"="+val)
		}
	}
	return result
}

func updateClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = updateProxy
	return &http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return errors.New("redirección de actualización rechazada")
	}}
}

type updateManifest struct {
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

func verifyELF(path string) error {
	f, err := elf.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	want := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[runtime.GOARCH]
	if want == 0 || f.Machine != want || (f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) {
		return errors.New("ELF inesperado para esta arquitectura")
	}
	// Evita instalar un artefacto que ni siquiera es un ejecutable Go.
	if _, err := buildinfo.ReadFile(path); err != nil {
		return fmt.Errorf("faltan metadatos Go en ELF: %w", err)
	}
	return nil
}

func updateDir(root, sha string) string { return filepath.Join(root, "updates", "versions", sha) }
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
	if !updateSHA.MatchString(sha) {
		return m, errors.New("SHA inválido")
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
	if m.Commit != sha || !updateSHA.MatchString(m.From) || m.From == m.Commit ||
		!updateSHA.MatchString(m.Studio) || !updateSHA.MatchString(m.Emulator) || len(m.Files) != len(updateFiles) {
		return m, errors.New("manifiesto de actualización incoherente")
	}
	return m, nil
}

// La versión descargada sólo se selecciona si pertenece a la cadena consentida
// que parte de la versión actual. No se degrada una instalación manual más nueva.
func selectInstalledUpdate(root, from string) (string, error) {
	if !updateSHA.MatchString(from) {
		return "", nil
	}
	data, err := readSmallRegular(filepath.Join(root, "updates", "current"), 128)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	for _, path := range []string{filepath.Join(root, "updates"), filepath.Join(root, "updates", "versions")} {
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

type updateSource struct{ repo, studio, emulator, branch string }

var productionUpdateSource = updateSource{updateRepository, updateStudio, updateEmulator, updateBranch}

// La única configuración reemplazable es usada por pruebas locales internas.
// La GUI siempre usa productionUpdateSource, nunca acepta URLs de un Intent/guest.
func prepareUpdate(ctx context.Context, root, from, target string) (string, error) {
	return prepareUpdateFrom(ctx, root, from, target, productionUpdateSource)
}

func prepareUpdateFrom(ctx context.Context, root, from, target string, src updateSource) (string, error) {
	if !updateSHA.MatchString(from) || !updateSHA.MatchString(target) || from == target {
		return "", errors.New("revisión de actualización no válida")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return "", errors.New("instala Git para aplicar la actualización desde fuentes")
	}
	goexe, err := exec.LookPath("go")
	if err != nil {
		return "", errors.New("instala Go >= 1.24 para aplicar la actualización desde fuentes")
	}
	dir := filepath.Join(root, "updates")
	if err = privateDirectory(dir); err != nil {
		return "", err
	}
	if err = privateDirectory(filepath.Join(dir, "versions")); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(dir, ".build-")
	if err != nil {
		return "", err
	}
	defer func() { _ = cleanupUpdateStage(stage) }()
	home := filepath.Join(stage, "home")
	if err = os.Mkdir(home, 0700); err != nil {
		return "", err
	}
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "LANG=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=/bin/false", "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off", "CGO_ENABLED=0", "GOOS=linux", "GOARCH=" + runtime.GOARCH, "GOPROXY=https://proxy.golang.org", "GOSUMDB=sum.golang.org"}
	env = append(env, safeUpdateProxyEnv()...)
	// Nunca se pasa el entorno completo ni el registro al compilador.
	run := func(work, bin string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir, cmd.Env = work, env
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		var out bytes.Buffer
		cmd.Stdout = &boundedOutput{buf: &out, max: 32 << 10}
		cmd.Stderr = cmd.Stdout
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%s: %w: %s", filepath.Base(bin), err, strings.TrimSpace(out.String()))
		}
		return strings.TrimSpace(out.String()), nil
	}
	if _, err = run(stage, goexe, "version"); err != nil {
		return "", fmt.Errorf("Go >= 1.24 requerido: %w", err)
	}
	g := func(work string, args ...string) (string, error) {
		flags := []string{"-c", "core.hooksPath=/dev/null", "-c", "http.followRedirects=false", "-c", "protocol.allow=never", "-c", "protocol.https.allow=always"}
		// Únicamente para pruebas internas con repositorios de fixture locales.
		if src.repo != updateRepository {
			flags = append(flags, "-c", "protocol.file.allow=always")
		}
		return run(work, git, append(flags, args...)...)
	}
	fetch := func(path, url, ref, expect string, shallow bool) error {
		if err := os.Mkdir(path, 0700); err != nil {
			return err
		}
		if _, err := g(path, "init", "--quiet", "--template="); err != nil {
			return err
		}
		args := []string{"fetch", "--quiet", "--no-tags", "--no-recurse-submodules"}
		if shallow {
			args = append(args, "--depth=1")
		}
		args = append(args, url, ref)
		if _, err := g(path, args...); err != nil {
			return err
		}
		got, err := g(path, "rev-parse", "FETCH_HEAD")
		if err != nil || got != expect {
			return errors.New("la revisión cambió durante la descarga; vuelve a comprobar")
		}
		if _, err = g(path, "checkout", "--quiet", "--detach", expect); err != nil {
			return err
		}
		return nil
	}
	rootSrc := filepath.Join(stage, "source")
	if err = fetch(rootSrc, src.repo, "refs/heads/"+src.branch, target, false); err != nil {
		return "", err
	}
	if _, err = g(rootSrc, "merge-base", "--is-ancestor", from, target); err != nil {
		return "", errors.New("la actualización no desciende de la revisión instalada")
	}
	pin := func(work, path string) (string, error) {
		s, err := g(work, "ls-tree", "HEAD", "--", path)
		if err != nil {
			return "", err
		}
		fields := strings.Fields(s)
		if len(fields) != 4 || fields[0] != "160000" || fields[1] != "commit" || !updateSHA.MatchString(fields[2]) || fields[3] != path {
			return "", errors.New("submódulo esperado no está fijado: " + path)
		}
		return fields[2], nil
	}
	studio, err := pin(rootSrc, "studio")
	if err != nil {
		return "", err
	}
	studioPath := filepath.Join(rootSrc, "studio")
	// Git checkout deja un directorio gitlink vacío.
	if err = os.Remove(studioPath); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err = fetch(studioPath, src.studio, studio, studio, true); err != nil {
		return "", err
	}
	emulator, err := pin(studioPath, "apkc-emulador")
	if err != nil {
		return "", err
	}
	emuPath := filepath.Join(studioPath, "apkc-emulador")
	if err = os.Remove(emuPath); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err = fetch(emuPath, src.emulator, emulator, emulator, true); err != nil {
		return "", err
	}
	if _, err = run(rootSrc, "/bin/sh", filepath.Join(rootSrc, "tools/materializar-emulador.sh"), rootSrc); err != nil {
		return "", err
	}
	out := filepath.Join(stage, "artifacts")
	if err = os.Mkdir(out, 0700); err != nil {
		return "", err
	}
	for _, item := range []struct{ dir, name string }{{"apkc", "apkc"}, {"tools/desktop-native", "apkc-gtk"}} {
		args := []string{"build", "-mod=readonly", "-modcacherw", "-buildvcs=false", "-trimpath", "-o", filepath.Join(out, item.name)}
		if item.name == "apkc-gtk" {
			args = append(args, "-ldflags", "-X main.releaseCommit="+target)
		}
		args = append(args, ".")
		if _, err = run(filepath.Join(rootSrc, item.dir), goexe, args...); err != nil {
			return "", err
		}
		if err = verifyELF(filepath.Join(out, item.name)); err != nil {
			return "", err
		}
	}
	iconPath := filepath.Join(emuPath, "assets", updateFiles[2])
	f, err := os.Open(iconPath)
	if err != nil {
		return "", err
	}
	iconData, err := readBounded(f, 8<<20)
	f.Close()
	if err != nil {
		return "", err
	}
	if _, err = png.DecodeConfig(bytes.NewReader(iconData)); err != nil {
		return "", err
	}
	if err = atomic(filepath.Join(out, updateFiles[2]), iconData); err != nil {
		return "", err
	}
	m := updateManifest{Commit: target, From: from, Studio: studio, Emulator: emulator, Files: map[string]string{}}
	for _, name := range updateFiles {
		if m.Files[name], err = hashUpdateFile(filepath.Join(out, name)); err != nil {
			return "", err
		}
	}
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
	destination := updateDir(root, target)
	if err = os.Rename(out, destination); err != nil {
		return "", fmt.Errorf("versión ya existe o no se pudo instalar: %w", err)
	}
	if err = cleanupUpdateStage(stage); err != nil {
		_ = os.RemoveAll(destination)
		return "", fmt.Errorf("limpieza de actualización: %w", err)
	}
	if err = ctx.Err(); err != nil {
		_ = os.RemoveAll(destination)
		return "", err
	}
	if err = atomic(filepath.Join(dir, "current"), []byte(target+"\n")); err != nil {
		_ = os.RemoveAll(destination)
		return "", err
	}
	return destination, nil
}

type boundedOutput struct {
	buf *bytes.Buffer
	max int
}

func (w *boundedOutput) Write(p []byte) (int, error) {
	n := len(p)
	remain := w.max - w.buf.Len()
	if remain > 0 {
		if len(p) > remain {
			p = p[:remain]
		}
		_, _ = w.buf.Write(p)
	}
	return n, nil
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
	sha, dir string
	err      error
	build    bool
}
type updaterUI struct {
	setButton                   func(widget, string)
	parent, button, status      widget
	current, available, restart string
	busy, disabled              bool
	next                        time.Time
	results                     chan updateResult
	cancel                      context.CancelFunc
	ctx                         context.Context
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
	if u.disabled || u.busy || u.current == "" || u.restart != "" {
		return
	}
	u.busy = true
	u.available = ""
	u.next = time.Now().Add(6 * time.Hour)
	labelText(u.status, "Buscando actualización…")
	u.setButton(u.button, "Comprobar actualización")
	widgetSensitive(u.button, 0)
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, 15*time.Second)
		defer cancel()
		sha, err := checkUpdate(ctx, updateClient(), updateEndpoint, updateBranch)
		u.results <- updateResult{sha: sha, err: err}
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
	if u.available == "" {
		u.check()
		return
	}
	d := dialogNew()
	windowTitle(d, "Actualizar APKC Emulator (revisión)")
	windowTransient(d, u.parent)
	windowModal(d, 1)
	contents := dialogContent(d)
	borderWidth(contents, 12)
	message := label("Nueva revisión " + u.available[:12] + ".\n\nSe descargará el canal de revisión y sus\ndos submódulos fijados. Git y Go 1.24+\ncompilarán localmente (puede tardar).\nLas APK instaladas se conservan.\n\n¿Instalar ahora?")
	widgetSize(message, 390, -1)
	labelLineWrapMode(message, 2)
	pack(contents, message, false)
	dialogButtonNew(d, "Cancelar", 0)
	dialogButtonNew(d, "Compilar e instalar", 1)
	widgetShowAll(d)
	answer := dialogRun(d)
	widgetDestroy(d)
	if answer != 1 {
		return
	}
	u.busy = true
	widgetSensitive(u.button, 0)
	labelText(u.status, "Descargando y compilando revisión…")
	target := u.available
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, 12*time.Minute)
		defer cancel()
		dir, err := prepareUpdate(ctx, root, u.current, target)
		u.results <- updateResult{sha: target, dir: dir, err: err, build: true}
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
			u.available = ""
			if r.build {
				u.next = time.Now().Add(6 * time.Hour)
			}
		case r.build:
			u.restart = r.dir
			labelText(u.status, "Actualización instalada. APK conservadas al reiniciar.")
			u.setButton(u.button, "Reiniciar APKC")
		case r.sha == u.current:
			labelText(u.status, "Última revisión · "+u.current[:12])
			u.setButton(u.button, "Comprobar actualización")
			u.available = ""
		default:
			u.available = r.sha
			labelText(u.status, "Nueva revisión "+r.sha[:12]+" disponible.")
			u.setButton(u.button, "Instalar actualización")
		}
	default:
		if !u.busy && u.restart == "" && u.current != "" && !u.next.IsZero() && time.Now().After(u.next) {
			u.check()
		}
	}
}
