// Native counterpart to Studio's verified deletion of installed APK fichas.
// The source APK is never touched; only exact registry-owned copies are removed.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (r *registry) removeRecords(selected []appRecord) error {
	if len(selected) == 0 {
		return errors.New("selección vacía")
	}
	rows, e := r.list()
	if e != nil {
		return e
	}
	wanted := map[string]string{}
	for _, a := range selected {
		if !packagePattern.MatchString(a.Paquete) || !hexPattern.MatchString(a.SHA256) || wanted[a.Paquete] != "" {
			return errors.New("ficha inválida")
		}
		wanted[a.Paquete] = a.SHA256
	}
	var keep, remove []appRecord
	for _, a := range rows {
		if want := wanted[a.Paquete]; want != "" {
			if a.SHA256 != want {
				return errors.New("la ficha cambió")
			}
			remove = append(remove, a)
		} else {
			keep = append(keep, a)
		}
	}
	if len(remove) != len(wanted) {
		return errors.New("una ficha ya no está instalada")
	}
	if keep == nil {
		keep = []appRecord{}
	}
	index, e := json.Marshal(keep)
	if e != nil {
		return e
	}
	root, e := os.OpenRoot(r.root)
	if e != nil {
		return e
	}
	defer root.Close()
	// Commit the index first. If power is lost before deletion, the old
	// copy is merely unlisted; the registry never references a missing APK.
	if e = atomic(filepath.Join(r.root, "apps.json"), index); e != nil {
		return e
	}
	var cleanup error
	for _, a := range remove {
		if x := root.Remove(filepath.Join("installed", relative(a))); x != nil && !os.IsNotExist(x) {
			cleanup = errors.Join(cleanup, x)
		}
		for _, suffix := range []string{".json", ".requests.json"} {
			if x := root.Remove(filepath.Join("permissions", a.SHA256+suffix)); x != nil && !os.IsNotExist(x) {
				cleanup = errors.Join(cleanup, x)
			}
		}
		_ = root.Remove(filepath.Join("installed", a.Paquete))
	}
	if cleanup != nil {
		return fmt.Errorf("fichas retiradas; limpieza privada pendiente: %w", cleanup)
	}

	return nil
}
func (a *frontend) manageInstalled() {
	if a.saving {
		return
	}
	rows, e := a.reg.list()
	if e != nil {
		a.err(e)
		return
	}
	if len(rows) == 0 {
		a.say("No hay APK instaladas")
		return
	}
	d := dialogNew()
	windowTitle(d, "Gestionar APK instaladas")
	windowTransient(d, a.window)
	windowModal(d, 1)
	content := dialogContent(d)
	borderWidth(content, 12)
	pack(content, label("Selecciona las copias instaladas que deseas quitar. No se elimina su APK original."), false)
	sc := scrolledNew(0, 0)
	scrolledPolicy(sc, 2, 1)
	widgetSize(sc, 420, int32(max(70, min(420, len(rows)*48+10))))
	inner := box(true, 4)
	checks := []widget{}
	controls := map[string]widget{}
	for _, rec := range rows {
		ch := checkNew(rec.Nombre + " · " + rec.Paquete)
		pack(inner, ch, false)
		checks = append(checks, ch)
		controls[rec.Paquete] = ch
	}
	containerAdd(sc, inner)
	pack(content, sc, true)
	controls["cancel"] = dialogButtonNew(d, "Cancelar", -6)
	controls["remove"] = dialogButtonNew(d, "Desinstalar selección", 1)
	traceDialogControls(d, "manageHost", controls)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	selected := []appRecord{}
	if answer == 1 {
		for i, ch := range checks {
			if checkGet(ch) != 0 {
				selected = append(selected, rows[i])
			}
		}
	}
	widgetDestroy(d)
	a.saving = false
	if len(selected) == 0 {
		return
	}
	names := []string{}
	for _, rec := range selected {
		names = append(names, rec.Nombre)
	}
	d = dialogNew()
	windowTitle(d, "Confirmar desinstalación")
	windowTransient(d, a.window)
	windowModal(d, 1)
	content = dialogContent(d)
	borderWidth(content, 12)
	pack(content, label("Quitar "+strings.Join(names, ", ")+" de este emulador.\nSi hay sesión activa, se cerrará para regenerar el registro."), false)
	cancel := dialogButtonNew(d, "Cancelar", -6)
	confirm := dialogButtonNew(d, "Confirmar", 1)
	traceDialogControls(d, "manageConfirmHost", map[string]widget{"cancel": cancel, "confirm": confirm})
	a.saving = true
	widgetShowAll(d)
	answer = dialogRun(d)
	widgetDestroy(d)
	a.saving = false
	if answer != 1 {
		return
	}
	if a.session != nil {
		a.closeGuest()
	}
	if e = a.reg.removeRecords(selected); e != nil {
		a.err(e)
		a.refresh()
		return
	}
	a.refresh()
	a.say(fmt.Sprintf("%d APK retiradas del registro", len(selected)))
	trace(map[string]any{"desinstaladasHost": len(selected)})
}
