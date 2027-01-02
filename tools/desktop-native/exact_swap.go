// The exact method editor is a native host control over the same core
// body-only swap/undo as Studio. It does not interpret guest code or write APKs.
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const (
	exactListCommand = "--listar-metodos-exactos-v1"
	exactSwapCommand = "--intercambiar-metodo-v1"
	exactUndoCommand = "--deshacer-metodo-exacto-v1"
	exactDexLimit    = 2 << 20
)

var exactSignaturePattern = regexp.MustCompile(`^L[^;[:space:]]+;/[^/()[:space:]<>]+\([^()[:space:]]*\)[^()[:space:]]+$`)

func validExactSignature(pkg, sig string) bool {
	return packagePattern.MatchString(pkg) && len(pkg) <= 240 && len(sig) <= 1600 &&
		strings.HasPrefix(sig, "L"+strings.ReplaceAll(pkg, ".", "/")+"/") &&
		exactSignaturePattern.MatchString(sig) && !strings.ContainsAny(sig, "\x00\r\n:")
}

// An explicitly picked local regular DEX is copied into the native process
// memory once. Neither the selection inventory nor swap receives its host path.
func readExactDex(path string) ([]byte, error) {
	if !strings.EqualFold(filepath.Ext(path), ".dex") {
		return nil, errors.New("Selecciona un DEX de hasta 2 MiB")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() < 112 || st.Size() > exactDexLimit {
		return nil, errors.New("Selecciona un DEX regular de hasta 2 MiB")
	}
	raw, err := io.ReadAll(io.LimitReader(f, exactDexLimit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != st.Size() || len(raw) > exactDexLimit || !strings.HasPrefix(string(raw[:4]), "dex\n") {
		return nil, errors.New("El DEX cambió durante la lectura o no tiene cabecera válida")
	}
	return raw, nil
}

// No raw DEX data in optional diagnostic traces. The package/signature and
// a digest of the transported bytes are sufficient to reproduce the host action.
func exactTraceArgs(args []string) []string {
	if len(args) == 3 && (args[0] == exactSwapCommand || args[0] == exactListCommand) {
		return []string{args[0], args[1], fmt.Sprintf("<base64:%d sha256:%s>", len(args[2]), digest([]byte(args[2])))}
	}
	return args
}

func (s *session) exactMethods(pkg string, raw []byte) ([]string, error) {
	if s == nil || len(raw) < 112 || len(raw) > exactDexLimit || !packagePattern.MatchString(pkg) {
		return nil, errors.New("No hay selección DEX válida")
	}
	args := []string{exactListCommand, pkg, base64.StdEncoding.EncodeToString(raw)}
	b, err := s.order(args)
	if err != nil {
		trace(map[string]any{"argv": exactTraceArgs(args), "errorOrden": err.Error()})
		return nil, err
	}
	var r struct {
		Paquete string
		Metodos []string
	}
	if err = json.Unmarshal(b, &r); err != nil || r.Paquete != pkg || len(r.Metodos) > 20000 {
		return nil, errors.New("El núcleo devolvió un inventario DEX inválido")
	}
	seen := map[string]bool{}
	for _, sig := range r.Metodos {
		if !validExactSignature(pkg, sig) || seen[sig] {
			return nil, errors.New("Firma DEX inválida o duplicada")
		}
		seen[sig] = true
	}
	trace(map[string]any{"argv": exactTraceArgs(args), "metodosExactos": len(r.Metodos), "sha256": digest(raw)})
	return r.Metodos, nil
}

func (s *session) updateExactUndo(args []string) {
	if len(args) == 0 {
		return
	}
	switch args[0] {
	case exactSwapCommand:
		if len(args) == 3 {
			s.exactUndo = args[1]
		}
	case exactUndoCommand, "--intercambiar", "--intercambiar-recursos", "--recrear":
		s.exactUndo = ""
	}
}

func (a *frontend) exactSessionCurrent(s *session, pkg string, epoch uint64) bool {
	return s != nil && a.session == s && a.epoch == epoch && a.running == pkg && a.model != nil && a.model.Paquete == pkg && a.model.Ejecucion != nil
}

func (a *frontend) openExactMethod() {
	if a.session == nil || a.saving || a.model == nil || a.model.Ejecucion == nil {
		a.say("Abre una aplicación antes de cambiar un método exacto")
		return
	}
	s, pkg, epoch := a.session, a.running, a.epoch
	a.saving = true
	defer func() { a.saving = false }()
	path := pickKind(a.window, "DEX propio para método exacto", "*.dex")
	if path == "" || !a.exactSessionCurrent(s, pkg, epoch) {
		return
	}
	raw, err := readExactDex(path)
	if err != nil {
		a.err(err)
		return
	}
	metodos, err := s.exactMethods(pkg, raw)
	if err != nil {
		a.err(err)
		return
	}
	if len(metodos) == 0 {
		a.say("Este DEX no declara métodos con cuerpo para la aplicación activa")
		return
	}
	valid := map[string]bool{}
	for _, m := range metodos {
		valid[m] = true
	}
	d := dialogNew()
	windowTitle(d, "Cambiar solo un método")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	pack(body, label("Aplicación: "+pkg+"\nDEX: "+filepath.Base(path)+"\nSolo cambia el cuerpo del método, sin modificar el APK ni sus datos."), false)
	search := entryNew()
	entryHint(search, "Buscar método en el DEX")
	entryMax(search, 1600)
	pack(body, search, false)
	sc := scrolledNew(0, 0)
	scrolledPolicy(sc, 2, 1)
	widgetSize(sc, 530, 210)
	inner := box(true, 4)
	containerAdd(sc, inner)
	pack(body, sc, true)
	status := label("")
	pack(body, status, false)
	sig := entryNew()
	entryHint(sig, "Firma DEX exacta (Lpaquete/Clase;/metodo()V)")
	entryMax(sig, 1600)
	entryWidth(sig, 55)
	pack(body, sig, false)
	own := checkNew("Este DEX es de mi aplicación o proyecto de prueba")
	pack(body, own, false)
	cancel := dialogButtonNew(d, "Cancelar", 0)
	apply := dialogButtonNew(d, "Aplicar al método", 1)
	widgetSensitive(apply, 0)
	alive := true
	update := func() {
		if !alive {
			return
		}
		ok := valid[strings.TrimSpace(entryGet(sig))] && checkGet(own) != 0 && a.exactSessionCurrent(s, pkg, epoch)
		widgetSensitive(apply, map[bool]int32{true: 1, false: 0}[ok])
	}
	var rows []widget
	refill := func() {
		if !alive {
			return
		}
		for _, w := range rows {
			widgetDestroy(w)
		}
		rows = nil
		filter := strings.ToLower(strings.TrimSpace(entryGet(search)))
		matches := 0
		for _, m := range metodos {
			if !strings.Contains(strings.ToLower(m), filter) {
				continue
			}
			matches++
			if len(rows) >= 150 {
				continue
			}
			value := m
			display := []rune(m)
			if len(display) > 100 {
				display = append(display[:97], []rune("...")...)
			}
			w := button(string(display), func() {
				if alive {
					entryText(sig, value)
					update()
				}
			})
			pack(inner, w, false)
			rows = append(rows, w)
		}
		labelText(status, fmt.Sprintf("%d de %d métodos coincidentes · selecciona o escribe la firma", len(rows), matches))
		widgetShowAll(inner)
	}
	connect(search, "changed", func(widget) { later(refill) })
	connect(sig, "changed", func(widget) { update() })
	connect(own, "toggled", func(widget) { update() })
	refill()
	traceDialogControls(d, "exactMethodDialog", map[string]widget{"search": search, "inventory": sc, "signature": sig, "own": own, "cancel": cancel, "apply": apply})
	widgetShowAll(d)
	answer := dialogRun(d)
	selected := strings.TrimSpace(entryGet(sig))
	confirmed := checkGet(own) != 0
	alive = false
	widgetDestroy(d)
	if answer != 1 || !confirmed || !valid[selected] || !a.exactSessionCurrent(s, pkg, epoch) {
		return
	}
	selector := pkg + ":" + selected
	before := len(a.model.Ejecucion.Intercambios)
	a.event([]string{exactSwapCommand, selector, base64.StdEncoding.EncodeToString(raw)}, "", -1)
	if a.exactSessionCurrent(s, pkg, epoch) && s.exactUndo == selector && len(a.model.Ejecucion.Intercambios) > before {
		a.say("Solo el método seleccionado cambió; APK y estado conservados")
		trace(map[string]any{"exactSwapHost": selected, "sha256": digest(raw)})
	}
}

func (a *frontend) undoExactMethod() {
	s := a.session
	if s == nil || s.exactUndo == "" || a.saving || a.model == nil || a.model.Ejecucion == nil {
		a.say("No hay revisión exacta vigente para deshacer")
		return
	}
	pkg, epoch, selector := a.running, a.epoch, s.exactUndo
	if !a.exactSessionCurrent(s, pkg, epoch) {
		return
	}
	d := dialogNew()
	windowTitle(d, "Deshacer método exacto")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	pack(body, label("Restaurar solo el código anterior de:\n"+strings.TrimPrefix(selector, pkg+":")+"\nSe conserva el estado de la aplicación."), false)
	cancel := dialogButtonNew(d, "Cancelar", 0)
	apply := dialogButtonNew(d, "Deshacer", 1)
	a.saving = true
	defer func() { a.saving = false }()
	traceDialogControls(d, "exactUndoDialog", map[string]widget{"cancel": cancel, "apply": apply})
	widgetShowAll(d)
	answer := dialogRun(d)
	widgetDestroy(d)
	if answer != 1 || !a.exactSessionCurrent(s, pkg, epoch) || s.exactUndo != selector {
		return
	}
	before := len(a.model.Ejecucion.Intercambios)
	a.event([]string{exactUndoCommand, selector}, "", -1)
	if a.exactSessionCurrent(s, pkg, epoch) && s.exactUndo == "" && len(a.model.Ejecucion.Intercambios) > before {
		a.say("Código anterior restaurado; el estado de la aplicación se conserva")
		trace(map[string]any{"exactUndoHost": strings.TrimPrefix(selector, pkg+":")})
	}
}
