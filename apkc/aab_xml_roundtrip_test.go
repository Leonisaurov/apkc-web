package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The linked fixture has multiple siblings and three nested levels;
// checking only the protobuf root previously accepted a discarded manifest.
func TestProtoXmlAXMLConservaJerarquia(t *testing.T) {
	build := preparaEnlaceGo(t)
	for _, path := range []string{"AndroidManifest.xml", "res/layout/main.xml"} {
		t.Run(path, func(t *testing.T) {
			original, err := os.ReadFile(filepath.Join(build, filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			proto, err := protoXmlDeAXML(original, nil)
			if err != nil {
				t.Fatal(err)
			}
			raiz, err := arbolManifestProtoAAB(proto)
			if err != nil {
				t.Fatal(err)
			}
			var nombres []string
			var visita func(*elementoManifestAAB, string)
			visita = func(n *elementoManifestAAB, p string) {
				p += "/" + n.nombre
				nombres = append(nombres, p)
				for _, h := range n.hijos {
					visita(h, p)
				}
			}
			visita(raiz, "")
			a, err := leeAXML(original)
			if err != nil {
				t.Fatal(err)
			}
			var esperado, pila []string
			for _, n := range a.nodos {
				switch n.tipo {
				case trozoInicioEtiqueta:
					pila = append(pila, a.nombreDe(n.nombre))
					esperado = append(esperado, "/"+strings.Join(pila, "/"))
				case trozoFinEtik:
					pila = pila[:len(pila)-1]
				}
			}
			if len(esperado) < 3 || !reflect.DeepEqual(nombres, esperado) {
				t.Fatalf("jerarquía protobuf: %v; AXML original: %v", nombres, esperado)
			}
			vuelta, err := xmlProtoAXML(proto, nil, true)
			if err != nil {
				t.Fatal(err)
			}
			vuelto, err := leeAXML(vuelta)
			if err != nil {
				t.Fatal(err)
			}
			// Compara cada etiqueta y atributo en orden. Los índices del string
			// pool y las posiciones de fuente pueden variar al regenerar AXML.
			type attr struct {
				namespace, nombre, texto string
				tipo                     byte
				datos, id                uint32
			}
			type nodo struct {
				tipo              uint16
				namespace, nombre string
				attrs             []attr
			}
			resumen := func(x *axml) []nodo {
				var out []nodo
				for _, n := range x.nodos {
					if n.tipo != trozoInicioEtiqueta && n.tipo != trozoFinEtik {
						continue
					}
					q := nodo{tipo: n.tipo, namespace: x.nombreDe(n.ns), nombre: x.nombreDe(n.nombre)}
					for _, at := range n.attrs {
						p := attr{namespace: x.nombreDe(at.ns), nombre: x.nombreDe(at.nombre), tipo: at.valor.tipo, datos: at.valor.datos}
						if at.valor.tipo == tipoCadena {
							p.texto = x.nombreDe(int32(at.valor.datos))
							p.datos = 0
						}
						// Protobuf represents a bool canonically; AXML permits any
						// nonzero value for true (aapt2 uses 0xffffffff).
						if at.valor.tipo == tipoBooleano && p.datos != 0 {
							p.datos = 1
						}
						if at.nombre >= 0 && int(at.nombre) < len(x.idsMapa) {
							p.id = x.idsMapa[at.nombre]
						}
						q.attrs = append(q.attrs, p)
					}
					out = append(out, q)
				}
				return out
			}
			if !reflect.DeepEqual(resumen(a), resumen(vuelto)) {
				t.Fatalf("AXML no conserva nodos/atributos originales:\n%+v\n%+v", resumen(a), resumen(vuelto))
			}
		})
	}
}

// A manifest without an application is intentionally rejected, rather
// than inventing an application to make a broken bundle appear valid.
func TestProtoXmlAXMLNoInventaAplicacion(t *testing.T) {
	doc := documentoAXML{utf8: true, raiz: &elementoEscribir{nombre: "manifest", attrs: []atributoEscribir{{nombre: "package", tipo: tipoCadena, texto: "com.ejemplo.vacio"}}}}
	axml, err := escribeAXML(doc)
	if err != nil {
		t.Fatal(err)
	}
	proto, err := protoXmlDeAXML(axml, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fusionaManifiestosAAB([][]byte{proto}); err == nil || !strings.Contains(err.Error(), "no contiene <application>") {
		t.Fatalf("se esperaba rechazo explícito: %v", err)
	}
}

// External Android SDK oracle: both the source AXML and the regenerated AXML
// must be readable with identical tree and typed attributes. Source line
// offsets alone are exempt because the importer currently regenerates them.
func TestProtoXmlAXMLAapt2Oracle(t *testing.T) {
	aapt2 := aapt2DeLaMaquina(t)
	build := preparaEnlaceGo(t)
	for _, path := range []string{"AndroidManifest.xml", "res/layout/main.xml"} {
		t.Run(path, func(t *testing.T) {
			bytes, err := os.ReadFile(filepath.Join(build, filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			proto, err := protoXmlDeAXML(bytes, nil)
			if err != nil {
				t.Fatal(err)
			}
			vuelta, err := xmlProtoAXML(proto, nil, true)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			dump := func(nombre string, xml []byte) string {
				t.Helper()
				apk := filepath.Join(dir, nombre+".apk")
				archivos := map[string][]byte{path: xml}
				if path != "AndroidManifest.xml" {
					for _, f := range []string{"AndroidManifest.xml", "resources.arsc"} {
						data, err := os.ReadFile(filepath.Join(build, f))
						if err != nil {
							t.Fatal(err)
						}
						archivos[f] = data
					}
				}
				if err := os.WriteFile(apk, zipDeEntradas(t, archivos), 0600); err != nil {
					t.Fatal(err)
				}
				out, err := exec.Command(aapt2, "dump", "xmltree", apk, "--file", path).CombinedOutput()
				if err != nil {
					t.Fatalf("aapt2 %s: %v %s", nombre, err, out)
				}
				return regexp.MustCompile(`\(line=[0-9]+\)`).ReplaceAllString(string(out), "(line)")
			}
			antes, despues := dump("antes", bytes), dump("despues", vuelta)
			if antes != despues {
				t.Fatalf("aapt2 árbol original:\n%s\nregenerado:\n%s", antes, despues)
			}
			t.Logf("aapt2 dump xmltree idéntico: %s", path)
		})
	}
}
