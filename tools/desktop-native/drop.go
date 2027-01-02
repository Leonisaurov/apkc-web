// Arrastre y suelta nativo GTK (text/uri-list). El instalador y la sesión
// son los mismos que usa el selector de archivos; no se añade IPC.
package main

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

const maxDropBytes = 64 << 10

// Se atiende el primer elemento, como el canvas de Studio. No se resuelve
// ninguna URI de red ni se admite una referencia a un directorio/descriptor.
func droppedAPK(raw string) (path string, ignored int, err error) {
	if len(raw) == 0 || len(raw) > maxDropBytes || strings.ContainsRune(raw, 0) {
		return "", 0, errors.New("arrastre inválido")
	}
	var uris []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		uris = append(uris, line)
	}
	if len(uris) == 0 {
		return "", 0, errors.New("no se soltó ningún APK")
	}
	u, e := url.Parse(uris[0])
	if e != nil || u.Scheme != "file" || u.Opaque != "" || u.User != nil || (u.Host != "" && !strings.EqualFold(u.Host, "localhost")) || u.RawQuery != "" || u.Fragment != "" || !filepath.IsAbs(u.Path) || strings.ContainsRune(u.Path, 0) || !(strings.EqualFold(filepath.Ext(u.Path), ".apk") || strings.EqualFold(filepath.Ext(u.Path), ".aab") || strings.EqualFold(filepath.Ext(u.Path), ".dex")) {
		return "", len(uris) - 1, errors.New("suelta un archivo APK, AAB o DEX local")
	}
	return u.Path, len(uris) - 1, nil
}

func (a *frontend) openDropped(raw string) bool {
	path, ignored, e := droppedAPK(raw)
	if e != nil {
		a.err(e)
		return false
	}
	if a.saving {
		a.say("Finaliza el diálogo de archivo antes de abrir otro APK")
		return false
	}
	// El APK inválido no debe destruir una sesión que ya estaba abierta.
	// La instalación atómica valida bytes e identidad antes de abrir la nueva.
	if strings.EqualFold(filepath.Ext(path), ".aab") {
		return a.convertAAB(path, true)
	}
	if strings.EqualFold(filepath.Ext(path), ".dex") {
		return a.openDexSwap(path)
	}
	rec, e := a.reg.install(path)
	if e != nil {
		a.err(e)
		return false
	}
	a.refresh()
	a.open(rec.Paquete)
	if a.session == nil || a.running != rec.Paquete {
		return false
	}
	if ignored > 0 {
		a.say(fmt.Sprintf("Ejecutando %s · se ignoraron %d archivos extra (uno por vez)", rec.Paquete, ignored))
	}
	trace(map[string]any{"dropAPK": map[string]any{"paquete": rec.Paquete, "bytes": rec.Bytes, "sha256": rec.SHA256, "ignorados": ignored, "abierta": true}})
	return true
}

func (a *frontend) enableAPKDrop(w widget) {
	// GTK_DEST_DEFAULT_ALL, GDK_ACTION_COPY: jamás borrar el original.
	dragDestSet(w, 7, 0, 0, 2)
	dragDestURIs(w)
	signalConnect(w, "drag-data-received", purego.NewCallback(func(_, ctx uintptr, _x, _y int32, data uintptr, _info, time uint32, _ uintptr) {
		var n int32
		ptr := selectionData(data, &n)
		ok := false
		if ptr != nil && n > 0 && n <= maxDropBytes {
			raw := string(unsafe.Slice(ptr, int(n)))
			// GtkSelectionData puede incluir terminador C. Sólo se retira
			// uno final, los NUL internos son rechazados por droppedAPK.
			raw = strings.TrimSuffix(raw, "\x00")
			path, _, err := droppedAPK(raw)
			if err == nil && (strings.EqualFold(filepath.Ext(path), ".aab") || strings.EqualFold(filepath.Ext(path), ".dex")) {
				// La transferencia XDND se acepta antes de abrir el selector
				// modal del perfil; la instalación sólo se confirma después.
				dragFinish(ctx, 1, 0, time)
				later(func() { a.openDropped(raw) })
				return
			}
			ok = a.openDropped(raw)
		} else {
			a.say("Arrastre vacío o demasiado grande")
		}
		result := int32(0)
		if ok {
			result = 1
		}
		dragFinish(ctx, result, 0, time)
	}), 0, 0, 0)
}
