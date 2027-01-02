package main

import "testing"

func TestDominantIconUsesOpaqueSample(t *testing.T) {
	b := &bitmap{Pixeles: []string{"#11223300", "#11223300", "#31566bff", "#31566bff", "#220000ff"}}
	if got := dominantIconColor(b); got != "#31566b" {
		t.Fatal(got)
	}
}
func TestPreviewSketchDoesNotInventGuestContent(t *testing.T) {
	n := &node{Tipo: "FragmentContainerView", Visible: true, Rect: rect{0, 0, 360, 640}}
	m := &model{Raiz: n, Pantalla: n.Rect, Ejecucion: &execution{Error: "guest failed"}}
	if len(unresolvedRegions(m)) != 1 {
		t.Fatal("missing schematic bounds")
	}
	n.Hijos = []*node{{Texto: "real", Visible: true, Rect: rect{0, 0, 100, 30}}}
	if len(unresolvedRegions(m)) != 0 {
		t.Fatal("covered real content")
	}
	n.Hijos = nil
	m.Ejecucion.Error = ""
	if len(unresolvedRegions(m)) != 0 {
		t.Fatal("empty successful app should not fabricate rows")
	}
}

func emptyMeasuredToolbarSketch() *model {
	full := rect{0, 0, 360, 640}
	// Generic shape: a failed full-screen fragment and a measured toolbar
	// with an unpopulated wide child. This carries no guest app-specific data.
	emptyBand := &node{Tipo: "CustomView", ID: "id/toolbar_field", Visible: true, Rect: rect{0, 4, 312, 40}}
	header := &node{Tipo: "Toolbar", ID: "id/toolbar", Visible: true, Rect: rect{0, 0, 360, 48}, Hijos: []*node{emptyBand}}
	fragment := &node{Tipo: "FragmentContainerView", Visible: true, Rect: full}
	root := &node{Tipo: "Layout", Visible: true, Rect: full, Hijos: []*node{fragment, header}}
	return &model{Raiz: root, Pantalla: full, Ejecucion: &execution{Error: "guest failed"}}
}

func TestIncompleteFullScreenSketchUsesMeasuredDecor(t *testing.T) {
	m := emptyMeasuredToolbarSketch()
	// An onDraw diagnostic with no measured operations is not artwork.
	m.Raiz.Dibujo = &drawing{Frontera: "no measured operations"}
	r := collectUnresolvedRegions(m)
	d := unresolvedDecor(m, r)
	if len(r) != 1 || d.top != 48 || d.bottom != 24 ||
		d.header != (rect{0, 0, 360, 104}) || d.maskHeight != 44 || d.maskColor != "#ffffff" {
		t.Fatalf("regions=%+v decor=%+v", r, d)
	}
	if p := unresolvedPalette(m); p != (sketchPalette{"#ffffff", "#30323a", "#cccccc", "#2c2c2c"}) {
		t.Fatalf("palette %+v", p)
	}
	// A smaller/larger presentation scales the measured boxes, not hardcoded
	// app positions. Real guest bounds are never changed by the diagnostic.
	scaled := scaleModel(m, screenSize{720, 1280})
	ds := unresolvedDecor(scaled, collectUnresolvedRegions(scaled))
	if ds.top != 96 || ds.bottom != 48 || ds.header.Alto != 208 || ds.maskHeight != 88 {
		t.Fatalf("scaled decor %+v", ds)
	}
	if m.Raiz.Hijos[1].Rect.Alto != 48 {
		t.Fatal("changed real guest bounds")
	}
}

func TestSketchDoesNotObscureMeasuredSiblingOrHiddenAncestor(t *testing.T) {
	m := emptyMeasuredToolbarSketch()
	m.Raiz.Hijos[1].Hijos[0].Oyente = true
	if len(unresolvedRegions(m)) > 0 {
		t.Fatal("schematic would obscure actual overlapping listener")
	}
	m.Raiz.Hijos[1].Hijos[0].Oyente = false
	m.Raiz.Hijos[1].Hijos[0].Imagen = &bitmap{}
	if len(unresolvedRegions(m)) > 0 {
		t.Fatal("schematic would obscure actual overlapping artwork")
	}
	m.Raiz.Hijos[1].Hijos[0].Imagen = nil
	m.Raiz.Dibujo = &drawing{Operaciones: []drawOperation{{Operacion: "color"}}}
	if len(unresolvedRegions(m)) > 0 {
		t.Fatal("schematic would obscure actual drawing")
	}
	m.Raiz.Dibujo = nil
	m.Raiz.Hijos[0].Visible = false
	if len(unresolvedRegions(m)) > 0 {
		t.Fatal("included hidden fragment")
	}
	m.Raiz.Hijos[0].Visible = true
	m.Raiz.Visible = false
	if len(unresolvedRegions(m)) > 0 {
		t.Fatal("included under hidden ancestor")
	}
}

func TestSketchFollowsDeclaredTheme(t *testing.T) {
	m := emptyMeasuredToolbarSketch()
	m.Raiz.Fondo = "#ff333333"
	m.Raiz.ColorTexto = "#eeeeee"
	p := unresolvedPalette(m)
	if p != (sketchPalette{"#333333", "#eeeeee", "#eeeeee", "#3f3f3f"}) {
		t.Fatalf("palette %+v", p)
	}
}
