package main

import (
	"encoding/hex"
	"math"
	"regexp"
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
// IDs, widgets or hit targets are added to the guest model. Never obscure
// actual content from another branch of the tree sharing these same bounds.
type sketchRegion struct {
	bounds rect
	fondo  string
}

type sketchEntry struct {
	n     *node
	depth int
}

func sketchVisibleTree(root *node) []sketchEntry {
	var nodes []sketchEntry
	var walk func(*node, int)
	walk = func(n *node, depth int) {
		if len(nodes) >= maxModelNodes || !guestVisible(n) {
			return
		}
		nodes = append(nodes, sketchEntry{n, depth})
		for _, child := range n.Hijos {
			walk(child, depth+1)
		}
	}
	walk(root, 0)
	return nodes
}

func sketchIntersection(a, b rect) rect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return rect{x, y, max(0, min(a.X+a.Ancho, b.X+b.Ancho)-x), max(0, min(a.Y+a.Alto, b.Y+b.Alto)-y)}
}

func sketchContent(n *node) bool {
	// Pista on an unresolved custom class is not a rendered control in GTK.
	// Ordinary text inputs, actual artwork, listeners and custom Canvas
	// operations all take precedence over the diagnostic.
	return n.text() != "" || n.Imagen != nil || n.Oyente || n.Tactil ||
		n.Marcado != nil || (n.Dibujo != nil && len(n.Dibujo.Operaciones) > 0) || nestedGuestTarget(n)
}

func sketchScale(m *model) (float64, float64) {
	sx, sy := m.Raiz.ScaleX, m.Raiz.ScaleY
	if sx <= 0 || !validCoord(sx) {
		sx = 1
	}
	if sy <= 0 || !validCoord(sy) {
		sy = 1
	}
	return sx, sy
}

func collectUnresolvedRegions(m *model) (out []sketchRegion) {
	if m == nil || m.Raiz == nil || m.Ejecucion == nil || m.Ejecucion.Error == "" {
		return nil
	}
	nodes := sketchVisibleTree(m.Raiz)
	if len(nodes) >= maxModelNodes {
		// Don't cover an unvisited real node if the model exceeds our budget.
		return nil
	}
	_, sy := sketchScale(m)
	minHeight := max(1, int(math.Round(104*sy)))
	seen := map[rect]bool{}
	for _, e := range nodes {
		n := e.n
		t := strings.ToLower(n.Tipo)
		if !strings.Contains(t, "fragmentcontainerview") && !strings.Contains(t, "recyclerview") && !strings.Contains(t, "listview") && !strings.Contains(t, "adapterview") && !strings.Contains(t, "gridview") {
			continue
		}
		r := sketchIntersection(n.Rect, m.Pantalla)
		if r.Ancho <= 0 || r.Alto < minHeight || seen[r] || sketchContent(n) {
			continue
		}
		content := false
		for _, candidate := range nodes {
			if !sketchContent(candidate.n) {
				continue
			}
			overlap := sketchIntersection(r, candidate.n.Rect)
			if overlap.Ancho > 0 && overlap.Alto > 0 {
				content = true
				break
			}
		}
		if content {
			continue
		}
		seen[r] = true
		out = append(out, sketchRegion{r, n.Fondo})
	}
	return out
}

func unresolvedRegions(m *model) (out []rect) {
	for _, r := range collectUnresolvedRegions(m) {
		out = append(out, r.bounds)
	}
	return out
}

// A measured toolbar is the only justification for composing system margins
// in this failed-guest preview. This mirrors Studio's generic decor condition,
// but does not apply it to an otherwise functioning guest where GTK would
// also need to move hit targets. No synthesized toolbar buttons or labels.
var sketchBarID = regexp.MustCompile("(?i)(?:^|/)(?:toolbar|actionbar|appbar|header|statusbar|navigation|barra|cabecera)")
var sketchHeaderID = regexp.MustCompile("(?i)(Toolbar|ActionBar|action_bar|cabecera|header)")

