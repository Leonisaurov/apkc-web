package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxEntradaAAB     = 512 << 20
	maxBundleAAB      = 1 << 30
	maxZipEntradasAAB = 100000
	maxManifiestoAAB  = 8 << 20
	maxManifiestosAAB = 64 << 20
)

type archivoAAB struct {
	nombre string
	datos  []byte
}

func validaEntradaZipAAB(f *zip.File, vistos map[string]bool, total *uint64) (string, error) {
	name := strings.ReplaceAll(f.Name, "\\", "/")
	clean := path.Clean(name)
	if clean != name || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || clean == "." {
		return "", fmt.Errorf("el AAB contiene una ruta insegura %q", f.Name)
	}
	if f.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("el AAB contiene un enlace simbólico no admitido: %s", name)
	}
	if vistos[name] {
		return "", fmt.Errorf("el AAB repite la entrada %q", name)
	}
	vistos[name] = true
	if f.UncompressedSize64 > maxEntradaAAB {
		return "", fmt.Errorf("%s declara %d bytes sin comprimir; supera el límite seguro de %d", name, f.UncompressedSize64, maxEntradaAAB)
	}
	*total += f.UncompressedSize64
	if *total > maxBundleAAB {
		return "", fmt.Errorf("el AAB declara más de %d bytes sin comprimir", maxBundleAAB)
	}
	return name, nil
}

