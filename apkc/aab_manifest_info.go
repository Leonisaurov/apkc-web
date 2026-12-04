package main

import (
	"fmt"
	"sort"
	"strings"
)

const (
	namespaceDistribucionAAB  = "http://schemas.android.com/apk/distribution"
	namespaceAndroidAAB       = "http://schemas.android.com/apk/res/android"
	maxNodosManifestAAB       = 100000
	maxProfundidadManifestAAB = 256
)

type atributoManifestAAB struct {
	namespace string
	nombre    string
	valor     string
}

type elementoManifestAAB struct {
	namespace string
	nombre    string
	attrs     []atributoManifestAAB
	hijos     []*elementoManifestAAB
}

type resumenModuloAAB struct {
	tipo         string
	entrega      string
	condiciones  []string
	fusion       string
	dependencias []string
}

func resumenManifiestoModuloAAB(datos []byte, assetPack bool) (resumenModuloAAB, error) {
	raiz, err := arbolManifestProtoAAB(datos)
	if err != nil {
		return resumenModuloAAB{}, err
	}
	if raiz.nombre != "manifest" {
		return resumenModuloAAB{}, fmt.Errorf("la raíz es %q y se esperaba manifest", raiz.nombre)
	}
	resumen := resumenModuloAAB{tipo: "feature", entrega: "sin clasificar", fusion: "sin declarar"}
	if assetPack {
		resumen.tipo = "asset pack"
	}
	var modulo *elementoManifestAAB
	for _, h := range raiz.hijos {
		if h.namespace == namespaceDistribucionAAB && h.nombre == "module" {
			if modulo != nil {
				return resumenModuloAAB{}, fmt.Errorf("el manifest repite dist:module")
			}
			modulo = h
		}
		if h.namespace == "" && h.nombre == "uses-split" {
			for _, a := range h.attrs {
				if a.namespace == namespaceAndroidAAB && a.nombre == "name" && a.valor != "" {
					resumen.dependencias = append(resumen.dependencias, a.valor)
				}
			}
		}
	}
	if modulo == nil {
		return resumenModuloAAB{}, fmt.Errorf("falta dist:module")
	}
	if legacy, ok := modulo.atributo(namespaceDistribucionAAB, "onDemand"); ok {
		if legacy == "true" {
			resumen.entrega = "on-demand (atributo legado)"
		} else if legacy == "false" {
			resumen.entrega = "install-time (atributo legado)"
		} else {
			return resumenModuloAAB{}, fmt.Errorf("dist:onDemand tiene el valor %q", legacy)
		}
	}
	deliverySeen := false
	fusingSeen := false
	for _, h := range modulo.hijos {
		if h.namespace != namespaceDistribucionAAB {
			continue
		}
		switch h.nombre {
		case "delivery":
			if deliverySeen {
				return resumenModuloAAB{}, fmt.Errorf("dist:module repite dist:delivery")
			}
			deliverySeen = true
			if _, legacy := modulo.atributo(namespaceDistribucionAAB, "onDemand"); legacy {
				return resumenModuloAAB{}, fmt.Errorf("dist:module combina dist:delivery con dist:onDemand legado")
			}
			entrega, condiciones, err := tipoEntregaModuloAAB(h)
			if err != nil {
				return resumenModuloAAB{}, err
			}
			resumen.entrega, resumen.condiciones = entrega, condiciones
		case "fusing":
			if fusingSeen {
				return resumenModuloAAB{}, fmt.Errorf("dist:module repite dist:fusing")
			}
			fusingSeen = true
			if include, ok := h.atributo(namespaceDistribucionAAB, "include"); ok {
				switch include {
				case "true":
					resumen.fusion = "incluido"
				case "false":
					resumen.fusion = "excluido"
				default:
					return resumenModuloAAB{}, fmt.Errorf("dist:fusing dist:include tiene el valor %q", include)
				}
			}
		}
	}
	resumen.dependencias = deduplicaOrdenaAAB(resumen.dependencias)
	return resumen, nil
}

func tipoEntregaModuloAAB(delivery *elementoManifestAAB) (string, []string, error) {
	var clase string
	var condiciones []string
	for _, modalidad := range delivery.hijos {
		if modalidad.namespace != namespaceDistribucionAAB {
			continue
		}
		switch modalidad.nombre {
		case "install-time":
			if clase != "" {
				return "", nil, fmt.Errorf("dist:delivery declara más de una modalidad")
			}
			clase = "install-time"
			for _, hijo := range modalidad.hijos {
				if hijo.namespace == namespaceDistribucionAAB && hijo.nombre == "conditions" {
					for _, condicion := range hijo.hijos {
						if condicion.namespace == namespaceDistribucionAAB {
							condiciones = append(condiciones, descripcionCondicionAAB(condicion))
						}
					}
				}
			}
		case "on-demand", "fast-follow":
			if clase != "" {
				return "", nil, fmt.Errorf("dist:delivery declara más de una modalidad")
			}
			clase = modalidad.nombre
		}
	}
	if clase == "" {
		return "", nil, fmt.Errorf("dist:delivery no contiene install-time, on-demand ni fast-follow")
	}
	if clase == "install-time" && len(condiciones) != 0 {
		clase = "install-time condicional"
	}
	return clase, deduplicaOrdenaAAB(condiciones), nil
}

