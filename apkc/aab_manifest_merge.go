package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// fusionaManifiestosAAB une el manifest base con manifests de features ya seleccionadas. Conserva
// los atributos protobuf tipados, que se perderían si primero se redujeran a una representación XML
// textual. La distribución dinámica (`dist:module`, `uses-split`) se elimina porque el resultado es
// una APK monolítica. Conflictos de atributos y componentes con el mismo nombre se rechazan.
func fusionaManifiestosAAB(manifiestos [][]byte) ([]byte, error) {
	if len(manifiestos) == 0 {
		return nil, fmt.Errorf("no hay manifests AAB para fusionar")
	}
	baseDoc, err := camposProto(manifiestos[0])
	if err != nil {
		return nil, fmt.Errorf("manifest base: %w", err)
	}
	baseRoot, ok, err := campoProtoBytes(baseDoc, 1)
	if err != nil || !ok {
		if err == nil {
			err = fmt.Errorf("XmlDocument sin elemento raíz")
		}
		return nil, fmt.Errorf("manifest base: %w", err)
	}
	rootFields, err := camposProto(baseRoot)
	if err != nil {
		return nil, fmt.Errorf("manifest base: %w", err)
	}
	rootURI, rootName, err := nombreElementoProto(rootFields)
	if err != nil || rootURI != "" || rootName != "manifest" {
		return nil, fmt.Errorf("manifest base: raíz inválida %q{%s}", rootName, rootURI)
	}
	rootFields, err = combinaAtributosManifiesto(rootFields, nil, "manifest")
	if err != nil {
		return nil, err
	}

	allRootChildren := camposProtoNumero(rootFields, 5)
	rootChildren := make([]campoProto, 0, len(allRootChildren))
	appIndex := -1
	var appFields []campoProto
	appComponentPositions := map[string]int{}
	rootPositions := map[string]int{}
	for _, child := range allRootChildren {
		if child.wire != 2 {
			return nil, fmt.Errorf("manifest: XmlNode hijo no es un mensaje")
		}
		uri, name, attrs, err := describeXmlNodeAAB(child.bytes)
		if err != nil {
			return nil, fmt.Errorf("manifest: %w", err)
		}
		if name == "" {
			continue
		}
		if uri == namespaceDistribucionAAB || (uri == "" && name == "uses-split") {
			continue
		}
		if uri == "" && name == "application" {
			if appIndex >= 0 {
				return nil, fmt.Errorf("manifest base repite <application>")
			}
			nodeFields, _ := camposProto(child.bytes)
			appRaw, _, _ := campoProtoBytes(nodeFields, 1)
			appFields, err = camposProto(appRaw)
			if err != nil {
				return nil, fmt.Errorf("manifest base <application>: %w", err)
			}
			for childIndex := range appFields {
				child := &appFields[childIndex]
				if child.numero != 5 || child.wire != 2 {
					continue
				}
				childURI, childName, _, err := describeXmlNodeAAB(child.bytes)
				if err != nil {
					return nil, err
				}
				if childName == "" || childURI == namespaceDistribucionAAB {
					continue
				}
				child.bytes, err = filtraAtributoSplitNodoAAB(child.bytes)
				if err != nil {
					return nil, err
				}
			}
			appIndex = len(rootChildren)
			rootChildren = append(rootChildren, child)
			appComponentPositions, err = indexaComponentesAAB(appFields)
			if err != nil {
				return nil, err
			}
			continue
		}
		key := identidadElementoAAB(name, attrs)
		if key != "" {
			if index, exists := rootPositions[key]; exists {
				merged, err := fusionaNodoComponenteAAB(rootChildren[index].bytes, child.bytes)
				if err != nil {
					return nil, fmt.Errorf("manifest base: %w", err)
				}
				rootChildren[index] = campoProto{numero: 5, wire: 2, bytes: merged}
				continue
			}
			rootPositions[key] = len(rootChildren)
		}
		rootChildren = append(rootChildren, child)
	}
	if appIndex < 0 {
		return nil, fmt.Errorf("manifest base no contiene <application>")
	}

	var namespaceFields []campoProto
	for _, field := range camposProtoNumero(rootFields, 1) {
		if field.wire != 2 {
			return nil, fmt.Errorf("manifest: declaración namespace no es un mensaje")
		}
		namespaceFields = append(namespaceFields, field)
	}
	namespaceByPrefix := map[string]string{}
	for _, field := range namespaceFields {
		prefix, uri, err := namespaceAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		if prior, exists := namespaceByPrefix[prefix]; exists && prior != uri {
			return nil, fmt.Errorf("el prefijo XML %q se declara para dos URI", prefix)
		}
		namespaceByPrefix[prefix] = uri
	}

	for moduleIndex, manifest := range manifiestos[1:] {
		doc, err := camposProto(manifest)
		if err != nil {
			return nil, fmt.Errorf("manifest del módulo %d: %w", moduleIndex+1, err)
		}
		moduleRoot, ok, err := campoProtoBytes(doc, 1)
		if err != nil || !ok {
			if err == nil {
				err = fmt.Errorf("XmlDocument sin elemento raíz")
			}
			return nil, fmt.Errorf("manifest del módulo %d: %w", moduleIndex+1, err)
		}
		moduleRootFields, err := camposProto(moduleRoot)
		if err != nil {
			return nil, err
		}
		uri, name, err := nombreElementoProto(moduleRootFields)
		if err != nil || uri != "" || name != "manifest" {
			return nil, fmt.Errorf("manifest del módulo %d: raíz inválida %q{%s}", moduleIndex+1, name, uri)
		}
		moduleRootFields, err = filtraAtributosSplitAAB(moduleRootFields)
		if err != nil {
			return nil, fmt.Errorf("manifest del módulo %d: %w", moduleIndex+1, err)
		}
		rootFields, err = combinaAtributosManifiesto(rootFields, moduleRootFields, "manifest del módulo")
		if err != nil {
			return nil, err
		}
		for _, field := range camposProtoNumero(moduleRootFields, 1) {
			if field.wire != 2 {
				return nil, fmt.Errorf("manifest del módulo %d: declaración namespace no es un mensaje", moduleIndex+1)
			}
			prefix, nsURI, err := namespaceAAB(field.bytes)
			if err != nil {
				return nil, err
			}
			if prior, exists := namespaceByPrefix[prefix]; exists {
				if prior != nsURI {
					return nil, fmt.Errorf("el prefijo XML %q se declara para dos URI", prefix)
				}
				continue
			}
			namespaceByPrefix[prefix] = nsURI
			namespaceFields = append(namespaceFields, field)
		}
		for _, child := range camposProtoNumero(moduleRootFields, 5) {
			if child.wire != 2 {
				return nil, fmt.Errorf("manifest del módulo %d: XmlNode hijo no es un mensaje", moduleIndex+1)
			}
			childURI, childName, childAttrs, err := describeXmlNodeAAB(child.bytes)
			if err != nil {
				return nil, err
			}
			if childName == "" {
				continue
			}
			if childURI == namespaceDistribucionAAB || (childURI == "" && childName == "uses-split") {
				continue
			}
			if childURI == "" && childName == "uses-sdk" {
				continue // El SDK efectivo del paquete proviene del manifest base.
			}
			if childURI == "" && childName == "application" {
				node, _ := camposProto(child.bytes)
				moduleAppRaw, _, _ := campoProtoBytes(node, 1)
				moduleApp, err := camposProto(moduleAppRaw)
				if err != nil {
					return nil, fmt.Errorf("manifest del módulo <application>: %w", err)
				}
				appFields, err = combinaAtributosManifiesto(appFields, moduleApp, "<application> del módulo")
				if err != nil {
					return nil, err
				}
				for _, component := range camposProtoNumero(moduleApp, 5) {
					if component.wire != 2 {
						return nil, fmt.Errorf("<application> del módulo contiene un XmlNode inválido")
					}
					cURI, cName, cAttrs, err := describeXmlNodeAAB(component.bytes)
					if err != nil {
						return nil, err
					}
					if cName == "" {
						continue
					}
					if cURI == namespaceDistribucionAAB {
						continue
					}
					componentRaw, err := filtraAtributoSplitNodoAAB(component.bytes)
					if err != nil {
						return nil, err
					}
					key := identidadElementoAAB(cName, cAttrs)
					if index, exists := appComponentPositions[key]; key != "" && exists {
						mergedComponent, err := fusionaNodoComponenteAAB(appFields[index].bytes, componentRaw)
						if err != nil {
							return nil, fmt.Errorf("<application> del módulo: %w", err)
						}
						appFields[index] = campoProto{numero: 5, wire: 2, bytes: mergedComponent}
						continue
					}
					if key != "" {
						appComponentPositions[key] = len(appFields)
					}
					appFields = append(appFields, campoProto{numero: 5, wire: 2, bytes: componentRaw})
				}
				continue
			}
			key := identidadElementoAAB(childName, childAttrs)
			if key != "" {
				if index, exists := rootPositions[key]; exists {
					merged, err := fusionaNodoComponenteAAB(rootChildren[index].bytes, child.bytes)
					if err != nil {
						return nil, fmt.Errorf("manifest del módulo: %w", err)
					}
					rootChildren[index] = campoProto{numero: 5, wire: 2, bytes: merged}
					continue
				}
				rootPositions[key] = len(rootChildren)
			}
			rootChildren = append(rootChildren, child)
		}
	}

	mergedApp := serializaCamposProto(filtraCamposProto(appFields, 5))
	for _, child := range appFields {
		if child.numero == 5 {
			mergedApp = append(mergedApp, serializaCampoProto(child)...)
		}
	}
	mergedRootFields := make([]campoProto, 0, len(rootFields)+len(namespaceFields))
	for _, field := range rootFields {
		if field.numero != 1 && field.numero != 5 {
			mergedRootFields = append(mergedRootFields, field)
		}
	}
	for _, field := range namespaceFields {
		mergedRootFields = append(mergedRootFields, field)
	}
	for i := range rootChildren {
		if i == appIndex {
			mergedNode := pbBytes(1, mergedApp)
			rootChildren[i] = campoProto{numero: 5, wire: 2, bytes: mergedNode}
		}
	}
	for _, child := range rootChildren {
		mergedRootFields = append(mergedRootFields, child)
	}
	rootBytes := serializaCamposProto(mergedRootFields)
	mergedDoc := make([]byte, 0, len(rootBytes)+len(baseDoc))
	for _, field := range baseDoc {
		if field.numero == 1 {
			continue
		}
		mergedDoc = append(mergedDoc, serializaCampoProto(field)...)
	}
	mergedDoc = append(mergedDoc, pbBytes(1, rootBytes)...)
	if _, err := arbolManifestProtoAAB(mergedDoc); err != nil {
		return nil, fmt.Errorf("manifest fusionado inválido: %w", err)
	}
	return mergedDoc, nil
}

