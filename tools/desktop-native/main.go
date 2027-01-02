package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"github.com/ebitengine/purego"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type frontend struct {
	consoleFilter                                                                           string
	requestSeen                                                                             map[string]bool
	requestPending                                                                          bool
	ephemeralGrants                                                                         []string
	rawModel                                                                                *model
	screen, phoneScreen                                                                     screenSize
	windowedWidth, windowedHeight                                                           int32
	phoneBar                                                                                widget
	paused, fullscreen                                                                      bool
	consentID                                                                               string
	saving                                                                                  bool
	guestFrame, guestInputLayer                                                             widget
	transient                                                                               []widget
	seenEntries                                                                             map[string]bool
	syncingEntry                                                                            bool
	rendering                                                                               bool
	touchActive                                                                             bool
	reg                                                                                     *registry
	fallback                                                                                string
	window, sidebar, inventory, status, guestBox, guest, closeButton, importButton, consent widget
	session                                                                                 *session
	model                                                                                   *model
	appButtons, entries                                                                     map[string]widget
	running                                                                                 string
	epoch                                                                                   uint64
	showingDialog                                                                           bool
	overlay, dim, modal, baseClip                                                           widget
	revision                                                                                uint64
	pendingText                                                                             map[string]string
	menuVisible                                                                             bool
	menuBackdrop, menuPanel, toastWidget                                                    widget
	toastKey                                                                                string
	toastUntil                                                                              time.Time
	dialogEntries                                                                           map[string]widget
	dialogIdentity                                                                          string
	consoleWindow, consoleBuffer                                                            widget
	hostControls                                                                            map[string]widget
	terminal                                                                                *terminalPanel
}

func (a *frontend) say(s string) { labelText(a.status, s); fmt.Println(s) }
func (a *frontend) err(e error) {
	if e != nil {
		a.say("Error: " + e.Error())
	}
}
func img(b *bitmap, fallback string, w, h int) widget {
	filename := ""
	if b == nil {
		filename = fallback
	}
	if b != nil && len(b.Pixeles) > 0 && len(b.Pixeles) <= 65536 {
		bw, bh := b.MuestraAncho, b.MuestraAlto
		if bw <= 0 || bh <= 0 || bw*bh != len(b.Pixeles) {
			bw, bh = b.Ancho, b.Alto
		}
		// Studio's imagenDePixeles preserves the true sample grid if the
		// declared dp dimensions differ. Only perfect square arrays qualify.
		if bw*bh != len(b.Pixeles) {
			side := int(math.Round(math.Sqrt(float64(len(b.Pixeles)))))
			if side > 0 && side*side == len(b.Pixeles) {
				bw, bh = side, side
			}
		}
		if bw > 0 && bh > 0 && bw <= 512 && bh <= 512 && bw*bh == len(b.Pixeles) {
			im := image.NewNRGBA(image.Rect(0, 0, bw, bh))
			for i, s := range b.Pixeles {
				v, e := hex.DecodeString(strings.TrimPrefix(s, "#"))
				if e != nil {
					continue
				}
				if len(v) == 3 {
					v = append(v, 255)
				}
				if len(v) == 4 {
					im.SetNRGBA(i%bw, i/bw, color.NRGBA{v[0], v[1], v[2], v[3]})
				}
			}
			f, e := os.CreateTemp("", "apkc-pixels-*.png")
			if e == nil {
				if png.Encode(f, im) == nil {
					filename = f.Name()
				}
				f.Close()
				defer os.Remove(f.Name())
			}
		}
	}
	if filename != "" {
		p := pixbufFile(filename, int32(w), int32(h), 1, 0)
		if p != 0 {
			im := imageNew(p)
			unref(p)
			return im
		}
	}
	return label("")
}

