// Hot swap del huésped: el usuario elige el DEX de forma explícita y el
// descriptor. El núcleo comparte el intérprete de Studio; la tubería sólo
// recibe un nombre opaco dentro del staging privado de esta sesión.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func pickKind(parent widget, title, pattern string) string {
	d := nativeChooserNew(title, parent, 0, "Elegir", "Cancelar")
	defer func() { nativeDestroy(d); unref(d) }()
	filter := chooserFilterNew()
	chooserFilterName(filter, pattern)
	chooserFilterPattern(filter, pattern)
	chooserAddFilter(d, filter)
	if nativeRun(d) != -3 {
		return ""
	}
	p := chooserFilename(d)
	if p == nil {
		return ""
	}
	defer free(p)
	return cString(p)
}

func (s *session) stageSwap(path, ext string) (string, error) {
	if s == nil || s.swapRoot == "" {
		return "", errors.New("sin sesión guest")
	}
	if ext != ".dex" && ext != ".apk" {
		return "", errors.New("tipo de intercambio inválido")
	}
	in, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return "", e
	}
	defer in.Close()
	st, e := in.Stat()
	if e != nil {
		return "", e
	}
	limit := int64(128 << 20)
	if ext == ".dex" {
		limit = 32 << 20
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > limit {
		return "", errors.New("archivo de intercambio no regular o demasiado grande")
	}
	if ext == ".dex" {
		header := make([]byte, 8)
		if _, e = io.ReadFull(in, header); e != nil || string(header[:4]) != "dex\n" {
			return "", errors.New("cabecera DEX no válida")
		}
		if _, e = in.Seek(0, 0); e != nil {
			return "", e
		}
	}
	name := nonce() + ext
	dst := filepath.Join(s.swapRoot, name)
	f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	n, e := io.Copy(f, io.LimitReader(in, limit+1))
	ce := f.Close()
	if e != nil || ce != nil || n != st.Size() || n > limit {
		os.Remove(dst)
		return "", errors.New("archivo de intercambio cambió durante la copia")
	}
	return name, nil
}
func (a *frontend) openDexSwap(path string) bool {
	if a.session == nil || a.saving {
		a.say("Abre una aplicación antes de intercambiar un DEX")
		return false
	}
	d := dialogNew()
	windowTitle(d, "Intercambio DEX del guest")
	windowTransient(d, a.window)
	windowModal(d, 1)
	c := dialogContent(d)
	borderWidth(c, 12)
	pack(c, label("DEX: "+filepath.Base(path)+"\nDescriptor de la clase/método, como en Studio.\nEjemplo: Lorg/ejemplo/App;/metodo()V"), false)
	entry := entryNew()
	entryHint(entry, "Lpaquete/Clase;/metodo()V")
	entryMax(entry, 4096)
	entryWidth(entry, 55)
	pack(c, entry, false)
	dialogButtonNew(d, "Cancelar", 0)
	dialogButtonNew(d, "Intercambiar", 1)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	spec := strings.TrimSpace(entryGet(entry))
	widgetDestroy(d)
	a.saving = false
	if answer != 1 {
		return false
	}
	if !strings.HasPrefix(spec, "L") || !strings.Contains(spec, ";") || strings.ContainsAny(spec, "=\x00\n\r") {
		a.say("Descriptor DEX no válido")
		return false
	}
	name, e := a.session.stageSwap(path, ".dex")
	if e != nil {
		a.err(e)
		return false
	}
	before := len(a.model.Ejecucion.Intercambios)
	a.event([]string{"--intercambiar", spec + "=" + name}, "", -1)
	if a.model.Ejecucion == nil || len(a.model.Ejecucion.Intercambios) <= before || a.model.Ejecucion.Error != "" {
		return false
	}
	a.say("Intercambio DEX ejecutado por el núcleo")
	trace(map[string]any{"dexSwapHost": spec})
	return true
}
func (a *frontend) swapResources() {
	if a.session == nil || a.saving {
		a.say("Abre una aplicación antes de sustituir recursos")
		return
	}
	a.saving = true
	path := pickKind(a.window, "APK nuevo de recursos de la misma aplicación", "*.apk")
	a.saving = false
	if path == "" {
		return
	}
	name, e := a.session.stageSwap(path, ".apk")
	if e != nil {
		a.err(e)
		return
	}
	abs := filepath.Join(a.session.swapRoot, name)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.reg.bin, "preview", "--sin-ejecutar", abs)
	cmd.Env = []string{"LANG=C.UTF-8", "TZ=UTC"}
	info, e := cmd.Output()
	var model model
	if e != nil || json.Unmarshal(info, &model) != nil || model.Paquete != a.running {
		a.err(errors.New("el APK de recursos debe tener el mismo paquete"))
		return
	}
	d := dialogNew()
	windowTitle(d, "Intercambiar recursos")
	windowTransient(d, a.window)
	windowModal(d, 1)
	c := dialogContent(d)
	borderWidth(c, 12)
	pack(c, label(fmt.Sprintf("Sustituir recursos de %s sin reinstalar.\nEl núcleo decide si es compatible.", a.running)), false)
	dialogButtonNew(d, "Cancelar", 0)
	dialogButtonNew(d, "Aplicar", 1)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	widgetDestroy(d)
	a.saving = false
	if answer != 1 {
		return
	}
	// La respuesta, incluidos errores, procede de la misma sesión Go.
	a.event([]string{"--intercambiar-recursos", name}, "", -1)
}
