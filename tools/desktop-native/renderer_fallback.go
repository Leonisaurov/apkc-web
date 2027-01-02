package main

import (
	"encoding/hex"
	"strings"
)

// Match Studio colorDominante, not a package-specific splash screen.
func dominantIconColor(b *bitmap) string {
	if b == nil {
		return ""
	}
	counts := map[string]int{}
	order := []string{}
	for _, p := range b.Pixeles {
		p = strings.ToLower(strings.TrimSpace(p))
		if len(p) != 9 || p[0] != '#' {
			continue
		}
		v, e := hex.DecodeString(p[1:])
		if e != nil || v[3] < 128 {
			continue
		}
		rgb := p[:7]
		if counts[rgb] == 0 {
			order = append(order, rgb)
		}
		counts[rgb]++
	}
	best := ""
	count := 0
	for _, c := range order {
		if counts[c] > count {
			best = c
			count = counts[c]
		}
	}
	return best
}
func rootBackdrop(m *model) string {
	if m == nil || m.Raiz == nil {
		return ""
	}
	if _, _, _, _, ok := guestRGBA(m.Raiz.Fondo, false); ok {
		return m.Raiz.Fondo
	}
	if _, _, _, _, ok := guestRGBA(m.Raiz.Color, false); ok {
		return m.Raiz.Color
	}
	if m.Icono != nil {
		return dominantIconColor(m.Icono.Imagen)
	}
	return ""
}

// Studio's preview can show a schematic list when the guest failed before
// furnishing rows. This is a presentation-only diagnostic: no text, data,
// IDs, widgets or hit targets are added to the guest model.
func unresolvedRegions(m *model) []rect {
	if m == nil || m.Raiz == nil || m.Ejecucion == nil || m.Ejecucion.Error == "" {
		return nil
	}
	seen := map[rect]bool{}
	var out []rect
	count := 0
	visitGuestTree(m.Raiz, false, &count, func(n *node, _ bool) {
		if !guestVisible(n) || n.Rect.Ancho <= 0 || n.Rect.Alto < 104 {
			return
		}
		t := strings.ToLower(n.Tipo)
		if !strings.Contains(t, "fragmentcontainerview") && !strings.Contains(t, "recyclerview") && !strings.Contains(t, "listview") && !strings.Contains(t, "adapterview") && !strings.Contains(t, "gridview") {
			return
		}
		content := false
		cnt := 0
		for _, h := range n.Hijos {
			visitGuestTree(h, false, &cnt, func(d *node, _ bool) {
				if guestVisible(d) && (d.text() != "" || d.Imagen != nil || d.Oyente) {
					content = true
				}
			})
		}
		if content {
			return
		}
		r := n.Rect
		r.Alto = min(r.Alto, m.Pantalla.Alto-r.Y)
		if r.Alto < 104 || seen[r] {
			return
		}
		seen[r] = true
		out = append(out, r)
	})
	return out
}
func previewSketch(m *model) widget {
	regions := unresolvedRegions(m)
	if len(regions) == 0 {
		return 0
	}
	// The same 104dp row height as Studio. Marked as an unresolved model in
	// the host status and never installed into the hit-test tree.
	return paintArea(func(cr uintptr) {
		cairoSave(cr)
		defer cairoRestore(cr)
		cairoRect(cr, 0, 0, float64(m.Pantalla.Ancho), float64(m.Pantalla.Alto))
		cairoClip(cr)
		for _, r := range regions {
			cairoSave(cr)
			cairoRect(cr, float64(r.X), float64(r.Y), float64(r.Ancho), float64(r.Alto))
			cairoClip(cr)
			for i, y := 0, r.Y; y < r.Y+r.Alto; y += 104 {
				paintColor(cr, "#ffffff", false)
				cairoRect(cr, float64(r.X), float64(y), float64(r.Ancho), 104)
				cairoFill(cr)
				paintColor(cr, "#cccccc", false)
				cairoRect(cr, float64(r.X+14), float64(y+38), 28, 28)
				cairoFill(cr)
				paintColor(cr, "#30323a", false)
				w := float64(max(1, r.Ancho-70)) * (.45 + .18*float64(i%3))
				cairoRect(cr, float64(r.X+56), float64(y)+104*.64, w, 7)
				cairoFill(cr)
				paintColor(cr, "#30323a", false)
				cairoRect(cr, float64(r.X), float64(y+103), float64(r.Ancho), 1)
				cairoFill(cr)
				i++
			}
			cairoRestore(cr)
		}
		trace(map[string]any{"esquemaPreviaHost": len(regions), "interactivo": false})
	})
}
