package main

import (
	"path/filepath"
	"sort"
	"strings"
)

type goJavaSelectiveResult struct {
	Classes        []claseEmitida
	Selective      bool
	EmittedClasses int
	TotalClasses   int
	Manifest       *goJavaManifest
	FallbackReason string
}

// compilarGoJavaSelectivamenteExperimental conserva el registro global y omite la emisión de una
// unidad solo después de validar la prueba previa y confirmar que el AST editado pertenece a un
// subconjunto deliberadamente pequeño. Ante cualquier duda devuelve la salida del compilador completo.
func compilarGoJavaSelectivamenteExperimental(fuentes []fuenteJava, rutas []string, classpath, classDir, manifestPath string) (goJavaSelectiveResult, error) {
	defer goJavaTraceStage("selective decision")()
	fallback := func(reason string) (goJavaSelectiveResult, error) {
		classes, err := compilarProyectoJavaConClasspath(fuentes, rutas)
		return goJavaSelectiveResult{Classes: classes, EmittedClasses: len(classes), TotalClasses: len(classes), FallbackReason: reason}, err
	}
	manifest, err := readGoJavaManifest(manifestPath)
	if err != nil {
		return fallback("manifest unavailable or invalid: " + err.Error())
	}
	diff := validateGoJavaManifestState(manifest, classDir, classpath, fuentes)
	if !diff.Valid {
		return fallback("existing outputs or manifest failed validation")
	}
	if len(diff.AddedSources) != 0 || len(diff.RemovedSources) != 0 || len(diff.ChangedSources) != 1 {
		return fallback("source roster changed or edit count is not one")
	}
	changedSource := diff.ChangedSources[0]
	var changed fuenteJava
	for _, f := range fuentes {
		if f.nombre == changedSource {
			changed = f
			break
		}
	}
	parsed, err := parsearJava(changed.contenido)
	if err != nil || !goJavaSelectiveASTEligible(parsed) {
		return fallback("changed AST is outside the proven subset")
	}
	var selected []claseEmitida
	func() {
		defer goJavaTraceStage("selective emit")()
		selected, err = compilarProyectoJavaConClasspathSeleccionado(fuentes, rutas, map[string]bool{changedSource: true})
	}()
	if err != nil {
		return fallback("selected emission failed")
	}
	if len(selected) == 0 {
		return fallback("selected emitter produced no classes")
	}
	for _, emitted := range selected {
		if emitted.fuente != changedSource || len(emitted.sinteticos) != 0 {
			return fallback("selected unit created synthetic obligations or ambiguous ownership")
		}
	}
	oldPaths := []string{}
	for path, class := range manifest.Classes {
		if class.Source == changedSource {
			oldPaths = append(oldPaths, path)
		}
	}
	newPaths := make([]string, 0, len(selected))
	newByPath := make(map[string]claseEmitida, len(selected))
	for _, emitted := range selected {
		path := filepath.ToSlash(filepath.Join(filepath.FromSlash(emitted.interno) + ".class"))
		newPaths = append(newPaths, path)
		newByPath[path] = emitted
	}
	sort.Strings(oldPaths)
	sort.Strings(newPaths)
	if !equalManifestStrings(oldPaths, newPaths) {
		return fallback("selected class roster differs from the prior source outputs")
	}
	newInfos := make(map[string]goJavaManifestClass, len(newPaths))
	changedOutputs := make([]claseEmitida, 0, len(newPaths))
	for _, path := range newPaths {
		prior := manifest.Classes[path]
		name, info, readErr := readClass(newByPath[path].datos)
		if readErr != nil || name != strings.ReplaceAll(path[:len(path)-len(".class")], "/", ".") {
			return fallback("selected class output is invalid")
		}
		if prior.Source != changedSource || prior.API != info.API || !equalStringMap(prior.Constants, info.Fields) ||
			!equalManifestStrings(prior.Refs, sortedUnique(info.Refs)) {
			return fallback("selected output changed API, constants, references, or ownership")
		}
		newInfos[path] = goJavaManifestClass{
			Source: changedSource, SHA256: digestBytes(newByPath[path].datos), API: info.API,
			Constants: info.Fields, Refs: sortedUnique(info.Refs),
		}
		if prior.SHA256 != newInfos[path].SHA256 {
			changedOutputs = append(changedOutputs, newByPath[path])
		}
	}
	next := &goJavaManifest{
		Version: manifest.Version, Schema: manifest.Schema, Emitter: manifest.Emitter, Classpath: manifest.Classpath,
		Sources: make(map[string]string, len(manifest.Sources)), Classes: make(map[string]goJavaManifestClass, len(manifest.Classes)),
	}
	for source, hash := range manifest.Sources {
		next.Sources[source] = hash
	}
	for path, class := range manifest.Classes {
		next.Classes[path] = class
	}
	next.Sources[changedSource] = digestBytes([]byte(changed.contenido))
	for _, path := range newPaths {
		next.Classes[path] = newInfos[path]
	}
	next.Dependencies, next.ExternalRefs = deriveGoJavaDependencies(next.Sources, next.Classes)
	if !validInMemoryManifestGraph(next) {
		return fallback("updated manifest graph failed validation")
	}
	sort.Slice(changedOutputs, func(i, j int) bool { return changedOutputs[i].interno < changedOutputs[j].interno })
	return goJavaSelectiveResult{Classes: changedOutputs, Selective: true, EmittedClasses: len(selected),
		TotalClasses: len(manifest.Classes), Manifest: next}, nil
}

func goJavaSelectiveASTEligible(file *archivoJava) bool {
	if file == nil || len(file.imports) != 0 || len(file.clases) != 1 {
		return false
	}
	c := file.clases[0]
	if c == nil || c.esInterface || c.esAnotacion || c.esEnum || c.anonima || len(c.interior) != 0 ||
		len(c.formales) != 0 || c.super != "" || len(c.implementa) != 0 || len(c.campos) != 0 ||
		len(c.anotaciones) != 0 || len(anonimasDe(c)) != 0 || len(c.metodos) != 1 {
		return false
	}
	m := c.metodos[0]
	if m.nombre == "<init>" || m.retorno != "int" || len(m.params) != 0 ||
		len(m.formales) != 0 || len(m.anotaciones) != 0 || m.abstracto || m.nativo || m.varargs || len(m.lanza) != 0 || len(m.cuerpo) != 1 {
		return false
	}
	ret, ok := m.cuerpo[0].(jretorno)
	if !ok {
		return false
	}
	lit, ok := ret.e.(jlit)
	return ok && lit.tipoJ == 'i'
}
