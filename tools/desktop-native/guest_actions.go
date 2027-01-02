// Native equivalent of Studio's Pulsar inspector. Only identities actually
// published by the current guest can be selected; no arbitrary IPC arguments.
package main

import (
	"fmt"
	"regexp"
)

var actionToken = regexp.MustCompile(`^(?:0x[0-9a-fA-F]{1,8}|id/[A-Za-z0-9_.-]+(?::[0-9]+)?|vista-codigo-[0-9.]+|tabla/[A-Za-z0-9_.:/-]+|dialogo/[a-z0-9-]+)$`)

type guestAction struct{ ID, Label string }

func guestActions(m *model) []guestAction {
	if m == nil || m.Ejecucion == nil {
		return nil
	}
	var actions []guestAction
	seen := map[string]bool{}
	add := func(id, label string) {
		if len(actions) >= 128 || !actionToken.MatchString(id) || seen[id] {
			return
		}
		seen[id] = true
		if label == "" {
			label = id
		}
		actions = append(actions, guestAction{id, label})
	}
	if d := m.Dialogo; d != nil {
		for _, b := range d.Botones {
			visible := true
			if d.Contenido != nil {
				// XML/programmatic controls are included only if the published node is visible.
				visible = false
				count := 0
				visitGuestTree(d.Contenido.Raiz, false, &count, func(n *node, _ bool) {
					if "vista-"+stripHex(n.IDRef) == b.Tipo && guestVisible(n) && n.Oyente {
						visible = true
					}
				})
			}
			if visible {
				add("dialogo/"+b.Tipo, b.Texto)
			}
		}
		if validCancel(d.CancelarAtras, "atras") {
			add(d.CancelarAtras, "Atrás")
		}
		return actions
	}
	var walk func(*node)
	walk = func(n *node) {
		if !guestVisible(n) {
			return
		}
		if n.Oyente {
			add(guestKey(n), n.text())
		}
		for _, h := range n.Hijos {
			walk(h)
		}
	}
	walk(m.Raiz)
	return actions
}
func stripHex(s string) string {
	if len(s) >= 2 && s[:2] == "0x" {
		return s[2:]
	}
	return s
}
func (a *frontend) openGuestActions() {
	if a.session == nil || a.saving {
		return
	}
	actions := guestActions(a.model)
	if len(actions) == 0 {
		a.say("El guest no publicó controles pulsables")
		return
	}
	d := dialogNew()
	windowTitle(d, "APKC · Pulsar controles del guest")
	windowTransient(d, a.consoleWindow)
	windowModal(d, 1)
	body := dialogContent(d)
	borderWidth(body, 12)
	count := len(a.model.Ejecucion.Pulsaciones)
	pack(body, label(fmt.Sprintf("%d pulsaciones publicadas · elige un control real", count)), false)
	sc := scrolledNew(0, 0)
	scrolledPolicy(sc, 2, 1)
	widgetSize(sc, 420, 350)
	inner := box(true, 4)
	controls := map[string]widget{}
	for i, act := range actions {
		index := i + 1
		w := button(act.Label+" · "+act.ID, func() { dialogResponse(d, int32(index)) })
		controls[act.ID] = w
		pack(inner, w, false)
	}
	containerAdd(sc, inner)
	pack(body, sc, true)
	dialogButtonNew(d, "Cerrar", -6)
	epoch, rev := a.epoch, a.revision
	a.saving = true
	traceDialogControls(d, "guestActionHost", controls)
	widgetShowAll(d)
	chosen := dialogRun(d)
	widgetDestroy(d)
	a.saving = false
	if chosen > 0 && int(chosen) <= len(actions) && epoch == a.epoch && rev == a.revision {
		a.event([]string{"--pulsar", actions[chosen-1].ID}, "", -1)
	}
}
