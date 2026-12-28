package main

// Versioned proof data for a future conservative `--compiler go` partial compile. The
// default compiler still runs the whole project; this manifest only records what a successful
// full compile actually emitted and provides fail-closed validation/invalidation helpers.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	goJavaManifestVersion = 2
	goJavaManifestSchema  = "apkc-go-java-output/v2"
	goJavaEmitterSchema   = "apkc-java-emitter/v1"
	goJavaManifestPath    = "build/java-incremental-manifest.json"
)

func goJavaTraceStage(stage string) func() {
	if os.Getenv("APKC_EXPERIMENTAL_JAVA_TRACE") != "1" {
		return func() {}
	}
	return timeItDetail("gojava " + stage)
}

func goJavaTraceIO(stage string, readFiles int, readBytes int64, writtenFiles int, writtenBytes int64) {
	if os.Getenv("APKC_EXPERIMENTAL_JAVA_TRACE") != "1" {
		return
	}
	LogI("gojava-trace", stage, "read_files", readFiles, "read_bytes", readBytes,
		"written_files", writtenFiles, "written_bytes", writtenBytes)
}

type goJavaManifest struct {
	Version      int                            `json:"version"`
	Schema       string                         `json:"schema"`
	Emitter      string                         `json:"emitter"`
	Classpath    string                         `json:"classpath"`
	Sources      map[string]string              `json:"sources"`
	Classes      map[string]goJavaManifestClass `json:"classes"`
	Dependencies map[string][]string            `json:"dependencies"`
	ExternalRefs map[string][]string            `json:"externalRefs"`
}

type goJavaManifestClass struct {
	Source    string            `json:"source"`
	SHA256    string            `json:"sha256"`
	API       string            `json:"api"`
	Constants map[string]string `json:"constants,omitempty"`
	Refs      []string          `json:"refs"`
}

type goJavaManifestDiff struct {
	Valid              bool     `json:"valid"`
	Reason             string   `json:"reason,omitempty"`
	ChangedSources     []string `json:"changedSources,omitempty"`
	AddedSources       []string `json:"addedSources,omitempty"`
	RemovedSources     []string `json:"removedSources,omitempty"`
	ChangedAPI         []string `json:"changedApi,omitempty"`
	ChangedConstants   []string `json:"changedConstants,omitempty"`
	ChangedOwnership   []string `json:"changedOwnership,omitempty"`
	ChangedReferences  []string `json:"changedReferences,omitempty"`
	AddedClasses       []string `json:"addedClasses,omitempty"`
	RemovedClasses     []string `json:"removedClasses,omitempty"`
	ChangedOutputs     []string `json:"changedOutputs,omitempty"`
	APIStableCandidate bool     `json:"apiStableCandidate"`
}

func digestBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// buildGoJavaManifest accepts ownership only from claseEmitida.fuente, which is assigned while
// the emitter emits the currently registered source unit. It rejects guessed or ambiguous owners,
// duplicates, missing output, and stale extra classes in build/classes.
func buildGoJavaManifest(fuentes []fuenteJava, classpath, classDir string, emitted []claseEmitida) (*goJavaManifest, error) {
	defer goJavaTraceStage("manifest rebuild")()
	m := &goJavaManifest{
		Version: goJavaManifestVersion, Schema: goJavaManifestSchema, Emitter: goJavaEmitterSchema,
		Classpath: classpath, Sources: make(map[string]string, len(fuentes)),
		Classes: make(map[string]goJavaManifestClass, len(emitted)),
	}
	for _, f := range fuentes {
		if f.nombre == "" {
			return nil, fmt.Errorf("manifest: source without a path")
		}
		if _, duplicate := m.Sources[f.nombre]; duplicate {
			return nil, fmt.Errorf("manifest: duplicate source %q", f.nombre)
		}
		m.Sources[f.nombre] = digestBytes([]byte(f.contenido))
	}
	outputReads := 0
	outputReadBytes := int64(0)
	for _, c := range emitted {
		if c.fuente == "" {
			return nil, fmt.Errorf("manifest: class %s has no emitter owner", c.interno)
		}
		if _, ok := m.Sources[c.fuente]; !ok {
			return nil, fmt.Errorf("manifest: class %s has unknown emitter owner %q", c.interno, c.fuente)
		}
		name := filepath.ToSlash(filepath.Join(filepath.FromSlash(c.interno) + ".class"))
		if _, duplicate := m.Classes[name]; duplicate {
			return nil, fmt.Errorf("manifest: duplicate emitted class %q", name)
		}
		actual, err := os.ReadFile(filepath.Join(classDir, filepath.FromSlash(name)))
		if err != nil {
			return nil, fmt.Errorf("manifest: emitted class %s is missing: %w", name, err)
		}
		outputReads++
		outputReadBytes += int64(len(actual))
		if !bytes.Equal(actual, c.datos) {
			return nil, fmt.Errorf("manifest: emitted class %s differs from bytes on disk", name)
		}
		className, info, err := readClass(c.datos)
		if err != nil {
			return nil, fmt.Errorf("manifest: cannot index class %s: %w", name, err)
		}
		if strings.ReplaceAll(className, ".", "/") != c.interno {
			return nil, fmt.Errorf("manifest: output path %s contains class %s", name, className)
		}
		m.Classes[name] = goJavaManifestClass{
			Source: c.fuente, SHA256: digestBytes(c.datos), API: info.API,
			Constants: info.Fields, Refs: sortedUnique(info.Refs),
		}
	}
	goJavaTraceIO("manifest output proof", outputReads, outputReadBytes, 0, 0)
	if len(m.Sources) == 0 {
		return nil, fmt.Errorf("manifest: no source inputs")
	}
	m.Dependencies, m.ExternalRefs = deriveGoJavaDependencies(m.Sources, m.Classes)
	if err := verifyManifestOutputSet(classDir, m.Classes); err != nil {
		return nil, err
	}
	return m, nil
}

func verifyManifestOutputSet(classDir string, classes map[string]goJavaManifestClass) error {
	paths, unread := getFiles(classDir, ".class", false)
	if len(unread) != 0 {
		return fmt.Errorf("manifest: cannot enumerate %d output class paths", len(unread))
	}
	actual := make(map[string]bool, len(paths))
	for _, path := range paths {
		rel, err := filepath.Rel(classDir, path)
		if err != nil {
			return fmt.Errorf("manifest: relative output path: %w", err)
		}
		actual[filepath.ToSlash(rel)] = true
	}
	if len(actual) != len(classes) {
		return fmt.Errorf("manifest: output set has %d files, emitter returned %d classes", len(actual), len(classes))
	}
	for path := range classes {
		if !actual[path] {
			return fmt.Errorf("manifest: emitted class %s is absent from output set", path)
		}
	}
	for path := range actual {
		if _, ok := classes[path]; !ok {
			return fmt.Errorf("manifest: extra class %s is not owned by this compile", path)
		}
	}
	return nil
}