func descripcionCondicionAAB(condicion *elementoManifestAAB) string {
	valores := []string{}
	for _, attr := range condicion.attrs {
		if attr.namespace == namespaceDistribucionAAB && attr.valor != "" {
			valores = append(valores, attr.valor)
		}
	}
	valores = deduplicaOrdenaAAB(valores)
	if len(valores) == 0 {
		return condicion.nombre
	}
	return condicion.nombre + "=" + strings.Join(valores, ",")
}

func (e *elementoManifestAAB) atributo(namespace, nombre string) (string, bool) {
	for _, a := range e.attrs {
		if a.namespace == namespace && a.nombre == nombre {
			return a.valor, true
		}
	}
	return "", false
}

func arbolManifestProtoAAB(datos []byte) (*elementoManifestAAB, error) {
	doc, err := camposProto(datos)
	if err != nil {
		return nil, err
	}
	rootElement, ok, err := campoProtoBytes(doc, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("XmlDocument sin nodo raíz")
	}
	nodos := 0
	return elementoManifestProtoAAB(rootElement, 0, &nodos)
}

func elementoManifestProtoAAB(node []byte, depth int, nodos *int) (*elementoManifestAAB, error) {
	if depth > maxProfundidadManifestAAB {
		return nil, fmt.Errorf("el manifest supera %d niveles", maxProfundidadManifestAAB)
	}
	*nodos = *nodos + 1
	if *nodos > maxNodosManifestAAB {
		return nil, fmt.Errorf("el manifest supera %d nodos", maxNodosManifestAAB)
	}
	fields, err := camposProto(node)
	if err != nil {
		return nil, err
	}
	name, _, err := campoProtoTexto(fields, 3)
	if err != nil {
		return nil, fmt.Errorf("nombre de XmlElement: %w", err)
	}
	if name == "" {
		return nil, fmt.Errorf("XmlElement sin nombre")
	}
	uri, _, err := campoProtoTexto(fields, 2)
	if err != nil {
		return nil, fmt.Errorf("namespace de %s: %w", name, err)
	}
	result := &elementoManifestAAB{namespace: uri, nombre: name}
	for _, attrField := range camposProtoNumero(fields, 4) {
		if attrField.wire != 2 {
			return nil, fmt.Errorf("atributo de %s no es mensaje", name)
		}
		attrs, err := camposProto(attrField.bytes)
		if err != nil {
			return nil, err
		}
		attrName, _, err := campoProtoTexto(attrs, 2)
		if err != nil {
			return nil, fmt.Errorf("nombre de atributo de %s: %w", name, err)
		}
		if attrName == "" {
			return nil, fmt.Errorf("atributo de %s sin nombre", name)
		}
		attrURI, _, err := campoProtoTexto(attrs, 1)
		if err != nil {
			return nil, err
		}
		value, _, err := campoProtoTexto(attrs, 3)
		if err != nil {
			return nil, err
		}
		result.attrs = append(result.attrs, atributoManifestAAB{namespace: attrURI, nombre: attrName, valor: value})
	}
	for _, childField := range camposProtoNumero(fields, 5) {
		if childField.wire != 2 {
			return nil, fmt.Errorf("XmlNode hijo de %s no es mensaje", name)
		}
		childFields, err := camposProto(childField.bytes)
		if err != nil {
			return nil, err
		}
		childElement, present, err := campoProtoBytes(childFields, 1)
		if err != nil {
			return nil, err
		}
		if !present {
			continue // Texto en XML: no afecta a la metadata de módulos.
		}
		child, err := elementoManifestProtoAAB(childElement, depth+1, nodos)
		if err != nil {
			return nil, err
		}
		result.hijos = append(result.hijos, child)
	}
	return result, nil
}

func deduplicaOrdenaAAB(valores []string) []string {
	set := make(map[string]bool, len(valores))
	for _, value := range valores {
		if value != "" {
			set[value] = true
		}
	}
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func (r resumenModuloAAB) String() string {
	parts := []string{r.tipo, r.entrega}
	if len(r.condiciones) != 0 {
		parts = append(parts, "condiciones: "+strings.Join(r.condiciones, ","))
	}
	if r.fusion != "" && r.fusion != "sin declarar" {
		parts = append(parts, "fusing "+r.fusion)
	}
	if len(r.dependencias) != 0 {
		parts = append(parts, "depende de "+strings.Join(r.dependencias, ","))
	}
	return strings.Join(parts, "; ")
}