// El drawable usa el área de contenido real, sin convertir el padding del
// modelo en píxeles del icono. El control pulsable conserva su rect completo.
func imageNode(n *node) widget {
	inner := fixedNew()
	w, h := max(1, n.Rect.Ancho-n.Padding.Izq-n.Padding.Der), max(1, n.Rect.Alto-n.Padding.Arr-n.Padding.Aba)
	im := img(n.Imagen, "", w, h)
	widgetSize(inner, int32(n.Rect.Ancho), int32(n.Rect.Alto))
	widgetSize(im, int32(w), int32(h))
	fixedPut(inner, im, int32(n.Padding.Izq), int32(n.Padding.Arr))
	return inner
}
func (a *frontend) refresh() {
	rows, e := a.reg.list()
	if e != nil {
		a.err(e)
		return
	}
	if a.inventory != 0 {
		widgetDestroy(a.inventory)
	}
	a.inventory = scrolledNew(0, 0)
	scrolledPolicy(a.inventory, 2, 1)
	widgetSize(a.inventory, 260, 88)
	rowsBox := box(true, 4)
	containerAdd(a.inventory, rowsBox)
	pack(a.sidebar, a.inventory, true)
	a.appButtons = map[string]widget{}
	for _, rec := range rows {
		row := rec
		w := buttonNew()
		inner := box(false, 8)
		var bm *bitmap
		if row.Icono != nil {
			bm = row.Icono.Imagen
		}
		fallback := a.fallback
		if row.Icono != nil {
			fallback = ""
		}
		pack(inner, img(bm, fallback, 36, 36), false)
		name := label(row.Nombre + "\n" + row.Paquete)
		labelMaxWidth(name, 26)
		labelLineWrapMode(name, 2)
		widgetTooltip(w, row.Nombre+" · "+row.Paquete)
		pack(inner, name, true)
		containerAdd(w, inner)
		connect(w, "clicked", func(widget) { later(func() { a.open(row.Paquete) }) })
		pack(rowsBox, w, false)
		a.appButtons[row.Paquete] = w
	}
	widgetShowAll(a.inventory)
}
func (a *frontend) closeGuest() {
	a.epoch++
	if a.consent != 0 {
		widgetDestroy(a.consent)
		a.consent = 0
		a.consentID = ""
	}
	if a.session != nil {
		a.session.close()
	}
	a.session = nil
	a.model = nil
	a.rawModel = nil
	if a.guestFrame != 0 {
		widgetDestroy(a.guestFrame)
		a.guestFrame = 0
		a.guest = 0
		a.guestInputLayer = 0
		a.overlay, a.dim, a.modal, a.baseClip = 0, 0, 0, 0
		a.menuBackdrop, a.menuPanel, a.toastWidget = 0, 0, 0
		a.menuVisible = false
		a.toastKey = ""
		a.dialogEntries = nil
		a.dialogIdentity = ""
		a.entries = map[string]widget{}
		a.transient = nil
	}
	a.running = ""
	a.pendingText = map[string]string{}
	a.touchActive = false
	a.paused = false

	a.render("", -1)
	widgetSensitive(a.closeButton, 0)
	widgetSensitive(a.importButton, 1)
	a.say("Aplicación cerrada; APK conservado")
	a.refreshConsole()
	a.refreshTerminal()
	a.queuePermissionRequest()
}
func (a *frontend) open(pkg string) {
	a.requestSeen = map[string]bool{}
	a.ephemeralGrants = nil
	if a.session != nil {
		a.closeGuest()
	}
	a.epoch++
	s, m, e := a.reg.open(pkg)
	if e != nil {
		a.err(e)
		return
	}
	a.activateGuest(pkg, s, m)
}
func (a *frontend) activateGuest(pkg string, s *session, m *model) {
	a.session = s
	a.rawModel = m
	a.model = a.presentation(m)
	a.running = pkg
	if e := a.reg.saveLast(pkg); e != nil {
		fmt.Println("Última APK:", e)
	}
	widgetSensitive(a.closeButton, 1)
	widgetSensitive(a.importButton, 0)
	a.say("Ejecutando " + pkg + " · Go nativo")
	if m.Ejecucion != nil && m.Ejecucion.Error != "" {
		fmt.Println("Error de inicio del guest:", m.Ejecucion.Error)
		a.say("Guest inició con error; consulta Consola.")
	}
	a.render("", -1)
	a.updateToast()
	a.refreshConsole()
	a.refreshTerminal()
	a.queuePermissionRequest()
}
func (a *frontend) install(path string) {
	if a.session != nil {
		a.say("Cierra la aplicación antes de importar")
		return
	}
	if strings.EqualFold(filepath.Ext(path), ".aab") {
		a.convertAAB(path, false)
		return
	}
	rec, e := a.reg.install(path)
	if e != nil {
		a.err(e)
		return
	}
	a.refresh()
	a.say("Instalación verificada: " + rec.Nombre)
}
func (a *frontend) event(args []string, focus string, caret int32) {
	if a.session == nil {
		return
	}
	m, e := a.session.event(args)
	if e != nil {
		a.err(e)
		return
	}
	// El reloj lógico puede publicar nuevos pasos sin cambiar la pantalla.
	// No destruir controles GTK en ese caso: un click X11 entre press y
	// release perdería su destino, aunque el árbol del guest sea idéntico.
	a.rawModel = m
	m = a.presentation(m)
	changed := visualChanged(a.model, m)
	a.model = m
	if m.Ejecucion != nil && m.Ejecucion.Error != "" {
		fmt.Println("Error del guest:", m.Ejecucion.Error)
		a.say("Error del guest; consulta Consola.")
	}
	if changed {
		a.revision++
		a.render(focus, caret)
	}
	a.updateToast()
	a.refreshConsole()
	a.refreshTerminal()
	a.queuePermissionRequest()
}
func (a *frontend) guestEvent(args []string) {
	epoch, revision := a.epoch, a.revision
	later(func() {
		if epoch == a.epoch && revision == a.revision {
			a.event(args, "", -1)
		}
	})
}
func (a *frontend) place(parent, w widget, r rect, originX, originY int) {
	if r.Ancho < 1 || r.Alto < 1 {
		return
	}
	widgetSize(w, int32(r.Ancho), int32(r.Alto))
	fixedPut(parent, w, int32(r.X-originX), int32(r.Y-originY))
	if parent == a.guest {
		isEntry := false
		for _, entry := range a.entries {
			if entry == w {
				isEntry = true
				break
			}
		}
		if !isEntry {
			a.transient = append(a.transient, w)
		}
	}
}
func (a *frontend) renderNestedTargets(parent widget, n *node, ox, oy int, dialog *guestDialog) {
	if !guestVisible(n) {
		return
	}
	if nestedGuestTarget(n) {
		a.renderNode(parent, n, ox, oy, false, dialog)
		return
	}
	for _, c := range n.Hijos {
		a.renderNestedTargets(parent, c, ox, oy, dialog)
	}
}
func (a *frontend) renderNode(parent widget, n *node, ox, oy int, inside bool, dialog *guestDialog) {
	if !guestVisible(n) || n.Rect.Ancho <= 0 || n.Rect.Alto <= 0 || (inside && nestedGuestTarget(n)) {
		return
	}
	id := guestKey(n)
	if dialog != nil && strings.HasPrefix(id, "0x") {
		ref := "vista-" + strings.TrimPrefix(id, "0x")
		id = ""
		if n.Oyente {
			id = "dialogo/" + ref
		}
		for _, b := range dialog.Botones {
			if b.Tipo == ref && n.Oyente {
				id = "dialogo/" + ref
			}
		}
		for _, c := range dialog.Campos {
			if c.ID == "dialogo-campo-"+ref {
				id = c.ID
			}
		}
	}
	press := func() {
		if id != "" {
			a.guestEvent([]string{"--pulsar", id})
		}
	}
	if len(n.Hijos) > 0 {
		if _, _, _, _, ok := guestRGBA(n.Fondo, false); ok {
			a.place(parent, backgroundNode(n), n.Rect, ox, oy)
		}
	}
	if n.Dibujo != nil && len(n.Dibujo.Operaciones) > 0 {
		area := drawingNode(n)
		if !inside && n.Oyente && id != "" && !n.Tactil {
			b := buttonNew()
			style(b, "guest-drawing")
			containerAdd(b, area)
			connect(b, "clicked", func(widget) { press() })
			area = b
		}
		if n.Tactil && id != "" && !inside {
			area = a.gestureNode(area, n, id)
		}
		a.place(parent, area, n.Rect, ox, oy)
		for _, child := range n.Hijos {
			a.renderNode(parent, child, ox, oy, inside, dialog)
		}
		return
	}
	// Las filas conservan todos los hijos reales (icono y textos); un solo
	// GtkButton recibe el click con el id de fila publicado por Go. Los
	// controles descendientes independientes se colocan encima, nunca se
	// convierten en una parte inerte del botón del padre.
	if n.Oyente && id != "" && len(n.Hijos) > 0 && !inside {
		w := buttonNew()
		style(w, "guest-row")
		nodeStyle(w, n)
		f := fixedNew()
		widgetSize(f, int32(n.Rect.Ancho), int32(n.Rect.Alto))
		for _, child := range n.Hijos {
			a.renderNode(f, child, n.Rect.X, n.Rect.Y, true, dialog)
		}
		containerAdd(w, f)
		if n.Tactil {
			w = a.gestureNode(w, n, id)
		} else {
			connect(w, "clicked", func(widget) { press() })
		}
		a.place(parent, w, n.Rect, ox, oy)
		for _, child := range n.Hijos {
			a.renderNestedTargets(parent, child, ox, oy, dialog)
		}
		return
	}
	var w widget
	typ := simpleType(n.Tipo)
	switch {
	case typ == "EditText" || typ == "AutoCompleteTextView" || typ == "MultiAutoCompleteTextView" || typ == "TextInputEditText":
		if dialog == nil && parent == a.guest && n.IDRef != "" {
			a.seenEntries[n.IDRef] = true
			if existing := a.entries[n.IDRef]; existing != 0 {
				// GTK conserva el cursor, la selección y la composición del mismo widget.
				_, pending := a.pendingText[n.IDRef]
				if entryGet(existing) != n.text() && !pending {
					caret := entryGetPosition(existing)
					a.syncingEntry = true
					entryText(existing, n.text())
					entryPosition(existing, caret)
					a.syncingEntry = false
				}
				entryHint(existing, n.Pista)
				widgetSize(existing, int32(n.Rect.Ancho), int32(n.Rect.Alto))
				fixedMove(a.guestInputLayer, existing, int32(n.Rect.X-ox), int32(n.Rect.Y-oy))
				return
			}
		}
		w = entryNew()
		entryMax(w, 16384)
		entryWidth(w, 1)
		entryHint(w, n.Pista)
		entryText(w, n.text())
		style(w, "guest-entry")
		if dialog != nil && strings.HasPrefix(id, "dialogo-campo-") {
			a.dialogEntries[id] = w
		}
		if dialog == nil && parent == a.guest && n.IDRef != "" {
			a.entries[n.IDRef] = w
			parent = a.guestInputLayer
		}
		if id != "" {
			epoch := a.epoch
			ref := id
			connect(w, "changed", func(w widget) {
				if epoch != a.epoch || a.syncingEntry || (dialog == nil && a.showingDialog) {
					return
				}
				a.pendingText[ref] = entryGet(w)
				later(func() {
					if epoch != a.epoch {
						return
					}
					v, ok := a.pendingText[ref]
					if !ok {
						return
					}
					delete(a.pendingText, ref)
					a.event([]string{"--escribir", ref + "/" + v}, "", -1)
				})
			})
		}
	case typ == "Button" || typ == "ImageButton" || typ == "AppCompatButton" || typ == "MaterialButton":
		if n.Imagen != nil {
			w = buttonNew()
			containerAdd(w, imageNode(n))
		} else {
			w = buttonLabel(displayText(n))
		}
		style(w, "guest-button")
		if !inside && id != "" && n.Oyente && !n.Tactil {
			connect(w, "clicked", func(widget) { press() })
		} else {
			widgetSensitive(w, 0)
		}
	case typ == "ImageView" || typ == "AppCompatImageView":
		if n.Imagen == nil {
			if n.Tactil {
				w = paintArea(func(uintptr) {})
			}
			break
		}
		im := imageNode(n)
		if !inside && n.Oyente && id != "" && !n.Tactil {
			w = buttonNew()
			style(w, "guest-image")
			containerAdd(w, im)
			connect(w, "clicked", func(widget) { press() })
		} else {
			w = im
		}
	case typ == "TextView" || typ == "AppCompatTextView" || typ == "MaterialTextView" || (typ == "CheckedTextView" && n.Marcado == nil):
		if !inside && n.Oyente && id != "" && !n.Tactil {
			w = buttonLabel(n.text())
			style(w, "guest-row")
			connect(w, "clicked", func(widget) { press() })
		} else {
			w = label(n.text())
			boundGuestLabel(a.window, w, n)
			if naturallyWide(n) {
				labelWrap(w, 0)
			}
			style(w, "guest-text")
			if n.TextCenter || strings.Contains(n.Gravity, "center_horizontal") || n.Gravity == "center" {
				labelXAlign(w, 0.5)
			} else if strings.Contains(n.Gravity, "right") || strings.Contains(n.Gravity, "end") {
				labelXAlign(w, 1)
			}
			if strings.Contains(n.Gravity, "top") {
				labelYAlign(w, 0)
			} else if strings.Contains(n.Gravity, "bottom") {
				labelYAlign(w, 1)
			}
		}
	case strings.HasSuffix(typ, "CheckBox") || strings.HasSuffix(typ, "RadioButton") || typ == "CheckedTextView" || typ == "ToggleButton" || typ == "Switch" || typ == "SwitchCompat" || typ == "SwitchMaterial" || typ == "MaterialSwitch":
		var target widget
		marked := n.Marcado != nil && *n.Marcado
		isSwitch := strings.Contains(typ, "Switch")
		isRadio := strings.HasSuffix(typ, "RadioButton")
		if isSwitch {
			w = box(false, 4)
			pack(w, label(n.text()), true)
			target = switchNew()
			if marked {
				switchSet(target, 1)
			}
			pack(w, target, false)
		} else if isRadio {
			hidden := refSink(radioNew(0, ""))
			w = radioNew(radioGroup(hidden), n.text())
			radioSentinel[w] = hidden
			destroyIDs[w] = nil
			signalConnect(w, "destroy", cleanupCallback, 0, 0, 0)
			// El núcleo gestiona el grupo Android; el miembro GTK invisible permite
			// reflejar también un RadioGroup sin selección sin falsear su estado.
			if marked {
				checkActive(w, 1)
			}
			target = w
		} else if typ == "ToggleButton" {
			w = toggleNew(n.text())
			if marked {
				checkActive(w, 1)
			}
			target = w
		} else {
			w = checkNew(n.text())
			if marked {
				checkActive(w, 1)
			}
			target = w
		}
		action := func(_ widget) {
			if a.rendering || inside || id == "" {
				return
			}
			checked := checkGet
			if isSwitch {
				checked = switchGet
			}
			on := checked(target) != 0
			if isRadio && !on {
				return
			}
			kind := "--desmarcar"
			if on {
				kind = "--marcar"
			}
			a.guestEvent([]string{kind, id})
		}
		if id != "" && !inside {
			if isSwitch {
				connectWith(target, "notify::active", action, allocationCallback)
			} else {
				connect(target, "toggled", action)
			}
		} else {
			widgetSensitive(w, 0)
		}

	default:
		// Custom View/Compose leaves and adapter rows carry the same real
		// model identity and listener as named Android widgets. Never make
		// a clickable model leaf an inert text label merely due to its class.
		if len(n.Hijos) == 0 && (n.text() != "" || n.Imagen != nil || n.Oyente) {
			l := label(n.text())
			boundGuestLabel(a.window, l, n)
			style(l, "guest-text")
			nodeStyle(l, n)
			if naturallyWide(n) {
				labelWrap(l, 0)
			}
			if n.TextCenter {
				labelXAlign(l, .5)
			}
			if n.InheritedDark {
				style(l, "guest-text-dark")
			}
			content := l
			if n.Imagen != nil && n.text() != "" {
				row := box(false, 8)
				size := max(1, min(32, n.Rect.Alto-4))
				pack(row, img(n.Imagen, "", size, size), false)
				pack(row, l, true)
				content = row
			} else if n.Imagen != nil {
				content = imageNode(n)
			}
			if !inside && n.Oyente && id != "" && !n.Tactil {
				w = buttonNew()
				if n.Imagen != nil || strings.HasPrefix(id, "id/list:") {
					style(w, "guest-row")
				} else {
					style(w, "guest-click-text")
				}
				if n.InheritedDark {
					style(w, "guest-row-dark")
				}
				containerAdd(w, content)
				connect(w, "clicked", func(widget) { press() })
			} else {
				w = content
			}
		}
	}
	if w == 0 && len(n.Hijos) == 0 {
		if _, _, _, _, ok := guestRGBA(n.Fondo, false); ok {
			w = backgroundNode(n)
		} else if n.Tactil && id != "" {
			w = paintArea(func(uintptr) {})
		}
	}
	if w != 0 {
		nodeStyle(w, n)
		if n.Tactil && id != "" && !inside {
			w = a.gestureNode(w, n, id)
		}
		a.place(parent, w, n.Rect, ox, oy)
	}
	for _, c := range n.Hijos {
		a.renderNode(parent, c, ox, oy, inside, dialog)
	}
}
func (a *frontend) render(focus string, caret int32) {
	a.rendering = true
	defer func() { a.rendering = false }()
	scroll := 0.0
	if a.baseClip != 0 {
		scroll = adjustmentGet(scrollVAdjustment(a.baseClip))
	}
	if a.guest == 0 {
		a.entries = map[string]widget{}
		a.guestFrame = eventBoxNew()
		style(a.guestFrame, "guest-screen")
		a.guest = fixedNew()
		a.overlay = overlayNew()
		if traceFile != nil {
			connectWith(a.overlay, "size-allocate", func(widget) { a.traceAllocation() }, allocationCallback)
		}
		// Entries are persistent across repaints and need a stable overlay
		// above the re-created guest buttons. Pass-through allows all
		// non-editor portions to retain the underlying native hit targets.
		canvas := overlayNew()
		containerAdd(canvas, a.guest)
		a.guestInputLayer = fixedNew()
		overlayAdd(canvas, a.guestInputLayer)
		overlayPass(canvas, a.guestInputLayer, 1)
		a.baseClip = clipped(canvas)
		containerAdd(a.overlay, a.baseClip)
		containerAdd(a.guestFrame, a.overlay)
		widgetHAlign(a.guestFrame, 3)
		widgetVAlign(a.guestFrame, 1)
		pack(a.guestBox, a.guestFrame, true)
	} else {
		for _, w := range a.transient {
			widgetDestroy(w)
		}
		a.transient = nil
	}
	a.seenEntries = map[string]bool{}
	d := a.displaySize()
	w, h := d.Width, d.Height
	if a.model != nil && a.model.Pantalla.Ancho > 0 && a.model.Pantalla.Alto > 0 {
		w, h = a.model.Pantalla.Ancho, a.model.Pantalla.Alto
	}
	contentH := h
	if a.model != nil {
		_, contentH = contentSize(a.model.Raiz, w, h)
	}
	widgetSize(a.guest, int32(w), int32(contentH))
	widgetSize(a.guestInputLayer, int32(w), int32(contentH))
	widgetSize(a.baseClip, int32(w), int32(h))
	widgetSize(a.overlay, int32(w), int32(h))
	// Paint the same icon-derived fallback as Studio (not app content).
	if color := rootBackdrop(a.model); color != "" {
		background := &node{Fondo: color, Rect: rect{0, 0, w, contentH}}
		a.place(a.guest, backgroundNode(background), background.Rect, 0, 0)
	}
	if a.model != nil {
		a.renderNode(a.guest, a.model.Raiz, 0, 0, false, nil)
		// A failed guest may publish only empty container bounds. Studio
		// shows schematic bars; here they are explicitly noninteractive.
		if sketch := previewSketch(a.model); sketch != 0 {
			a.place(a.guest, sketch, rect{0, 0, w, h}, 0, 0)
			a.say("Vista aproximada, sin contenido real en contenedor; consulta Consola")
		}
	}
	for id, w := range a.entries {
		if !a.seenEntries[id] {
			widgetDestroy(w)
			delete(a.entries, id)
		}
	}
	a.composeDialog(w, h)
	a.composeMenu(w, h)
	widgetShowAll(a.guestFrame)
	if scroll > 0 {
		epoch := a.epoch
		later(func() {
			if a.epoch == epoch && a.baseClip != 0 {
				adjustmentSet(scrollVAdjustment(a.baseClip), scroll)
			}
		})
	}
	a.traceAllocation()
	var currentOffer *offer
	if a.model != nil && a.model.Ejecucion != nil {
		currentOffer = a.model.Ejecucion.ArchivoCompartido
	}
	if a.consent != 0 && (currentOffer == nil || currentOffer.ID != a.consentID) {
		widgetDestroy(a.consent)
		a.consent = 0
		a.consentID = ""
	}
	if currentOffer != nil {
		a.showOffer()
	}
}
func (a *frontend) showOffer() {
	o := a.model.Ejecucion.ArchivoCompartido
	if o == nil || a.consent != 0 {
		return
	}
	s := a.session
	epoch := a.epoch
	a.consent = box(true, 4)
	a.consentID = o.ID
	pack(a.guestBox, a.consent, false)
	pack(a.consent, label(fmt.Sprintf("Archivo ofrecido por Android: %s (%d bytes)", o.Nombre, o.Bytes)), false)
	clear := func() {
		if a.consent != 0 {
			widgetDestroy(a.consent)
			a.consent = 0
			a.consentID = ""
		}
		if a.model != nil && a.model.Ejecucion != nil {
			a.model.Ejecucion.ArchivoCompartido = nil
		}
	}
	pack(a.consent, button("Autorizar y guardar", func() {
		if epoch != a.epoch || a.session != s {
			return
		}
		a.saving = true
		path := pick(a.window, true, filepath.Base(o.Nombre))
		a.saving = false
		if path == "" {
			return
		}
		b, e := s.share(o)
		if e != nil {
			a.err(e)
			return
		}
		if e = atomic(path, b); e != nil {
			a.err(e)
			return
		}
		clear()
		a.say("Guardado; SHA-256 verificado: " + digest(b))
	}), false)
	pack(a.consent, button("Cancelar compartir", func() {
		if epoch != a.epoch || a.session != s {
			return
		}
		if e := s.withdraw(o.ID); e != nil {
			a.err(e)
			return
		}
		clear()
		a.say("Compartir cancelado; sesión conservada")
	}), false)
	widgetShowAll(a.consent)
}
func main() {
	runtime.LockOSThread()
	bin := flag.String("apkc", "", "binario Go de APKC")
	data := flag.String("data", "", "registro privado en disco")
	fallback := flag.String("default-icon", "", "icono Android predeterminado del repositorio")
	tracePath := flag.String("trace", "", "traza privada JSONL de modelos y eventos")
	printVersion := flag.Bool("version", false, "mostrar revisión")
	noUpdates := flag.Bool("no-updates", os.Getenv("APKC_DESKTOP_OFFLINE") == "1", "desactiva consultas y selección del canal de revisión")
	var importAPKs []string
	flag.Func("import", "importar APK local al iniciar (repetible; no se ejecuta)", func(path string) error { importAPKs = append(importAPKs, path); return nil })
	flag.Parse()
	if *printVersion {
		fmt.Println("APKC Emulator Linux", runningCommit())
		return
	}
	if *bin == "" || *data == "" {
		flag.Usage()
		os.Exit(2)
	}
	if !*noUpdates {
		if dir, err := selectInstalledUpdate(*data, runningCommit()); err != nil {
			fmt.Fprintln(os.Stderr, "Actualización:", err)
		} else if dir != "" {
			var args []string
			if *tracePath != "" {
				args = append(args, "--trace", *tracePath)
			}
			for _, path := range importAPKs {
				args = append(args, "--import", path)
			}
			if err := execUpdate(dir, *data, args); err != nil {
				fmt.Fprintln(os.Stderr, "Actualización:", err)
			}
		}
	}
	if *tracePath != "" {
		f, err := os.OpenFile(*tracePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		traceFile = f
		defer f.Close()
	}
	reg, e := newRegistry(*data, *bin)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	defer reg.Close()
	if e = setupGTK(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	initSignals()

	css := `.guest-menu-block { background-color:transparent; } .guest-menu-panel { background-color:#ffffff; color:#30323a; } .guest-toast { background-color:#333333;color:#ffffff;border-radius:14px;padding:8px; } .guest-drawing { min-height:0;min-width:0;padding:0;border:0;box-shadow:none;background-image:none;background-color:transparent; } .guest-dim { background-color:rgba(0,0,0,0.32); } .guest-dialog { background-color:#ffffff; color:#202124; } .guest-screen { background-color:#ffffff; color:#202124; } .guest-text { color:#202124; font-size:14px; } .guest-text-dark {color:#eeeeee;} .guest-row.guest-row-dark {color:#eeeeee;background-image:none;background-color:#333333;border-color:#555555;} .guest-row.guest-row-dark:hover {background-color:#454545;} .guest-button { min-height:0; min-width:0; padding:0 5px; border-radius:2px; color:#202124; background-image:none; background-color:#d6d7d7; } .guest-row { min-height:0; min-width:0; padding:0; border-radius:0; border-width:0 0 1px 0; border-color:#e2e2e2; background-image:none; background-color:#ffffff; color:#202124; } .guest-row:hover { background-color:#e2eaf2; } .guest-image { min-height:0; min-width:0; padding:0; border:0; box-shadow:none; background-image:none; background-color:#ffffff; } .guest-click-text { min-height:0;min-width:0;padding:0;border:0;box-shadow:none;background-image:none;background-color:transparent; } .guest-entry { min-height:0; min-width:0; padding:0 3px; border-width:0 0 1px 0; border-radius:0; background-color:#ffffff; color:#202124; }`
	provider := cssNew()
	cssLoad(provider, css, uintptr(len(css)), 0)
	cssAdd(screenDefault(), provider, 600)
	unref(provider)
	a := &frontend{reg: reg, fallback: *fallback, pendingText: map[string]string{}}
	if c, e := reg.deviceSettings(); e == nil {
		a.screen = c.Screen
	}
	a.window = windowNew(0)
	windowTitle(a.window, "APKC Emulator · Linux nativo GTK")
	windowSize(a.window, 800, 710)
	windowPosition(a.window, 1)
	a.enableAPKDrop(a.window)
	layout := box(false, 16)
	borderWidth(layout, 14)
	containerAdd(a.window, layout)
	a.sidebar = box(true, 8)
	widgetSize(a.sidebar, 260, -1)
	pack(layout, a.sidebar, false)
	pack(a.sidebar, label("APKC Emulator\nLinux GTK · Go nativo"), false)
	a.importButton = button("Importar e instalar APK", func() {
		if path := pick(a.window, false, ""); path != "" {
			a.install(path)
		}
	})
	importRow := box(false, 4)
	pack(importRow, a.importButton, true)
	a.hostControl(importRow, "manage", "Gestionar", a.manageInstalled)
	pack(a.sidebar, importRow, false)
	a.closeButton = button("Cerrar aplicación", a.closeGuest)
	widgetSensitive(a.closeButton, 0)
	pack(a.sidebar, a.closeButton, false)
	a.status = label("APK instalados")
	labelLineWrapMode(a.status, 2)
	labelMaxWidth(a.status, 30)
	widgetSize(a.status, 260, -1)
	pack(a.sidebar, a.status, false)
	a.guestBox = box(true, 6)
	pack(layout, a.guestBox, true)
	a.phoneBar = box(false, 6)
	pack(a.phoneBar, button("Salir de pantalla completa (F11/Esc)", a.toggleFullscreen), true)
	pack(a.phoneBar, button("Menú Android", a.toggleMenu), false)
	pack(a.phoneBar, button("Consola", a.openConsole), false)
	boxPackEnd(a.guestBox, a.phoneBar, 0, 0, 0)
	connectWith(a.window, "size-allocate", func(widget) {
		if a.fullscreen {
			later(a.fitPhone)
		}
		// The viewport may move while retaining its size (e.g. phone exit).
		a.traceAllocation()
	}, allocationCallback)
	a.refresh()
	a.render("", -1)
	a.addGuestControls()
	updates := createUpdaterUI(a, *noUpdates)
	defer updates.cancel()
	for _, path := range importAPKs {
		a.install(path)
	}
	signalConnect(a.window, "key-press-event", purego.NewCallback(func(_, e, _ uintptr) int32 {
		var key, mods uint32
		eventKeyval(e, &key)
		eventState(e, &mods)
		if key == 0x71 && mods&4 != 0 {
			later(func() { widgetDestroy(a.window) })
			return 1
		}
		if key == 0xffc9 {
			later(a.openScreen)
			return 1
		} // F12
		if key == 0xffc8 {
			later(a.toggleFullscreen)
			return 1
		} // F11
		if key == 0xffc7 {
			later(a.toggleMenu)
			return 1
		} // F10
		if key == 0xff1b {
			// Studio reserves Escape for a focused EditText. Release that
			// editor before considering the Android dialog/menu or phone mode.
			for _, entries := range []map[string]widget{a.entries, a.dialogEntries} {
				for _, entry := range entries {
					if widgetHasFocus(entry) != 0 {
						later(func() { windowFocus(a.window, 0) })
						return 1
					}
				}
			}
		}
		if key == 0xff1b && a.menuVisible {
			later(a.closeGuestMenu)
			return 1
		}
		if key == 0xff1b && a.model != nil && a.model.Dialogo != nil {
			if token := a.model.Dialogo.CancelarAtras; validCancel(token, "atras") {
				a.guestEvent([]string{"--pulsar", token})
			}
			return 1
		}
		if key == 0xff1b && a.fullscreen {
			later(a.toggleFullscreen)
			return 1
		}
		return 0
	}), 0, 0, 0)
	signalConnect(a.window, "destroy", purego.NewCallback(func(_, _ uintptr) { mainQuit() }), 0, 0, 0)
	timerFunc = func() {
		updates.tick()
		a.tickToast()
		a.resizeTerminal()
		if a.session != nil && !a.saving && !a.touchActive && !a.paused && !hasLivePTY(a.model) && a.model != nil && a.model.Ejecucion != nil && a.model.Ejecucion.RelojPendiente {
			a.event([]string{"--avanzar", "50"}, "", -1)
		}
	}
	timeoutAdd(100, timerCallback, 0)
	widgetShowAll(a.window)
	widgetHide(a.phoneBar)
	mainLoop()
	updates.cancel()
	if a.session != nil {
		a.session.close()
	}
	if updates.restart != "" {
		reg.Close()
		if err := execUpdate(updates.restart, *data, nil); err != nil {
			fmt.Fprintln(os.Stderr, "Actualización: reinicia desde el lanzador:", err)
		}
	}
}