// convertirAAB empaqueta el módulo base de un bundle sin procesos externos. La salida queda sin
// firmar para que Studio pueda pasarla al preview de Go; una futura instalación Android debe
// firmarla con la identidad elegida por el usuario. Por ahora se rechazan los módulos de feature
// antes de escribir nada, porque omitirlos produciría silenciosamente una app incompleta.
func convertirAAB(entrada, salida string) error {
	if entrada == "" || salida == "" {
		return fmt.Errorf("se requieren una ruta de AAB y una ruta APK de salida")
	}
	inAbs, err := filepath.Abs(entrada)
	if err != nil {
		return err
	}
	outAbs, err := filepath.Abs(salida)
	if err != nil {
		return err
	}
	if inAbs == outAbs {
		return fmt.Errorf("la salida APK no puede reemplazar al AAB de entrada")
	}
	zr, err := zip.OpenReader(entrada)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el AAB como ZIP: %w", err)
	}
	defer zr.Close()
	if len(zr.File) > maxZipEntradasAAB {
		return fmt.Errorf("el bundle tiene %d entradas; el límite seguro es %d", len(zr.File), maxZipEntradasAAB)
	}
	base := map[string][]byte{}
	modulos := map[string]bool{}
	manifiestosModulo := map[string][]byte{}
	paquetesAssets := map[string]bool{}
	vistos := map[string]bool{}
	hayBundleConfig := false
	var total uint64
	var totalManifiestos uint64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name, err := validaEntradaZipAAB(f, vistos, &total)
		if err != nil {
			return err
		}
		if name == "BundleConfig.pb" {
			hayBundleConfig = true
			continue
		}
		if strings.HasPrefix(name, "META-INF/") || strings.HasPrefix(name, "BUNDLE-METADATA/") {
			continue
		}
		modulo, rel, ok := strings.Cut(name, "/")
		if !ok {
			return fmt.Errorf("entrada de bundle fuera de un módulo: %s", name)
		}
		if modulo != "base" {
			modulos[modulo] = true
			if rel == "assets.pb" {
				paquetesAssets[modulo] = true
			}
			if rel == "manifest/AndroidManifest.xml" {
				if f.UncompressedSize64 > maxManifiestoAAB {
					return fmt.Errorf("%s supera el límite de 8 MiB para un manifest de módulo", name)
				}
				totalManifiestos += f.UncompressedSize64
				if totalManifiestos > maxManifiestosAAB {
					return fmt.Errorf("los manifests de módulos adicionales superan el límite de 64 MiB")
				}
				r, err := f.Open()
				if err != nil {
					return fmt.Errorf("no se pudo abrir %s: %w", name, err)
				}
				manifest, readErr := io.ReadAll(io.LimitReader(r, maxManifiestoAAB+1))
				closeErr := r.Close()
				if readErr != nil {
					return fmt.Errorf("no se pudo leer %s: %w", name, readErr)
				}
				if closeErr != nil {
					return fmt.Errorf("no se pudo cerrar %s: %w", name, closeErr)
				}
				if len(manifest) > maxManifiestoAAB || uint64(len(manifest)) != f.UncompressedSize64 {
					return fmt.Errorf("%s no coincide con el tamaño declarado por el ZIP", name)
				}
				manifiestosModulo[modulo] = manifest
			}
			continue
		}
		r, err := f.Open()
		if err != nil {
			return fmt.Errorf("no se pudo abrir %s: %w", name, err)
		}
		b, readErr := io.ReadAll(io.LimitReader(r, maxEntradaAAB+1))
		closeErr := r.Close()
		if readErr != nil {
			return fmt.Errorf("no se pudo leer %s: %w", name, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("no se pudo cerrar %s: %w", name, closeErr)
		}
		if len(b) > maxEntradaAAB || uint64(len(b)) != f.UncompressedSize64 {
			return fmt.Errorf("%s no coincide con el tamaño declarado por el ZIP", name)
		}
		base[rel] = b
	}
	if !hayBundleConfig {
		return fmt.Errorf("el ZIP no contiene BundleConfig.pb y no se reconoce como Android App Bundle")
	}
	if len(modulos) != 0 {
		ids := make([]string, 0, len(modulos))
		for name := range modulos {
			ids = append(ids, name)
		}
		sort.Strings(ids)
		resumenes := make([]string, 0, len(ids))
		for _, id := range ids {
			manifest, ok := manifiestosModulo[id]
			if !ok {
				resumenes = append(resumenes, id+": manifest no disponible")
				continue
			}
			resumen, err := resumenManifiestoModuloAAB(manifest, paquetesAssets[id])
			if err != nil {
				resumenes = append(resumenes, id+": entrega sin clasificar ("+err.Error()+")")
				continue
			}
			resumenes = append(resumenes, id+": "+resumen.String())
		}
		return fmt.Errorf("el AAB contiene módulos adicionales (%s); metadatos: %s; la conversión Go actual solo empaqueta base y no los omite", strings.Join(ids, ", "), strings.Join(resumenes, " | "))
	}
	manifestProto, ok := base["manifest/AndroidManifest.xml"]
	if !ok {
		return fmt.Errorf("el AAB no contiene base/manifest/AndroidManifest.xml")
	}
	resourcesProto, ok := base["resources.pb"]
	if !ok {
		return fmt.Errorf("el AAB no contiene base/resources.pb")
	}
	arsc, names, fileRefs, err := tablaARSCDesdeProto(resourcesProto)
	if err != nil {
		return fmt.Errorf("base/resources.pb: %w", err)
	}
	manifest, err := xmlProtoAXML(manifestProto, names, false)
	if err != nil {
		return fmt.Errorf("base/manifest/AndroidManifest.xml: %w", err)
	}
	entries := []archivoAAB{{nombre: "AndroidManifest.xml", datos: manifest}, {nombre: "resources.arsc", datos: arsc}}
	for rel, data := range base {
		switch {
		case rel == "manifest/AndroidManifest.xml", rel == "resources.pb":
			continue
		case strings.HasPrefix(rel, "dex/"):
			name := strings.TrimPrefix(rel, "dex/")
			if !strings.HasSuffix(name, ".dex") || name == "" || strings.Contains(name, "/") {
				return fmt.Errorf("entrada DEX no reconocida en el módulo base: %s", rel)
			}
			if !bytes.HasPrefix(data, []byte("dex\n")) || len(data) < 112 {
				return fmt.Errorf("%s no tiene una cabecera DEX válida", rel)
			}
			entries = append(entries, archivoAAB{nombre: name, datos: data})
		case strings.HasPrefix(rel, "res/"):
			name := strings.TrimPrefix(rel, "res/")
			refType, referenced := fileRefs[rel]
			if !referenced {
				return fmt.Errorf("res/%s no tiene una FileReference en resources.pb", name)
			}
			if refType == 2 { // FileReference.BINARY_XML is forbidden in an AAB.
				return fmt.Errorf("res/%s declara BINARY_XML; el AAB debe traer XML protobuf", name)
			}
			if refType == 3 { // FileReference.PROTO_XML
				data, err = xmlProtoAXML(data, names, true)
				if err != nil {
					return fmt.Errorf("res/%s: %w", name, err)
				}
			} else if strings.HasSuffix(strings.ToLower(name), ".xml") && refType != 0 {
				return fmt.Errorf("res/%s declara FileReference tipo %d no compatible", name, refType)
			}
			entries = append(entries, archivoAAB{nombre: "res/" + name, datos: data})
		case strings.HasPrefix(rel, "assets/"):
			entries = append(entries, archivoAAB{nombre: rel, datos: data})
		case strings.HasPrefix(rel, "lib/"):
			parts := strings.Split(rel, "/")
			if len(parts) != 3 || parts[1] == "" || !strings.HasSuffix(parts[2], ".so") {
				return fmt.Errorf("biblioteca nativa fuera de lib/<abi>/*.so: %s", rel)
			}
			entries = append(entries, archivoAAB{nombre: rel, datos: data})
		case strings.HasPrefix(rel, "root/"):
			name := strings.TrimPrefix(rel, "root/")
			if name == "" {
				return fmt.Errorf("entrada vacía bajo base/root/")
			}
			entries = append(entries, archivoAAB{nombre: name, datos: data})
		case strings.HasPrefix(rel, "manifest/") || rel == "module.pb" || rel == "resources.pb":
			// Metadatos de bundle que no son ficheros APK.
		default:
			return fmt.Errorf("entrada del módulo base no reconocida: %s", rel)
		}
	}
	for rel := range fileRefs {
		if _, ok := base[rel]; !ok {
			return fmt.Errorf("resources.pb referencia %s, pero el fichero no existe en el módulo base", rel)
		}
	}
	if !hayEntradaAAB(entries, "classes.dex") {
		return fmt.Errorf("el módulo base no contiene dex/classes.dex")
	}
	return escribeAPKDesdeAAB(salida, entries)
}

