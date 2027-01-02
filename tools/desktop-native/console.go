// Registro del mismo modelo de ejecución que consume Studio. No se inventan
// mensajes ni se inspecciona el filesystem del host para mostrar una consola.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func consoleText(m *model) string {
	if m == nil || m.Ejecucion == nil {
		return "No hay una aplicación ejecutándose."
	}
	e := m.Ejecucion
	var s strings.Builder
	fmt.Fprintf(&s, "%s\nActividad: %s\nMétodo: %s\nPasos: %d · Reloj lógico: %d ms\nDEX: %s\n", m.Paquete, e.Actividad, e.Metodo, e.Pasos, e.Reloj, strings.Join(m.DexCargados, ", "))
	if e.Error != "" {
		fmt.Fprintf(&s, "ERROR: %s\n", e.Error)
	}
	s.WriteString("\nConsola Android\n")
	for _, l := range e.Consola {
		fmt.Fprintf(&s, "%d [%s] %s\n", l.Secuencia, l.Origen, l.Texto)
	}
	for _, a := range e.Avisos {
		fmt.Fprintf(&s, "[Aviso] %s\n", a)
	}
	for _, v := range []struct {
		name  string
		items []json.RawMessage
	}{
		{"Diagnósticos", e.Diagnosticos}, {"Cortes", e.Cortes}, {"Intercambios", e.Intercambios}, {"Nativos", m.Nativos}, {"Intentos nativos", e.IntentosNativos}, {"Terminales", e.Terminales},
	} {
		if len(v.items) == 0 {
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
		textBufferSet(a.consoleBuffer, consoleText(a.model), -1)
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
	containerAdd(w, sc)
	connect(w, "destroy", func(widget) { a.consoleWindow = 0; a.consoleBuffer = 0 })
	a.refreshConsole()
	widgetShowAll(w)
	windowPresent(w)
}