func writeGoJavaManifest(path string, m *goJavaManifest) error {
	defer goJavaTraceStage("manifest atomic write")()
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	goJavaTraceIO("manifest atomic write", 0, 0, 1, int64(len(b)))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func readGoJavaManifest(path string) (*goJavaManifest, error) {
	defer goJavaTraceStage("manifest decode")()
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	goJavaTraceIO("manifest file read", 1, int64(len(b)), 0, 0)
	var m goJavaManifest
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("manifest has trailing data")
	}
	if m.Version != goJavaManifestVersion || m.Schema != goJavaManifestSchema || m.Emitter != goJavaEmitterSchema {
		return nil, fmt.Errorf("unsupported Go Java manifest schema/version")
	}
	if m.Sources == nil || m.Classes == nil || m.Dependencies == nil || m.ExternalRefs == nil {
		return nil, fmt.Errorf("manifest is missing source, ownership, or dependency proof")
	}
	for source, hash := range m.Sources {
		if source == "" || !validManifestHash(hash) {
			return nil, fmt.Errorf("manifest source %q has incomplete proof data", source)
		}
	}
	for name, c := range m.Classes {
		cleanName := filepath.ToSlash(filepath.Clean(filepath.FromSlash(name)))
		if name == "" || filepath.IsAbs(filepath.FromSlash(name)) || cleanName != name ||
			!strings.HasSuffix(name, ".class") || strings.HasPrefix(name, "../") ||
			c.Source == "" || m.Sources[c.Source] == "" || !validManifestHash(c.SHA256) || c.API == "" {
			return nil, fmt.Errorf("manifest class %s has incomplete proof data", name)
		}
	}
	if len(m.Dependencies) != len(m.Sources) || len(m.ExternalRefs) != len(m.Sources) {
		return nil, fmt.Errorf("manifest dependency graph does not match source roster")
	}
	for source := range m.Sources {
		if _, ok := m.Dependencies[source]; !ok {
			return nil, fmt.Errorf("manifest has no dependency node for %s", source)
		}
		if _, ok := m.ExternalRefs[source]; !ok {
			return nil, fmt.Errorf("manifest has no external-reference node for %s", source)
		}
		for _, dependency := range m.Dependencies[source] {
			if dependency == source || m.Sources[dependency] == "" {
				return nil, fmt.Errorf("manifest has invalid dependency %s -> %s", source, dependency)
			}
		}
	}
	expectedDependencies, expectedExternal := deriveGoJavaDependencies(m.Sources, m.Classes)
	if !equalManifestStringMap(m.Dependencies, expectedDependencies) ||
		!equalManifestStringMap(m.ExternalRefs, expectedExternal) {
		return nil, fmt.Errorf("manifest dependency graph does not match emitted class references")
	}
	return &m, nil
}

func deriveGoJavaDependencies(sources map[string]string, classes map[string]goJavaManifestClass) (map[string][]string, map[string][]string) {
	dependencies := make(map[string][]string, len(sources))
	external := make(map[string][]string, len(sources))
	owners := make(map[string]string, len(classes))
	for source := range sources {
		dependencies[source] = nil
		external[source] = nil
	}
	for path, class := range classes {
		internal := strings.TrimSuffix(path, ".class")
		owners[strings.ReplaceAll(internal, "/", ".")] = class.Source
	}
	for _, class := range classes {
		for _, ref := range class.Refs {
			if owner, local := owners[ref]; local {
				if owner != class.Source {
					dependencies[class.Source] = append(dependencies[class.Source], owner)
				}
			} else {
				external[class.Source] = append(external[class.Source], ref)
			}
		}
	}
	for source := range sources {
		dependencies[source] = sortedUnique(dependencies[source])
		external[source] = sortedUnique(external[source])
	}
	return dependencies, external
}

