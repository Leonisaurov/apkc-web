// Consume las operaciones de Canvas publicadas por el mismo núcleo que Studio.
// GTK/Cairo/Pango dibujan de forma nativa, sin motor web ni otro intérprete.
package main

import (
	"encoding/hex"
	"math"
	"strings"

	"github.com/ebitengine/purego"
)

type drawing struct {
	Operaciones []drawOperation
	Frontera    string
}
type drawOperation struct {
	Operacion, Color, Estilo, Texto       string
	Grosor, X1, Y1, X2, Y2, Radio, Tamano float64
}

var drawingAreaNew func() widget
var widgetPangoLayout func(widget, string) uintptr
var pangoPixelSize func(uintptr, *int32, *int32)
var pangoWeight func(uintptr, int32)
var widgetHasWindowSet func(widget, int32)
var (
	cairoSave, cairoRestore, cairoNew, cairoClip, cairoFill, cairoStroke func(uintptr)
	cairoRect                                                            func(uintptr, float64, float64, float64, float64)
	cairoColor                                                           func(uintptr, float64, float64, float64, float64)
	cairoWidth                                                           func(uintptr, float64)
	cairoScale                                                           func(uintptr, float64, float64)
	cairoMove, cairoLine                                                 func(uintptr, float64, float64)
	cairoArc                                                             func(uintptr, float64, float64, float64, float64, float64)
	pangoLayout                                                          func(uintptr) uintptr
	pangoText                                                            func(uintptr, string, int32)
	pangoDesc                                                            func() uintptr
	pangoFamily                                                          func(uintptr, string)
	pangoSize                                                            func(uintptr, float64)
	pangoLayoutDesc                                                      func(uintptr, uintptr)
	pangoBaseline                                                        func(uintptr) int32
	pangoShow                                                            func(uintptr, uintptr)
	pangoFree                                                            func(uintptr)
)
var drawFns = map[widget]func(uintptr){}
var drawTrampoline uintptr