type sketchDecor struct {
	top, bottom int
	header      rect
	maskHeight  int
	maskColor   string
}

func measuredSketchChildren(n *node) bool {
	for _, child := range n.Hijos {
		if guestVisible(child) && child.Rect.Ancho > 0 && child.Rect.Alto > 0 {
			return true
		}
	}
	return false
}

func unresolvedDecor(m *model, regions []sketchRegion) sketchDecor {
	var d sketchDecor
	if len(regions) == 0 || m.Raiz == nil || m.Pantalla.Ancho < 1 || m.Pantalla.Alto < 1 {
		return d
	}
	// Restrict to an empty whole-screen fallback, so no decoration can
	// cover a real measured sibling outside the unresolved region.
	whole := false
	for _, r := range regions {
		if r.bounds == m.Pantalla {
			whole = true
			break
		}
	}
	if !whole {
		return d
	}
	_, sy := sketchScale(m)
	nodes := sketchVisibleTree(m.Raiz)
	var toolbar, mask *sketchEntry
	for i := range nodes {
		e := &nodes[i]
		n := e.n
		r := n.Rect
		if sketchContent(n) {
			return sketchDecor{}
		}
		if r.Y > int(math.Round(8*sy)) || r.Alto < int(math.Round(8*sy)) ||
			r.Alto > m.Pantalla.Alto/2 || r.Ancho < m.Pantalla.Ancho*7/10 {
			continue
		}
		isBar := sketchBarID.MatchString(n.ID) || sketchBarID.MatchString(n.Tipo)
		if toolbar == nil && sketchHeaderID.MatchString(n.Tipo+" "+n.ID) && isBar && measuredSketchChildren(n) {
			toolbar = e
		}
		// Studio's upper mask chooses a measured empty bar by identifier,
		// then a shallow unpopulated layout. Never invent its dimensions.
		isContainer := strings.Contains(n.Tipo, "Layout") || strings.Contains(n.Tipo, "ScrollView")
		if e.depth == 0 || measuredSketchChildren(n) || !(isBar || isContainer) {
			continue
		}
		if mask == nil ||
			(isBar && !(sketchBarID.MatchString(mask.n.ID) || sketchBarID.MatchString(mask.n.Tipo))) ||
			(isBar == (sketchBarID.MatchString(mask.n.ID) || sketchBarID.MatchString(mask.n.Tipo)) &&
				(e.depth < mask.depth || (e.depth == mask.depth && r.Alto > mask.n.Rect.Alto))) {
			mask = e
		}
	}
	if toolbar == nil {
		return d
	}
	d.top = max(1, int(math.Round(48*float64(m.Pantalla.Alto)/640)))
	d.bottom = max(1, int(math.Round(24*float64(m.Pantalla.Alto)/640)))
	d.header = toolbar.n.Rect
	d.header.Alto = max(1, int(math.Round(104*sy)))
	if mask != nil {
		d.maskHeight = min(mask.n.Rect.Y+mask.n.Rect.Alto, m.Pantalla.Alto/2)
		d.maskColor = sketchColor(mask.n.Fondo, sketchColor(m.Raiz.Fondo, sketchColor(m.Raiz.Color, "#ffffff")))
	}
	return d
}