func nombreElementoProto(fields []campoProto) (string, string, error) {
	uri, _, err := campoProtoTexto(fields, 2)
	if err != nil {
		return "", "", err
	}
	name, _, err := campoProtoTexto(fields, 3)
	return uri, name, err
}

func describeXmlNodeAAB(node []byte) (string, string, []campoProto, error) {
	fields, err := camposProto(node)
	if err != nil {
		return "", "", nil, err
	}
	element, ok, err := campoProtoBytes(fields, 1)
	if err != nil || !ok {
		if err == nil {
			text, found, textErr := campoProtoTexto(fields, 2)
			if textErr == nil && found && strings.TrimSpace(text) == "" {
				return "", "", nil, nil
			}
			if textErr != nil {
				err = textErr
			} else if found {
				err = fmt.Errorf("el manifest contiene texto inesperado %q", text)
			} else {
				err = fmt.Errorf("el manifest contiene un nodo de texto inesperado")
			}
		}
		return "", "", nil, err
	}
	elementFields, err := camposProto(element)
	if err != nil {
		return "", "", nil, err
	}
	uri, name, err := nombreElementoProto(elementFields)
	if err != nil || name == "" {
		return "", "", nil, fmt.Errorf("XmlElement sin nombre")
	}
	return uri, name, camposProtoNumero(elementFields, 4), nil
}

