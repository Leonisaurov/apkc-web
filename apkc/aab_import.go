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
	"strconv"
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

// convertirAAB conserva el comportamiento seguro para callers sin perfil: un bundle con módulos
// extra se rechaza en lugar de producir una APK incompleta. El CLI puede usar convertirAABConPerfil
// para planificar y fusionar un conjunto concreto.
func convertirAAB(entrada, salida string) error {
	return convertirAABConPerfil(entrada, salida, 0, nil)
}

func convertirAABConPerfil(entrada, salida string, sdk int, solicitados []string) error {
	if entrada == "" || salida == "" {
		return fmt.Errorf("se requieren una ruta de AAB y una ruta APK de salida")
	}
	if sdk < 0 {
		return fmt.Errorf("el nivel SDK no puede ser negativo")
	}
	if sdk == 0 && len(solicitados) != 0 {
		return fmt.Errorf("la selección explícita de módulos requiere un nivel SDK mayor que cero")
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
	archivosZipModulo := map[string]map[string]*zip.File{}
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
			if archivosZipModulo[modulo] == nil {
				archivosZipModulo[modulo] = map[string]*zip.File{}
			}
			archivosZipModulo[modulo][rel] = f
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
		if rel == "manifest/AndroidManifest.xml" && f.UncompressedSize64 > maxManifiestoAAB {
			return fmt.Errorf("%s supera el límite de 8 MiB para un manifest de módulo", name)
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
	resumenes := map[string]resumenModuloAAB{}
	ids := make([]string, 0, len(modulos))
	for name := range modulos {
		ids = append(ids, name)
	}
	sort.Strings(ids)
	for _, id := range ids {
		manifest, ok := manifiestosModulo[id]
		if !ok {
			if sdk == 0 {
				continue
			}
			return fmt.Errorf("el módulo %s no contiene manifest/AndroidManifest.xml", id)
		}
		resumen, err := resumenManifiestoModuloAAB(manifest, paquetesAssets[id])
		if err != nil {
			if sdk == 0 {
				continue
			}
			return fmt.Errorf("el módulo %s no se puede clasificar: %w", id, err)
		}
		resumenes[id] = resumen
	}
	seleccionados := []string{"base"}
	if sdk == 0 && len(modulos) != 0 {
		lineasResumen := make([]string, 0, len(ids))
		for _, id := range ids {
			resumen, ok := resumenes[id]
			if !ok {
				lineasResumen = append(lineasResumen, id+": manifest no disponible")
				continue
			}
			lineasResumen = append(lineasResumen, id+": "+resumen.String())
		}
		return fmt.Errorf("el AAB contiene módulos adicionales (%s); metadatos: %s; indique --sdk para planificar el contenido seleccionado", strings.Join(ids, ", "), strings.Join(lineasResumen, " | "))
	}
	if sdk > 0 {
		plan, err := planificarModulosAAB(resumenes, sdk, solicitados)
		if err != nil {
			return fmt.Errorf("no se pudo planificar el contenido AAB: %w", err)
		}
		for _, module := range plan.Modulos {
			if module.Incluido && module.Tipo == "asset pack" {
				return fmt.Errorf("el módulo asset pack %s fue seleccionado, pero la conversión a APK monolítica aún no admite asset packs", module.Nombre)
			}
			if strings.HasPrefix(module.Motivo, "entrega sin regla de selección compatible:") {
				return fmt.Errorf("el módulo %s tiene una modalidad de entrega que el perfil SDK %d no puede seleccionar: %s", module.Nombre, sdk, module.Motivo)
			}
			if strings.HasPrefix(module.Motivo, "condición no evaluada:") && strings.Contains(module.Entrega, "condicional") {
				return fmt.Errorf("el módulo %s tiene condiciones de entrega que el perfil SDK %d no puede evaluar: %s", module.Nombre, sdk, module.Motivo)
			}
		}
		seleccionados = plan.Seleccionados
	}

	contenido := map[string]map[string][]byte{"base": base}
	for _, id := range seleccionados {
		if id == "base" {
			continue
		}
		files := archivosZipModulo[id]
		if files == nil {
			return fmt.Errorf("el plan seleccionó el módulo %s, pero no existe en el bundle", id)
		}
		content := map[string][]byte{}
		for rel, f := range files {
			if rel == "manifest/AndroidManifest.xml" {
				continue
			}
			r, err := f.Open()
			if err != nil {
				return fmt.Errorf("no se pudo abrir %s/%s: %w", id, rel, err)
			}
			data, readErr := io.ReadAll(io.LimitReader(r, maxEntradaAAB+1))
			closeErr := r.Close()
			if readErr != nil {
				return fmt.Errorf("no se pudo leer %s/%s: %w", id, rel, readErr)
			}
			if closeErr != nil {
				return fmt.Errorf("no se pudo cerrar %s/%s: %w", id, rel, closeErr)
			}
			if len(data) > maxEntradaAAB || uint64(len(data)) != f.UncompressedSize64 {
				return fmt.Errorf("%s/%s no coincide con el tamaño declarado por el ZIP", id, rel)
			}
			content[rel] = data
		}
		contenido[id] = content
	}
	manifestProto, ok := base["manifest/AndroidManifest.xml"]
	if !ok {
		return fmt.Errorf("el AAB no contiene base/manifest/AndroidManifest.xml")
	}
	resourcesProto, ok := base["resources.pb"]
	if !ok {
		return fmt.Errorf("el AAB no contiene base/resources.pb")
	}
	modulosRecursos := []recursosModuloAAB{{nombre: "base", datos: resourcesProto}}
	ordenModulosRecursos := []string{"base"}
	for _, id := range seleccionados {
		if id == "base" {
			continue
		}
		resources, exists := contenido[id]["resources.pb"]
		if !exists {
			if hayArchivosBajoAAB(contenido[id], "res/") {
				return fmt.Errorf("el módulo %s incluye res/ pero no resources.pb", id)
			}
			continue
		}
		modulosRecursos = append(modulosRecursos, recursosModuloAAB{nombre: id, datos: resources})
		ordenModulosRecursos = append(ordenModulosRecursos, id)
	}
	arsc, names, fileRefsPorModulo, err := fusionaRecursosModulosAAB(modulosRecursos)
	if err != nil {
		return fmt.Errorf("resources.pb de módulos seleccionados: %w", err)
	}
	manifests := [][]byte{manifestProto}
	for _, id := range seleccionados {
		if id != "base" {
			manifests = append(manifests, manifiestosModulo[id])
		}
	}
	mergedManifest, err := fusionaManifiestosAAB(manifests)
	if err != nil {
		return fmt.Errorf("manifests de módulos seleccionados: %w", err)
	}
	manifest, err := xmlProtoAXML(mergedManifest, names, false)
	if err != nil {
		return fmt.Errorf("manifest de módulos seleccionados: %w", err)
	}
	entries := []archivoAAB{}
	seenEntries := map[string][]byte{}
	if err := agregaEntradaUnicaAAB(&entries, seenEntries, "AndroidManifest.xml", manifest, "manifesto fusionado"); err != nil {
		return err
	}
	if err := agregaEntradaUnicaAAB(&entries, seenEntries, "resources.arsc", arsc, "tabla fusionada"); err != nil {
		return err
	}
	var dexFiles []struct {
		module string
		name   string
		data   []byte
		index  int
	}
	for _, id := range seleccionados {
		moduleFiles := contenido[id]
		fileRefs := map[string]uint32{}
		for i, name := range ordenModulosRecursos {
			if name == id {
				fileRefs = fileRefsPorModulo[i]
				break
			}
		}
		for rel, data := range moduleFiles {
			switch {
			case rel == "manifest/AndroidManifest.xml", rel == "resources.pb":
				continue
			case strings.HasPrefix(rel, "dex/"):
				name := strings.TrimPrefix(rel, "dex/")
				index, err := indiceDEXAAB(name)
				if err != nil {
					return fmt.Errorf("DEX del módulo %s: %w", id, err)
				}
				if !bytes.HasPrefix(data, []byte("dex\n")) || len(data) < 112 {
					return fmt.Errorf("%s/%s no tiene una cabecera DEX válida", id, rel)
				}
				dexFiles = append(dexFiles, struct {
					module string
					name   string
					data   []byte
					index  int
				}{id, name, data, index})
			case strings.HasPrefix(rel, "res/"):
				name := strings.TrimPrefix(rel, "res/")
				refType, referenced := fileRefs[rel]
				if !referenced {
					return fmt.Errorf("%s/%s no tiene una FileReference en resources.pb", id, rel)
				}
				if refType == 2 {
					return fmt.Errorf("%s/%s declara BINARY_XML; el AAB debe traer XML protobuf", id, rel)
				}
				if refType == 3 {
					data, err = xmlProtoAXML(data, names, true)
					if err != nil {
						return fmt.Errorf("%s/res/%s: %w", id, name, err)
					}
				} else if strings.HasSuffix(strings.ToLower(name), ".xml") && refType != 0 {
					return fmt.Errorf("%s/res/%s declara FileReference tipo %d no compatible", id, name, refType)
				}
				if err := agregaEntradaUnicaAAB(&entries, seenEntries, "res/"+name, data, id); err != nil {
					return err
				}
			case strings.HasPrefix(rel, "assets/"):
				if err := agregaEntradaUnicaAAB(&entries, seenEntries, rel, data, id); err != nil {
					return err
				}
			case strings.HasPrefix(rel, "lib/"):
				parts := strings.Split(rel, "/")
				if len(parts) != 3 || parts[1] == "" || !strings.HasSuffix(parts[2], ".so") {
					return fmt.Errorf("biblioteca nativa fuera de lib/<abi>/*.so: %s/%s", id, rel)
				}
				if err := agregaEntradaUnicaAAB(&entries, seenEntries, rel, data, id); err != nil {
					return err
				}
			case strings.HasPrefix(rel, "root/"):
				name := strings.TrimPrefix(rel, "root/")
				if name == "" {
					return fmt.Errorf("entrada vacía bajo %s/root/", id)
				}
				if err := agregaEntradaUnicaAAB(&entries, seenEntries, name, data, id); err != nil {
					return err
				}
			case strings.HasPrefix(rel, "manifest/") || rel == "module.pb" || rel == "assets.pb" || rel == "native.pb":
				// Metadatos de bundle que no son ficheros APK.
			default:
				return fmt.Errorf("entrada del módulo seleccionado %s no reconocida: %s", id, rel)
			}
		}
		for rel := range fileRefs {
			if _, ok := moduleFiles[rel]; !ok {
				return fmt.Errorf("%s/resources.pb referencia %s, pero el fichero no existe en el módulo", id, rel)
			}
		}
		for rel := range moduleFiles {
			if strings.HasPrefix(rel, "res/") {
				if _, ok := fileRefs[rel]; !ok {
					return fmt.Errorf("%s/%s no aparece en FileReference de resources.pb", id, rel)
				}
			}
		}
	}
	ordenDEX := make(map[string]int, len(seleccionados))
	for i, id := range seleccionados {
		ordenDEX[id] = i
	}
	sort.Slice(dexFiles, func(i, j int) bool {
		moduleI, moduleJ := dexFiles[i].module, dexFiles[j].module
		if moduleI != moduleJ {
			return ordenDEX[moduleI] < ordenDEX[moduleJ]
		}
		if dexFiles[i].index != dexFiles[j].index {
			return dexFiles[i].index < dexFiles[j].index
		}
		return dexFiles[i].name < dexFiles[j].name
	})
	if sdk > 0 {
		if err := validaDEXFusionAAB(dexFiles); err != nil {
			return err
		}
	}
	for i, dex := range dexFiles {
		name := "classes.dex"
		if i > 0 {
			name = fmt.Sprintf("classes%d.dex", i+1)
		}
		if err := agregaEntradaUnicaAAB(&entries, seenEntries, name, dex.data, dex.module); err != nil {
			return err
		}
	}
	if !hayEntradaAAB(entries, "classes.dex") {
		return fmt.Errorf("los módulos seleccionados no contienen dex/classes.dex en el módulo base")
	}
	return escribeAPKDesdeAAB(salida, entries)
}

func validaDEXFusionAAB(files []struct {
	module string
	name   string
	data   []byte
	index  int
}) error {
	definidas := map[string]string{}
	for _, file := range files {
		dex, err := readDex(file.data)
		if err != nil {
			return fmt.Errorf("%s/%s no se pudo validar antes de fusionar: %w", file.module, file.name, err)
		}
		for _, class := range dex.classes {
			if prior, exists := definidas[class.name]; exists {
				return fmt.Errorf("la clase DEX %s aparece tanto en %s como en %s; la conversión no puede resolver una definición duplicada", class.name, prior, file.module)
			}
			definidas[class.name] = file.module
		}
	}
	return nil
}

func hayArchivosBajoAAB(files map[string][]byte, prefix string) bool {
	for name := range files {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func agregaEntradaUnicaAAB(entries *[]archivoAAB, seen map[string][]byte, name string, data []byte, module string) error {
	if prior, exists := seen[name]; exists {
		if bytes.Equal(prior, data) {
			return nil
		}
		return fmt.Errorf("colisión al fusionar módulos AAB: %s tiene contenidos distintos en %s", name, module)
	}
	seen[name] = data
	*entries = append(*entries, archivoAAB{nombre: name, datos: data})
	return nil
}

func indiceDEXAAB(name string) (int, error) {
	if name == "classes.dex" {
		return 1, nil
	}
	if !strings.HasPrefix(name, "classes") || !strings.HasSuffix(name, ".dex") || strings.Contains(name, "/") {
		return 0, fmt.Errorf("nombre no reconocido %q", name)
	}
	index, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "classes"), ".dex"))
	if err != nil || index < 2 {
		return 0, fmt.Errorf("nombre no reconocido %q", name)
	}
	return index, nil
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

type poolGlobalAAB struct {
	cadenas  []string
	indices  map[string]uint32
	paquetes map[uint32]bool
}

func nuevoPoolGlobalAAB() *poolGlobalAAB {
	return &poolGlobalAAB{indices: map[string]uint32{}, paquetes: map[uint32]bool{}}
}

func (p *poolGlobalAAB) agrega(cadena string) uint32 {
	if indice, ok := p.indices[cadena]; ok {
		return indice
	}
	indice := uint32(len(p.cadenas))
	p.indices[cadena] = indice
	p.cadenas = append(p.cadenas, cadena)
	return indice
}

func tablaARSCDesdeProto(datos []byte) ([]byte, map[uint32]string, map[string]uint32, error) {
	return tablaARSCDesdeProtoConPool(datos, nuevoPoolGlobalAAB())
}

func tablaARSCDesdeProtoConPool(datos []byte, pool *poolGlobalAAB) ([]byte, map[uint32]string, map[string]uint32, error) {
	if pool == nil {
		return nil, nil, nil, fmt.Errorf("falta el pool global de recursos")
	}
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
	pool.paquetes[packageID] = true
	packageName := campoTextoProto(pc, 2)
	if packageName == "" {
		return nil, nil, nil, fmt.Errorf("Package sin package_name")
	}
	types := camposProtoNumero(pc, 3)
	typeIDs := map[uint32]string{}
	entriesByType := map[uint32]map[uint32]map[string]valorAAB{}
	addGlobal := pool.agrega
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
		if name == "styleable" {
			// declare-styleable solo existe para generar R.styleable y los índices compilados;
			// aapt2 no lo serializa como tipo runtime en resources.arsc.
			continue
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
					item, err = compoundARSCDesdeProto(compound, addGlobal, fileRefs)
					if err != nil {
						return nil, nil, nil, fmt.Errorf("recurso complejo %s/%s: %w", name, entryName, err)
					}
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
						if err := agregaFileRefAAB(fileRefs, archivo, archivoTipo); err != nil {
							return nil, nil, nil, err
						}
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
	// El ResourceTable enumera entradas por id; los índices de claves del ARSC son una tabla
	// distinta y se asignan aquí de forma estable sin alterar ningún resource id.
	table := tablaEscribir{idPaquete: packageID, nombrePaquete: packageName, global: pool.cadenas, globalUTF8: true, paquetesPermitidos: pool.paquetes,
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
			block := bloqueEscribir{config: config, sinVersionImplicita: true, entradas: make([]entradaEscribir, maxEntry+1)}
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

type recursosModuloAAB struct {
	nombre string
	datos  []byte
}

// fusionaRecursosModulosAAB transforma una tabla resources.pb por módulo en un solo resources.arsc.
// Los módulos comparten el pool global de cadenas que usa cada Res_value, pero conservan sus pools
// locales de tipo y clave, igual que los paquetes escritos por bundletool.
func fusionaRecursosModulosAAB(modulos []recursosModuloAAB) ([]byte, map[uint32]string, []map[string]uint32, error) {
	if len(modulos) == 0 {
		return nil, nil, nil, fmt.Errorf("no hay tablas resources.pb para fusionar")
	}
	if len(modulos) > 255 {
		return nil, nil, nil, fmt.Errorf("hay %d módulos de recursos; el límite de paquetes ARSC es 255", len(modulos))
	}
	pool := nuevoPoolGlobalAAB()
	paquetesPrevistos := map[uint32]string{}
	for _, modulo := range modulos {
		if modulo.nombre == "" {
			return nil, nil, nil, fmt.Errorf("hay una tabla resources.pb sin nombre de módulo")
		}
		packageID, err := packageIDResourceTableAAB(modulo.datos)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s/resources.pb: %w", modulo.nombre, err)
		}
		if anterior, existe := paquetesPrevistos[packageID]; existe {
			return nil, nil, nil, fmt.Errorf("%s y %s declaran el mismo package_id %#02x", anterior, modulo.nombre, packageID)
		}
		paquetesPrevistos[packageID] = modulo.nombre
		pool.paquetes[packageID] = true
	}
	paquetes := make([][]byte, 0, len(modulos))
	fileRefsPorModulo := make([]map[string]uint32, 0, len(modulos))
	nombres := map[uint32]string{}
	idsPaquete := map[uint32]string{}
	var global []byte

	for _, modulo := range modulos {
		if modulo.nombre == "" {
			return nil, nil, nil, fmt.Errorf("hay una tabla resources.pb sin nombre de módulo")
		}
		arsc, moduleNames, fileRefs, err := tablaARSCDesdeProtoConPool(modulo.datos, pool)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s/resources.pb: %w", modulo.nombre, err)
		}
		globalChunk, packageChunk, packageID, err := separaTablaARSCUnPaquete(arsc)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s/resources.pb produjo una tabla ARSC inválida: %w", modulo.nombre, err)
		}
		if anterior, existe := idsPaquete[packageID]; existe {
			return nil, nil, nil, fmt.Errorf("%s y %s declaran el mismo package_id %#02x", anterior, modulo.nombre, packageID)
		}
		idsPaquete[packageID] = modulo.nombre
		for id, nombre := range moduleNames {
			if anterior, existe := nombres[id]; existe {
				return nil, nil, nil, fmt.Errorf("el recurso %#08x colisiona entre %s y %s (%s)", id, anterior, modulo.nombre, nombre)
			}
			nombres[id] = modulo.nombre + ":" + nombre
		}
		global = globalChunk // los índices son append-only; el último pool contiene todas las cadenas.
		paquetes = append(paquetes, packageChunk)
		fileRefsPorModulo = append(fileRefsPorModulo, fileRefs)
	}

	total := 12 + len(global)
	for _, paquete := range paquetes {
		total += len(paquete)
	}
	if uint64(total) > maxBundleAAB {
		return nil, nil, nil, fmt.Errorf("resources.arsc fusionado supera el límite seguro de %d bytes", maxBundleAAB)
	}
	out := trozoCabecera(trozoTabla, 12, total)
	out = putU32(out, uint32(len(paquetes)))
	out = append(out, global...)
	for _, paquete := range paquetes {
		out = append(out, paquete...)
	}
	parsed, err := leeTabla(out)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("resources.arsc fusionado no pasó la validación estructural: %w", err)
	}
	if len(parsed.paquetes) != len(modulos) {
		return nil, nil, nil, fmt.Errorf("resources.arsc fusionado contiene %d paquetes; se esperaban %d", len(parsed.paquetes), len(modulos))
	}
	return out, nombres, fileRefsPorModulo, nil
}

func packageIDResourceTableAAB(datos []byte) (uint32, error) {
	root, err := camposProto(datos)
	if err != nil {
		return 0, err
	}
	packages := camposProtoNumero(root, 2)
	if len(packages) != 1 || packages[0].wire != 2 {
		return 0, fmt.Errorf("se esperaba un Package y llegaron %d", len(packages))
	}
	packageFields, err := camposProto(packages[0].bytes)
	if err != nil {
		return 0, err
	}
	idMessage, ok, err := campoProtoBytes(packageFields, 1)
	if err != nil || !ok {
		return 0, errors.Join(fmt.Errorf("Package sin package_id"), err)
	}
	idFields, err := camposProto(idMessage)
	if err != nil {
		return 0, err
	}
	id, ok, err := campoProtoU32(idFields, 1)
	if err != nil || !ok || id == 0 || id > 255 {
		return 0, errors.Join(fmt.Errorf("package_id ausente o fuera de byte"), err)
	}
	return id, nil
}

func separaTablaARSCUnPaquete(arsc []byte) ([]byte, []byte, uint32, error) {
	if len(arsc) < 20 || u16re(arsc, 0) != trozoTabla || u16re(arsc, 2) != 12 || int(u32re(arsc, 4)) != len(arsc) {
		return nil, nil, 0, fmt.Errorf("cabecera de tabla ausente, corta o inconsistente")
	}
	if u32re(arsc, 8) != 1 {
		return nil, nil, 0, fmt.Errorf("la tabla individual declara %d paquetes", u32re(arsc, 8))
	}
	globalSize := int(u32re(arsc, 16))
	if globalSize < 8 || globalSize > len(arsc)-20 {
		return nil, nil, 0, fmt.Errorf("tamaño de pool global fuera de la tabla: %d", globalSize)
	}
	globalEnd := 12 + globalSize
	if u16re(arsc, 12) != trozoPool || int(u32re(arsc, 16)) != globalSize {
		return nil, nil, 0, fmt.Errorf("pool global con tipo o tamaño inválido")
	}
	if globalSize < 8 || int(u32re(arsc, 16)) > len(arsc)-12 {
		return nil, nil, 0, fmt.Errorf("pool global truncado")
	}
	packageStart := globalEnd
	if packageStart+288 > len(arsc) || u16re(arsc, packageStart) != trozoPaquete {
		return nil, nil, 0, fmt.Errorf("paquete ARSC ausente o truncado")
	}
	packageSize := int(u32re(arsc, packageStart+4))
	if packageSize < 288 || packageSize != len(arsc)-packageStart {
		return nil, nil, 0, fmt.Errorf("tamaño de paquete inconsistente: %d", packageSize)
	}
	packageID := u32re(arsc, packageStart+8)
	return arsc[12:globalEnd], arsc[packageStart:], packageID, nil
}

func agregaFileRefAAB(fileRefs map[string]uint32, archivo string, tipo uint32) error {
	if !strings.HasPrefix(archivo, "res/") || path.Clean(archivo) != archivo {
		return fmt.Errorf("FileReference insegura %q", archivo)
	}
	if anterior, existe := fileRefs[archivo]; existe && anterior != tipo {
		return fmt.Errorf("FileReference %s declara dos tipos (%d y %d)", archivo, anterior, tipo)
	}
	fileRefs[archivo] = tipo
	return nil
}

func referenciaIDARSCDesdeProto(datos []byte) (uint32, error) {
	fields, err := camposProto(datos)
	if err != nil {
		return 0, err
	}
	id, ok, err := campoProtoU32(fields, 2)
	if err != nil {
		return 0, err
	}
	if !ok || id == 0 {
		return 0, fmt.Errorf("Reference sin id resuelto")
	}
	return id, nil
}

func campoProtoInt32AAB(fields []campoProto, number int) (uint32, bool, error) {
	for _, field := range fields {
		if field.numero != number {
			continue
		}
		if field.wire != 0 {
			return 0, false, fmt.Errorf("campo %d: se esperaba int32", number)
		}
		return uint32(field.varint), true, nil
	}
	return 0, false, nil
}

func compoundARSCDesdeProto(datos []byte, addGlobal func(string) uint32, fileRefs map[string]uint32) (entradaEscribir, error) {
	compound := entradaEscribir{compleja: true, flags: 0x0001}
	fields, err := camposProto(datos)
	if err != nil {
		return compound, err
	}
	var kind campoProto
	for _, field := range fields {
		if field.numero >= 1 && field.numero <= 6 {
			if kind.numero != 0 {
				return compound, fmt.Errorf("CompoundValue declara más de una variante")
			}
			kind = field
		}
	}
	if kind.numero == 0 || kind.wire != 2 {
		return compound, fmt.Errorf("CompoundValue no declara una variante compatible")
	}
	parseItem := func(data []byte) (valorEscribir, error) {
		item, archivo, tipo, err := itemARSCDesdeProto(data, addGlobal)
		if err != nil {
			return valorEscribir{}, err
		}
		if archivo != "" {
			if err := agregaFileRefAAB(fileRefs, archivo, tipo); err != nil {
				return valorEscribir{}, err
			}
		}
		return item.valor, nil
	}
	appendRecord := func(name uint32, value valorEscribir) error {
		if name == 0 {
			return fmt.Errorf("CompoundValue contiene un nombre de mapa cero")
		}
		for _, prior := range compound.registros {
			if prior.nombre == name {
				return fmt.Errorf("CompoundValue repite la clave de mapa %#08x", name)
			}
		}
		compound.registros = append(compound.registros, registroEscribir{nombre: name, valor: value})
		return nil
	}

	switch kind.numero {
	case 1: // Attribute: ATTR_TYPE/MIN/MAX y símbolos enum/flags.
		attribute, err := camposProto(kind.bytes)
		if err != nil {
			return compound, err
		}
		if flags, ok, err := campoProtoU32(attribute, 1); err != nil {
			return compound, err
		} else if ok && flags != 0 {
			if err := appendRecord(0x01000000, valorEscribir{tipo: tipoEnteroDec, datos: flags}); err != nil {
				return compound, err
			}
		}
		for _, bound := range []struct{ field, name uint32 }{{2, 0x01000001}, {3, 0x01000002}} {
			value, ok, err := campoProtoInt32AAB(attribute, int(bound.field))
			if err != nil {
				return compound, err
			}
			if ok {
				if err := appendRecord(bound.name, valorEscribir{tipo: tipoEnteroDec, datos: value}); err != nil {
					return compound, err
				}
			}
		}
		for _, symbolField := range camposProtoNumero(attribute, 4) {
			if symbolField.wire != 2 {
				return compound, fmt.Errorf("Attribute.Symbol no es mensaje")
			}
			symbol, err := camposProto(symbolField.bytes)
			if err != nil {
				return compound, err
			}
			nameData, ok, err := campoProtoBytes(symbol, 3)
			if err != nil || !ok {
				return compound, errors.Join(fmt.Errorf("Attribute.Symbol sin name"), err)
			}
			name, err := referenciaIDARSCDesdeProto(nameData)
			if err != nil {
				return compound, err
			}
			value, ok, err := campoProtoInt32AAB(symbol, 4)
			if err != nil {
				return compound, err
			}
			if !ok {
				value = 0
			}
			valueType, hasType, err := campoProtoU32(symbol, 5)
			if err != nil || hasType && valueType > 0xff {
				return compound, errors.Join(fmt.Errorf("Attribute.Symbol type fuera de byte"), err)
			}
			if !hasType {
				valueType = uint32(tipoEnteroDec)
			}
			if err := appendRecord(name, valorEscribir{tipo: byte(valueType), datos: value}); err != nil {
				return compound, err
			}
		}
	case 2: // Style: mapa de atributo a Item, con parent separado en la entrada compleja.
		style, err := camposProto(kind.bytes)
		if err != nil {
			return compound, err
		}
		if parentData, ok, err := campoProtoBytes(style, 1); err != nil {
			return compound, err
		} else if ok {
			compound.padre, err = referenciaIDARSCDesdeProto(parentData)
			if err != nil {
				return compound, fmt.Errorf("Style.parent: %w", err)
			}
		}
		for _, entryField := range camposProtoNumero(style, 3) {
			if entryField.wire != 2 {
				return compound, fmt.Errorf("Style.Entry no es mensaje")
			}
			entry, err := camposProto(entryField.bytes)
			if err != nil {
				return compound, err
			}
			keyData, ok, err := campoProtoBytes(entry, 3)
			if err != nil || !ok {
				return compound, errors.Join(fmt.Errorf("Style.Entry sin key"), err)
			}
			key, err := referenciaIDARSCDesdeProto(keyData)
			if err != nil {
				return compound, err
			}
			valueData, ok, err := campoProtoBytes(entry, 4)
			if err != nil || !ok {
				return compound, errors.Join(fmt.Errorf("Style.Entry sin item"), err)
			}
			value, err := parseItem(valueData)
			if err != nil {
				return compound, err
			}
			if err := appendRecord(key, value); err != nil {
				return compound, err
			}
		}
	case 4: // Array: los mapas usan ATTR_ITEM = 0x01000000 | (índice + 1).
		array, err := camposProto(kind.bytes)
		if err != nil {
			return compound, err
		}
		index := uint32(0)
		for _, elementField := range camposProtoNumero(array, 1) {
			if elementField.wire != 2 {
				return compound, fmt.Errorf("Array.Element no es mensaje")
			}
			element, err := camposProto(elementField.bytes)
			if err != nil {
				return compound, err
			}
			itemData, ok, err := campoProtoBytes(element, 3)
			if err != nil || !ok {
				return compound, errors.Join(fmt.Errorf("Array.Element sin item"), err)
			}
			value, err := parseItem(itemData)
			if err != nil {
				return compound, err
			}
			index++
			if index > 0x00ffffff {
				return compound, fmt.Errorf("Array supera el límite de registros")
			}
			if err := appendRecord(0x01000000|index, value); err != nil {
				return compound, err
			}
		}
	case 5: // Plural: las cantidades comparten los ids medidos por aapt2.
		plural, err := camposProto(kind.bytes)
		if err != nil {
			return compound, err
		}
		quantityIDs := map[uint32]uint32{0: 0x01000005, 1: 0x01000006, 2: 0x01000007, 3: 0x01000008, 4: 0x01000009, 5: 0x01000004}
		for _, entryField := range camposProtoNumero(plural, 1) {
			if entryField.wire != 2 {
				return compound, fmt.Errorf("Plural.Entry no es mensaje")
			}
			entry, err := camposProto(entryField.bytes)
			if err != nil {
				return compound, err
			}
			arity, ok, err := campoProtoU32(entry, 3)
			if err != nil {
				return compound, errors.Join(fmt.Errorf("Plural.Entry sin arity"), err)
			}
			if !ok {
				arity = 0 // Arity.ZERO es el valor enum predeterminado de proto3.
			}
			key, ok := quantityIDs[arity]
			if !ok {
				return compound, fmt.Errorf("Plural.Entry arity %d no soportado", arity)
			}
			itemData, ok, err := campoProtoBytes(entry, 4)
			if err != nil || !ok {
				return compound, errors.Join(fmt.Errorf("Plural.Entry sin item"), err)
			}
			value, err := parseItem(itemData)
			if err != nil {
				return compound, err
			}
			if err := appendRecord(key, value); err != nil {
				return compound, err
			}
		}
	case 3:
		return compound, fmt.Errorf("CompoundValue.styleable es metadata de compilación y no un valor runtime")
	case 6:
		return compound, fmt.Errorf("CompoundValue.macro requiere expansión previa de aapt2")
	default:
		return compound, fmt.Errorf("CompoundValue variante %d no soportada", kind.numero)
	}
	sort.SliceStable(compound.registros, func(i, j int) bool { return compound.registros[i].nombre < compound.registros[j].nombre })
	return compound, nil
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
		qualifier, err := calificadorLocaleAAB(locale)
		if err != nil {
			return "", err
		}
		if qualifier != "" {
			partes = append(partes, qualifier)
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
		case 4:
			switch f.varint {
			case 1:
				q = "ldltr"
			case 2:
				q = "ldrtl"
			default:
				return "", fmt.Errorf("layout_direction %d no soportado", f.varint)
			}
		case 7:
			if f.varint > 65535 {
				return "", fmt.Errorf("screen_width_dp %d no cabe en ResTable_config", f.varint)
			}
			q = fmt.Sprintf("w%ddp", f.varint)
		case 8:
			if f.varint > 65535 {
				return "", fmt.Errorf("screen_height_dp %d no cabe en ResTable_config", f.varint)
			}
			q = fmt.Sprintf("h%ddp", f.varint)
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
		case 11:
			switch f.varint {
			case 1:
				q = "long"
			case 2:
				q = "notlong"
			default:
				return "", fmt.Errorf("screen_layout_long %d no soportado", f.varint)
			}
		case 12:
			switch f.varint {
			case 1:
				q = "round"
			case 2:
				q = "notround"
			default:
				return "", fmt.Errorf("screen_round %d no soportado", f.varint)
			}
		case 13:
			switch f.varint {
			case 1:
				q = "widecg"
			case 2:
				q = "nowidecg"
			default:
				return "", fmt.Errorf("wide_color_gamut %d no soportado", f.varint)
			}
		case 14:
			switch f.varint {
			case 1:
				q = "highdr"
			case 2:
				q = "lowdr"
			default:
				return "", fmt.Errorf("hdr %d no soportado", f.varint)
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
		case 16:
			switch f.varint {
			case 1: // normal es el tipo predeterminado de ResTable_config.
			case 2:
				q = "desk"
			case 3:
				q = "car"
			case 4:
				q = "television"
			case 5:
				q = "appliance"
			case 6:
				q = "watch"
			case 7:
				q = "vrheadset"
			default:
				return "", fmt.Errorf("ui_mode_type %d no soportado", f.varint)
			}
		case 17:
			switch f.varint {
			case 1:
				q = "night"
			case 2:
				q = "notnight"
			default:
				return "", fmt.Errorf("ui_mode_night %d no soportado", f.varint)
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
			case 0xfffe:
				q = "anydpi"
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

func calificadorLocaleAAB(locale string) (string, error) {
	separador := "-"
	if strings.HasPrefix(locale, "b+") {
		locale = strings.TrimPrefix(locale, "b+")
		separador = "+"
	}
	partes := strings.Split(locale, separador)
	if len(partes) == 0 || len(partes[0]) != 2 || !esLengua(partes[0]) {
		return "", fmt.Errorf("locale BCP-47 %q no entra en los calificadores soportados", locale)
	}
	if len(partes) == 1 {
		return partes[0], nil
	}
	if len(partes) == 2 && esRegionAAB(partes[1]) {
		if len(partes[1]) == 2 && separador == "-" {
			return partes[0] + "-r" + strings.ToUpper(partes[1]), nil
		}
		return "b+" + partes[0] + "+" + strings.ToUpper(partes[1]), nil
	}
	if len(partes) > 4 {
		return "", fmt.Errorf("locale BCP-47 %q no entra en los calificadores soportados", locale)
	}
	items := []string{partes[0]}
	indice := 1
	if len(partes[1]) == 4 && esAlfaAAB(partes[1]) {
		items = append(items, titleCaseAAB(partes[1]))
		indice = 2
	}
	if indice < len(partes) && esRegionAAB(partes[indice]) {
		items = append(items, strings.ToUpper(partes[indice]))
		indice++
	}
	if indice < len(partes) {
		variant := partes[indice]
		if indice+1 != len(partes) || len(variant) < 4 || len(variant) > 8 || !esAlfaNumericoAAB(variant) {
			return "", fmt.Errorf("variante de locale %q no está soportada", locale)
		}
		items = append(items, variant)
	}
	if len(items) == 1 {
		return "", fmt.Errorf("locale BCP-47 %q no tiene script, región o variante válida", locale)
	}
	return "b+" + strings.Join(items, "+"), nil
}

func esRegionAAB(s string) bool {
	if len(s) == 2 {
		return esAlfaAAB(s)
	}
	return len(s) == 3 && soloDigitos(s)
}

func esAlfaAAB(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z') && !(c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

func esAlfaNumericoAAB(s string) bool {
	for _, c := range s {
		if !(c >= 'a' && c <= 'z') && !(c >= 'A' && c <= 'Z') && !(c >= '0' && c <= '9') {
			return false
		}
	}
	return s != ""
}

func titleCaseAAB(s string) string {
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func localeBCP47ConfigAAB(c string) (idioma, script, region, variant string, ok bool) {
	if !strings.HasPrefix(c, "b+") {
		return "", "", "", "", false
	}
	locale := strings.SplitN(c, "-", 2)[0]
	partes := strings.Split(strings.TrimPrefix(locale, "b+"), "+")
	if len(partes) < 2 || len(partes) > 4 || len(partes[0]) != 2 || !esLengua(partes[0]) {
		return "", "", "", "", false
	}
	idioma = partes[0]
	indice := 1
	if len(partes[1]) == 4 && esAlfaAAB(partes[1]) {
		script = titleCaseAAB(partes[1])
		indice = 2
	}
	if indice < len(partes) && esRegionAAB(partes[indice]) {
		region = strings.ToUpper(partes[indice])
		indice++
	}
	if indice < len(partes) {
		variant = partes[indice]
		if indice+1 != len(partes) || len(variant) < 4 || len(variant) > 8 || !esAlfaNumericoAAB(variant) {
			return "", "", "", "", false
		}
	}
	if script == "" && region == "" && variant == "" {
		return "", "", "", "", false
	}
	return idioma, script, region, variant, true
}
