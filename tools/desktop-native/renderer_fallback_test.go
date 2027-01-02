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
