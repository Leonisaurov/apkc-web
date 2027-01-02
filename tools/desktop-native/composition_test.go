package main

import "testing"

func TestDialogGeometryClipsAndCenters(t *testing.T) {
	for _, size := range [][2]int{{360, 640}, {180, 320}, {640, 360}} {
		d := &guestDialog{}
		d.Contenido = &struct {
			Ancho, Alto int
			Raiz        *node
		}{300, 448, &node{Rect: rect{0, 0, 300, 448}}}
		got := layoutDialog(d, size[0], size[1])
		b := got.Box
		if b.X < 0 || b.Y < 0 || b.X+b.Ancho > size[0] || b.Y+b.Alto > size[1] || (size[0]-b.Ancho)/2 != b.X || (size[1]-b.Alto)/2 != b.Y {
			t.Fatalf("%v: %+v", size, b)
		}
	}
}
func TestExplicitButtonsOnly(t *testing.T) {
	d := &guestDialog{Titulo: "Guest", CancelarFuera: "dialogo/afuera-1"}
	if l := layoutDialog(d, 360, 640); len(l.Buttons) != 0 {
		t.Fatal("botón sintético")
	}
	d.Botones = []dialogButton{{Tipo: "positivo", Texto: "Accept"}}
	if l := layoutDialog(d, 360, 640); len(l.Buttons) != 1 {
		t.Fatal("botón real perdido")
	}
	if !validCancel(d.CancelarFuera, "afuera") || validCancel(d.CancelarFuera, "atras") || validCancel("dialogo/positivo", "afuera") {
		t.Fatal("token confuso")
	}
}

func TestRelojNoInvalidaControlesSinCambioVisual(t *testing.T) {
	a := &model{Pantalla: rect{0, 0, 360, 640}, Raiz: &node{Tipo: "Button", Texto: "Search", Visible: true}}
	b := *a
	if visualChanged(a, &b) {
		t.Fatal("el pulso sin cambio invalida el click")
	}
	b.Raiz = &node{Tipo: "Button", Texto: "Otro", Visible: true}
	if !visualChanged(a, &b) {
		t.Fatal("cambio visual ignorado")
	}
}
