package main

import (
	"fmt"
	"regexp"
	"time"
)

var menuToken = regexp.MustCompile(`^menu/[0-9]+$`)

// Controles host como el panel de Studio. Los datos y acciones del menú son
// exclusivamente los publicados después de ejecutar onCreateOptionsMenu.
func (a *frontend) hostControl(row widget, id, title string, fn func()) {
	if a.hostControls == nil {
		a.hostControls = map[string]widget{}
	}
	b := button(title, fn)
	a.hostControls[id] = b
	pack(row, b, true)
}
func (a *frontend) addGuestControls() {
	row := box(false, 4)
	a.hostControl(row, "menu", "Menú (F10)", a.toggleMenu)
	a.hostControl(row, "recreate", "Recrear", func() {
		if a.session != nil {
			a.event([]string{"--recrear"}, "", -1)
		}
	})
	boxPackEnd(a.sidebar, row, 0, 0, 0)
	row2 := box(false, 4)
	a.hostControl(row2, "permissions", "Permisos", a.openPermissions)
	a.hostControl(row2, "console", "Consola", a.openConsole)
	boxPackEnd(a.sidebar, row2, 0, 0, 0)
	row3 := box(false, 4)
	a.hostControl(row3, "dex", "DEX swap", func() {
		if f := pickKind(a.window, "DEX para intercambio", "*.dex"); f != "" {
			a.openDexSwap(f)
		}
	})
	a.hostControl(row3, "resources", "Recursos", a.swapResources)
	boxPackEnd(a.sidebar, row3, 0, 0, 0)
	exactRow := box(false, 4)
	a.hostControl(exactRow, "exactMethod", "Método exacto", a.openExactMethod)
	a.hostControl(exactRow, "undoExact", "Deshacer exacto", a.undoExactMethod)
	boxPackEnd(a.sidebar, exactRow, 0, 0, 0)
	row4 := box(false, 4)
	a.hostControl(row4, "last", "Última APK", a.openLast)
	a.hostControl(row4, "restart", "Reiniciar", func() {
		if a.session != nil {
			a.open(a.running)
		}
	})
	a.hostControl(row4, "export", "Exportar", a.exportInstalled)
	boxPackEnd(a.sidebar, row4, 0, 0, 0)
	row5 := box(false, 4)
	a.hostControl(row5, "terminal", "Terminal", a.openTerminal)
	a.hostControl(row5, "profile", "Perfil sistema", a.openSystemProfile)
	boxPackEnd(a.sidebar, row5, 0, 0, 0)
	row6 := box(false, 4)
	a.hostControl(row6, "device", "Dispositivo", a.openDeviceSettings)
	a.hostControl(row6, "pause", "Reloj", a.togglePause)
	a.hostControl(row6, "screen", "Pantalla", a.openScreen)
	boxPackEnd(a.sidebar, row6, 0, 0, 0)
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
