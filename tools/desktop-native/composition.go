// La actividad y el diálogo comparten un viewport GtkOverlay; el contenido
// Android se mide en el núcleo. No se crean ventanas GTK para diálogos guest.
package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func nodeStyle(w widget, n *node) {
	declarations := ""
	txt := n.ColorTexto
	if txt == "" {
		txt = n.Color
	}
	if txt == "" && n.InheritedDark && !strings.Contains(simpleType(n.Tipo), "Button") && !strings.Contains(simpleType(n.Tipo), "EditText") {
		txt = "#eeeeee"
	}
	if r, g, b, _, ok := guestRGBA(txt, false); ok {
		declarations += fmt.Sprintf("color:rgb(%d,%d,%d);", int(r*255+.5), int(g*255+.5), int(b*255+.5))
	}
	if strings.Contains(strings.ToLower(n.EstiloTexto), "bold") {
		declarations += "font-weight:700;"
	}
	if strings.Contains(strings.ToLower(n.EstiloTexto), "italic") {
		declarations += "font-style:italic;"
	}
	if r, g, b, _, ok := guestRGBA(n.Fondo, false); ok {
		declarations += fmt.Sprintf("background-image:none;background-color:rgb(%d,%d,%d);", int(r*255+.5), int(g*255+.5), int(b*255+.5))
	}
	if n.text() != "" || n.Pista != "" {
		size := textDP(n)
		if n.ScaleX > 0 {
			size *= n.ScaleX
		}
		declarations += fmt.Sprintf("font-family:Roboto,\"Noto Sans\",sans-serif;font-size:%.2fpx;", size)
	}
	if declarations == "" {
		return
	}
	css := "* {" + declarations + "}"
	p := cssNew()
	cssLoad(p, css, uintptr(len(css)), 0)
	styleProvider(widgetStyle(w), p, 800)
	unref(p)
}

var cancelToken = regexp.MustCompile(`^dialogo/(afuera|atras)-[1-9][0-9]{0,19}$`)

func validCancel(token, kind string) bool {
	return cancelToken.MatchString(token) && strings.HasPrefix(token, "dialogo/"+kind+"-")
}

// GTK_POLICY_EXTERNAL evita que el tamaño natural de un hijo fuerce a
// crecer el teléfono: GtkViewport conserva el clipping y no añade barras.
func clipped(child widget) widget {
	clip := scrolledNew(0, 0)
	scrolledPolicy(clip, 3, 3)
	containerAdd(clip, child)
	return clip
}

type dialogLayout struct {
	Box                         rect
	ContentWidth, ContentHeight int
	Title, Message              rect
	Buttons                     []rect
}

func layoutDialog(d *guestDialog, w, h int) dialogLayout {
	var l dialogLayout
	if w < 1 || h < 1 || d == nil {
		return l
	}
	if d.Contenido != nil && d.Contenido.Raiz != nil {
		l.ContentWidth = max(1, d.Contenido.Ancho)
		l.ContentHeight = max(1, d.Contenido.Alto)
		l.Box.Ancho = max(1, min(w*94/100, l.ContentWidth))
		l.Box.Alto = max(1, min(h*94/100, l.ContentHeight))
	} else {
		// Mismos márgenes del consumidor Studio para el contrato AlertDialog
		// sin árbol custom; el núcleo todavía no publica decor/gravedad.
		l.Box.Ancho = max(1, min(w*90/100, 300))
		y := 20
		if d.Titulo != "" {
			l.Title = rect{20, y, max(1, l.Box.Ancho-40), 24}
			y += 32
		}
		if d.Mensaje != "" {
			l.Message = rect{20, y, max(1, l.Box.Ancho-40), max(24, min(96, 24*(1+len([]rune(d.Mensaje))/max(1, (l.Box.Ancho-40)/8))))}
			y += l.Message.Alto + 8
		}
		if len(d.Botones) > 0 {
			for i := range d.Botones {
				x := i * l.Box.Ancho / len(d.Botones)
				right := (i + 1) * l.Box.Ancho / len(d.Botones)
				l.Buttons = append(l.Buttons, rect{x + 4, y, max(1, right-x-8), 40})
			}
			y += 40
		}
		l.Box.Alto = max(1, min(h*72/100, y+20))
	}
	l.Box.X = (w - l.Box.Ancho) / 2
	l.Box.Y = (h - l.Box.Alto) / 2
	return l
}

