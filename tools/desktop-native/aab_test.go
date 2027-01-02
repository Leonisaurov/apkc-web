package main

import "testing"

func TestAABPlanBaseAndOptional(t *testing.T) {
	if !validAABPlan(aabPlan{Version: 1, SDK: 34, Seleccionados: []string{"base"}}, 34) {
		t.Fatal("base-only")
	}
	p := aabPlan{Version: 1, SDK: 34, Seleccionados: []string{"base", "feature"}, Modulos: []modulePlan{{Nombre: "feature", Tipo: "feature", Entrega: "on-demand"}}}
	if !validAABPlan(p, 34) {
		t.Fatal("optional")
	}
	p.Seleccionados = append(p.Seleccionados, "../bad")
	if validAABPlan(p, 34) {
		t.Fatal("unvalidated module")
	}
}
