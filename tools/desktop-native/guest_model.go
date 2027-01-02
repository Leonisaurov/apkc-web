// Normalización del contrato del núcleo según modeloConEjecucion del renderer
// Studio. No interpreta DEX ni inventa datos; las capturas y el árbol mandan.
package main

import (
	"regexp"
	"strings"
)

const maxModelNodes = 512

var transientText = regexp.MustCompile(`(?i)^(?:loading|cargando|copi|movi|borr|delet|cutting|prepar|escane|busc).*[.][.][.]\s*$`)

func guestKey(n *node) string {
	if n.IDRef != "" {
		return n.IDRef
	}
	return n.ID
}
func guestVisible(n *node) bool {
	return n != nil && n.Visible && n.Visibilidad != "gone" && n.Visibilidad != "invisible"
}
func visitGuestTree(n *node, inheritedList bool, total *int, f func(*node, bool)) {
	if n == nil || *total >= maxModelNodes {
		return
	}
	*total++
	typ := strings.ToLower(n.Tipo)
	inList := inheritedList || strings.Contains(typ, "listview") || strings.Contains(typ, "recyclerview") || strings.Contains(typ, "gridview") || strings.Contains(typ, "adapterview") || strings.Contains(typ, "scrollview") || strings.Contains(strings.ToLower(n.ID), "list")
	f(n, inList)
	for _, child := range n.Hijos {
		visitGuestTree(child, inList, total, f)
	}
}
func prepareGuestModel(m *model) {
	if m == nil || m.Ejecucion == nil {
		return
	}
	e := m.Ejecucion
	if len(e.Dialogos) > 0 {
		d := e.Dialogos[len(e.Dialogos)-1]
		m.Dialogo = &d
	} else if e.Dialogo != nil {
		m.Dialogo = e.Dialogo
	}
	last := map[string]string{}
	lastIdentified := -1
	captures := []textCapture{}
	for _, c := range e.Capturas {
		if c.Origen != "TextView.setText" {
			continue
		}
		captures = append(captures, c)
		id := c.IDRef
		if id == "" {
			id = c.ID
		}
		if id != "" {
			last[id] = c.Texto
			lastIdentified = len(captures) - 1
		}
	}
	if len(captures) == 0 {
		return
	}
	values := []string{}
	for _, c := range captures[lastIdentified+1:] {
		if c.Texto != "" && !transientText.MatchString(strings.TrimSpace(c.Texto)) {
			values = append(values, c.Texto)
		}
	}
	nodes := []*node{}
	count := 0
	visitGuestTree(m.Raiz, false, &count, func(n *node, _ bool) {
		if guestVisible(n) && guestKey(n) == "" && len(n.Hijos) == 0 && (n.Texto != "" || n.Pista != "" || n.Imagen != nil) {
			nodes = append(nodes, n)
		}
	})
	if len(values) > len(nodes) {
		values = values[len(values)-len(nodes):]
	}
	byNode := map[*node]string{}
	for i, v := range values {
		if i < len(nodes) {
			byNode[nodes[i]] = v
		}
	}
	count = 0
	visitGuestTree(m.Raiz, false, &count, func(n *node, inList bool) {
		if text, ok := last[guestKey(n)]; ok {
			v := text
			n.TextoDinamico = &v
		}
		if text, ok := byNode[n]; ok {
			v := text
			n.TextoDinamico = &v
		}
		if inList && guestKey(n) == "" && n.Imagen == nil && n.Recurso == "" && strings.Contains(strings.ToLower(n.Tipo), "textview") && transientText.MatchString(strings.TrimSpace(n.text())) {
			n.Visible = false
		}
	})
}
func contentSize(n *node, w, h int) (int, int) {
	width, height := w, h
	count := 0
	visitGuestTree(n, false, &count, func(v *node, _ bool) {
		if !guestVisible(v) {
			return
		}
		// Acota geometrías anómalas; conserva las coordenadas del modelo
		// en el rango que permite GtkFixed sin desbordar enteros.
		right, bottom := v.Rect.X+max(0, v.Rect.Ancho), v.Rect.Y+max(0, v.Rect.Alto)
		if right > width && right <= 100000 {
			width = right
		}
		if bottom > height && bottom <= 100000 {
			height = bottom
		}
	})
	return width, height
}

func simpleType(t string) string {
	if i := strings.LastIndex(t, "."); i >= 0 {
		return t[i+1:]
	}
	return t
}
func displayText(n *node) string {
	t := simpleType(n.Tipo)
	if strings.Contains(t, "Button") && !strings.HasPrefix(n.ID, "id/menu_") && t != "RadioButton" && t != "ToggleButton" {
		return strings.ToUpper(n.text())
	}
	return n.text()
}

// Nested Android controls take precedence over an enclosing clickable row.
// This matches Studio's deepest-target hit test and keeps editors interactive.
func nestedGuestTarget(n *node) bool {
	if !guestVisible(n) || guestKey(n) == "" {
		return false
	}
	if n.Oyente || n.Tactil || n.Marcado != nil {
		return true
	}
	switch simpleType(n.Tipo) {
	case "EditText", "AutoCompleteTextView", "MultiAutoCompleteTextView", "TextInputEditText":
		return true
	}
	return false
}
