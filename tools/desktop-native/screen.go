// Same contract as Studio's modeloConPantalla: changing the host framebuffer
// changes presentation, not the guest's Android DisplayMetrics or execution.
package main

import (
	"fmt"
	"math"
	"strconv"
)

type screenSize struct{ Width, Height int }

func (s screenSize) valid() bool {
	return s.Width >= 200 && s.Width <= 1600 && s.Height >= 240 && s.Height <= 2000
}
func (s screenSize) effective() screenSize {
	if !s.valid() {
		return screenSize{360, 640}
	}
	return s
}
func scaledRect(r rect, sx, sy float64) rect {
	round := func(v float64) int { return int(math.Round(v)) }
	// Round both edges so adjacent children share an edge.
	x, y := round(float64(r.X)*sx), round(float64(r.Y)*sy)
	return rect{x, y, round(float64(r.X+r.Ancho)*sx) - x, round(float64(r.Y+r.Alto)*sy) - y}
}
func screenScaledNode(n *node, sx, sy float64) *node {
	if n == nil {
		return nil
	}
	copy := *n
	copy.Rect = scaledRect(n.Rect, sx, sy)
	copy.ScaleX, copy.ScaleY = sx, sy
	if n.Clip != nil {
		c := scaledRect(*n.Clip, sx, sy)
		copy.Clip = &c
	}
	round := func(v int, f float64) int { return int(math.Round(float64(v) * f)) }
	copy.Padding.Izq = round(n.Padding.Izq, sx)
	copy.Padding.Der = round(n.Padding.Der, sx)
	copy.Padding.Arr = round(n.Padding.Arr, sy)
	copy.Padding.Aba = round(n.Padding.Aba, sy)
	copy.Hijos = make([]*node, len(n.Hijos))
	for i, h := range n.Hijos {
		copy.Hijos[i] = screenScaledNode(h, sx, sy)
	}
	return &copy
}
func scaleModel(m *model, d screenSize) *model {
	if m == nil || m.Pantalla.Ancho < 1 || m.Pantalla.Alto < 1 {
		return m
	}
	d = d.effective()
	if d.Width == m.Pantalla.Ancho && d.Height == m.Pantalla.Alto {
		return m
	}
	sx, sy := float64(d.Width)/float64(m.Pantalla.Ancho), float64(d.Height)/float64(m.Pantalla.Alto)
	c := *m
	c.Pantalla = scaledRect(m.Pantalla, sx, sy)
	c.Raiz = screenScaledNode(m.Raiz, sx, sy)
	if m.Dialogo != nil && m.Dialogo.Contenido != nil {
		d := *m.Dialogo
		box := *d.Contenido
		box.Ancho = int(math.Round(float64(box.Ancho) * sx))
		box.Alto = int(math.Round(float64(box.Alto) * sy))
		box.Raiz = screenScaledNode(box.Raiz, sx, sy)
		d.Contenido = &box
		c.Dialogo = &d
	}
	return &c
}
func (a *frontend) setScreen(s screenSize) {
	a.screen = s
	a.model = a.presentation(a.rawModel)
	a.revision++
	a.render("", -1)
	trace(map[string]any{"pantallaHost": a.screen.effective()})
}
func (a *frontend) openScreen() {
	d := dialogNew()
	windowTitle(d, "Tamaño del framebuffer Android")
	windowTransient(d, a.window)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	pack(body, label("Presentación del mismo modelo Go (no modifica DisplayMetrics)"), false)
	current := a.screen.effective()
	row := box(false, 5)
	width, height := entryNew(), entryNew()
	entryText(width, strconv.Itoa(current.Width))
	entryText(height, strconv.Itoa(current.Height))
	entryWidth(width, 6)
	entryWidth(height, 6)
	pack(row, label("Ancho"), false)
	pack(row, width, false)
	pack(row, label("Alto"), false)
	pack(row, height, false)
	pack(body, row, false)
	dialogButtonNew(d, "Cancelar", -6)
	dialogButtonNew(d, "360×640", 1)
	dialogButtonNew(d, "411×823", 2)
	dialogButtonNew(d, "Aplicar", 3)
	dialogButtonNew(d, "Pantalla completa (F11)", 4)
	a.saving = true
	widgetShowAll(d)
	answer := dialogRun(d)
	w, e1 := strconv.Atoi(entryGet(width))
	h, e2 := strconv.Atoi(entryGet(height))
	widgetDestroy(d)
	a.saving = false
	switch answer {
	case 1:
		w, h = 360, 640
	case 2:
		w, h = 411, 823
	case 3:
		if e1 != nil || e2 != nil {
			a.say("Tamaño inválido")
			return
		}
	case 4:
		a.toggleFullscreen()
		return
	default:
		return
	}
	size := screenSize{w, h}
	if !size.valid() {
		a.say("Tamaño permitido: 200–1600 × 240–2000")
		return
	}
	c, e := a.reg.deviceSettings()
	if e != nil {
		a.err(e)
		return
	}
	c.Screen = size
	if e = a.reg.saveDevice(c); e != nil {
		a.err(e)
		return
	}
	a.setScreen(size)
	a.say(fmt.Sprintf("Framebuffer: %d×%d", w, h))
}

// The phone view fits the selected framebuffer aspect ratio into the actual
// native window; it never changes the saved device settings or guest metrics.
func fitScreen(base screenSize, width, height int) screenSize {
	base = base.effective()
	if width < 1 || height < 1 {
		return base
	}
	factor := math.Min(float64(width)/float64(base.Width), float64(height)/float64(base.Height))
	factor = math.Min(factor, math.Min(1600/float64(base.Width), 2000/float64(base.Height)))
	result := screenSize{int(math.Floor(float64(base.Width) * factor)), int(math.Floor(float64(base.Height) * factor))}
	if !result.valid() {
		return base
	}
	return result
}
func (a *frontend) displaySize() screenSize {
	if a.fullscreen && a.phoneScreen.valid() {
		return a.phoneScreen
	}
	return a.screen.effective()
}
func (a *frontend) fitPhone() {
	if !a.fullscreen {
		return
	}
	var al gtkAllocation
	widgetGetAllocation(a.window, &al)
	// Border and the real exit bar; reserve enough room for the explicit share offer.
	reserved := a.geometry(a.phoneBar).Alto + 40
	if a.consent != 0 {
		reserved += a.geometry(a.consent).Alto + 8
	}
	target := fitScreen(a.screen, int(al.Width)-28, int(al.Height)-reserved)
	if target == a.phoneScreen {
		return
	}
	a.phoneScreen = target
	a.model = a.presentation(a.rawModel)
	a.revision++
	a.render("", -1)
	trace(map[string]any{"phoneViewport": target})
}
