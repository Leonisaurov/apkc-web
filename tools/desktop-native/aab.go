// AAB local: usa aab-plan/aab-apk del mismo ejecutable Go. Sólo el perfil y
// selección de módulos son GTK; no se duplican recursos, DEX ni conversión.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const maxAAB = 512 << 20

var moduleName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,127}$`)

type modulePlan struct {
	Nombre, Tipo, Entrega, Fusing, Motivo string
	Incluido                              bool
	Condiciones, Dependencias             []string
}
type aabPlan struct {
	Version, SDK  int
	Seleccionados []string
	Modulos       []modulePlan
}

func validAABPlan(p aabPlan, sdk int) bool {
	if p.Version != 1 || p.SDK != sdk || len(p.Modulos) > 512 {
		return false
	}
	seen := map[string]bool{"base": true}
	for _, m := range p.Modulos {
		if !moduleName.MatchString(m.Nombre) || seen[m.Nombre] {
			return false
		}
		seen[m.Nombre] = true
	}
	if !slices.Contains(p.Seleccionados, "base") {
		return false
	}
	for _, id := range p.Seleccionados {
		if !seen[id] {
			return false
		}
	}
	return true
}
func (r *registry) stageAAB(path string) (string, func(), error) {
	in, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return "", nil, e
	}
	defer in.Close()
	st, e := in.Stat()
	if e != nil {
		return "", nil, e
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > maxAAB {
		return "", nil, errors.New("AAB no es un archivo regular o supera 512 MiB")
	}
	dir, e := os.MkdirTemp(r.root, "aab-")
	if e != nil {
		return "", nil, e
	}
	clean := func() { os.RemoveAll(dir) }
	name := filepath.Join(dir, "input.aab")
	f, e := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		clean()
		return "", nil, e
	}
	n, e := io.Copy(f, io.LimitReader(in, maxAAB+1))
	ce := f.Close()
	if e != nil || ce != nil || n != st.Size() || n > maxAAB {
		clean()
		return "", nil, errors.New("AAB cambió o no se pudo copiar")
	}
	return name, clean, nil
}
func (r *registry) aabCommand(dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"LANG=C.UTF-8", "TZ=UTC"}
	out, e := cmd.Output()
	if e != nil {
		return nil, fmt.Errorf("APKC %s: %w", args[0], e)
	}
	return out, nil
}
func (r *registry) aabPlan(path string, sdk int) (aabPlan, error) {
	var plan aabPlan
	if sdk < 1 || sdk > 1000 {
		return plan, errors.New("API Android fuera de rango")
	}
	b, e := r.aabCommand(filepath.Dir(path), "aab-plan", "--sdk", strconv.Itoa(sdk), path)
	if e != nil {
		return plan, e
	}
	if e = json.NewDecoder(bytes.NewReader(b)).Decode(&plan); e != nil || !validAABPlan(plan, sdk) {
		return plan, errors.New("plan AAB inválido")
	}
	return plan, nil
}
func (a *frontend) chooseAABProfile(path string) (sdk int, include []string, ok bool) {
	sdk = 35
	previous := map[string]bool{}
	for {
		plan, e := a.reg.aabPlan(path, sdk)
		if e != nil {
			a.err(e)
			return 0, nil, false
		}
		d := dialogNew()
		windowTitle(d, "Perfil Android del AAB")
		windowTransient(d, a.window)
		windowModal(d, 1)
		c := dialogContent(d)
		borderWidth(c, 12)
		pack(c, label("Convierte el AAB a una APK monolítica sin firmar.\nElige API y módulos opcionales del bundle."), false)
		sdkRow := box(false, 6)
		pack(sdkRow, label("API Android"), false)
		input := entryNew()
		entryWidth(input, 5)
		entryText(input, strconv.Itoa(sdk))
		pack(sdkRow, input, false)
		pack(c, sdkRow, false)
		scroll := scrolledNew(0, 0)
		scrolledPolicy(scroll, 2, 1)
		widgetSize(scroll, 360, int32(max(80, min(440, len(plan.Modulos)*55))))
		rows := box(true, 4)
		pack(rows, label("base · incluido por el plan"), false)
		containerAdd(scroll, rows)
		pack(c, scroll, true)
		choices := map[string]widget{}
		for _, m := range plan.Modulos {
			optional := m.Tipo == "feature" && m.Entrega == "on-demand"
			b := checkNew(m.Nombre + " · " + m.Tipo + " / " + m.Entrega)
			if m.Incluido || optional && previous[m.Nombre] {
				checkActive(b, 1)
			}
			if !optional {
				widgetSensitive(b, 0)
			} else {
				choices[m.Nombre] = b
			}
			pack(rows, b, false)
			if m.Motivo != "" {
				pack(rows, label(m.Motivo), false)
			}
		}
		dialogButtonNew(d, "Cancelar", 0)
		dialogButtonNew(d, "Recalcular API", 2)
		dialogButtonNew(d, "Convertir e importar", 1)
		widgetShowAll(d)
		answer := dialogRun(d)
		newSDK, e := strconv.Atoi(strings.TrimSpace(entryGet(input)))
		previous = map[string]bool{}
		include = nil
		for _, m := range plan.Modulos {
			if b := choices[m.Nombre]; b != 0 && checkGet(b) != 0 {
				previous[m.Nombre] = true
				include = append(include, m.Nombre)
			}
		}
		widgetDestroy(d)
		if answer != 1 && answer != 2 {
			return 0, nil, false
		}
		if e != nil || newSDK < 1 || newSDK > 1000 {
			a.say("API Android inválida")
			continue
		}
		if answer == 2 || newSDK != sdk {
			sdk = newSDK
			continue
		}
		return sdk, include, true
	}
}
func (a *frontend) convertAAB(path string, open bool) bool {
	if a.saving {
		return false
	}
	a.saving = true
	defer func() { a.saving = false }()
	staged, clean, e := a.reg.stageAAB(path)
	if e != nil {
		a.err(e)
		return false
	}
	defer clean()
	sdk, include, ok := a.chooseAABProfile(staged)
	if !ok {
		return false
	}
	output := filepath.Join(filepath.Dir(staged), "converted.apk")
	args := []string{"aab-apk", "--sdk", strconv.Itoa(sdk)}
	if len(include) > 0 {
		args = append(args, "--incluir", strings.Join(include, ","))
	}
	args = append(args, "-o", output, staged)
	if _, e = a.reg.aabCommand(filepath.Dir(staged), args...); e != nil {
		a.err(e)
		return false
	}
	rec, e := a.reg.install(output)
	if e != nil {
		a.err(e)
		return false
	}
	a.refresh()
	a.say("AAB convertido; instalación verificada: " + rec.Nombre)
	trace(map[string]any{"aabConvertido": map[string]any{"paquete": rec.Paquete, "sdk": sdk, "modulos": include, "sha256": rec.SHA256, "bytes": rec.Bytes}})
	if open {
		a.open(rec.Paquete)
		return a.session != nil && a.running == rec.Paquete
	}
	return true
}
