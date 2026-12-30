package main

// Minimal ownership state for files emitted by the Go Java compiler. It deliberately records
// only the emitter's source ownership and class bytes hash: the richer Java ABI manifest remains
// opt-in because it reparses every class and serves the experimental selective compiler.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const goJavaOutputsVersion = 1
const goJavaOutputsName = ".apkc-go-outputs.json"

type goJavaOwnedClass struct {
	Source string `json:"source"`
	SHA256 string `json:"sha256"`
}

type goJavaOwnedOutputs struct {
	Version int                         `json:"version"`
	Classes map[string]goJavaOwnedClass `json:"classes"`
}

type goJavaOutputPlan struct {
	Manifest goJavaOwnedOutputs
	Remove   []string
}

func goJavaOutputDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func goJavaOutputPath(name string) bool {
	if name == "" || filepath.IsAbs(name) || filepath.ToSlash(filepath.Clean(filepath.FromSlash(name))) != name {
		return false
	}
	if name == ".." || strings.HasPrefix(name, "../") || !strings.HasSuffix(name, ".class") {
		return false
	}
	return true
}

func readGoJavaOwnedOutputs(classDir string) (goJavaOwnedOutputs, error) {
	path := filepath.Join(classDir, goJavaOutputsName)
	b, err := os.ReadFile(path)
	if err != nil {
		return goJavaOwnedOutputs{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var m goJavaOwnedOutputs
	if err := dec.Decode(&m); err != nil {
		return goJavaOwnedOutputs{}, fmt.Errorf("read Go Java ownership %s: %w", path, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return goJavaOwnedOutputs{}, fmt.Errorf("read Go Java ownership %s: trailing data", path)
	}
	if m.Version != goJavaOutputsVersion || m.Classes == nil {
		return goJavaOwnedOutputs{}, fmt.Errorf("read Go Java ownership %s: unsupported schema", path)
	}
	for name, c := range m.Classes {
		if !goJavaOutputPath(name) || c.Source == "" || !validManifestHash(c.SHA256) {
			return goJavaOwnedOutputs{}, fmt.Errorf("read Go Java ownership %s: invalid class record %q", path, name)
		}
	}
	return m, nil
}

func buildGoJavaOwnedOutputs(sources []fuenteJava, emitted []claseEmitida) (goJavaOwnedOutputs, error) {
	owners := make(map[string]struct{}, len(sources))
	for _, f := range sources {
		if f.nombre == "" {
			return goJavaOwnedOutputs{}, errors.New("Go Java ownership: source without path")
		}
		owners[f.nombre] = struct{}{}
	}
	m := goJavaOwnedOutputs{Version: goJavaOutputsVersion, Classes: make(map[string]goJavaOwnedClass, len(emitted))}
	for _, c := range emitted {
		if c.fuente == "" {
			return goJavaOwnedOutputs{}, fmt.Errorf("Go Java ownership: class %s has no emitter owner", c.interno)
		}
		if _, ok := owners[c.fuente]; !ok {
			return goJavaOwnedOutputs{}, fmt.Errorf("Go Java ownership: class %s has unknown owner %q", c.interno, c.fuente)
		}
		name := filepath.ToSlash(filepath.Join(filepath.FromSlash(c.interno) + ".class"))
		if !goJavaOutputPath(name) {
			return goJavaOwnedOutputs{}, fmt.Errorf("Go Java ownership: invalid emitted output %q", name)
		}
		if _, duplicate := m.Classes[name]; duplicate {
			return goJavaOwnedOutputs{}, fmt.Errorf("Go Java ownership: duplicate emitted output %q", name)
		}
		m.Classes[name] = goJavaOwnedClass{Source: c.fuente, SHA256: goJavaOutputDigest(c.datos)}
	}
	return m, nil
}

// planGoJavaOwnedOutputs identifies only old Go-owned outputs that disappeared from the actual
// emitter result. A stale file is deletable only if its current bytes still match the prior
// ownership record; unknown or edited files remain untouched and stop the build before writes.
func planGoJavaOwnedOutputs(classDir string, sources []fuenteJava, emitted []claseEmitida) (goJavaOutputPlan, error) {
	next, err := buildGoJavaOwnedOutputs(sources, emitted)
	if err != nil {
		return goJavaOutputPlan{}, err
	}
	prior, err := readGoJavaOwnedOutputs(classDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return goJavaOutputPlan{}, fmt.Errorf("Go Java output ownership is not trusted: %w", err)
	}
	known := err == nil
	var files []string
	if walkErr := filepath.WalkDir(classDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) && path == classDir {
				return nil
			}
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".class" {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("Go Java output ownership: refusing class symlink %s", path)
		}
		rel, relErr := filepath.Rel(classDir, path)
		if relErr != nil {
			return relErr
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	}); walkErr != nil {
		return goJavaOutputPlan{}, fmt.Errorf("scan Go Java outputs: %w", walkErr)
	}
	sort.Strings(files)

	remove := []string{}
	for _, name := range files {
		if _, current := next.Classes[name]; current {
			continue
		}
		old, owned := prior.Classes[name]
		if !known {
			return goJavaOutputPlan{}, fmt.Errorf("Go Java output ownership is missing for existing class %s; refusing to delete or bless it", name)
		}
		if !owned {
			// A class that was never emitted by this compiler is foreign output. Keep it; it is
			// covered by the normal full output roster but is never a candidate for deletion.
			continue
		}
		path := filepath.Join(classDir, filepath.FromSlash(name))
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return goJavaOutputPlan{}, fmt.Errorf("read stale Go Java output %s: %w", name, readErr)
		}
		if goJavaOutputDigest(data) != old.SHA256 {
			return goJavaOutputPlan{}, fmt.Errorf("stale Go Java output %s changed since its ownership record; refusing to remove it", name)
		}
		remove = append(remove, name)
	}
	return goJavaOutputPlan{Manifest: next, Remove: remove}, nil
}

func applyGoJavaOutputPlan(classDir string, plan goJavaOutputPlan) error {
	for _, name := range plan.Remove {
		if err := os.Remove(filepath.Join(classDir, filepath.FromSlash(name))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove stale Go Java output %s: %w", name, err)
		}
	}
	b, err := json.Marshal(plan.Manifest)
	if err != nil {
		return fmt.Errorf("encode Go Java ownership: %w", err)
	}
	b = append(b, '\n')
	path := filepath.Join(classDir, goJavaOutputsName)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("write Go Java ownership temporary: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace Go Java ownership: %w", err)
	}
	return nil
}

func validGoJavaOwnedOutputs(classDir string) bool {
	m, err := readGoJavaOwnedOutputs(classDir)
	if err != nil || len(m.Classes) == 0 {
		return false
	}
	for name, owned := range m.Classes {
		b, err := os.ReadFile(filepath.Join(classDir, filepath.FromSlash(name)))
		if err != nil || goJavaOutputDigest(b) != owned.SHA256 {
			return false
		}
	}
	return true
}
