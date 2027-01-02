// Equivalente al panel de permisos del Emulador web: decisiones por paquete y
// SHA exactos, sólo permisos de Android declarados por el manifiesto Go.
// Nunca concede un permiso real del SO anfitrión.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"
)

var permissionName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

const maxPermissions = 512

type permissionDecision struct {
	Package string
	SHA256  string
	Granted []string
}

func validPermission(s string) bool { return len(s) <= 240 && permissionName.MatchString(s) }
func validGranted(grants, declared []string) bool {
	if len(grants) > maxPermissions {
		return false
	}
	allowed := map[string]bool{}
	for _, p := range declared {
		if validPermission(p) {
			allowed[p] = true
		}
	}
	for _, p := range grants {
		if !allowed[p] {
			return false
		}
		delete(allowed, p)
	}
	return true
}
func (r *registry) findRecord(pkg string) (appRecord, error) {
	rows, e := r.list()
	if e != nil {
		return appRecord{}, e
	}
	for _, a := range rows {
		if a.Paquete == pkg {
			return a, nil
		}
	}
	return appRecord{}, errors.New("APK no instalado")
}
func (r *registry) declaredPermissions(a appRecord) ([]string, error) {
	if e := r.validate(a); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bin, "preview", "--sin-ejecutar", r.apk(a))
	cmd.Env = []string{"LANG=C.UTF-8", "TZ=UTC"}
	b, e := cmd.Output()
	if e != nil {
		return nil, e
	}
	var m model
	if e = json.Unmarshal(b, &m); e != nil {
		return nil, e
	}
	if m.Paquete != a.Paquete || len(m.PermisosDeclarados) > maxPermissions {
		return nil, errors.New("identidad o permisos del APK no válidos")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, p := range m.PermisosDeclarados {
		if validPermission(p) && !seen[p] {
			out = append(out, p)
			seen[p] = true
		}
	}
	sort.Strings(out)
	return out, nil
}
func (r *registry) permissionDecision(a appRecord) ([]string, error) {
	if !packagePattern.MatchString(a.Paquete) || !hexPattern.MatchString(a.SHA256) {
		return nil, errors.New("identidad inválida")
	}
	root, e := os.OpenRoot(r.root)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	f, e := root.Open(filepath.Join("permissions", a.SHA256+".json"))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := readBounded(f, 128<<10)
	if e != nil {
		return nil, e
	}
	var d permissionDecision
	if e = json.Unmarshal(b, &d); e != nil {
		return nil, e
	}
	if d.Package != a.Paquete || d.SHA256 != a.SHA256 || len(d.Granted) > maxPermissions {
		return nil, errors.New("decisión de otra identidad APK")
	}
	return d.Granted, nil
}
func (r *registry) storePermissions(a appRecord, grants, declared []string) error {
	if !packagePattern.MatchString(a.Paquete) || !hexPattern.MatchString(a.SHA256) || !validGranted(grants, declared) {
		return errors.New("decisión de permisos no válida")
	}
	dir := filepath.Join(r.root, "permissions")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	copied := slices.Clone(grants)
	sort.Strings(copied)
	b, e := json.Marshal(permissionDecision{a.Paquete, a.SHA256, copied})
	if e != nil {
		return e
	}
	return atomic(filepath.Join(dir, a.SHA256+".json"), b)
}
func (a *frontend) openPermissions() {
	if a.session == nil || a.saving {
		return
	}
	rec, e := a.reg.findRecord(a.running)
	if e != nil {
		a.err(e)
		return
	}
	declared, e := a.reg.declaredPermissions(rec)
	if e != nil {
		a.err(e)
		return
	}
	prev, e := a.reg.permissionDecision(rec)
	if e != nil {
		a.err(e)
		return
	}
	epoch := a.epoch
	d := dialogNew()
	windowTitle(d, "Permisos Android virtuales")
	windowTransient(d, a.window)
	windowModal(d, 1)
	content := dialogContent(d)
	borderWidth(content, 12)
	pack(content, label(fmt.Sprintf("%s\n%s · %s\nPermisos del manifiesto; no son permisos del Linux anfitrión.\nAplicar, conceder todos o denegar todos reinician esta actividad.", rec.Nombre, rec.Paquete, rec.SHA256[:12])), false)
	inner := box(true, 4)
	scroll := scrolledNew(0, 0)
	scrolledPolicy(scroll, 2, 1)
	widgetSize(scroll, 350, int32(max(60, min(440, len(declared)*36+12))))
	containerAdd(scroll, inner)
	pack(content, scroll, true)
	checks := map[string]widget{}
	controls := map[string]widget{}
	for _, p := range declared {
		w := checkNew(p)
		if slices.Contains(prev, p) {
			checkActive(w, 1)
		}
		pack(inner, w, false)
		checks[p] = w
		controls[p] = w
	}
	if len(declared) == 0 {
		pack(inner, label("La APK no declara permisos."), false)
	}
	const (
		applySelected = 1
		grantAll      = 2
		denyAll       = 3
	)
	controls["cancel"] = dialogButtonNew(d, "Cancelar", 0)
	controls["apply"] = dialogButtonNew(d, "Aplicar", applySelected)
	controls["grantAll"] = dialogButtonNew(d, "Conceder todos", grantAll)
	controls["denyAll"] = dialogButtonNew(d, "Denegar todos", denyAll)
	if len(declared) == 0 {
		widgetSensitive(controls["grantAll"], 0)
		widgetSensitive(controls["denyAll"], 0)
	}
	traceDialogControls(d, "permisosDialogHost", controls)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	proposed := []string{}
	switch answer {
	case applySelected:
		for _, p := range declared {
			if checkGet(checks[p]) != 0 {
				proposed = append(proposed, p)
			}
		}
	case grantAll:
		// La acción explícita concede únicamente la lista validada del
		// manifiesto de esta copia APK, no permisos adicionales del host.
		proposed = append(proposed, declared...)
	case denyAll:
		// La propuesta vacía revoca todos los permisos virtuales.
	}
	widgetDestroy(d)
	a.saving = false
	if answer != applySelected && answer != grantAll && answer != denyAll {
		return
	}
	// El consentimiento corresponde a la identidad que mostró el diálogo.
	if a.session == nil || a.epoch != epoch || a.running != rec.Paquete {
		return
	}
	actual, e := a.reg.findRecord(rec.Paquete)
	if e != nil {
		a.err(e)
		return
	}
	if actual.SHA256 != rec.SHA256 {
		a.say("Permisos no aplicados: cambió la identidad del APK")
		return
	}
	if e = a.reg.validate(actual); e != nil {
		a.err(e)
		return
	}
	sorted := slices.Clone(prev)
	sort.Strings(sorted)
	if slices.Equal(proposed, sorted) {
		return
	}
	// No se destruye ni se cambia la decisión anterior si no llega un nuevo
	// modelo ejecutado correctamente con los permisos propuestos.
	s, m, e := a.reg.openWithPermissions(rec.Paquete, proposed, true)
	if e != nil {
		a.err(e)
		return
	}
	if m.Ejecucion.Error != "" {
		s.close()
		a.say("Permisos no aplicados: " + m.Ejecucion.Error)
		return
	}
	if e = a.reg.storePermissions(rec, proposed, declared); e != nil {
		s.close()
		a.err(e)
		return
	}
	a.closeGuest()
	a.activateGuest(rec.Paquete, s, m)
	a.say("Permisos Android virtuales aplicados; actividad reiniciada")
	trace(map[string]any{"permisosHost": map[string]any{"paquete": rec.Paquete, "concedidos": proposed}})
}