func hayEntradaAAB(entries []archivoAAB, nombre string) bool {
	for _, e := range entries {
		if e.nombre == nombre {
			return true
		}
	}
	return false
}

func escribeAPKDesdeAAB(salida string, entries []archivoAAB) error {
	seen := map[string]bool{}
	for _, e := range entries {
		if e.nombre == "" || path.Clean(e.nombre) != e.nombre || strings.HasPrefix(e.nombre, "../") || strings.HasPrefix(e.nombre, "/") {
			return fmt.Errorf("ruta APK no segura: %q", e.nombre)
		}
		if seen[e.nombre] {
			return fmt.Errorf("el AAB produciría dos entradas APK llamadas %q", e.nombre)
		}
		seen[e.nombre] = true
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].nombre < entries[j].nombre })
	if err := os.MkdirAll(filepath.Dir(salida), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(salida), ".aab-apk-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	zw := zip.NewWriter(tmp)
	for _, e := range entries {
		method := uint16(zip.Deflate)
		if strings.HasSuffix(e.nombre, ".so") || e.nombre == "resources.arsc" {
			method = zip.Store
		}
		h := &zip.FileHeader{Name: e.nombre, Method: method}
		h.SetMode(0o644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			zw.Close()
			tmp.Close()
			return fmt.Errorf("no se pudo crear %s: %w", e.nombre, err)
		}
		if _, err := w.Write(e.datos); err != nil {
			zw.Close()
			tmp.Close()
			return fmt.Errorf("no se pudo escribir %s: %w", e.nombre, err)
		}
	}
	if err := zw.Close(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, salida); err != nil {
		return err
	}
	return nil
}

func xmlProtoAXML(datos []byte, nombres map[uint32]string, utf8 bool) ([]byte, error) {
	rootFields, err := camposProto(datos)
	if err != nil {
		return nil, err
	}
	root, ok, err := campoProtoBytes(rootFields, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		if _, text, _ := campoProtoBytes(rootFields, 2); text {
			return nil, fmt.Errorf("el XML protobuf tiene un nodo de texto en la raíz")
		}
		return nil, fmt.Errorf("el XmlNode no contiene un elemento raíz")
	}
	declaraciones := []declaracionNS{}
	porURI := map[string]string{}
	porPrefijo := map[string]string{}
	registrar := func(prefijo, uri string, linea int) (string, error) {
		if uri == "" {
			return "", nil
		}
		if prefijo == "" {
			for i := 0; ; i++ {
				candidate := fmt.Sprintf("ns%d", i)
				if _, exists := porPrefijo[candidate]; !exists {
					prefijo = candidate
					break
				}
			}
		}
		if prior, exists := porPrefijo[prefijo]; exists && prior != uri {
			return "", fmt.Errorf("el prefijo XML %q se declaró para dos URI", prefijo)
		}
		if known, exists := porURI[uri]; exists {
			return known, nil
		}
		porURI[uri], porPrefijo[prefijo] = prefijo, uri
		declaraciones = append(declaraciones, declaracionNS{prefijo: prefijo, uri: uri, linea: linea})
		return prefijo, nil
	}
	var leerElemento func([]byte) (*elementoEscribir, error)
	leerElemento = func(b []byte) (*elementoEscribir, error) {
		cs, err := camposProto(b)
		if err != nil {
			return nil, err
		}
		e := &elementoEscribir{linea: lineaFuenteProto(cs)}
		e.nombre = campoTextoProto(cs, 3)
		if e.nombre == "" {
			return nil, fmt.Errorf("XmlElement sin nombre")
		}
		for _, nsf := range camposProtoNumero(cs, 1) {
			if nsf.wire != 2 {
				return nil, fmt.Errorf("declaración namespace no es un mensaje")
			}
			nsc, err := camposProto(nsf.bytes)
			if err != nil {
				return nil, err
			}
			prefix, err := registrar(campoTextoProto(nsc, 1), campoTextoProto(nsc, 2), lineaFuenteProto(campoAnidadoProto(nsc, 3)))
			if err != nil {
				return nil, err
			}
			if prefix == "" && campoTextoProto(nsc, 2) != "" {
				return nil, fmt.Errorf("no se pudo asignar prefijo a namespace %q", campoTextoProto(nsc, 2))
			}
		}
		e.ns = campoTextoProto(cs, 2)
		if e.ns != "" {
			prefix, err := registrar("", e.ns, e.linea)
			if err != nil {
				return nil, err
			}
			e.ns = prefix
		}
		for _, af := range camposProtoNumero(cs, 4) {
			if af.wire != 2 {
				return nil, fmt.Errorf("XmlAttribute no es un mensaje")
			}
			ac, err := camposProto(af.bytes)
			if err != nil {
				return nil, err
			}
			a := atributoEscribir{nombre: campoTextoProto(ac, 2), tipo: tipoCadena, texto: campoTextoProto(ac, 3)}
			uri := campoTextoProto(ac, 1)
			if uri != "" {
				prefix, ok := porURI[uri]
				if !ok {
					prefix, err = registrar("", uri, 0)
					if err != nil {
						return nil, err
					}
				}
				a.ns = prefix
			}
			a.id, _, err = campoProtoU32(ac, 5)
			if err != nil {
				return nil, err
			}
			if a.ns != "" && a.id == 0 {
				return nil, fmt.Errorf("el atributo %s:%s no incluye resource_id; no se puede emitir un mapa AXML correcto", a.ns, a.nombre)
			}
			if compiled, ok, err := campoProtoBytes(ac, 6); err != nil {
				return nil, err
			} else if ok {
				if err := decodificaItemXML(compiled, &a); err != nil {
					return nil, fmt.Errorf("atributo %s: %w", a.nombre, err)
				}
			}
			if a.nombre == "" {
				return nil, fmt.Errorf("XmlAttribute sin nombre")
			}
			e.attrs = append(e.attrs, a)
		}
		for _, child := range camposProtoNumero(cs, 5) {
			if child.wire != 2 {
				return nil, fmt.Errorf("XmlNode hijo no es un mensaje")
			}
			cc, err := camposProto(child.bytes)
			if err != nil {
				return nil, err
			}
			childElement, ok, err := campoProtoBytes(cc, 1)
			if err != nil {
				return nil, err
			}
			if !ok {
				text, hasText, err := campoProtoTexto(cc, 2)
				if err != nil {
					return nil, err
				}
				if hasText && strings.TrimSpace(text) == "" {
					// AXML no conserva nodos de indentación entre elementos.
					continue
				}
				return nil, fmt.Errorf("XmlNode de texto %q no se puede representar en AXML con el escritor actual", text)
			}
			h, err := leerElemento(childElement)
			if err != nil {
				return nil, err
			}
			e.hijos = append(e.hijos, h)
		}
		return e, nil
	}
	raiz, err := leerElemento(root)
	if err != nil {
		return nil, err
	}
	doc := documentoAXML{ns: declaraciones, raiz: raiz, utf8: utf8}
	return escribeAXML(doc)
}