func scaledNode(n *node, sw, sh, dw, dh int) *node {
	if n == nil {
		return nil
	}
	c := *n
	x, y := n.Rect.X*dw/sw, n.Rect.Y*dh/sh
	right, bottom := (n.Rect.X+n.Rect.Ancho)*dw/sw, (n.Rect.Y+n.Rect.Alto)*dh/sh
	c.Rect = rect{x, y, right - x, bottom - y}
	c.Padding.Izq, c.Padding.Der = n.Padding.Izq*dw/sw, n.Padding.Der*dw/sw
	c.Padding.Arr, c.Padding.Aba = n.Padding.Arr*dh/sh, n.Padding.Aba*dh/sh
	c.Hijos = nil
	for _, child := range n.Hijos {
		c.Hijos = append(c.Hijos, scaledNode(child, sw, sh, dw, dh))
	}
	return &c
}

func (a *frontend) geometry(w widget) rect { return relativeGeometry(w, a.window) }

func relativeGeometry(w, target widget) rect {
	if w == 0 || target == 0 {
		return rect{}
	}
	var al gtkAllocation
	widgetGetAllocation(w, &al)
	var x, y int32
	if widgetTranslate(w, target, 0, 0, &x, &y) == 0 {
		return rect{}
	}
	return rect{int(x), int(y), int(al.Width), int(al.Height)}
}
func (a *frontend) traceAllocation() {
	if traceFile == nil {
		return
	}
	revision, epoch := a.revision, a.epoch
	later(func() {
		if a.revision != revision || a.epoch != epoch {
			return
		}
		v, d, b := a.geometry(a.overlay), a.geometry(a.modal), a.geometry(a.dim)
		if v.Ancho < 2 || v.Alto < 2 || a.modal != 0 && (d.Ancho < 2 || d.Alto < 2 || b.Ancho < 2 || b.Alto < 2) {
			return
		}
		host := map[string]rect{}
		for name, w := range a.hostControls {
			host[name] = a.geometry(w)
		}
		trace(map[string]any{"gtkAsignacion": map[string]any{"viewport": v, "dialogo": d, "dimming": b, "host": host}})
	})
}
func (a *frontend) composeDialog(w, h int) {
	d := (*guestDialog)(nil)
	if a.model != nil {
		d = a.model.Dialogo
	}
	identity := ""
	if d != nil {
		identity = d.CancelarAtras
		if identity == "" {
			identity = d.CancelarFuera
		}
		if identity == "" {
			identity = d.Titulo + "\x00" + d.Mensaje
		}
	}
	focusID := ""
	var caret int32
	if d != nil && identity == a.dialogIdentity {
		for id, entry := range a.dialogEntries {
			if widgetHasFocus(entry) != 0 {
				focusID = id
				caret = entryGetPosition(entry)
				break
			}
		}
	}
	a.dialogEntries = map[string]widget{}
	a.dialogIdentity = identity
	if a.modal != 0 {
		widgetDestroy(a.modal)
		a.modal = 0
	}
	if a.dim != 0 {
		widgetDestroy(a.dim)
		a.dim = 0
	}
	a.showingDialog = d != nil
	if d == nil {
		widgetSensitive(a.baseClip, 1)
		return
	}
	widgetSensitive(a.baseClip, 0) // también bloquea navegación por teclado
	l := layoutDialog(d, w, h)
	a.dim = eventBoxNew()
	style(a.dim, "guest-dim")
	widgetHAlign(a.dim, 0)
	widgetVAlign(a.dim, 0)
	widgetEvents(a.dim, 1<<8)
	connectHandled(a.dim, "button-press-event", func(widget) {
		if validCancel(d.CancelarFuera, "afuera") {
			a.guestEvent([]string{"--pulsar", d.CancelarFuera})
		}
	})
	overlayAdd(a.overlay, a.dim)
	a.modal = eventBoxNew()
	style(a.modal, "guest-dialog")
	widgetHAlign(a.modal, 3)
	widgetVAlign(a.modal, 3)
	widgetSize(a.modal, int32(l.Box.Ancho), int32(l.Box.Alto))
	f := fixedNew()
	widgetSize(f, int32(l.Box.Ancho), int32(l.Box.Alto))
	clip := clipped(f)
	widgetSize(clip, int32(l.Box.Ancho), int32(l.Box.Alto))
	containerAdd(a.modal, clip)
	widgetEvents(a.modal, 1<<8)
	connectHandled(a.modal, "button-press-event", func(widget) {})
	if d.Contenido != nil && d.Contenido.Raiz != nil {
		n := scaledNode(d.Contenido.Raiz, l.ContentWidth, l.ContentHeight, l.Box.Ancho, l.Box.Alto)
		a.renderNode(f, n, 0, 0, false, d)
	} else {
		if d.Titulo != "" {
			a.place(f, label(d.Titulo), l.Title, 0, 0)
		}
		if d.Mensaje != "" {
			a.place(f, label(d.Mensaje), l.Message, 0, 0)
		}
		for i, b := range d.Botones {
			if b.Tipo == "" {
				continue
			}
			id := "dialogo/" + b.Tipo
			btn := buttonLabel(b.Texto)
			style(btn, "guest-button")
			connect(btn, "clicked", func(widget) { a.guestEvent([]string{"--pulsar", id}) })
			a.place(f, btn, l.Buttons[i], 0, 0)
		}
	}
	overlayAdd(a.overlay, a.modal)
	if traceFile != nil {
		connectWith(a.modal, "size-allocate", func(widget) { a.traceAllocation() }, allocationCallback)
	}
	widgetCanFocus(a.modal, 1)
	widgetShowAll(a.modal)
	if entry := a.dialogEntries[focusID]; entry != 0 {
		widgetFocus(entry)
		entryPosition(entry, caret)
	} else {
		widgetFocus(a.modal)
	}
	trace(map[string]any{"composicion": map[string]any{"viewport": rect{0, 0, w, h}, "dialogo": l.Box, "botones": d.Botones, "fuera": d.CancelarFuera, "atras": d.CancelarAtras}})
	fmt.Printf("Composición guest: viewport=%dx%d dialogo=%+v\n", w, h, l.Box)
}

