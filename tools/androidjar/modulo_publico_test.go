package main

import "testing"

func TestModuloOmiteSoloNombresAnidadosNoResueltos(t *testing.T) {
	formas := map[string]bool{
		"()Landroid/net/NetworkInfo/DetailedState;":                                   true,
		"([Landroid/net/NetworkInfo/DetailedState;)Z":                                 true,
		"(Landroid/net/wifi/SupplicantState;)Landroid/net/NetworkInfo$DetailedState;": false,
		"()Landroid/net/wifi/WifiInfo;":                                               false,
	}
	for desc, esperado := range formas {
		if got := descriptorConTipoAnidadoIncierto(desc); got != esperado {
			t.Errorf("%s: %v, quiero %v", desc, got, esperado)
		}
	}
	desc := "()Landroid/net/NetworkInfo/DetailedState;"
	c := &api{clases: map[string]*apiClase{
		"anterior": {metodos: []*apiMetodo{{nombre: "intacto", desc: desc}}},
		"wifi": {metodos: []*apiMetodo{
			{nombre: "ambiguo", desc: desc},
			{nombre: "exacto", desc: "()Landroid/net/wifi/WifiInfo;"},
		}},
	}}
	omitidos := omiteMiembrosConTipoAnidadoIncierto(c, map[string]bool{"anterior": true})
	if len(omitidos) != 1 || len(c.clases["anterior"].metodos) != 1 ||
		len(c.clases["wifi"].metodos) != 1 || c.clases["wifi"].metodos[0].nombre != "exacto" {
		t.Fatalf("recorte fuera de alcance: %v", omitidos)
	}
}