func campoTextoProto(cs []campoProto, numero int) string {
	s, _, _ := campoProtoTexto(cs, numero)
	return s
}

func campoAnidadoProto(cs []campoProto, numero int) []campoProto {
	b, ok, _ := campoProtoBytes(cs, numero)
	if !ok {
		return nil
	}
	cs, _ = camposProto(b)
	return cs
}

func lineaFuenteProto(cs []campoProto) int {
	if len(cs) == 0 {
		return 0
	}
	n, _, _ := campoProtoU32(cs, 1)
	return int(n)
}

func decodificaItemXML(datos []byte, a *atributoEscribir) error {
	item, err := camposProto(datos)
	if err != nil {
		return err
	}
	if len(item) == 0 {
		return fmt.Errorf("Item vacío")
	}
	v := item[0]
	if v.wire != 2 {
		return fmt.Errorf("el valor Item no es un mensaje")
	}
	switch v.numero {
	case 1: // Reference
		ref, err := camposProto(v.bytes)
		if err != nil {
			return err
		}
		id, _, err := campoProtoU32(ref, 2)
		if err != nil {
			return err
		}
		tipo, _, err := campoProtoU32(ref, 1)
		if err != nil {
			return err
		}
		a.tipo, a.datos = tipoReferencia, id
		if tipo == 1 {
			a.tipo = 0x02
		}
	case 2, 3: // String, RawString
		str, err := camposProto(v.bytes)
		if err != nil {
			return err
		}
		a.tipo = tipoCadena
		a.texto = campoTextoProto(str, 1)
	case 4: // StyledString
		str, err := camposProto(v.bytes)
		if err != nil {
			return err
		}
		if len(camposProtoNumero(str, 2)) != 0 {
			return fmt.Errorf("StyledString con spans requiere conservar estilo y aún no está soportado")
		}
		a.tipo, a.texto = tipoCadena, campoTextoProto(str, 1)
	case 6: // Id
		a.tipo, a.datos = 0x00, 0
	case 7: // Primitive
		return decodificaPrimitiveXML(v.bytes, a)
	default:
		return fmt.Errorf("tipo Item %d no compatible con atributos AXML", v.numero)
	}
	return nil
}

func decodificaPrimitiveXML(datos []byte, a *atributoEscribir) error {
	cs, err := camposProto(datos)
	if err != nil {
		return err
	}
	if len(cs) == 0 {
		return fmt.Errorf("Primitive vacío")
	}
	c := cs[0]
	switch c.numero {
	case 1, 2:
		a.tipo, a.datos = 0x00, 0
	case 3:
		v, err := campoProtoFixed32(c)
		if err != nil {
			return err
		}
		a.tipo, a.datos = 0x04, v
	case 6:
		if c.wire != 0 {
			return fmt.Errorf("int_decimal no es varint")
		}
		a.tipo, a.datos = tipoEnteroDec, uint32(c.varint)
	case 7:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return fmt.Errorf("int_hexadecimal no es uint32")
		}
		a.tipo, a.datos = tipoEnteroHex, uint32(c.varint)
	case 8:
		if c.wire != 0 {
			return fmt.Errorf("boolean no es varint")
		}
		a.tipo, a.datos = tipoBooleano, uint32(c.varint)
	case 9, 10, 11, 12:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return fmt.Errorf("color no es uint32")
		}
		a.tipo, a.datos = byte(0x1c+c.numero-9), uint32(c.varint)
	case 13, 14:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return fmt.Errorf("dimension o fracción no es uint32")
		}
		a.tipo, a.datos = byte(0x05+c.numero-13), uint32(c.varint)
	case 4, 5:
		return fmt.Errorf("Primitive deprecated float dimension/fraction no tiene conversión AXML medida")
	default:
		return fmt.Errorf("Primitive field %d no compatible", c.numero)
	}
	return nil
}