// Studio's schematic palette uses the declared effective theme, or its
// generic reference foreground/accent/divider for an undeclared theme.
func sketchColor(s, fallback string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if !strings.HasPrefix(s, "#") {
		return fallback
	}
	if len(s) == 4 {
		s = "#" + string([]byte{s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	if len(s) == 9 && (s[1:3] == "00" || s[1:3] == "ff") {
		s = "#" + s[3:]
	}
	if len(s) != 7 {
		return fallback
	}
	if _, e := hex.DecodeString(s[1:]); e != nil {
		return fallback
	}
	return s
}

type sketchPalette struct{ fondo, texto, acento, divisor string }

func unresolvedPalette(m *model) sketchPalette {
	p := sketchPalette{"#ffffff", "#30323a", "#cccccc", "#2c2c2c"}
	f := sketchColor(m.Raiz.Fondo, sketchColor(m.Raiz.Color, ""))
	t := sketchColor(m.Raiz.ColorTexto, sketchColor(m.Raiz.Color, ""))
	if f == "" && t == "" {
		return p
	}
	p.fondo = sketchColor(f, p.fondo)
	r, g, b, _, _ := guestRGBA(p.fondo, false)
	delta := -12
	if .2126*r+.7152*g+.0722*b < .5 {
		p.texto = "#ffffff"
		delta = 12
	}
	p.texto = sketchColor(t, p.texto)
	p.acento = p.texto
	components := []byte{byte(max(0, min(255, int(math.Round(r*255))+delta))),
		byte(max(0, min(255, int(math.Round(g*255))+delta))),
		byte(max(0, min(255, int(math.Round(b*255))+delta)))}
	p.divisor = "#" + hex.EncodeToString(components)
	return p
}

func previewSketch(m *model) widget {
	regions := collectUnresolvedRegions(m)
	if len(regions) == 0 {
		return 0
	}
	sx, sy := sketchScale(m)
	d := unresolvedDecor(m, regions)
	p := unresolvedPalette(m)
	// The same nominal 104dp row height as Studio, scaled with the
	// framebuffer. This stays a noninteractive host diagnostic.
	return paintArea(func(cr uintptr) {
		fill := func(col string, x, y, w, h float64) {
			if w > 0 && h > 0 {
				paintColor(cr, col, false)
				cairoRect(cr, x, y, w, h)
				cairoFill(cr)
			}
		}
		cairoSave(cr)
		defer cairoRestore(cr)
		cairoRect(cr, 0, 0, float64(m.Pantalla.Ancho), float64(m.Pantalla.Alto))
		cairoClip(cr)
		cairoSave(cr)
		cairoRect(cr, 0, float64(d.top), float64(m.Pantalla.Ancho), float64(m.Pantalla.Alto-d.top-d.bottom))
		cairoClip(cr)
		for _, region := range regions {
			r := region.bounds
			r.Y += d.top
			cairoSave(cr)
			cairoRect(cr, float64(r.X), float64(r.Y), float64(r.Ancho), float64(r.Alto))
			cairoClip(cr)
			rowH := max(1, 104*sy)
			for i, y := 0, float64(r.Y); y < float64(r.Y+r.Alto); y += rowH {
				fill(sketchColor(region.fondo, p.fondo), float64(r.X), y, float64(r.Ancho), rowH)
				fill(p.acento, float64(r.X)+14*sx, y+38*sy, 28*sx, 28*sy)
				w := math.Max(1, float64(r.Ancho)-70*sx) * (.45 + .18*float64(i%3))
				fill(p.texto, float64(r.X)+56*sx, y+rowH*.64, w, max(1, 7*sy))
				fill(p.divisor, float64(r.X), y+rowH-max(1, sy), float64(r.Ancho), max(1, sy))
				i++
			}
			cairoRestore(cr)
		}
		if d.header.Ancho > 0 {
			r := d.header
			fill(p.acento, float64(r.X), float64(r.Y+d.top), float64(r.Ancho), float64(r.Alto))
			// Studio uses the foreground fill for the toolbar's final rule.
			fill(p.texto, float64(r.X), float64(r.Y+d.top+r.Alto)-max(1, sy), float64(r.Ancho), max(1, sy))
		}
		if d.maskHeight > 0 {
			fill(d.maskColor, 0, float64(d.top), float64(m.Pantalla.Ancho), float64(d.maskHeight))
		}
		cairoRestore(cr)
		fill("#000000", 0, 0, float64(m.Pantalla.Ancho), float64(d.top))
		fill("#000000", 0, float64(m.Pantalla.Alto-d.bottom), float64(m.Pantalla.Ancho), float64(d.bottom))
		trace(map[string]any{"esquemaPreviaHost": len(regions), "interactivo": false, "decorSuperior": d.top, "decorInferior": d.bottom})
	})
}
