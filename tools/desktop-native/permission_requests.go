// Model-driven permission requests, equivalent to Studio's permisos.js.
// The prompt belongs to the emulator host, not a simulated Android Settings
// process; a helper is explicitly ephemeral and can never grant host files.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type permissionRequest struct {
	Package           string   `json:"paquete"`
	Permissions       []string `json:"permisos"`
	Results           []int32  `json:"resultados"`
	Delivered, Helper bool
}

func requestsOf(m *model, declared []string, granted []string) ([]string, bool) {
	if m == nil || m.Ejecucion == nil {
		return nil, false
	}
	var out []string
	helper := true
	for _, rq := range m.Ejecucion.SolicitudesPermisos {
		if rq.Package != "" && rq.Package != m.Paquete {
			continue
		}
		if !rq.Helper {
			helper = false
		}
		for _, p := range rq.Permissions {
			if validPermission(p) && slices.Contains(declared, p) && !slices.Contains(granted, p) && !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out, helper
}
func (r *registry) requestPath(rec appRecord) string {
	return filepath.Join(r.root, "permissions", rec.SHA256+".requests.json")
}
func (r *registry) requestAnswered(rec appRecord, key string) bool {
	b, e := os.ReadFile(r.requestPath(rec))
	if e != nil || len(b) > 64<<10 {
		return false
	}
	var seen []string
	if json.Unmarshal(b, &seen) != nil {
		return false
	}
	return slices.Contains(seen, key)
}
func (r *registry) rememberRequest(rec appRecord, key string) error {
	if e := os.MkdirAll(filepath.Dir(r.requestPath(rec)), 0700); e != nil {
		return e
	}
	var seen []string
	if b, e := os.ReadFile(r.requestPath(rec)); e == nil && len(b) <= 64<<10 {
		_ = json.Unmarshal(b, &seen)
	}
	if len(seen) > 256 {
		seen = nil
	}
	if !slices.Contains(seen, key) {
		seen = append(seen, key)
	}
	b, e := json.Marshal(seen)
	if e != nil {
		return e
	}
	return atomic(r.requestPath(rec), b)
}
func (a *frontend) queuePermissionRequest() {
	if a.model == nil || a.model.Ejecucion == nil || len(a.model.Ejecucion.SolicitudesPermisos) == 0 || a.saving || a.requestPending || a.session == nil {
		return
	}
	if a.requestSeen == nil {
		a.requestSeen = map[string]bool{}
	}
	epoch := a.epoch
	a.requestPending = true
	later(func() {
		a.requestPending = false
		if epoch != a.epoch || a.saving || a.session == nil {
			return
		}
		a.showPermissionRequest()
	})
}
func (a *frontend) showPermissionRequest() {
	rec, e := a.reg.findRecord(a.running)
	if e != nil {
		a.err(e)
		return
	}
	// Reuse the verified manifest and previously stored decision, never trust an
	// arbitrary permission string or package supplied by guest code.
	declared, e := a.reg.declaredPermissions(rec)
	if e != nil {
		a.err(e)
		return
	}
	granted, e := a.reg.permissionDecision(rec)
	if e != nil {
		a.err(e)
		return
	}
	for _, p := range a.ephemeralGrants {
		if !slices.Contains(granted, p) {
			granted = append(granted, p)
		}
	}
	requested, helper := requestsOf(a.model, declared, granted)
	if len(requested) == 0 {
		return
	}
	key := strings.Join(requested, "|")
	if helper {
		key = "helper:" + key
	} else if a.reg.requestAnswered(rec, key) {
		return
	}
	if a.requestSeen[key] {
		return
	}
	a.requestSeen[key] = true
	d := dialogNew()
	windowTitle(d, "Solicitud de permisos Android")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	pack(body, label(rec.Nombre+"\n"+rec.Paquete+" solicita:"), false)
	for _, p := range requested {
		pack(body, label(p), false)
	}
	note := "Decisión virtual guardada para esta instalación exacta. No concede permisos de Linux."
	if helper {
		note = "Ayuda del emulador: acceso sólo a la ROM Android durante esta ejecución. No concede permisos del host ni se guarda."
	}
	l := label(note)
	widgetSize(l, 390, -1)
	pack(body, l, false)
	dialogButtonNew(d, "Denegar", -6)
	dialogButtonNew(d, "Permitir", 1)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	widgetDestroy(d)
	a.saving = false
	if answer != 1 {
		if !helper {
			if e = a.reg.rememberRequest(rec, key); e != nil {
				a.err(e)
				return
			}
		}
		trace(map[string]any{"solicitudPermisoHost": map[string]any{"paquete": rec.Paquete, "permisos": requested, "permitido": false, "helper": helper}})
		return
	}
	next := append(slices.Clone(granted), requested...)
	if !validGranted(next, declared) {
		a.err(fmt.Errorf("solicitud no coincide con manifiesto"))
		return
	}
	s, m, e := a.reg.openWithPermissions(rec.Paquete, next, true)
	if e != nil {
		a.err(e)
		return
	}
	if m.Ejecucion == nil || m.Ejecucion.Error != "" {
		s.close()
		a.say("El guest no pudo aplicar permisos")
		return
	}
	if !helper {
		if e = a.reg.storePermissions(rec, next, declared); e != nil {
			s.close()
			a.err(e)
			return
		}
		if e = a.reg.rememberRequest(rec, key); e != nil {
			s.close()
			a.err(e)
			return
		}
	}
	if helper {
		a.ephemeralGrants = slices.Clone(next)
	}
	a.closeGuest()
	a.activateGuest(rec.Paquete, s, m)
	trace(map[string]any{"solicitudPermisoHost": map[string]any{"paquete": rec.Paquete, "permisos": requested, "permitido": true, "helper": helper}})
}
