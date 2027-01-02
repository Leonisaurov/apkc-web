package main

import (
	"fmt"
	"regexp"
	"time"
)

var menuToken = regexp.MustCompile(`^menu/[0-9]+$`)

// Controles host como el panel de Studio. Los datos y acciones del menú son
// exclusivamente los publicados después de ejecutar onCreateOptionsMenu.
func (a *frontend) addGuestControls() {
	row := box(false, 4)
	pack(row, button("Menú (F10)", a.toggleMenu), true)
	pack(row, button("Recrear", func() {
		if a.session != nil {
			a.event([]string{"--recrear"}, "", -1)
		}
	}), true)
	boxPackEnd(a.sidebar, row, 0, 0, 0)
}
func (a *frontend) toggleMenu() {
	if a.session == nil || a.model == nil || a.model.Dialogo != nil {
		return
	}
	if a.menuVisible {
		a.closeGuestMenu()
		return
	}
	a.menuVisible = true
	a.event([]string{"--menu"}, "", -1)
	if a.model.Ejecucion == nil || a.model.Ejecucion.Menu == nil || !a.model.Ejecucion.Menu.Abierto || len(a.model.Ejecucion.Menu.Items) == 0 {
		a.closeGuestMenu()
		a.say("La aplicación no publicó opciones de menú")
		return
	}
	a.composeMenu(a.model.Pantalla.Ancho, a.model.Pantalla.Alto)
	widgetShowAll(a.guestFrame)
}
func (a *frontend) clearMenuWidgets() {
	if a.menuPanel != 0 {
		widgetDestroy(a.menuPanel)
		a.menuPanel = 0
	}
	if a.menuBackdrop != 0 {
		widgetDestroy(a.menuBackdrop)
		a.menuBackdrop = 0
	}
}
func (a *frontend) closeGuestMenu() {
	a.menuVisible = false
	a.clearMenuWidgets()
	if a.baseClip != 0 && (a.model == nil || a.model.Dialogo == nil) {
		widgetSensitive(a.baseClip, 1)
	}
}
func (a *frontend) composeMenu(w, h int) {
	a.clearMenuWidgets()
	if !a.menuVisible || a.model == nil || a.model.Dialogo != nil || a.model.Ejecucion == nil || a.model.Ejecucion.Menu == nil || !a.model.Ejecucion.Menu.Abierto {
		return
	}
	items := a.model.Ejecucion.Menu.Items
	if len(items) == 0 {
		return
	}
	widgetSensitive(a.baseClip, 0)
	a.menuBackdrop = eventBoxNew()
	style(a.menuBackdrop, "guest-menu-block")
	widgetHAlign(a.menuBackdrop, 0)
	widgetVAlign(a.menuBackdrop, 0)
	widgetEvents(a.menuBackdrop, 1<<8)
	connectHandled(a.menuBackdrop, "button-press-event", func(widget) { later(a.closeGuestMenu) })
	overlayAdd(a.overlay, a.menuBackdrop)
	a.menuPanel = eventBoxNew()
	style(a.menuPanel, "guest-menu-panel")
	widgetHAlign(a.menuPanel, 2)
	widgetVAlign(a.menuPanel, 1)
	mw := max(1, min(260, w-16))
	mh := max(1, min(h-16, len(items)*44))
	widgetSize(a.menuPanel, int32(mw), int32(mh))
	inner := box(true, 0)
	clip := clipped(inner)
	widgetSize(clip, int32(mw), int32(mh))
	containerAdd(a.menuPanel, clip)
	for _, item := range items {
		if !menuToken.MatchString(item.ID) {
			continue
		}
		id := item.ID
		b := buttonLabel(item.Titulo)
		style(b, "guest-row")
		widgetSize(b, int32(mw), 44)
		connect(b, "clicked", func(widget) { a.menuVisible = false; a.guestEvent([]string{"--menu-item", id}) })
		pack(inner, b, false)
	}
	overlayAdd(a.overlay, a.menuPanel)
	widgetShowAll(a.menuBackdrop)
	widgetShowAll(a.menuPanel)
	trace(map[string]any{"menuGTK": items})
}
func (a *frontend) updateToast() {
	if a.model == nil || a.model.Ejecucion == nil || a.overlay == 0 {
		return
	}
	e := a.model.Ejecucion
	if e.Toast == "" {
		return
	}
	seq := 0
	for _, l := range e.Consola {
		if l.Origen == "Toast" || l.Texto == e.Toast {
			seq = l.Secuencia
		}
	}
	key := fmt.Sprintf("%d/%s", seq, e.Toast)
	if key == a.toastKey {
		return
	}
	if a.toastWidget != 0 {
		widgetDestroy(a.toastWidget)
	}
	a.toastKey = key
	a.toastUntil = time.Now().Add(2200 * time.Millisecond)
	a.toastWidget = eventBoxNew()
	style(a.toastWidget, "guest-toast")
	widgetHAlign(a.toastWidget, 3)
	widgetVAlign(a.toastWidget, 2)
	text := label(e.Toast)
	style(text, "guest-toast")
	containerAdd(a.toastWidget, text)
	overlayAdd(a.overlay, a.toastWidget)
	overlayPass(a.overlay, a.toastWidget, 1)
	widgetShowAll(a.toastWidget)
	trace(map[string]any{"toastGTK": e.Toast})
}
func (a *frontend) tickToast() {
	if a.toastWidget != 0 && time.Now().After(a.toastUntil) {
		widgetDestroy(a.toastWidget)
		a.toastWidget = 0
	}
}
