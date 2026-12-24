package main

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
)

func palabrasCadenaUTF16(us ...uint16) []byte {
	b := make([]byte, 2*len(us))
	for i, u := range us {
		binary.LittleEndian.PutUint16(b[2*i:], u)
	}
	return b
}

func TestCadenaPoolUTF16ParesSustitutos(t *testing.T) {
	for _, tc := range []struct {
		nombre   string
		unidades []uint16
		esperada string
	}{
		{"vacia", nil, ""},
		{"bmp", []uint16{'A', 'ñ', '\u4e2d'}, "Añ\u4e2d"},
		{"fuera-bmp", []uint16{'x', 0xd83d, 0xde00, 0xd800, 0xdc00, 0xdbff, 0xdfff, 'Z'}, "x\U0001f600\U00010000\U0010ffffZ"},
		{"sustitutas-sueltas", []uint16{0xdc00, 'A', 0xd800, 0xd803, 0xdf30, 0xd800}, "\uFFFDA\uFFFD\U00010f30\uFFFD"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			b := palabrasCadenaUTF16(0x5555, uint16(len(tc.unidades)))
			b = append(b, palabrasCadenaUTF16(tc.unidades...)...)
			b = append(b, 0, 0, 0x10, 0xdc)
			fin := len(b) - 2
			got, hasta, err := leeCadena(b, 2, len(b), false)
			if err != nil || got != tc.esperada || hasta != fin {
				t.Fatalf("leeCadena: %q, %d, %v; esperado %q, %d", got, hasta, err, tc.esperada, fin)
			}
		})
	}
}

func TestCadenaPoolUTF16LimitaPrefijosYDatos(t *testing.T) {
	for _, tc := range []struct {
		nombre       string
		b            []byte
		desde, hasta int
		error        string
	}{
		{"offset negativo", palabrasCadenaUTF16(0, 0), -1, 4, "outside"},
		{"fin fuera del búfer", palabrasCadenaUTF16(0, 0), 0, 6, "outside"},
		{"prefijo largo truncado", palabrasCadenaUTF16(0x8000, 0x0000), 0, 3, "cut short"},
		{"prefijo sin espacio", palabrasCadenaUTF16(0xffff, 0xffff, 0), 0, 6, "run past"},
		{"par truncado por límite", palabrasCadenaUTF16(2, 0xd83d, 0xde00, 0), 0, 5, "run past"},
		{"falta terminador", palabrasCadenaUTF16(2, 0xd83d, 0xde00), 0, 6, "run past"},
		{"terminador incorrecto", palabrasCadenaUTF16(2, 0xd83d, 0xde00, 1), 0, 8, "no zero terminator"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			got, _, err := leeCadena(tc.b, tc.desde, tc.hasta, false)
			if got != "" || err == nil || !strings.Contains(err.Error(), tc.error) {
				t.Fatalf("leeCadena: %q, %v; esperado %q", got, err, tc.error)
			}
		})
	}
}

// Binario de aapt2 35.0.0: paquete com.example.astral, application con
// android:label="Astro &#x1f600; &#x10000;", sin recursos ni código.
// aapt2 link -I android.jar --manifest AndroidManifest.xml --min-sdk-version 23 -o sonda.apk
// unzip -p sonda.apk AndroidManifest.xml
const axmlAstralAAPT2 = "AwAIAOADAAABABwAUAIAAA8AAAAAAAAAAAAAAFgAAAAAAAAAAAAAAA4AAAAsAAAAUgAAAIgAAACQAAAAqgAAALwAAADWAAAA/gAAAFYBAABqAQAAfAEAALABAADkAQAABQBsAGEAYgBlAGwAAAANAG0AaQBuAFMAZABrAFYAZQByAHMAaQBvAG4AAAARAGMAbwBtAHAAaQBsAGUAUwBkAGsAVgBlAHIAcwBpAG8AbgAAABkAYwBvAG0AcABpAGwAZQBTAGQAawBWAGUAcgBzAGkAbwBuAEMAbwBkAGUAbgBhAG0AZQAAAAIAMQA0AAAACwBBAHMAdAByAG8AIAA92ADeIAAA2ADcAAAHAGEAbgBkAHIAbwBpAGQAAAALAGEAcABwAGwAaQBjAGEAdABpAG8AbgAAABIAYwBvAG0ALgBlAHgAYQBtAHAAbABlAC4AYQBzAHQAcgBhAGwAAAAqAGgAdAB0AHAAOgAvAC8AcwBjAGgAZQBtAGEAcwAuAGEAbgBkAHIAbwBpAGQALgBjAG8AbQAvAGEAcABrAC8AcgBlAHMALwBhAG4AZAByAG8AaQBkAAAACABtAGEAbgBpAGYAZQBzAHQAAAAHAHAAYQBjAGsAYQBnAGUAAAAYAHAAbABhAHQAZgBvAHIAbQBCAHUAaQBsAGQAVgBlAHIAcwBpAG8AbgBDAG8AZABlAAAAGABwAGwAYQB0AGYAbwByAG0AQgB1AGkAbABkAFYAZQByAHMAaQBvAG4ATgBhAG0AZQAAAAgAdQBzAGUAcwAtAHMAZABrAAAAgAEIABgAAAABAAEBDAIBAXIFAQFzBQEBAAEQABgAAAABAAAA/////wYAAAAJAAAAAgEQAIgAAAABAAAA//////////8KAAAAFAAUAAUAAAAAAAAACQAAAAIAAAD/////CAAAECIAAAAJAAAAAwAAAAQAAAAIAAADBAAAAP////8LAAAACAAAAAgAAAMIAAAA/////wwAAAD/////CAAAECIAAAD/////DQAAAP////8IAAAQDgAAAAIBEAA4AAAAAAAAAP//////////DgAAABQAFAABAAAAAAAAAAkAAAABAAAA/////wgAABAXAAAAAwEQABgAAAAAAAAA//////////8OAAAAAgEQADgAAAABAAAA//////////8HAAAAFAAUAAEAAAAAAAAACQAAAAAAAAAFAAAACAAAAwUAAAADARAAGAAAAAEAAAD//////////wcAAAADARAAGAAAAAEAAAD//////////woAAAABARAAGAAAAAEAAAD/////BgAAAAkAAAA="

func TestLectorDeAXMLEtiquetaAstralAAPT2(t *testing.T) {
	b, err := base64.StdEncoding.DecodeString(axmlAstralAAPT2)
	if err != nil {
		t.Fatal(err)
	}
	a, err := leeAXML(b)
	if err != nil {
		t.Fatal(err)
	}
	if a.tabla.utf8 {
		t.Fatal("la prueba requiere un pool UTF-16")
	}
	esperada := "Astro \U0001f600 \U00010000"
	for _, n := range a.nodos {
		if a.nombreDe(n.nombre) != "application" {
			continue
		}
		for _, attr := range n.attrs {
			if a.nombreDe(attr.nombre) != "label" || attr.valor.tipo != 0x03 {
				continue
			}
			if leida := a.nombreDe(int32(attr.valor.datos)); leida != esperada {
				t.Fatalf("etiqueta del manifiesto: %q, se esperaba %q", leida, esperada)
			}
			return
		}
	}
	t.Fatal("no se encontró android:label en el manifiesto")
}
