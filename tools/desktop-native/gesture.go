// Gesto de puntero local GTK; el motor Go genera la secuencia Android y sus
// coordenadas, nunca simulamos el resultado del OnTouchListener.
package main

import (
	"fmt"
	"math"
	"time"

	"github.com/ebitengine/purego"
)

type guestGesture struct {
	frontend *frontend
	n        *node
	id       string
	x, y     float64
	started  time.Time
	epoch    uint64
	active   bool
}

var gestures = map[uintptr]*guestGesture{}
var gesturesByWidget = map[widget]uintptr{}
var gestureBegin, gestureEnd, gestureCancel uintptr

func initGestureSignals() {
	gestureBegin = purego.NewCallback(func(g uintptr, x, y float64, _ uintptr) {
		v := gestures[g]
		if v == nil {
			return
		}
		v.x, v.y = x, y
		v.started = time.Now()
		v.epoch = v.frontend.epoch
		v.active = true
		v.frontend.touchActive = true
	})
	gestureEnd = purego.NewCallback(func(g uintptr, dx, dy float64, _ uintptr) {
		v := gestures[g]
		if v == nil || !v.active {
			return
		}
		v.active = false
		a := v.frontend
		a.touchActive = false
		if v.epoch != a.epoch || a.showingDialog || a.menuVisible {
			return
		}
		if math.Hypot(dx, dy) <= 8 && v.n.Oyente {
			a.guestEvent([]string{"--pulsar", v.id})
			return
		}
		fx := math.Max(0, math.Min(1, v.x/float64(max(1, v.n.Rect.Ancho))))
		fy := math.Max(0, math.Min(1, v.y/float64(max(1, v.n.Rect.Alto))))
		if v.n.ScaleX > 0 {
			dx /= v.n.ScaleX
		}
		if v.n.ScaleY > 0 {
			dy /= v.n.ScaleY
		}
		ms := max(int64(1), min(int64(10000), time.Since(v.started).Milliseconds()))
		if !validCoord(dx) || !validCoord(dy) || math.Abs(dx) > 16384 || math.Abs(dy) > 16384 {
			return
		}
		value := fmt.Sprintf("%s:%.3f:%.3f:%.6f:%.6f:%d", v.id, dx, dy, fx, fy, ms)
		a.guestEvent([]string{"--arrastrar", value})
	})
	gestureCancel = purego.NewCallback(func(g, _, _ uintptr) {
		if v := gestures[g]; v != nil {
			v.active = false
			v.frontend.touchActive = false
		}
	})
}
func cleanupGesture(w widget) {
	g := gesturesByWidget[w]
	if g == 0 {
		return
	}
	if v := gestures[g]; v != nil && v.active {
		v.frontend.touchActive = false
	}
	delete(gestures, g)
	delete(gesturesByWidget, w)
	unref(g)
}
func (a *frontend) gestureNode(child widget, n *node, id string) widget {
	w := eventBoxNew()
	eventBoxAbove(w, 1)
	containerAdd(w, child)
	g := gestureDragNew(w)
	if g == 0 {
		return w
	}
	gestureSetButton(g, 1)
	controllerPhase(g, 1)
	gestures[g] = &guestGesture{frontend: a, n: n, id: id}
	gesturesByWidget[w] = g
	signalConnect(w, "destroy", cleanupCallback, 0, 0, 0)
	signalConnect(g, "drag-begin", gestureBegin, 0, 0, 0)
	signalConnect(g, "drag-end", gestureEnd, 0, 0, 0)
	signalConnect(g, "cancel", gestureCancel, 0, 0, 0)
	return w
}