type valorAAB struct {
	entrada     entradaEscribir
	archivo     string
	tipoArchivo uint32
}

func tablaARSCDesdeProto(datos []byte) ([]byte, map[uint32]string, map[string]uint32, error) {
	root, err := camposProto(datos)
	if err != nil {
		return nil, nil, nil, err
	}
	packages := camposProtoNumero(root, 2)
	if len(packages) != 1 {
		return nil, nil, nil, fmt.Errorf("se esperaba un solo Package en ResourceTable; llegaron %d (los recursos de múltiples paquetes requieren fusionar pools y bibliotecas)", len(packages))
	}
	if packages[0].wire != 2 {
		return nil, nil, nil, fmt.Errorf("ResourceTable.package no es un mensaje")
	}
	pc, err := camposProto(packages[0].bytes)
	if err != nil {
		return nil, nil, nil, err
	}
	idMsg, ok, err := campoProtoBytes(pc, 1)
	if err != nil || !ok {
		return nil, nil, nil, errors.Join(fmt.Errorf("Package sin package_id"), err)
	}
	idFields, err := camposProto(idMsg)
	if err != nil {
		return nil, nil, nil, err
	}
	packageID, ok, err := campoProtoU32(idFields, 1)
	if err != nil || !ok || packageID == 0 || packageID > 255 {
		return nil, nil, nil, errors.Join(fmt.Errorf("package_id ausente o fuera de byte"), err)
	}
	packageName := campoTextoProto(pc, 2)
	if packageName == "" {
		return nil, nil, nil, fmt.Errorf("Package sin package_name")
	}
	types := camposProtoNumero(pc, 3)
	if len(types) == 0 {
		return nil, nil, nil, fmt.Errorf("ResourceTable no declara ningún Type; no se puede crear resources.arsc")
	}
	typeIDs := map[uint32]string{}
	entriesByType := map[uint32]map[uint32]map[string]valorAAB{}
	global := []string{}
	globalIndex := map[string]uint32{}
	addGlobal := func(s string) uint32 {
		if n, ok := globalIndex[s]; ok {
			return n
		}
		n := uint32(len(global))
		globalIndex[s] = n
		global = append(global, s)
		return n
	}
	fileRefs := map[string]uint32{}
	maxType := uint32(0)
	for _, tf := range types {
		if tf.wire != 2 {
			return nil, nil, nil, fmt.Errorf("Type no es un mensaje")
		}
		tc, err := camposProto(tf.bytes)
		if err != nil {
			return nil, nil, nil, err
		}
		tidMsg, ok, err := campoProtoBytes(tc, 1)
		if err != nil || !ok {
			return nil, nil, nil, errors.Join(fmt.Errorf("Type sin type_id"), err)
		}
		tidFields, err := camposProto(tidMsg)
		if err != nil {
			return nil, nil, nil, err
		}
		tid, ok, err := campoProtoU32(tidFields, 1)
		if err != nil || !ok || tid == 0 || tid > 255 {
			return nil, nil, nil, errors.Join(fmt.Errorf("type_id ausente o fuera de byte"), err)
		}
		name := campoTextoProto(tc, 2)
		if name == "" {
			return nil, nil, nil, fmt.Errorf("Type %d sin name", tid)
		}
		if _, exists := typeIDs[tid]; exists {
			return nil, nil, nil, fmt.Errorf("Type id %d repetido", tid)
		}
		typeIDs[tid] = name
		if tid > maxType {
			maxType = tid
		}
		entriesByType[tid] = map[uint32]map[string]valorAAB{}
		for _, ef := range camposProtoNumero(tc, 3) {
			if ef.wire != 2 {
				return nil, nil, nil, fmt.Errorf("Entry no es un mensaje")
			}
			ec, err := camposProto(ef.bytes)
			if err != nil {
				return nil, nil, nil, err
			}
			eidMsg, ok, err := campoProtoBytes(ec, 1)
			if err != nil || !ok {
				return nil, nil, nil, errors.Join(fmt.Errorf("Entry sin entry_id"), err)
			}
			eidFields, err := camposProto(eidMsg)
			if err != nil {
				return nil, nil, nil, err
			}
			eid, ok, err := campoProtoU32(eidFields, 1)
			// En protobuf proto3 el valor por defecto 0 no aparece en el wire. La presencia
			// del EntryId ya distingue un id cero válido de un campo Entry.entry_id ausente.
			if err != nil || eid > 65535 {
				return nil, nil, nil, errors.Join(fmt.Errorf("entry_id ausente o fuera de 16 bits"), err)
			}
			_ = ok
			entryName := campoTextoProto(ec, 2)
			if entryName == "" {
				return nil, nil, nil, fmt.Errorf("recurso %d/%d sin nombre", tid, eid)
			}
			if entriesByType[tid][eid] == nil {
				entriesByType[tid][eid] = map[string]valorAAB{}
			}
			configs := camposProtoNumero(ec, 6)
			if len(configs) == 0 {
				configs = []campoProto{{numero: 6, wire: 2, bytes: nil}}
			}
			for _, cvf := range configs {
				if cvf.wire != 2 {
					return nil, nil, nil, fmt.Errorf("ConfigValue de %s/%s no es mensaje", name, entryName)
				}
				cvc, err := camposProto(cvf.bytes)
				if err != nil {
					return nil, nil, nil, err
				}
				configKey := ""
				if configData, ok, err := campoProtoBytes(cvc, 1); err != nil {
					return nil, nil, nil, err
				} else if ok {
					configKey, err = calificadorAAB(configData)
					if err != nil {
						return nil, nil, nil, fmt.Errorf("recurso %s/%s: %w", name, entryName, err)
					}
				}
				valueData, ok, err := campoProtoBytes(cvc, 2)
				if err != nil || !ok {
					return nil, nil, nil, errors.Join(fmt.Errorf("recurso %s/%s sin Value", name, entryName), err)
				}
				vc, err := camposProto(valueData)
				if err != nil {
					return nil, nil, nil, err
				}
				var item entradaEscribir
				compound, compoundOK, err := campoProtoBytes(vc, 5)
				if err != nil {
					return nil, nil, nil, err
				}
				if compoundOK {
					if len(compound) == 0 {
						return nil, nil, nil, fmt.Errorf("CompoundValue vacío en %s/%s", name, entryName)
					}
					item.compleja = true
					item.flags = 0x0001
				} else if itemData, ok, err := campoProtoBytes(vc, 4); err != nil {
					return nil, nil, nil, err
				} else if ok {
					var archivo string
					var archivoTipo uint32
					item, archivo, archivoTipo, err = itemARSCDesdeProto(itemData, addGlobal)
					if err != nil {
						return nil, nil, nil, fmt.Errorf("recurso %s/%s: %w", name, entryName, err)
					}
					if archivo != "" {
						if !strings.HasPrefix(archivo, "res/") || path.Clean(archivo) != archivo {
							return nil, nil, nil, fmt.Errorf("FileReference insegura %q", archivo)
						}
						if prev, exists := fileRefs[archivo]; exists && prev != archivoTipo {
							return nil, nil, nil, fmt.Errorf("FileReference %s declara dos tipos (%d y %d)", archivo, prev, archivoTipo)
						}
						fileRefs[archivo] = archivoTipo
					}
				} else {
					item.valor.tipo = 0
				}
				item.clave = -1
				// El pool de claves se crea abajo, en el orden estable de los entry_id.
				if item.compleja {
					item.flags |= 0x0001
				} else {
					item.flags = 0
				}
				item.valor.texto = entryName
				if previous, exists := entriesByType[tid][eid][configKey]; exists {
					return nil, nil, nil, fmt.Errorf("recurso %s/%s repite la configuración %q", name, entryName, configKey)
				} else {
					_ = previous
				}
				// Guardamos el item y el nombre por separado; texto conserva el valor resuelto y el
				// nombre se inyecta como índice de clave al terminar de ordenar las entradas.
				entriesByType[tid][eid][configKey] = valorAAB{entrada: item}
			}
		}
	}
	if maxType == 0 {
		return nil, nil, nil, fmt.Errorf("ResourceTable no declara ids de tipo")
	}
	// El ResourceTable enumera entradas por id; los índices de claves del ARSC son una tabla
	// distinta y se asignan aquí de forma estable sin alterar ningún resource id.
	table := tablaEscribir{idPaquete: packageID, nombrePaquete: packageName, global: global, globalUTF8: true,
		nombresTipo: make([]string, maxType), nombresUTF8: true, clavesUTF8: true}
	for id, name := range typeIDs {
		table.nombresTipo[id-1] = name
	}
	for tid := uint32(1); tid <= maxType; tid++ {
		if typeIDs[tid] == "" {
			table.nombresTipo[tid-1] = fmt.Sprintf("?%d", tid)
		}
	}
	for tid := uint32(1); tid <= maxType; tid++ {
		ids := make([]int, 0, len(entriesByType[tid]))
		maxEntry := -1
		for eid := range entriesByType[tid] {
			ids = append(ids, int(eid))
			if int(eid) > maxEntry {
				maxEntry = int(eid)
			}
		}
		if maxEntry < 0 {
			continue
		}
		sort.Ints(ids)
		keyIndices := map[int]int{}
		entryNames := map[int]string{}
		for _, eid := range ids {
			perConfig := entriesByType[tid][uint32(eid)]
			name := ""
			for _, v := range perConfig {
				// nombre temporal escrito por el decoder en valor.texto
				name = v.entrada.valor.texto
				break
			}
			if name == "" {
				return nil, nil, nil, fmt.Errorf("recurso %s/%d sin nombre", typeIDs[tid], eid)
			}
			entryNames[eid] = name
			keyIndices[eid] = len(table.claves)
			table.claves = append(table.claves, name)
		}
		configKeys := map[string]bool{}
		for _, eid := range ids {
			for key := range entriesByType[tid][uint32(eid)] {
				configKeys[key] = true
			}
		}
		configs := make([]string, 0, len(configKeys))
		for key := range configKeys {
			configs = append(configs, key)
		}
		sort.Strings(configs)
		ti := tipoEscribir{id: byte(tid), specFlags: make([]uint32, maxEntry+1)}
		for _, config := range configs {
			block := bloqueEscribir{config: config, entradas: make([]entradaEscribir, maxEntry+1)}
			for i := range block.entradas {
				block.entradas[i].falta = true
			}
			for _, eid := range ids {
				v, exists := entriesByType[tid][uint32(eid)][config]
				if !exists {
					continue
				}
				e := v.entrada
				e.clave = keyIndices[eid]
				if e.compleja {
					e.padre = 0
				}
				e.falta = false
				block.entradas[eid] = e
			}
			ti.bloques = append(ti.bloques, block)
		}
		table.tipos = append(table.tipos, ti)
	}
	arsc, err := escribeTablaRecursos(table)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("no se pudo escribir resources.arsc: %w", err)
	}
	// Releer el resultado verifica offsets, ids y pools antes de que llegue al preview.
	tr, err := leeTabla(arsc)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("resources.arsc reconstruido no se pudo validar: %w", err)
	}
	names := map[uint32]string{}
	for _, block := range tr.bloques {
		for eid, entry := range block.entradas {
			if entry.ausente || entry.clave < 0 || int(entry.clave) >= len(tr.claves) {
				continue
			}
			id := idDeRecurso(packageID, uint32(block.id), eid)
			names[id] = block.nombre + "/" + tr.claves[entry.clave]
		}
	}
	return arsc, names, fileRefs, nil
}