// Sólo las diferencias que pinta el frontend invalidan los widgets. El
// resultado de ejecución (reloj, pasos, capturas) sigue vivo en el modelo.
func visualChanged(a, b *model) bool {
	if a == nil || b == nil {
		return a != b
	}
	var ao, bo *offer
	var am, bm *guestMenu
	if a.Ejecucion != nil {
		ao = a.Ejecucion.ArchivoCompartido
		am = a.Ejecucion.Menu
	}
	if b.Ejecucion != nil {
		bo = b.Ejecucion.ArchivoCompartido
		bm = b.Ejecucion.Menu
	}
	return a.Pantalla != b.Pantalla || !reflect.DeepEqual(a.Raiz, b.Raiz) || !reflect.DeepEqual(a.Dialogo, b.Dialogo) || !reflect.DeepEqual(ao, bo) || !reflect.DeepEqual(am, bm)
}

// Real GTK allocations for opt-in UI test traces, never for guest IPC.
func traceDialogControls(d widget, key string, controls map[string]widget) {
	if traceFile == nil {
		return
	}
	alive := true
	connect(d, "destroy", func(widget) { alive = false })
	connectWith(d, "size-allocate", func(widget) {
		later(func() {
			if !alive {
				return
			}
			positions := map[string]rect{}
			for name, w := range controls {
				positions[name] = relativeGeometry(w, d)
			}
			trace(map[string]any{key: positions})
		})
	}, allocationCallback)
}