func namespaceAAB(raw []byte) (string, string, error) {
	fields, err := camposProto(raw)
	if err != nil {
		return "", "", err
	}
	prefix, _, err := campoProtoTexto(fields, 1)
	if err != nil {
		return "", "", err
	}
	uri, _, err := campoProtoTexto(fields, 2)
	return prefix, uri, err
}

func attrXMLAAB(raw []byte) (string, string, string, error) {
	fields, err := camposProto(raw)
	if err != nil {
		return "", "", "", err
	}
	uri, _, err := campoProtoTexto(fields, 1)
	if err != nil {
		return "", "", "", err
	}
	name, _, err := campoProtoTexto(fields, 2)
	if err != nil {
		return "", "", "", err
	}
	value, _, err := campoProtoTexto(fields, 3)
	return uri, name, value, err
}

func filtraAtributosSplitAAB(fields []campoProto) ([]campoProto, error) {
	var filtered []campoProto
	for _, field := range fields {
		if field.numero != 4 {
			filtered = append(filtered, field)
			continue
		}
		if field.wire != 2 {
			return nil, fmt.Errorf("manifest de feature contiene un atributo inválido")
		}
		uri, name, _, err := attrXMLAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		if (uri == "" && (name == "split" || name == "configForSplit")) ||
			(uri == namespaceAndroidAAB && (name == "isFeatureSplit" || name == "isSplitRequired")) {
			continue
		}
		filtered = append(filtered, field)
	}
	return filtered, nil
}

