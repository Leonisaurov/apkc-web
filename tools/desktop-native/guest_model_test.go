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

func TestNestedGuestTargetPrioritizesIndependentControl(t *testing.T) {
	cases := []struct {
		n    *node
		want bool
	}{
		{&node{ID: "id/row", Visible: true, Oyente: true}, true},
		{&node{ID: "id/child", Visible: true, Tactil: true}, true},
		{&node{ID: "id/edit", Visible: true, Tipo: "android.widget.EditText"}, true},
		{&node{ID: "id/label", Visible: true, Tipo: "android.widget.TextView"}, false},
		{&node{ID: "id/hidden", Visible: true, Visibilidad: "gone", Oyente: true}, false},
		{&node{Visible: true, Oyente: true}, false},
	}
	for _, c := range cases {
		if got := nestedGuestTarget(c.n); got != c.want {
			t.Errorf("target %v want %v got %v", c.n.ID, c.want, got)
		}
	}
}