func itemARSCDesdeProto(datos []byte, addGlobal func(string) uint32) (entradaEscribir, string, uint32, error) {
	item := entradaEscribir{}
	cs, err := camposProto(datos)
	if err != nil {
		return item, "", 0, err
	}
	if len(cs) == 0 {
		return item, "", 0, fmt.Errorf("Item vacío")
	}
	c := cs[0]
	if c.wire != 2 {
		return item, "", 0, fmt.Errorf("Item no es un mensaje")
	}
	switch c.numero {
	case 1: // Reference
		ref, err := camposProto(c.bytes)
		if err != nil {
			return item, "", 0, err
		}
		id, _, err := campoProtoU32(ref, 2)
		if err != nil {
			return item, "", 0, err
		}
		typ, _, err := campoProtoU32(ref, 1)
		if err != nil {
			return item, "", 0, err
		}
		item.valor = valorEscribir{tipo: tipoReferencia, datos: id}
		if typ == 1 {
			item.valor.tipo = 0x02
		}
	case 2, 3: // String y RawString
		str, err := camposProto(c.bytes)
		if err != nil {
			return item, "", 0, err
		}
		value := campoTextoProto(str, 1)
		item.valor = valorEscribir{tipo: tipoCadena, datos: addGlobal(value), texto: value}
	case 4: // StyledString
		str, err := camposProto(c.bytes)
		if err != nil {
			return item, "", 0, err
		}
		if len(camposProtoNumero(str, 2)) != 0 {
			return item, "", 0, fmt.Errorf("StyledString con spans aún no se puede escribir como StringPool ARSC")
		}
		value := campoTextoProto(str, 1)
		item.valor = valorEscribir{tipo: tipoCadena, datos: addGlobal(value), texto: value}
	case 5: // FileReference
		f, err := camposProto(c.bytes)
		if err != nil {
			return item, "", 0, err
		}
		file := campoTextoProto(f, 1)
		kind, _, err := campoProtoU32(f, 2)
		if err != nil {
			return item, "", 0, err
		}
		item.valor = valorEscribir{tipo: tipoCadena, datos: addGlobal(file), texto: file}
		return item, file, kind, nil
	case 6: // Id
		item.valor = valorEscribir{tipo: 0x00}
	case 7: // Primitive
		value, err := primitiveARSC(c.bytes)
		if err != nil {
			return item, "", 0, err
		}
		if value.tipo == 0x03 {
			value.datos = addGlobal(value.texto)
		}
		item.valor = value
	default:
		return item, "", 0, fmt.Errorf("Item type %d no soportado", c.numero)
	}
	return item, "", 0, nil
}