func filtraAtributoSplitNodoAAB(raw []byte) ([]byte, error) {
	nodeFields, err := camposProto(raw)
	if err != nil {
		return nil, err
	}
	elementRaw, ok, err := campoProtoBytes(nodeFields, 1)
	if err != nil || !ok {
		return nil, fmt.Errorf("nodo de feature sin XmlElement")
	}
	elementFields, err := camposProto(elementRaw)
	if err != nil {
		return nil, err
	}
	filtered := make([]campoProto, 0, len(elementFields))
	for _, field := range elementFields {
		if field.numero != 4 {
			filtered = append(filtered, field)
			continue
		}
		uri, name, _, err := attrXMLAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		if uri == namespaceAndroidAAB && name == "splitName" {
			continue
		}
		filtered = append(filtered, field)
	}
	result := make([]campoProto, 0, len(nodeFields))
	for _, field := range nodeFields {
		if field.numero != 1 {
			result = append(result, field)
		}
	}
	result = append(result, campoProto{numero: 1, wire: 2, bytes: serializaCamposProto(filtered)})
	return serializaCamposProto(result), nil
}

func attrFirmaAAB(raw []byte) (string, error) {
	fields, err := camposProto(raw)
	if err != nil {
		return "", err
	}
	var signature []byte
	for _, field := range fields {
		if field.numero == 7 { // source position differs between modules and does not change meaning.
			continue
		}
		signature = append(signature, serializaCampoProto(field)...)
	}
	return string(signature), nil
}

