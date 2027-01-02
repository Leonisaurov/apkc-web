package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"github.com/ebitengine/purego"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type frontend struct {
	consentID                                                                               string
	saving                                                                                  bool
	guestFrame                                                                              widget
	transient                                                                               []widget
	seenEntries                                                                             map[string]bool
	syncingEntry                                                                            bool
	reg                                                                                     *registry
	fallback                                                                                string
	window, sidebar, inventory, status, guestBox, guest, closeButton, importButton, consent widget
	session                                                                                 *session
	model                                                                                   *model
	appButtons, entries                                                                     map[string]widget
	running                                                                                 string
	epoch                                                                                   uint64
	showingDialog                                                                           bool
	pendingText                                                                             map[string]string
}

func (a *frontend) say(s string) { labelText(a.status, s); fmt.Println(s) }
func (a *frontend) err(e error) {
	if e != nil {
		a.say("Error: " + e.Error())
	}
}
func img(b *bitmap, fallback string, w, h int) widget {
	filename := fallback
	if b != nil && len(b.Pixeles) > 0 && len(b.Pixeles) <= 65536 {
		bw, bh := b.MuestraAncho, b.MuestraAlto
		if bw <= 0 || bh <= 0 || bw*bh != len(b.Pixeles) {
			bw, bh = b.Ancho, b.Alto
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
func (a *frontend) refresh() {
	rows, e := a.reg.list()
	if e != nil {
		a.err(e)
		return
	}
	if a.inventory != 0 {
		widgetDestroy(a.inventory)
	}
	a.inventory = box(true, 4)
	pack(a.sidebar, a.inventory, false)
	a.appButtons = map[string]widget{}
	for _, rec := range rows {
		row := rec
		w := buttonNew()
		inner := box(false, 8)
		var bm *bitmap
		if row.Icono != nil {
			bm = row.Icono.Imagen
		}
		pack(inner, img(bm, a.fallback, 36, 36), false)
		name := label(row.Nombre + "\n" + row.Paquete)
		pack(inner, name, true)
		containerAdd(w, inner)
		connect(w, "clicked", func(widget) { later(func() { a.open(row.Paquete) }) })
		pack(a.inventory, w, false)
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
	if a.guestFrame != 0 {
		widgetDestroy(a.guestFrame)
		a.guestFrame = 0
		a.guest = 0
		a.entries = map[string]widget{}
		a.transient = nil
	}
	a.running = ""
	a.pendingText = map[string]string{}

	a.render("", -1)
	widgetSensitive(a.closeButton, 0)
	widgetSensitive(a.importButton, 1)
	a.say("Aplicación cerrada; APK conservado")
}
func (a *frontend) open(pkg string) {
	if a.session != nil {
		a.closeGuest()
	}
	a.epoch++
	s, m, e := a.reg.open(pkg)
	if e != nil {
		a.err(e)
		return
	}
	a.session = s
	a.model = m
	a.running = pkg
	widgetSensitive(a.closeButton, 1)
	widgetSensitive(a.importButton, 0)
	a.say("Ejecutando " + pkg + " · Go nativo")
	a.render("", -1)
}
func (a *frontend) install(path string) {
	if a.session != nil {
		a.say("Cierra la aplicación antes de importar")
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
	a.model = m
	if m.Ejecucion != nil && m.Ejecucion.Error != "" {
		a.say("Error invitado: " + m.Ejecucion.Error)
	}
	a.render(focus, caret)
	if m.Dialogo != nil && !a.showingDialog {
		a.showDialog(m.Dialogo)
	}
}
func (a *frontend) guestEvent(args []string) {
	epoch := a.epoch
	later(func() {
		if epoch == a.epoch {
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
func (a *frontend) renderNode(parent widget, n *node, ox, oy int, inside bool, dialog *guestDialog) {
	if n == nil || !n.Visible || n.Rect.Ancho <= 0 || n.Rect.Alto <= 0 {
		return
	}
	id := n.IDRef
	if dialog != nil && n.Oyente && strings.HasPrefix(id, "0x") {
		id = "dialogo/vista-" + strings.TrimPrefix(id, "0x")
	}
	press := func() {
		if id != "" {
			a.guestEvent([]string{"--pulsar", id})
		}
	}
	// Las filas conservan todos los hijos reales (icono y textos); un solo
	// GtkButton recibe el click con el id de fila publicado por Go.
	if n.Oyente && id != "" && len(n.Hijos) > 0 && !inside {
		w := buttonNew()
		style(w, "guest-row")
		f := fixedNew()
		widgetSize(f, int32(n.Rect.Ancho), int32(n.Rect.Alto))
		for _, child := range n.Hijos {
			a.renderNode(f, child, n.Rect.X, n.Rect.Y, true, dialog)
		}
		containerAdd(w, f)
		connect(w, "clicked", func(widget) { press() })
		a.place(parent, w, n.Rect, ox, oy)
		return
	}
	var w widget
	switch n.Tipo {
	case "EditText", "AutoCompleteTextView", "MultiAutoCompleteTextView", "TextInputEditText":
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
				fixedMove(parent, existing, int32(n.Rect.X-ox), int32(n.Rect.Y-oy))
				return
			}
		}
		w = entryNew()
		entryMax(w, 16384)
		entryWidth(w, 1)
		entryHint(w, n.Pista)
		entryText(w, n.text())
		style(w, "guest-entry")
		if dialog == nil && parent == a.guest && n.IDRef != "" {
			a.entries[n.IDRef] = w
		}
		if id != "" && dialog == nil {
			epoch := a.epoch
			ref := id
			connect(w, "changed", func(w widget) {
				if epoch != a.epoch || a.syncingEntry {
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
	case "Button", "ImageButton":
		if n.Imagen != nil {
			w = buttonNew()
			containerAdd(w, img(n.Imagen, "", n.Rect.Ancho, n.Rect.Alto))
		} else {
			w = buttonLabel(n.text())
		}
		style(w, "guest-button")
		if !inside && id != "" && n.Oyente {
			connect(w, "clicked", func(widget) { press() })
		} else {
			widgetSensitive(w, 0)
		}
	case "ImageView":
		if n.Imagen == nil {
			return
		}
		im := img(n.Imagen, "", n.Rect.Ancho, n.Rect.Alto)
		if !inside && n.Oyente && id != "" {
			w = buttonNew()
			style(w, "guest-image")
			containerAdd(w, im)
			connect(w, "clicked", func(widget) { press() })
		} else {
			w = im
		}
	case "TextView", "CheckedTextView":
		if !inside && n.Oyente && id != "" {
			w = buttonLabel(n.text())
			style(w, "guest-row")
			connect(w, "clicked", func(widget) { press() })
		} else {
			w = label(n.text())
			labelEllipsize(w, 3)
			style(w, "guest-text")
		}
	case "CheckBox", "RadioButton", "Switch":
		w = checkNew(n.text())
		if n.Marcado != nil && *n.Marcado {
			checkActive(w, 1)
		}
		if id != "" {
			connect(w, "toggled", func(w widget) {
				kind := "--desmarcar"
				if checkGet(w) != 0 {
					kind = "--marcar"
				}
				a.guestEvent([]string{kind, id})
			})
		}
	default:
		if len(n.Hijos) == 0 && n.text() != "" {
			w = label(n.text())
		}
	}
	if w != 0 {
		a.place(parent, w, n.Rect, ox, oy)
	}
	for _, c := range n.Hijos {
		a.renderNode(parent, c, ox, oy, inside, dialog)
	}
}
func (a *frontend) render(focus string, caret int32) {
	if a.guest == 0 {
		a.entries = map[string]widget{}
		a.guestFrame = eventBoxNew()
		style(a.guestFrame, "guest-screen")
		a.guest = fixedNew()
		containerAdd(a.guestFrame, a.guest)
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
	w, h := 360, 640
	if a.model != nil && a.model.Pantalla.Ancho > 0 && a.model.Pantalla.Alto > 0 {
		w, h = a.model.Pantalla.Ancho, a.model.Pantalla.Alto
	}
	widgetSize(a.guest, int32(w), int32(h))
	if a.model != nil {
		a.renderNode(a.guest, a.model.Raiz, 0, 0, false, nil)
	}
	for id, w := range a.entries {
		if !a.seenEntries[id] {
			widgetDestroy(w)
			delete(a.entries, id)
		}
	}
	widgetShowAll(a.guestFrame)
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
func (a *frontend) showDialog(d *guestDialog) {
	a.showingDialog = true
	defer func() { a.showingDialog = false }()
	win := dialogNew()
	windowTitle(win, "Diálogo Android · APKC")
	if d.Titulo != "" {
		windowTitle(win, d.Titulo)
	}
	windowTransient(win, a.window)
	windowModal(win, 1)
	windowPosition(win, 4)
	content := dialogContent(win)
	borderWidth(content, 12)
	if d.Titulo != "" {
		pack(content, label(d.Titulo), false)
	}
	if d.Mensaje != "" {
		pack(content, label(d.Mensaje), false)
	}
	// El árbol custom del guest se materializa con sus mismas posiciones.
	// Los botones custom disparan su ID publicado y cierran el GtkDialog local.
	responses := map[int32]string{}
	if d.Contenido != nil && d.Contenido.Raiz != nil {
		f := fixedNew()
		widgetSize(f, int32(d.Contenido.Ancho), int32(d.Contenido.Alto))
		pack(content, f, false)
		// Un callback específico para imágenes/botones dentro del diálogo usa
		// el id de acción del modelo, no el listener de la actividad debajo.
		a.renderDialogNode(win, f, d.Contenido.Raiz, d, responses)
	}
	for i, b := range d.Botones {
		if strings.HasPrefix(b.Tipo, "vista-") && d.Contenido != nil {
			continue
		}
		id := int32(100 + i)
		responses[id] = "dialogo/" + b.Tipo
		dialogButtonNew(win, b.Texto, id)
	}
	if d.CancelarFuera != "" {
		responses[-6] = d.CancelarFuera
		responses[-4] = d.CancelarFuera
		dialogButtonNew(win, "Cancelar", -6)
	}
	widgetShowAll(win)
	r := dialogRun(win)
	widgetDestroy(win)
	if id := responses[r]; id != "" {
		a.event([]string{"--pulsar", id}, "", -1)
	}
}

var dialogResponse func(widget, int32)

func (a *frontend) renderDialogNode(win, parent widget, n *node, d *guestDialog, responses map[int32]string) {
	if n == nil || !n.Visible || n.Rect.Ancho <= 0 || n.Rect.Alto <= 0 {
		return
	}
	if n.Oyente && strings.HasPrefix(n.IDRef, "0x") {
		id := int32(500 + len(responses))
		responses[id] = "dialogo/vista-" + strings.TrimPrefix(n.IDRef, "0x")
		w := buttonNew()
		style(w, "guest-image")
		if n.Imagen != nil {
			containerAdd(w, img(n.Imagen, "", n.Rect.Ancho, n.Rect.Alto))
		} else {
			containerAdd(w, label(n.text()))
		}
		connect(w, "clicked", func(widget) { dialogResponse(win, id) })
		a.place(parent, w, n.Rect, 0, 0)
		return
	}
	if len(n.Hijos) == 0 {
		a.renderNode(parent, n, 0, 0, true, d)
		return
	}
	for _, c := range n.Hijos {
		a.renderDialogNode(win, parent, c, d, responses)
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
	importAPK := flag.String("import", "", "importar APK local al iniciar (no se ejecuta)")
	flag.Parse()
	if *bin == "" || *data == "" {
		flag.Usage()
		os.Exit(2)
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

	css := `.guest-screen { background-color:#ffffff; color:#202124; } .guest-text { color:#202124; font-size:14px; } .guest-button { min-height:0; min-width:0; padding:0 5px; border-radius:2px; color:#202124; background-image:none; background-color:#d6d7d7; } .guest-row { min-height:0; min-width:0; padding:0; border-radius:0; border-width:0 0 1px 0; border-color:#e2e2e2; background-image:none; background-color:#ffffff; color:#202124; } .guest-row:hover { background-color:#e2eaf2; } .guest-image { min-height:0; min-width:0; padding:0; border:0; box-shadow:none; background-image:none; background-color:#ffffff; } .guest-entry { min-height:0; min-width:0; padding:0 3px; border-width:0 0 1px 0; border-radius:0; background-color:#ffffff; color:#202124; }`
	provider := cssNew()
	cssLoad(provider, css, uintptr(len(css)), 0)
	cssAdd(screenDefault(), provider, 600)
	unref(provider)
	a := &frontend{reg: reg, fallback: *fallback, pendingText: map[string]string{}}
	a.window = windowNew(0)
	windowTitle(a.window, "APKC Emulator · Linux nativo GTK")
	windowSize(a.window, 800, 710)
	windowPosition(a.window, 1)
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
	pack(a.sidebar, a.importButton, false)
	a.closeButton = button("Cerrar aplicación", a.closeGuest)
	widgetSensitive(a.closeButton, 0)
	pack(a.sidebar, a.closeButton, false)
	a.status = label("APK instalados")
	pack(a.sidebar, a.status, false)
	a.guestBox = box(true, 6)
	pack(layout, a.guestBox, true)
	a.refresh()
	a.render("", -1)
	if *importAPK != "" {
		a.install(*importAPK)
	}
	signalConnect(a.window, "destroy", purego.NewCallback(func(_, _ uintptr) { mainQuit() }), 0, 0, 0)
	timerFunc = func() {
		if a.session != nil && !a.showingDialog && !a.saving && a.model != nil && a.model.Ejecucion != nil && a.model.Ejecucion.RelojPendiente {
			a.event([]string{"--avanzar", "50"}, "", -1)
		}
	}
	timeoutAdd(100, timerCallback, 0)
	widgetShowAll(a.window)
	mainLoop()
	if a.session != nil {
		a.session.close()
	}
}