func primitiveARSC(datos []byte) (valorEscribir, error) {
	cs, err := camposProto(datos)
	if err != nil {
		return valorEscribir{}, err
	}
	if len(cs) == 0 {
		return valorEscribir{}, fmt.Errorf("Primitive vacío")
	}
	c := cs[0]
	switch c.numero {
	case 1, 2:
		return valorEscribir{tipo: 0x00}, nil
	case 3:
		v, err := campoProtoFixed32(c)
		return valorEscribir{tipo: 0x04, datos: v}, err
	case 6:
		if c.wire != 0 {
			return valorEscribir{}, fmt.Errorf("int_decimal no es varint")
		}
		return valorEscribir{tipo: 0x10, datos: uint32(c.varint)}, nil
	case 7:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return valorEscribir{}, fmt.Errorf("int_hexadecimal no es uint32")
		}
		return valorEscribir{tipo: 0x11, datos: uint32(c.varint)}, nil
	case 8:
		if c.wire != 0 {
			return valorEscribir{}, fmt.Errorf("boolean no es varint")
		}
		v := uint32(0)
		if c.varint != 0 {
			v = 1
		}
		return valorEscribir{tipo: 0x12, datos: v}, nil
	case 9, 10, 11, 12:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return valorEscribir{}, fmt.Errorf("color no es uint32")
		}
		return valorEscribir{tipo: byte(0x1c + c.numero - 9), datos: uint32(c.varint)}, nil
	case 13, 14:
		if c.wire != 0 || c.varint > uint64(^uint32(0)) {
			return valorEscribir{}, fmt.Errorf("dimensión/fracción no es uint32")
		}
		return valorEscribir{tipo: byte(0x05 + c.numero - 13), datos: uint32(c.varint)}, nil
	case 4, 5:
		return valorEscribir{}, fmt.Errorf("Primitive deprecated float dimension/fraction no tiene conversión ARSC medida")
	default:
		return valorEscribir{}, fmt.Errorf("Primitive field %d no soportado", c.numero)
	}
}