func combinaAtributosManifiesto(base, extra []campoProto, scope string) ([]campoProto, error) {
	attrs := map[string]string{}
	for _, field := range camposProtoNumero(base, 4) {
		if field.wire != 2 {
			return nil, fmt.Errorf("%s contiene un atributo inválido", scope)
		}
		uri, name, _, err := attrXMLAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		value, err := attrFirmaAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		attrs[uri+"\x00"+name] = value
	}
	for _, field := range camposProtoNumero(extra, 4) {
		if field.wire != 2 {
			return nil, fmt.Errorf("%s contiene un atributo inválido", scope)
		}
		uri, name, _, err := attrXMLAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		key := uri + "\x00" + name
		value, err := attrFirmaAAB(field.bytes)
		if err != nil {
			return nil, err
		}
		if prior, exists := attrs[key]; exists {
			if prior != value {
				if (scope == "<application> del módulo" || scope == "componente de feature") && uri == namespaceAndroidAAB {
					// AAPT's manifest merger gives the base manifest higher priority. Keep its
					// application attribute when a feature repeats it with a different value.
					continue
				}
				return nil, fmt.Errorf("%s repite atributo %s con valores distintos", scope, name)
			}
			continue
		}
		attrs[key] = value
		base = append(base, field)
	}
	return base, nil
}

func identidadElementoAAB(name string, attrs []campoProto) string {
	for _, field := range attrs {
		if field.wire != 2 {
			continue
		}
		uri, attrName, value, err := attrXMLAAB(field.bytes)
		if err == nil && uri == namespaceAndroidAAB && attrName == "name" && value != "" {
			return name + "\x00" + value
		}
	}
	return ""
}

func indexaComponentesAAB(fields []campoProto) (map[string]int, error) {
	positions := map[string]int{}
	for index, child := range fields {
		if child.numero != 5 || child.wire != 2 {
			continue
		}
		_, name, attrs, err := describeXmlNodeAAB(child.bytes)
		if err != nil {
			return nil, err
		}
		key := identidadElementoAAB(name, attrs)
		if key == "" {
			continue
		}
		if _, exists := positions[key]; exists {
			return nil, fmt.Errorf("<application> base repite componente %q", strings.ReplaceAll(key, "\x00", " "))
		}
		positions[key] = index
	}
	return positions, nil
}

func fusionaNodoComponenteAAB(baseNode, extraNode []byte) ([]byte, error) {
	baseNodeFields, err := camposProto(baseNode)
	if err != nil {
		return nil, err
	}
	extraNodeFields, err := camposProto(extraNode)
	if err != nil {
		return nil, err
	}
	baseRaw, ok, err := campoProtoBytes(baseNodeFields, 1)
	if err != nil || !ok {
		return nil, fmt.Errorf("componente base sin XmlElement")
	}
	extraRaw, ok, err := campoProtoBytes(extraNodeFields, 1)
	if err != nil || !ok {
		return nil, fmt.Errorf("componente de feature sin XmlElement")
	}
	baseElement, err := camposProto(baseRaw)
	if err != nil {
		return nil, err
	}
	extraElement, err := camposProto(extraRaw)
	if err != nil {
		return nil, err
	}
	baseURI, baseName, err := nombreElementoProto(baseElement)
	if err != nil {
		return nil, err
	}
	extraURI, extraName, err := nombreElementoProto(extraElement)
	if err != nil {
		return nil, err
	}
	if baseURI != extraURI || baseName != extraName {
		return nil, fmt.Errorf("el componente de feature no coincide con el componente base")
	}
	attrs, err := combinaAtributosManifiesto(baseElement, extraElement, "componente de feature")
	if err != nil {
		return nil, err
	}
	var namespaces, children []campoProto
	for _, fields := range [][]campoProto{baseElement, extraElement} {
		for _, field := range fields {
			if field.numero != 1 && field.numero != 5 {
				continue
			}
			if field.numero == 1 {
				duplicate := false
				for _, prior := range namespaces {
					if bytes.Equal(serializaCampoProto(prior), serializaCampoProto(field)) {
						duplicate = true
						break
					}
				}
				if !duplicate {
					namespaces = append(namespaces, field)
				}
				continue
			}
			duplicate := false
			for _, prior := range children {
				priorSignature, priorErr := firmaNodoXMLAAB(prior.bytes)
				fieldSignature, fieldErr := firmaNodoXMLAAB(field.bytes)
				if priorErr == nil && fieldErr == nil && bytes.Equal(priorSignature, fieldSignature) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				children = append(children, field)
			}
		}
	}
	mergedElement := make([]campoProto, 0, len(attrs)+len(namespaces)+len(children))
	for _, field := range attrs {
		if field.numero != 1 && field.numero != 4 && field.numero != 5 {
			mergedElement = append(mergedElement, field)
		}
	}
	mergedElement = append(mergedElement, namespaces...)
	for _, field := range attrs {
		if field.numero == 4 {
			mergedElement = append(mergedElement, field)
		}
	}
	mergedElement = append(mergedElement, children...)
	mergedNode := make([]campoProto, 0, len(baseNodeFields)+1)
	for _, field := range baseNodeFields {
		if field.numero != 1 {
			mergedNode = append(mergedNode, field)
		}
	}
	mergedNode = append(mergedNode, campoProto{numero: 1, wire: 2, bytes: serializaCamposProto(mergedElement)})
	return serializaCamposProto(mergedNode), nil
}