func validManifestHash(hash string) bool {
	if len(hash) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

// validateGoJavaManifest proves the old full-build output still matches exactly and reports only
// source-body candidates. It never authorizes skipping compilation by itself: a future caller must
// emit changed units and compare their output/API before committing any replacement classes.
func validateGoJavaManifest(path, classDir, classpath string, current []fuenteJava) goJavaManifestDiff {
	m, err := readGoJavaManifest(path)
	if err != nil {
		return goJavaManifestDiff{Reason: "manifest unavailable: " + err.Error()}
	}
	diff := validateGoJavaManifestState(m, classDir, classpath, current)
	return diff
}

func validateGoJavaManifestState(m *goJavaManifest, classDir, classpath string, current []fuenteJava) goJavaManifestDiff {
	defer goJavaTraceStage("manifest validate")()
	if m == nil {
		return goJavaManifestDiff{Reason: "manifest unavailable"}
	}
	if m.Classpath != classpath {
		return goJavaManifestDiff{Reason: "classpath changed"}
	}
	if err := verifyManifestOutputSet(classDir, m.Classes); err != nil {
		return goJavaManifestDiff{Reason: err.Error()}
	}
	classReads := 0
	classReadBytes := int64(0)
	for name, class := range m.Classes {
		b, err := os.ReadFile(filepath.Join(classDir, filepath.FromSlash(name)))
		if err == nil {
			classReads++
			classReadBytes += int64(len(b))
		}
		if err != nil || digestBytes(b) != class.SHA256 {
			return goJavaManifestDiff{Reason: "class output missing/corrupt: " + name}
		}
	}
	goJavaTraceIO("manifest validation outputs", classReads, classReadBytes, 0, 0)
	currentSources := make(map[string]string, len(current))
	for _, f := range current {
		if f.nombre == "" {
			return goJavaManifestDiff{Reason: "current source has no path"}
		}
		if _, duplicate := currentSources[f.nombre]; duplicate {
			return goJavaManifestDiff{Reason: "duplicate current source: " + f.nombre}
		}
		currentSources[f.nombre] = digestBytes([]byte(f.contenido))
	}
	var diff goJavaManifestDiff
	diff.Valid = true
	for name, digest := range currentSources {
		old, ok := m.Sources[name]
		if !ok {
			diff.AddedSources = append(diff.AddedSources, name)
		} else if old != digest {
			diff.ChangedSources = append(diff.ChangedSources, name)
		}
	}
	for name := range m.Sources {
		if _, ok := currentSources[name]; !ok {
			diff.RemovedSources = append(diff.RemovedSources, name)
		}
	}
	sort.Strings(diff.ChangedSources)
	sort.Strings(diff.AddedSources)
	sort.Strings(diff.RemovedSources)
	diff.APIStableCandidate = len(diff.ChangedSources) > 0 && len(diff.AddedSources) == 0 && len(diff.RemovedSources) == 0
	return diff
}

// compareGoJavaManifests classifies outputs only after a successful full compile. API/constant
// changes, ownership changes and class roster changes are explicit invalidations; body-only output
// changes remain candidates for a future selective emitter, never proof for one by themselves.
func compareGoJavaManifests(old, next *goJavaManifest) goJavaManifestDiff {
	d := goJavaManifestDiff{Valid: old != nil && next != nil}
	if !d.Valid {
		d.Reason = "missing manifest"
		return d
	}
	if old.Version != next.Version || old.Schema != next.Schema || old.Emitter != next.Emitter || old.Classpath != next.Classpath {
		d.Reason = "build schema or classpath changed"
		return d
	}
	for path, c := range next.Classes {
		prior, ok := old.Classes[path]
		if !ok {
			d.AddedClasses = append(d.AddedClasses, path)
			continue
		}
		if prior.Source != c.Source {
			d.ChangedOwnership = append(d.ChangedOwnership, path)
		}
		if prior.API != c.API {
			d.ChangedAPI = append(d.ChangedAPI, path)
		}
		if !equalStringMap(prior.Constants, c.Constants) {
			d.ChangedConstants = append(d.ChangedConstants, path)
		}
		if !equalManifestStrings(prior.Refs, c.Refs) {
			d.ChangedReferences = append(d.ChangedReferences, path)
		}
		if prior.SHA256 != c.SHA256 {
			d.ChangedOutputs = append(d.ChangedOutputs, path)
		}
	}
	for path := range old.Classes {
		if _, ok := next.Classes[path]; !ok {
			d.RemovedClasses = append(d.RemovedClasses, path)
		}
	}
	sort.Strings(d.AddedClasses)
	sort.Strings(d.RemovedClasses)
	sort.Strings(d.ChangedAPI)
	sort.Strings(d.ChangedConstants)
	sort.Strings(d.ChangedOwnership)
	sort.Strings(d.ChangedReferences)
	sort.Strings(d.ChangedOutputs)
	d.APIStableCandidate = len(d.AddedClasses) == 0 && len(d.RemovedClasses) == 0 && len(d.ChangedAPI) == 0 &&
		len(d.ChangedConstants) == 0 && len(d.ChangedOwnership) == 0
	return d
}

// invalidatedGoJavaSources computes the reverse transitive dependency closure over the union of
// both full-build graphs. It deliberately reports a full compile if identities or rosters differ;
// this graph is evidence for a future selective path, not permission to skip validation/emission.
func invalidatedGoJavaSources(old, next *goJavaManifest, changed []string) ([]string, bool) {
	if old == nil || next == nil || old.Version != next.Version || old.Schema != next.Schema ||
		old.Emitter != next.Emitter || old.Classpath != next.Classpath ||
		!equalManifestSourceRoster(old.Sources, next.Sources) {
		return nil, true
	}
	if !validInMemoryManifestGraph(old) || !validInMemoryManifestGraph(next) {
		return nil, true
	}
	expectedChanged := []string{}
	for source, oldHash := range old.Sources {
		if next.Sources[source] != oldHash {
			expectedChanged = append(expectedChanged, source)
		}
	}
	sort.Strings(expectedChanged)
	actualChanged := append([]string(nil), changed...)
	sort.Strings(actualChanged)
	if !equalManifestStrings(expectedChanged, actualChanged) {
		return nil, true
	}
	reverse := make(map[string]map[string]bool, len(old.Sources))
	for _, manifest := range []*goJavaManifest{old, next} {
		for dependent, providers := range manifest.Dependencies {
			if manifest.Sources[dependent] == "" {
				return nil, true
			}
			for _, provider := range providers {
				if manifest.Sources[provider] == "" {
					return nil, true
				}
				if reverse[provider] == nil {
					reverse[provider] = map[string]bool{}
				}
				reverse[provider][dependent] = true
			}
		}
	}
	seen := make(map[string]bool, len(changed))
	queue := append([]string(nil), changed...)
	for _, source := range queue {
		if old.Sources[source] == "" {
			return nil, true
		}
		seen[source] = true
	}
	for i := 0; i < len(queue); i++ {
		for dependent := range reverse[queue[i]] {
			if !seen[dependent] {
				seen[dependent] = true
				queue = append(queue, dependent)
			}
		}
	}
	sort.Strings(queue)
	return queue, false
}

func validInMemoryManifestGraph(manifest *goJavaManifest) bool {
	if manifest.Sources == nil || manifest.Classes == nil || manifest.Dependencies == nil || manifest.ExternalRefs == nil ||
		len(manifest.Dependencies) != len(manifest.Sources) || len(manifest.ExternalRefs) != len(manifest.Sources) {
		return false
	}
	for source := range manifest.Sources {
		if _, ok := manifest.Dependencies[source]; !ok {
			return false
		}
		if _, ok := manifest.ExternalRefs[source]; !ok {
			return false
		}
	}
	wantDependencies, wantExternal := deriveGoJavaDependencies(manifest.Sources, manifest.Classes)
	return equalManifestStringMap(manifest.Dependencies, wantDependencies) &&
		equalManifestStringMap(manifest.ExternalRefs, wantExternal)
}

func equalManifestSourceRoster(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for source := range a {
		if _, ok := b[source]; !ok {
			return false
		}
	}
	return true
}

func equalManifestStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalStringMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func equalManifestStringMap(a, b map[string][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, values := range a {
		if !equalManifestStrings(values, b[key]) {
			return false
		}
	}
	return true
}

func manifestSummary(m *goJavaManifest) string {
	return fmt.Sprintf("%d sources, %d owned classes, classpath %s", len(m.Sources), len(m.Classes), strings.TrimSpace(m.Classpath))
}
