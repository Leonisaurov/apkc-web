// Registro del mismo modelo de ejecución que consume Studio. No se inventan
// mensajes ni se inspecciona el filesystem del host para mostrar una consola.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func consoleText(m *model) string { return consoleFiltered(m, "TODO") }
func consoleFiltered(m *model, filter string) string {
	if m == nil || m.Ejecucion == nil {
		return "No hay una aplicación ejecutándose."
	}
	e := m.Ejecucion
	var s strings.Builder
	fmt.Fprintf(&s, "%s\nActividad: %s\nMétodo: %s\nPasos: %d · Reloj lógico: %d ms\nDEX: %s\n", m.Paquete, e.Actividad, e.Metodo, e.Pasos, e.Reloj, strings.Join(m.DexCargados, ", "))
	if e.Error != "" && (filter == "TODO" || filter == "ERROR") {
		fmt.Fprintf(&s, "ERROR: %s\n", e.Error)
	}
	s.WriteString("\nConsola Android\n")
	for _, l := range e.Consola {
		level := "INFO"
		origin := strings.ToLower(l.Origen)
		if strings.Contains(origin, "log.w") {
			level = "WARN"
		} else if strings.Contains(origin, "log.e") || strings.Contains(origin, "log.wtf") {
			level = "ERROR"
		}
		if filter != "TODO" && filter != level {
			continue
		}
		fmt.Fprintf(&s, "%d [%s] %s\n", l.Secuencia, l.Origen, l.Texto)
	}
	for _, a := range e.Avisos {
		if filter != "TODO" && filter != "WARN" {
			continue
		}
		fmt.Fprintf(&s, "[Aviso] %s\n", a)
	}
	if filter == "TODO" || filter == "INFO" {
		for _, c := range e.Capturas {
			fmt.Fprintf(&s, "[Captura] %s %s: %s\n", c.Origen, c.ID, c.Texto)
		}
		for _, p := range e.Pulsaciones {
			fmt.Fprintf(&s, "[Pulsación] %s\n", p)
		}
	}
	for _, v := range []struct {
		name  string
		items []json.RawMessage
	}{
		{"Diagnósticos", e.Diagnosticos}, {"Cortes", e.Cortes}, {"Intercambios", e.Intercambios}, {"Nativos", m.Nativos}, {"Intentos nativos", e.IntentosNativos}, {"Terminales", e.Terminales},
	} {
		if len(v.items) == 0 || filter != "TODO" {
			continue
		}
		fmt.Fprintf(&s, "\n%s\n", v.name)
		for _, raw := range v.items {
			fmt.Fprintln(&s, string(raw))
		}
	}
	return s.String()
}
func (a *frontend) refreshConsole() {
	if a.consoleBuffer != 0 {
		filter := a.consoleFilter
		if filter == "" {
			filter = "TODO"
		}
		textBufferSet(a.consoleBuffer, consoleFiltered(a.model, filter), -1)
	}
}
func (a *frontend) openConsole() {
	if a.consoleWindow != 0 {
		windowPresent(a.consoleWindow)
		return
	}
	w := windowNew(0)
	a.consoleWindow = w
	windowTitle(w, "APKC · Consola y diagnóstico del guest")
	windowTransient(w, a.window)
	windowSize(w, 650, 470)
	tv := textViewNew()
	textViewEditable(tv, 0)
	textViewMonospace(tv, 1)
	textViewWrap(tv, 2)
	a.consoleBuffer = textViewBuffer(tv)
	sc := scrolledNew(0, 0)
	scrolledPolicy(sc, 1, 1)
	containerAdd(sc, tv)
	content := box(true, 4)
	row := box(false, 4)
	controls := map[string]widget{}
	add := func(name string, f func()) { w := button(name, f); controls[name] = w; pack(row, w, false) }
	for _, name := range []string{"TODO", "INFO", "WARN", "ERROR"} {
		label := name
		add(label, func() { a.consoleFilter = label; a.refreshConsole() })
	}
	add("Pulsar", a.openGuestActions)
	add("Avanzar 50 ms", func() {
		if a.session != nil {
			a.event([]string{"--avanzar", "50"}, "", -1)
		}
	})
	pack(content, row, false)
	pack(content, sc, true)
	containerAdd(w, content)
	connect(w, "destroy", func(widget) { a.consoleWindow = 0; a.consoleBuffer = 0 })
	traceDialogControls(w, "consoleHost", controls)
	a.refreshConsole()
	widgetShowAll(w)
	windowPresent(w)
}
