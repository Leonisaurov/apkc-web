package main

import "testing"

func TestGuestCaptureEmptyAndAnonymous(t *testing.T) {
	a := &node{IDRef: "0x1234", Texto: "initial", Visible: true}
	r := &node{Texto: "placeholder", Visible: true, Tipo: "TextView"}
	m := &model{Raiz: &node{Visible: true, Tipo: "ListView", Hijos: []*node{a, r}}, Ejecucion: &execution{Capturas: []textCapture{{Origen: "TextView.setText", IDRef: "0x1234", Texto: "old"}, {Origen: "TextView.setText", IDRef: "0x1234", Texto: ""}, {Origen: "TextView.setText", Texto: "Loading..."}, {Origen: "TextView.setText", Texto: "actual row"}}}}
	prepareGuestModel(m)
	if a.text() != "" || r.text() != "actual row" {
		t.Fatalf("%q %q", a.text(), r.text())
	}
}
func TestGuestTopDialog(t *testing.T) {
	m := &model{Ejecucion: &execution{Dialogos: []guestDialog{{Titulo: "old"}, {Titulo: "new"}}}}
	prepareGuestModel(m)
	if m.Dialogo == nil || m.Dialogo.Titulo != "new" {
		t.Fatal("wrong top")
	}
}
func TestContentSize(t *testing.T) {
	a := &node{Visible: true, Rect: rect{0, 0, 360, 640}, Hijos: []*node{{Visible: true, Rect: rect{0, 900, 100, 50}}, {Visible: false, Rect: rect{0, 2000, 100, 50}}}}
	_, h := contentSize(a, 360, 640)
	if h != 950 {
		t.Fatal(h)
	}
}