func setupDrawing(h uintptr) {
	purego.RegisterLibFunc(&drawingAreaNew, h, "gtk_drawing_area_new")
	purego.RegisterLibFunc(&widgetPangoLayout, h, "gtk_widget_create_pango_layout")
	purego.RegisterLibFunc(&widgetHasWindowSet, h, "gtk_widget_set_has_window")
	c, e := purego.Dlopen("libcairo.so.2", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if e != nil {
		panic(e)
	}
	for name, f := range map[string]any{
		"cairo_save": &cairoSave, "cairo_restore": &cairoRestore, "cairo_new_path": &cairoNew,
		"cairo_clip": &cairoClip, "cairo_fill": &cairoFill, "cairo_stroke": &cairoStroke,
		"cairo_rectangle": &cairoRect, "cairo_set_source_rgba": &cairoColor, "cairo_set_line_width": &cairoWidth,
		"cairo_scale": &cairoScale, "cairo_move_to": &cairoMove, "cairo_line_to": &cairoLine, "cairo_arc": &cairoArc,
	} {
		purego.RegisterLibFunc(f, c, name)
	}
	p, e := purego.Dlopen("libpangocairo-1.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if e != nil {
		panic(e)
	}
	for name, f := range map[string]any{
		"pango_cairo_create_layout": &pangoLayout, "pango_layout_set_text": &pangoText,
		"pango_font_description_new": &pangoDesc, "pango_font_description_set_family": &pangoFamily,
		"pango_font_description_set_absolute_size": &pangoSize, "pango_layout_set_font_description": &pangoLayoutDesc,
		"pango_layout_get_baseline": &pangoBaseline, "pango_layout_get_pixel_size": &pangoPixelSize, "pango_font_description_set_weight": &pangoWeight, "pango_cairo_show_layout": &pangoShow, "pango_font_description_free": &pangoFree,
	} {
		purego.RegisterLibFunc(f, p, name)
	}
}
func initDrawingSignals() {
	drawTrampoline = purego.NewCallback(func(w, cr, _ uintptr) int32 {
		if f := drawFns[w]; f != nil {
			f(cr)
		}
		return 1
	})
}
func paintArea(f func(uintptr)) widget {
	w := drawingAreaNew()
	widgetHasWindowSet(w, 0)
	drawFns[w] = f
	signalConnect(w, "destroy", cleanupCallback, 0, 0, 0)
	signalConnect(w, "draw", drawTrampoline, 0, 0, 0)
	return w
}
func guestRGBA(s string, draw bool) (r, g, b, a float64, ok bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	bytes, e := hex.DecodeString(s)
	if e != nil {
		return
	}
	var x, y, z, t byte
	switch len(bytes) {
	case 3:
		x, y, z, t = bytes[0], bytes[1], bytes[2], 255
	case 4:
		x, y, z, t = bytes[1], bytes[2], bytes[3], bytes[0]
		if !draw {
			t = 255
		}
	default:
		return
	}
	return float64(x) / 255, float64(y) / 255, float64(z) / 255, float64(t) / 255, true
}
func paintColor(cr uintptr, s string, draw bool) bool {
	r, g, b, a, ok := guestRGBA(s, draw)
	if ok {
		cairoColor(cr, r, g, b, a)
	}
	return ok
}
func validCoord(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 100000 }
func drawOps(cr uintptr, n *node) int {
	if n == nil || n.Dibujo == nil {
		return 0
	}
	cairoSave(cr)
	defer cairoRestore(cr)
	cairoRect(cr, 0, 0, float64(n.Rect.Ancho), float64(n.Rect.Alto))
	cairoClip(cr)
	w, h := float64(n.Rect.Ancho), float64(n.Rect.Alto)
	if n.ScaleX > 0 && n.ScaleY > 0 {
		cairoScale(cr, n.ScaleX, n.ScaleY)
		w /= n.ScaleX
		h /= n.ScaleY
	}
	count := 0
	for i, op := range n.Dibujo.Operaciones {
		if i >= 512 {
			break
		}
		if !validCoord(op.X1) || !validCoord(op.Y1) || !validCoord(op.X2) || !validCoord(op.Y2) || !validCoord(op.Radio) || !validCoord(op.Grosor) || !validCoord(op.Tamano) {
			continue
		}
		if !paintColor(cr, op.Color, true) {
			paintColor(cr, "#30323a", true)
		}
		stroke := op.Estilo == "STROKE" || op.Estilo == "" && op.Grosor > 0
		width := math.Max(1, op.Grosor)
		if op.Grosor > 0 && op.Estilo != "" {
			width = op.Grosor
		}
		cairoWidth(cr, width)
		cairoNew(cr)
		switch op.Operacion {
		case "color":
			cairoRect(cr, 0, 0, w, h)
			cairoFill(cr)
		case "linea":
			cairoMove(cr, op.X1, op.Y1)
			cairoLine(cr, op.X2, op.Y2)
			cairoStroke(cr)
		case "rectangulo":
			w, h := op.X2-op.X1, op.Y2-op.Y1
			if w <= 0 || h <= 0 {
				continue
			}
			extra := 0.0
			if op.Estilo == "FILL_AND_STROKE" && op.Grosor > 0 {
				extra = width / 2
			}
			cairoRect(cr, op.X1-extra, op.Y1-extra, w+extra*2, h+extra*2)
			if stroke {
				cairoStroke(cr)
			} else {
				cairoFill(cr)
			}
		case "circulo":
			if op.Radio <= 0 {
				continue
			}
			extra := 0.0
			if op.Estilo == "FILL_AND_STROKE" && op.Grosor > 0 {
				extra = width / 2
			}
			cairoArc(cr, op.X1, op.Y1, op.Radio+extra, 0, math.Pi*2)
			if stroke {
				cairoStroke(cr)
			} else {
				cairoFill(cr)
			}
		case "texto":
			if op.Texto == "" {
				continue
			}
			size := op.Tamano
			if size <= 0 {
				size = 12
			}
			size = math.Min(size, 1024)
			l := pangoLayout(cr)
			d := pangoDesc()
			pangoFamily(d, "Sans")
			pangoSize(d, size*1024)
			pangoLayoutDesc(l, d)
			pangoText(l, op.Texto, -1)
			cairoMove(cr, op.X1, op.Y1-float64(pangoBaseline(l))/1024)
			pangoShow(cr, l)
			pangoFree(d)
			unref(l)
		default:
			continue
		}
		count++
	}
	return count
}
func drawingNode(n *node) widget {
	return paintArea(func(cr uintptr) {
		k := drawOps(cr, n)
		trace(map[string]any{"dibujoGTK": map[string]any{"id": n.IDRef, "operaciones": k, "frontera": n.Dibujo.Frontera}})
	})
}
func backgroundNode(n *node) widget {
	return paintArea(func(cr uintptr) {
		if paintColor(cr, n.Fondo, false) {
			cairoRect(cr, 0, 0, float64(n.Rect.Ancho), float64(n.Rect.Alto))
			cairoFill(cr)
		}
	})
}
