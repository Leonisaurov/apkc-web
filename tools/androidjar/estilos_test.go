package main

import (
	"strings"
	"testing"
)

func TestProyectaSoloCadenasCompletasYTiposExactos(t *testing.T) {
	rs := []recurso{
		{tipo: "style", nombre: "Caja", id: 0x01030001},
		{tipo: "style", nombre: "Caja.Hijo", id: 0x01030002},
		{tipo: "style", nombre: "Incompleta", id: 0x01030003},
		{tipo: "style", nombre: "Incompleta.Hijo", id: 0x01030004},
		{tipo: "style", nombre: "Caja.Otro", id: 0x01030005},
		{tipo: "style", nombre: "Caja.Nulo", id: 0x01030006},
		{tipo: "attr", nombre: "vista", id: 0x01010001},
		{tipo: "attr", nombre: "visible", id: 0x01010002},
		{tipo: "color", nombre: "publico", id: 0x01060001},
	}
	const fuente = `<resources>
	  <style name="Caja"><item name="vista">?attr/vista</item></style>
	  <style name="Caja.Hijo"><item name="visible">true</item><item name="vista">@color/publico</item></style>
	  <style name="Incompleta"><item name="vista">@color/privado</item></style>
	  <style name="Incompleta.Hijo"/>
	  <style name="Caja.Otro" parent="ausente"/>
	  <style name="Caja.Nulo"><item name="vista"><b>otro</b></item></style>
	</resources>`
	estilos, err := interpretaTemas([]byte(fuente), rs)
	if err != nil {
		t.Fatal(err)
	}
	raiz, hijo := estilos[0x01030001], estilos[0x01030002]
	if len(estilos) != 2 || raiz.padre != 0 || len(raiz.items) != 1 || hijo.padre != 0x01030001 || len(hijo.items) != 2 {
		t.Fatalf("barrera de proyección: %+v", estilos)
	}
	if raiz.items[0].valor != (valorARSC{tipo: 2, datos: 0x01010001}) ||
		hijo.items[0].valor != (valorARSC{tipo: 1, datos: 0x01060001}) ||
		hijo.items[1].valor != (valorARSC{tipo: 0x12, datos: 0xffffffff}) {
		t.Fatalf("valores JVM/ARSC distintos: %+v %+v", raiz, hijo)
	}
	for _, mala := range []string{
		`<!DOCTYPE resources><resources/>`,
		`<resources><style name="Caja" parent="Caja.Hijo"/><style name="Caja.Hijo"/></resources>`,
		`<resources><style name="Caja"/><style name="Caja"/></resources>`,
		strings.Repeat(" ", maxXMLTemas+1),
	} {
		if _, err := interpretaTemas([]byte(mala), rs); err == nil {
			t.Fatal("entrada inesperadamente aceptada")
		}
	}
	if _, err := temasAOSP29("no existe", 30, rs); err == nil || !strings.Contains(err.Error(), "API 29") {
		t.Fatalf("se aceptó otro nivel: %v", err)
	}
}
