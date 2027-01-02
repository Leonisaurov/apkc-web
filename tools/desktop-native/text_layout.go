// Host text metrics mirror Studio's wrap_content correction without altering
// the shared Go guest layout or introducing a browser renderer.
package main

import (
	"math"
	"strconv"
	"strings"
)

func textDP(n *node) float64 {
	s := strings.TrimSpace(n.TamTexto)
	for _, u := range []string{"sp", "dp", "dip", "px"} {
		s = strings.TrimSuffix(s, u)
	}
	if f, e := strconv.ParseFloat(s, 64); e == nil && f >= 1 && f <= 96 {
		return f
	}
	style := strings.ToLower(n.Estilo)
	switch {
	case strings.Contains(style, "1030042"):
		return 22
	case strings.Contains(style, "1030044"):
		return 18
	case strings.Contains(style, "1030046"):
		return 14
	}
	return 14
}
func naturallyWide(n *node) bool { return strings.EqualFold(n.Ancho, "wrap_content") }
func measureText(w widget, n *node) (int, int) {
	text := n.text()
	if text == "" {
		return 0, 0
	}
	if strings.Contains(simpleType(n.Tipo), "Button") {
		text = displayText(n)
	}
	layout := widgetPangoLayout(w, text)
	if layout == 0 {
		return 0, 0
	}
	defer unref(layout)
	desc := pangoDesc()
	defer pangoFree(desc)
	pangoFamily(desc, "Roboto,Noto Sans,Sans")
	size := textDP(n)
	if n.ScaleX > 0 {
		size *= n.ScaleX
	}
	pangoSize(desc, size*1024)
	if strings.Contains(strings.ToLower(n.EstiloTexto), "bold") {
		pangoWeight(desc, 700)
	} else if strings.Contains(simpleType(n.Tipo), "Button") {
		pangoWeight(desc, 500)
	}
	pangoLayoutDesc(layout, desc)
	var width, height int32
	pangoPixelSize(layout, &width, &height)
	return int(width), int(height)
}
func nativeTextTree(parent widget, n *node, outer rect, count *int, dark bool) *node {
	if n == nil || *count >= maxModelNodes {
		return n
	}
	*count++
	c := *n
	if r, g, b, _, ok := guestRGBA(n.Fondo, false); ok {
		dark = .2126*r+.7152*g+.0722*b < .45
	}
	c.InheritedDark = dark
	if guestVisible(n) && naturallyWide(n) && n.text() != "" && len(n.Hijos) == 0 && n.Rect.Ancho > 0 {
		// The core rect is in dp; GTK measures the actual current font. Preserve
		// the center of a wrap-content child centered by the guest's parent.
		w, h := measureText(parent, n)
		w += n.Padding.Izq + n.Padding.Der
		if strings.Contains(simpleType(n.Tipo), "Button") {
			w += 10
		}
		center := float64(n.Rect.X) + float64(n.Rect.Ancho)/2
		middle := float64(outer.X) + float64(outer.Ancho)/2
		centered := outer.Ancho > 0 && math.Abs(center-middle) <= 1.5
		c.TextCenter = centered
		if w > n.Rect.Ancho {
			limit := max(n.Rect.Ancho, outer.X+outer.Ancho-n.Rect.X)
			if centered {
				limit = outer.Ancho
			}
			c.Rect.Ancho = min(limit, w)
			if centered {
				c.Rect.X = int(math.Round(center - float64(c.Rect.Ancho)/2))
			}
		}
		if strings.EqualFold(n.Alto, "wrap_content") && h+n.Padding.Arr+n.Padding.Aba > n.Rect.Alto {
			c.Rect.Alto = h + n.Padding.Arr + n.Padding.Aba
		}
	}
	c.Hijos = make([]*node, len(n.Hijos))
	for i, h := range n.Hijos {
		c.Hijos[i] = nativeTextTree(parent, h, c.Rect, count, dark)
	}
	return &c
}
func (a *frontend) presentation(m *model) *model {
	m = scaleModel(m, a.displaySize())
	if m == nil || a.window == 0 {
		return m
	}
	copy := *m
	count := 0
	copy.Raiz = nativeTextTree(a.window, m.Raiz, m.Pantalla, &count, false)
	if m.Dialogo != nil && m.Dialogo.Contenido != nil {
		d := *m.Dialogo
		c := *d.Contenido
		count = 0
		c.Raiz = nativeTextTree(a.window, c.Raiz, rect{0, 0, c.Ancho, c.Alto}, &count, false)
		d.Contenido = &c
		copy.Dialogo = &d
	}
	return &copy
}

// GTK size requests are minimums; an unconstrained GtkLabel may allocate
// beyond its Android rectangle and overpaint siblings. Studio's canvas clips
// each fixed box. Keep GTK's accessible text and approximate that clip via
// the real Pango line height and native ellipsizing, not additional guest data.
func boundGuestLabel(parent, labelWidget widget, n *node) {
	if n == nil || n.text() == "" {
		return
	}
	// Measure an actual glyph with the same font/size as the rendered node.
	probe := *n
	probe.Texto, probe.TextoDinamico = "Mg", nil
	_, lineHeight := measureText(parent, &probe)
	if lineHeight < 1 {
		return
	}
	available := max(1, n.Rect.Alto-n.Padding.Arr-n.Padding.Aba)
	lines := max(1, available/lineHeight)
	labelLines(labelWidget, int32(lines))
	labelEllipsize(labelWidget, 3)    // PANGO_ELLIPSIZE_END
	labelLineWrapMode(labelWidget, 2) // PANGO_WRAP_WORD_CHAR
	if width, _ := measureText(parent, n); width > n.Rect.Ancho {
		widgetTooltip(labelWidget, n.text())
	}
}
