// System profiles are chosen explicitly by the host owner and validated by the
// shared runtime. The running guest never receives a host-controlled file path.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const maxSystemProfile = (256 << 20) + (1 << 20)

func (r *registry) profilePath() string { return filepath.Join(r.root, "system-profile.zip") }
func (r *registry) setProfile(file string, app appRecord) error {
	f, e := os.Open(file)
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() {
		return errors.New("solo ZIP regular")
	}
	b, e := readBounded(f, maxSystemProfile)
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(r.root, "profile-*.zip")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if _, e = tmp.Write(b); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bin, "preview", "--sin-ejecutar", "--perfil-sistema", tmp.Name(), r.apk(app))
	cmd.Env = []string{"LANG=C.UTF-8", "TZ=UTC"}
	cmd.Dir = r.root
	output, e := cmd.Output()
	if e != nil {
		return fmt.Errorf("perfil rechazado por el núcleo: %w", e)
	}
	var m model
	if e = json.Unmarshal(output, &m); e != nil {
		return e
	}
	if m.Paquete != app.Paquete || m.Error != "" {
		return errors.New("perfil no verificado")
	}
	if e = os.Rename(tmp.Name(), r.profilePath()); e != nil {
		return e
	}
	return nil
}
func (r *registry) clearProfile() error {
	e := os.Remove(r.profilePath())
	if os.IsNotExist(e) {
		return nil
	}
	return e
}
func (a *frontend) openSystemProfile() {
	if a.saving {
		return
	}
	rows, e := a.reg.list()
	if e != nil {
		a.err(e)
		return
	}
	if len(rows) == 0 {
		a.say("Instala primero una APK para validar el perfil del sistema")
		return
	}
	app := rows[0]
	if a.running != "" {
		if r, e := a.reg.findRecord(a.running); e == nil {
			app = r
		}
	}
	d := dialogNew()
	windowTitle(d, "Perfil Android del sistema")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	msg := "No hay perfil ZIP seleccionado."
	if info, e := os.Stat(a.reg.profilePath()); e == nil {
		msg = fmt.Sprintf("Perfil activo: %d bytes; se aplica al abrir o reiniciar.", info.Size())
	}
	pack(body, label(msg), false)
	pack(body, label("Usa un ZIP compatible API/ABI. Se valida con el núcleo Go; no concede acceso a archivos del host."), false)
	dialogButtonNew(d, "Cancelar", -6)
	dialogButtonNew(d, "Quitar perfil", 1)
	dialogButtonNew(d, "Elegir ZIP", 2)
	a.saving = true
	widgetShowAll(d)
	choice := dialogRun(d)
	widgetDestroy(d)
	a.saving = false
	if choice == 1 {
		if e = a.reg.clearProfile(); e != nil {
			a.err(e)
			return
		}
		a.say("Perfil retirado; se aplica al reiniciar")
		return
	}
	if choice != 2 {
		return
	}
	a.saving = true
	path := pickKind(a.window, "Perfil Android ZIP", "*.zip")
	a.saving = false
	if path == "" {
		return
	}
	if e = a.reg.setProfile(path, app); e != nil {
		a.err(e)
		return
	}
	a.say("Perfil ZIP validado por Go; se aplica al abrir o reiniciar")
	trace(map[string]any{"perfilSistemaHost": true})
}