func firmaNodoXMLAAB(raw []byte) ([]byte, error) {
	node, err := camposProto(raw)
	if err != nil {
		return nil, err
	}
	elementRaw, ok, err := campoProtoBytes(node, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		if text, hasText, textErr := campoProtoTexto(node, 2); textErr == nil && hasText {
			return pbCadena(2, text), nil
		}
		return nil, fmt.Errorf("XmlNode sin element ni text")
	}
	element, err := camposProto(elementRaw)
	if err != nil {
		return nil, err
	}
	var attributes, children [][]byte
	var others []campoProto
	for _, field := range element {
		switch field.numero {
		case 1: // Declaraciones XML de namespace: la URI efectiva ya está en nombres/atributos.
			continue
		case 4:
			if field.wire != 2 {
				return nil, fmt.Errorf("XmlAttribute inválido")
			}
			attribute, err := camposProto(field.bytes)
			if err != nil {
				return nil, err
			}
			var normalized []byte
			for _, part := range attribute {
				if part.numero != 7 { // SourcePosition
					normalized = append(normalized, serializaCampoProto(part)...)
				}
			}
			attributes = append(attributes, normalized)
		case 5:
			if field.wire != 2 {
				return nil, fmt.Errorf("XmlNode hijo inválido")
			}
			normalized, err := firmaNodoXMLAAB(field.bytes)
			if err != nil {
				return nil, err
			}
			children = append(children, normalized)
		case 6: // SourcePosition
			continue
		default:
			others = append(others, field)
		}
	}
	sort.Slice(attributes, func(i, j int) bool { return bytes.Compare(attributes[i], attributes[j]) < 0 })
	var normalizedElement []byte
	for _, field := range element {
		if field.numero == 2 || field.numero == 3 {
			normalizedElement = append(normalizedElement, serializaCampoProto(field)...)
		}
	}
	for _, attribute := range attributes {
		normalizedElement = append(normalizedElement, pbBytes(4, attribute)...)
	}
	for _, child := range children {
		normalizedElement = append(normalizedElement, pbBytes(5, child)...)
	}
	normalizedElement = append(normalizedElement, serializaCamposProto(others)...)
	return pbBytes(1, normalizedElement), nil
}

func filtraCamposProto(fields []campoProto, numero int) []campoProto {
	out := make([]campoProto, 0, len(fields))
	for _, field := range fields {
		if field.numero != numero {
			out = append(out, field)
		}
	}
	return out
}

func serializaCamposProto(fields []campoProto) []byte {
	var out []byte
	for _, field := range fields {
		out = append(out, serializaCampoProto(field)...)
	}
	return out
}

func serializaCampoProto(field campoProto) []byte {
	out := pbClave(field.numero, byte(field.wire))
	switch field.wire {
	case 0:
		return append(out, pbVarint(field.varint)...)
	case 1, 5:
		return append(out, field.bytes...)
	case 2:
		out = pbVarintAppend(out, uint64(len(field.bytes)))
		return append(out, field.bytes...)
	default:
		return nil
	}
}