func calificadorAAB(datos []byte) (string, error) {
	cs, err := camposProto(datos)
	if err != nil {
		return "", err
	}
	partes := []string{}
	locale := campoTextoProto(cs, 3)
	if locale != "" {
		if strings.HasPrefix(locale, "b+") {
			return "", fmt.Errorf("locale BCP-47 %q todavía no está representado por el escritor ARSC", locale)
		}
		seg := strings.Split(locale, "-")
		if len(seg) > 2 || len(seg[0]) != 2 {
			return "", fmt.Errorf("locale BCP-47 %q no entra en los calificadores medidos", locale)
		}
		partes = append(partes, seg[0])
		if len(seg) == 2 {
			if len(seg[1]) != 2 {
				return "", fmt.Errorf("región de locale %q no está soportada", locale)
			}
			partes = append(partes, "r"+strings.ToUpper(seg[1]))
		}
	}
	for _, f := range cs {
		if f.numero == 3 || f.varint == 0 {
			continue
		}
		if f.wire != 0 {
			return "", fmt.Errorf("Configuration field %d usa wire type %d", f.numero, f.wire)
		}
		var q string
		switch f.numero {
		case 9:
			q = fmt.Sprintf("sw%ddp", f.varint)
		case 10:
			switch f.varint {
			case 1:
				q = "small"
			case 2: // normal es el valor por defecto del config writer
			case 3:
				q = "large"
			case 4:
				q = "xlarge"
			default:
				return "", fmt.Errorf("screen_layout_size %d no soportado", f.varint)
			}
		case 15:
			switch f.varint {
			case 1:
				q = "port"
			case 2:
				q = "land"
			default:
				return "", fmt.Errorf("orientation %d no soportada", f.varint)
			}
		case 18:
			// El escritor ARSC conserva por ahora nombres de densidad del SDK.
			switch f.varint {
			case 120:
				q = "ldpi"
			case 160:
				q = "mdpi"
			case 213:
				q = "tvdpi"
			case 240:
				q = "hdpi"
			case 320:
				q = "xhdpi"
			case 480:
				q = "xxhdpi"
			case 640:
				q = "xxxhdpi"
			case 0xffff:
				q = "nodpi"
			default:
				return "", fmt.Errorf("densidad %d dpi no está soportada por el escritor ARSC", f.varint)
			}
		case 24:
			q = fmt.Sprintf("v%d", f.varint)
		case 19:
			switch f.varint {
			case 1:
				q = "notouch"
			case 2:
				q = "stylus"
			case 3:
				q = "finger"
			default:
				return "", fmt.Errorf("touchscreen %d no soportado", f.varint)
			}
		case 21:
			switch f.varint {
			case 1:
				q = "nokeys"
			case 2:
				q = "qwerty"
			case 3:
				q = "12key"
			default:
				return "", fmt.Errorf("keyboard %d no soportado", f.varint)
			}
		case 23:
			switch f.varint {
			case 1:
				q = "nonav"
			case 2:
				q = "dpad"
			case 3:
				q = "trackball"
			case 4:
				q = "wheel"
			default:
				return "", fmt.Errorf("navigation %d no soportada", f.varint)
			}
		default:
			return "", fmt.Errorf("Configuration field %d no está soportado todavía", f.numero)
		}
		if q != "" {
			partes = append(partes, q)
		}
	}
	return strings.Join(partes, "-"), nil
}
