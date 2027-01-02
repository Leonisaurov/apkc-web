// El anfitrión nativo consume el contrato de apkc preview; no contiene intérprete.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const maxAPK = 128 << 20

type bitmap struct {
	Ancho        int      `json:"ancho"`
	Alto         int      `json:"alto"`
	MuestraAncho int      `json:"muestraAncho,omitempty"`
	MuestraAlto  int      `json:"muestraAlto,omitempty"`
	Pixeles      []string `json:"pixeles"`
}
type icon struct {
	Imagen *bitmap `json:"imagen"`
}
type rect struct{ X, Y, Ancho, Alto int }
type node struct {
	InheritedDark                                                                                                               bool `json:"-"`
	Ancho, Alto, Estilo                                                                                                         string
	TextCenter                                                                                                                  bool    `json:"-"`
	ScaleX, ScaleY                                                                                                              float64 `json:"-"`
	Tipo, ID, IDRef, Texto, Pista, Fondo, Color, ColorTexto, TamTexto, Gravity, EstiloTexto, Visibilidad, Recurso, ImagenAjuste string
	TextoDinamico                                                                                                               *string
	Padding                                                                                                                     struct{ Izq, Arr, Der, Aba int }
	Visible, Oyente, Tactil                                                                                                     bool
	Marcado                                                                                                                     *bool
	Rect                                                                                                                        rect
	Clip                                                                                                                        *rect
	Imagen                                                                                                                      *bitmap
	Dibujo                                                                                                                      *drawing
	Hijos                                                                                                                       []*node
}

func (n *node) text() string {
	if n.TextoDinamico != nil {
		return *n.TextoDinamico
	}
	return n.Texto
}

type textCapture struct{ Origen, ID, IDRef, Texto string }
type menuItem struct {
	ID, Titulo string
	Marcado    bool
}
type guestMenu struct {
	Abierto      bool
	Items        []menuItem
	Seleccionado string
}
type consoleLine struct {
	Origen, Texto string
	Secuencia     int
}
type execution struct {
	SolicitudesPermisos                                             []permissionRequest
	Error                                                           string
	RelojPendiente                                                  bool
	ArchivoCompartido                                               *offer
	Capturas                                                        []textCapture
	Dialogos                                                        []guestDialog
	Dialogo                                                         *guestDialog
	Menu                                                            *guestMenu
	Toast                                                           string
	Consola                                                         []consoleLine
	Actividad, Metodo                                               string
	Pasos, Reloj                                                    int64
	Avisos                                                          []string
	Pulsaciones                                                     []string
	Diagnosticos, Cortes, Intercambios, IntentosNativos, Terminales []json.RawMessage
}
type offer struct {
	ID, Nombre, Tipo, SHA256 string
	Bytes                    int
}
type dialogButton struct{ Tipo, Texto string }
type guestDialog struct {
	Titulo, Mensaje, CancelarFuera, CancelarAtras string
	Botones                                       []dialogButton
	Campos                                        []struct{ ID, Texto, Pista string }
	Contenido                                     *struct {
		Ancho, Alto int
		Raiz        *node
	}
}
type model struct {
	Paquete, Nombre, Actividad, Version string
	VersionCode                         int
	PermisosDeclarados                  []string
	Pantalla                            rect
	Icono                               *icon
	Raiz                                *node
	Dialogo                             *guestDialog
	Ejecucion                           *execution
	Error                               string
	DexCargados                         []string
	Nativos                             []json.RawMessage
}
type appRecord struct {
	Paquete     string `json:"paquete"`
	Nombre      string `json:"nombre"`
	Actividad   string `json:"actividad"`
	Version     string `json:"version"`
	VersionCode int    `json:"versionCode"`
	SHA256      string `json:"sha256"`
	Bytes       int    `json:"bytes"`
	Icono       *icon  `json:"icono,omitempty"`
}
type registry struct {
	root, bin string
	lock      *os.File
}

var packagePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*(\.[A-Za-z_][A-Za-z_0-9]*)+$`)
var hexPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func nonce() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func relative(a appRecord) string          { return a.Paquete + "/" + a.SHA256 + ".apk" }
func (r *registry) installed() string      { return filepath.Join(r.root, "installed") }
func (r *registry) apk(a appRecord) string { return filepath.Join(r.installed(), relative(a)) }
func atomic(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".apkc-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, path)
}
func newRegistry(root, bin string) (*registry, error) {
	root, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	bin, e = filepath.Abs(bin)
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(filepath.Join(root, "installed"), 0700); e != nil {
		return nil, e
	}
	f, e := os.OpenFile(filepath.Join(root, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, fmt.Errorf("registro en uso: %w", e)
	}
	return &registry{root: root, bin: bin, lock: f}, nil
}
func (r *registry) Close() { r.lock.Close() }
func readBounded(f io.Reader, max int) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(f, int64(max)+1))
	if e != nil {
		return nil, e
	}
	if len(b) > max {
		return nil, errors.New("archivo demasiado grande")
	}
	return b, nil
}
func (r *registry) validate(a appRecord) error {
	if !packagePattern.MatchString(a.Paquete) || len(a.Paquete) > 240 || !hexPattern.MatchString(a.SHA256) || a.Nombre == "" || a.Bytes < 1 || a.Bytes > maxAPK {
		return errors.New("registro inválido")
	}
	root, e := os.OpenRoot(r.installed())
	if e != nil {
		return e
	}
	defer root.Close()
	f, e := root.Open(relative(a))
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := readBounded(f, maxAPK)
	if e != nil {
		return e
	}
	if len(b) != a.Bytes || digest(b) != a.SHA256 {
		return fmt.Errorf("APK alterado: %s", a.Paquete)
	}
	return nil
}
func (r *registry) list() ([]appRecord, error) {
	b, e := os.ReadFile(filepath.Join(r.root, "apps.json"))
	if os.IsNotExist(e) {
		return []appRecord{}, nil
	}
	if e != nil {
		return nil, e
	}
	var rows []appRecord
	if e = json.Unmarshal(b, &rows); e != nil {
		return nil, e
	}
	seen := map[string]bool{}
	for _, a := range rows {
		if seen[a.Paquete] {
			return nil, errors.New("paquete duplicado")
		}
		seen[a.Paquete] = true
		if e = r.validate(a); e != nil {
			return nil, e
		}
	}
	return rows, nil
}
func (r *registry) install(source string) (appRecord, error) {
	var a appRecord
	f, e := os.OpenFile(source, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return a, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return a, e
	}
	if !info.Mode().IsRegular() {
		return a, errors.New("sólo se admite un APK local regular")
	}

	b, e := readBounded(f, maxAPK)
	if e != nil {
		return a, e
	}
	t, e := os.CreateTemp(r.root, "import-*.apk")
	if e != nil {
		return a, e
	}
	tmp := t.Name()
	defer os.Remove(tmp)
	if _, e = t.Write(b); e != nil {
		t.Close()
		return a, e
	}
	if e = t.Close(); e != nil {
		return a, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	output, e := exec.CommandContext(ctx, r.bin, "preview", "--sin-ejecutar", tmp).Output()
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && len(exit.Stderr) > 0 {
			detail := strings.TrimSpace(string(exit.Stderr))
			detail = strings.ReplaceAll(detail, tmp, "APK")
			if len(detail) > 600 {
				detail = detail[:600]
			}
			return a, fmt.Errorf("metadata APK no válida: %s", detail)
		}
		return a, fmt.Errorf("metadata APK no válida: %w", e)
	}
	var m model
	if e = json.Unmarshal(output, &m); e != nil {
		return a, e
	}
	a = appRecord{m.Paquete, m.Nombre, m.Actividad, m.Version, m.VersionCode, digest(b), len(b), m.Icono}
	if !packagePattern.MatchString(a.Paquete) || len(a.Paquete) > 240 || strings.TrimSpace(a.Nombre) == "" {
		return a, errors.New("APK sin identidad válida")
	}
	rows, e := r.list()
	if e != nil {
		return a, e
	}
	var old *appRecord
	for i, rec := range rows {
		if rec.Paquete == a.Paquete {
			if rec.SHA256 == a.SHA256 {
				return rec, nil
			}
			copy := rec
			old = &copy
			rows[i] = a
			break
		}
	}
	if old == nil {
		rows = append(rows, a)
	}
	if e = os.MkdirAll(filepath.Dir(r.apk(a)), 0700); e != nil {
		return a, e
	}
	if e = atomic(r.apk(a), b); e != nil {
		return a, e
	}
	if e = r.validate(a); e != nil {
		return a, e
	}
	index, e := json.Marshal(rows)
	if e != nil {
		return a, e
	}
	if e = atomic(filepath.Join(r.root, "apps.json"), index); e != nil {
		return a, e
	}
	if old != nil {
		_ = os.Remove(r.apk(*old))
	}
	return a, nil
}

type session struct {
	cmd       *exec.Cmd
	in        io.WriteCloser
	out       *bufio.Reader
	serial    uint64
	cancel    context.CancelFunc
	swapRoot  string
	exactUndo string // selector exacto de la última revisión de esta sesión
}

func (r *registry) open(packageName string) (*session, *model, error) {
	return r.openWithPermissions(packageName, nil, false)
}
func (r *registry) openWithPermissions(packageName string, proposed []string, explicit bool) (*session, *model, error) {
	rows, e := r.list()
	if e != nil {
		return nil, nil, e
	}
	var selected *appRecord
	romApps := make([]map[string]any, 0, len(rows))
	for i, a := range rows {
		if a.Paquete == packageName {
			selected = &rows[i]
		}
		romApps = append(romApps, map[string]any{"paquete": a.Paquete, "etiqueta": a.Nombre, "actividad": a.Actividad, "version": a.Version, "versionCode": a.VersionCode, "sha256": a.SHA256, "ruta": "/sdk/instaladas/" + relative(a)})
	}
	if selected == nil {
		return nil, nil, errors.New("APK no instalado")
	}
	rom, e := json.Marshal(map[string]any{"apps": romApps})
	if e != nil {
		return nil, nil, e
	}
	romFile := filepath.Join(r.root, "rom.json")
	if e = atomic(romFile, rom); e != nil {
		return nil, nil, e
	}
	id := nonce()
	swaps, e := os.MkdirTemp(r.root, "swap-")
	if e != nil {
		return nil, nil, e
	}
	opened := false
	defer func() {
		if !opened {
			os.RemoveAll(swaps)
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	grants := proposed
	if !explicit {
		grants, e = r.permissionDecision(*selected)
		if e != nil {
			cancel()
			return nil, nil, e
		}
	}
	if len(grants) > 0 {
		declared, err := r.declaredPermissions(*selected)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		if !validGranted(grants, declared) {
			cancel()
			return nil, nil, errors.New("decisión de permisos no coincide con el manifiesto")
		}
	}
	argv := []string{"preview", "--sesion", id, "--rom", romFile}
	config, err := r.deviceSettings()
	if err != nil {
		cancel()
		return nil, nil, err
	}
	if config.Locale != "" {
		argv = append(argv, "--locale", config.Locale)
	}
	for _, feature := range config.Features {
		argv = append(argv, "--caracteristica", feature)
	}
	if info, err := os.Lstat(r.profilePath()); err == nil {
		if !info.Mode().IsRegular() || info.Size() > maxSystemProfile {
			cancel()
			return nil, nil, errors.New("perfil de sistema no válido")
		}
		argv = append(argv, "--perfil-sistema", r.profilePath())
	} else if !os.IsNotExist(err) {
		cancel()
		return nil, nil, err
	}
	for _, permission := range grants {
		argv = append(argv, "--permiso", permission)
	}
	argv = append(argv, r.apk(*selected))
	cmd := exec.CommandContext(ctx, r.bin, argv...)
	// El invitado no hereda credenciales, proxies, HOME ni variables del host.
	cmd.Env = []string{"APKC_SESION_ID=" + id, "APKC_INSTALADAS_ROOT=" + r.installed(), "APKC_INTERCAMBIOS_ROOT=" + swaps, "LANG=C.UTF-8", "TZ=UTC"}
	cmd.Dir = r.root
	// Además del EOF y Wait del cierre normal, el núcleo se termina si cae
	// el proceso/hilo anfitrión que creó sus tuberías.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	cmd.Stderr = io.Discard
	in, e := cmd.StdinPipe()
	if e != nil {
		cancel()
		return nil, nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		cancel()
		return nil, nil, e
	}
	if e = cmd.Start(); e != nil {
		cancel()
		return nil, nil, e
	}
	s := &session{cmd: cmd, in: in, out: bufio.NewReaderSize(out, 64<<10), cancel: cancel, swapRoot: swaps}
	m, e := s.event(nil)
	if e != nil || m.Ejecucion == nil {
		s.close()
		if e == nil {
			e = errors.New("sin ejecución guest")
		}
		return nil, nil, e
	}
	opened = true
	return s, m, nil
}
func (s *session) close() {
	if s == nil {
		return
	}
	s.in.Close()
	s.cancel()
	_ = s.cmd.Wait()
	if s.swapRoot != "" {
		_ = os.RemoveAll(s.swapRoot)
	}
}

type sessionResponse struct {
	ID     uint64
	Codigo int
	Modelo json.RawMessage
}

func (s *session) order(args []string) (json.RawMessage, error) {
	s.serial++
	id := s.serial
	b, e := json.Marshal(map[string]any{"id": id, "argv": args})
	if e != nil {
		return nil, e
	}
	if _, e = s.in.Write(append(b, '\n')); e != nil {
		return nil, e
	}
	type result struct {
		line []byte
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		var line []byte
		for {
			part, prefix, err := s.out.ReadLine()
			line = append(line, part...)
			if len(line) > 32<<20 {
				ch <- result{nil, errors.New("modelo demasiado grande")}
				return
			}
			if err != nil || !prefix {
				ch <- result{line, err}
				return
			}
		}
	}()
	var r result
	select {
	case r = <-ch:
	case <-time.After(30 * time.Second):
		s.cancel()
		return nil, errors.New("tiempo de sesión agotado")
	}
	if r.err != nil {
		return nil, r.err
	}
	var response sessionResponse
	if e = json.Unmarshal(r.line, &response); e != nil {
		return nil, e
	}
	if response.ID != id {
		return nil, errors.New("respuesta fuera de orden")
	}
	if response.Codigo != 0 {
		var m model
		_ = json.Unmarshal(response.Modelo, &m)
		if m.Ejecucion != nil && m.Ejecucion.Error != "" {
			return nil, errors.New(m.Ejecucion.Error)
		}
		return nil, fmt.Errorf("orden rechazada por el guest: %s", m.Error)
	}
	return response.Modelo, nil
}

// Opcional, solo para evidencia privada: guarda el modelo real recibido, sin leer
// archivos del invitado ni inventar respuestas.
var traceFile *os.File

func trace(v any) {
	if traceFile != nil {
		_ = json.NewEncoder(traceFile).Encode(v)
	}
}

func (s *session) event(args []string) (*model, error) {
	b, e := s.order(args)
	if e != nil {
		// Preserve real evidence of rejected runtime events for diagnosis.
		trace(map[string]any{"argv": exactTraceArgs(args), "errorOrden": e.Error()})
		if len(args) > 0 && args[0] == exactUndoCommand {
			s.exactUndo = ""
		}
		return nil, e
	}
	var m model
	e = json.Unmarshal(b, &m)
	trace(map[string]any{"argv": exactTraceArgs(args), "modelo": json.RawMessage(b)})
	if e == nil {
		s.updateExactUndo(args)
		prepareGuestModel(&m)
	}
	return &m, e
}
func (s *session) withdraw(id string) error {
	_, e := s.order([]string{"--retirar-archivo-compartido", id})
	trace(map[string]any{"retirar": id, "aceptado": e == nil})
	return e
}
func (s *session) share(o *offer) ([]byte, error) {
	if o == nil || o.Bytes < 0 || o.Bytes > maxAPK {
		return nil, errors.New("oferta inválida")
	}
	var bytes []byte
	expected := o.SHA256
	for {
		b, e := s.order([]string{"--leer-archivo-compartido", o.ID, fmt.Sprint(len(bytes))})
		if e != nil {
			return nil, e
		}
		var resp struct {
			ArchivoCompartidoBloque struct {
				ID, SHA256 string
				Offset     int
				Datos      []byte
				Fin        bool
			}
		}
		if e = json.Unmarshal(b, &resp); e != nil {
			return nil, e
		}
		p := resp.ArchivoCompartidoBloque
		if p.ID != o.ID || p.Offset != len(bytes) {
			return nil, errors.New("bloque inválido")
		}
		if len(bytes) == 0 {
			if expected != "" && expected != p.SHA256 {
				return nil, errors.New("huella cambiada")
			}
			expected = p.SHA256
		}
		bytes = append(bytes, p.Datos...)
		if len(bytes) > o.Bytes || (!p.Fin && len(p.Datos) == 0) || p.Fin != (len(bytes) == o.Bytes) {
			return nil, errors.New("longitud inválida")
		}
		if p.Fin {
			break
		}
	}
	if !hexPattern.MatchString(expected) || digest(bytes) != expected {
		return nil, errors.New("SHA-256 distinto")
	}
	if e := s.withdraw(o.ID); e != nil {
		return nil, e
	}
	return bytes, nil
}
