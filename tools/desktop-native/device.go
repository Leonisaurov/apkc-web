// Virtual configuration is persisted and passed only as arguments to the
// shared Go session. No host hardware is claimed or inspected.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type deviceSettings struct {
	Screen   screenSize
	Locale   string
	Features []string
}

var featureName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)
var localeName = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)

func (c deviceSettings) valid() bool {
	if c.Screen != (screenSize{}) && !c.Screen.valid() {
		return false
	}
	if c.Locale != "" && !localeName.MatchString(c.Locale) {
		return false
	}
	if len(c.Features) > 64 {
		return false
	}
	for _, f := range c.Features {
		if len(f) > 160 || !featureName.MatchString(f) {
			return false
		}
	}
	return true
}
func (r *registry) deviceSettings() (deviceSettings, error) {
	var d deviceSettings
	root, e := os.OpenRoot(r.root)
	if e != nil {
		return d, e
	}
	defer root.Close()
	f, e := root.Open("device.json")
	if os.IsNotExist(e) {
		return d, nil
	}
	if e != nil {
		return d, e
	}
	defer f.Close()
	b, e := readBounded(f, 16<<10)
	if e != nil {
		return d, e
	}
	if e = json.Unmarshal(b, &d); e != nil {
		return d, e
	}
	if !d.valid() {
		return d, errors.New("configuración virtual inválida")
	}
	return d, nil
}
func (r *registry) saveDevice(d deviceSettings) error {
	if !d.valid() {
		return errors.New("idioma o características inválidas")
	}
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	return atomic(filepath.Join(r.root, "device.json"), b)
}
func (a *frontend) openDeviceSettings() {
	c, e := a.reg.deviceSettings()
	if e != nil {
		a.err(e)
		return
	}
	d := dialogNew()
	windowTitle(d, "Dispositivo Android virtual")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	pack(body, label("Idioma del guest (vacío = predeterminado, es, es-MX)"), false)
	loc := entryNew()
	entryText(loc, c.Locale)
	entryMax(loc, 12)
	pack(body, loc, false)
	pack(body, label("Características virtuales, separadas por coma; no hardware físico"), false)
	features := entryNew()
	entryText(features, strings.Join(c.Features, ","))
	entryMax(features, 10000)
	entryWidth(features, 55)
	pack(body, features, false)
	dialogButtonNew(d, "Cancelar", -6)
	dialogButtonNew(d, "Aplicar y reiniciar", 1)
	a.saving = true
	widgetShowAll(d)
	result := dialogRun(d)
	c.Locale = strings.TrimSpace(entryGet(loc))
	c.Features = nil
	seen := map[string]bool{}
	for _, s := range strings.FieldsFunc(entryGet(features), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		if !seen[s] {
			c.Features = append(c.Features, s)
			seen[s] = true
		}
	}
	widgetDestroy(d)
	a.saving = false
	if result != 1 {
		return
	}
	if e = a.reg.saveDevice(c); e != nil {
		a.err(e)
		return
	}
	a.say("Configuración Android virtual guardada")
	if a.running != "" {
		a.open(a.running)
	}
}
func (a *frontend) togglePause() {
	if a.session == nil {
		a.say("No hay una aplicación en ejecución")
		return
	}
	a.paused = !a.paused
	if a.paused {
		a.say("Reloj lógico pausado; las acciones manuales siguen disponibles")
	} else {
		a.say("Reloj lógico reanudado")
	}
	trace(map[string]any{"relojPausadoHost": a.paused})
}
func (a *frontend) toggleFullscreen() {
	a.fullscreen = !a.fullscreen
	if a.fullscreen {
		windowGetSize(a.window, &a.windowedWidth, &a.windowedHeight)
		widgetHide(a.sidebar)
		widgetShowAll(a.phoneBar)
		windowFullscreen(a.window)
		later(a.fitPhone)
	} else {
		a.phoneScreen = screenSize{}
		widgetHide(a.phoneBar)
		widgetShowAll(a.sidebar)
		a.model = a.presentation(a.rawModel)
		a.revision++
		a.render("", -1)
		windowUnfullscreen(a.window)
		later(func() {
			if !a.fullscreen && a.windowedWidth > 0 && a.windowedHeight > 0 {
				windowResize(a.window, a.windowedWidth, a.windowedHeight)
			}
		})
	}
	a.say(fmt.Sprintf("Pantalla completa: %t (F11)", a.fullscreen))
	trace(map[string]any{"phoneFullscreen": a.fullscreen})
}
