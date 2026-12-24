package main

import "testing"

func TestMetadatosCompilacionOreoSinIdsPublicos(t *testing.T) {
	ids := map[string]uint32{}
	oreo := opcionesDeEnlace{compileSdkVersion: 27, compileSdkCodename: "8.1"}
	m := &marcoRecursos{ids: ids}
	if attrs, err := atributosQueElEnlaceAnade(oreo, m); err != nil || len(attrs) != 0 {
		t.Fatalf("Oreo sin ids: attrs=%v err=%v", attrs, err)
	}
	manual := &nodoFuente{nombre: "manifest", attrs: []attrFuente{
		{prefijo: "android", nombre: "compileSdkVersion", texto: "27"},
	}}
	if _, err := nodoAXMLDe(manual, m, nil, "android", nil); err == nil {
		t.Fatal("un atributo ausente declarado por el autor no debe silenciarse")
	}
	idVersion, idNombre := "attr/compileSdkVersion", "attr/compileSdkVersionCodename"
	ids[idNombre] = 0x01010573
	if _, err := atributosQueElEnlaceAnade(oreo, m); err == nil {
		t.Fatal("pareja moderna incompleta en Oreo")
	}
	delete(ids, idNombre)
	ids[idVersion] = 0x01010572
	if _, err := atributosQueElEnlaceAnade(oreo, m); err == nil {
		t.Fatal("pareja moderna incompleta en Oreo (versión sin nombre)")
	}
	android13 := opcionesDeEnlace{compileSdkVersion: 33, compileSdkCodename: "13"}
	delete(ids, idVersion)
	if _, err := atributosQueElEnlaceAnade(android13, m); err == nil {
		t.Fatal("faltan ambos metadatos en API 33")
	}
	ids[idVersion], ids[idNombre] = 0x01010572, 0x01010573
	for _, opciones := range []opcionesDeEnlace{oreo, android13} {
		attrs, err := atributosQueElEnlaceAnade(opciones, m)
		if err != nil || len(attrs) != 4 || attrs[0].id != ids[idVersion] ||
			attrs[1].id != ids[idNombre] || attrs[2].datos != uint32(opciones.compileSdkVersion) {
			t.Fatalf("%+v: attrs=%v err=%v", opciones, attrs, err)
		}
	}
}
