package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func loadHealthPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("HealthFitness solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModule(a, dir, level, "health", "HealthFitness", "android.health.")
}

func loadWifi35Public(a *api, dir string, level int) ([]string, error) {
	if level != 35 {
		return nil, fmt.Errorf("el perfil de Wi-Fi de Android 15 solo se admite en API 35")
	}
	return loadFrozenPublicModule(a, dir, level, "wifi35", "Wi-Fi", "android.net.wifi.")
}

func loadConnectivity34Public(a *api, dir string, level int) ([]string, error) {
	if level != 34 {
		return nil, fmt.Errorf("el perfil de Connectivity de Android 14 solo se admite en API 34")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "conn34", "Connectivity",
		[]string{"-current.txt", "-t-current.txt"}, []string{"-framework-license.bp", "-framework-t-license.bp", "-soong-license.bp", "-license.txt"},
		"android.net.", "android.app.usage.")
}

func loadFrozenPublicModule(a *api, dir string, level int, profile, label, namespace string) ([]string, error) {
	return loadFrozenPublicModuleFiles(a, dir, level, profile, label, []string{"-current.txt"},
		[]string{"-framework-license.bp", "-soong-license.bp", "-license.txt"}, namespace)
}

func loadFrozenPublicModuleFiles(a *api, dir string, level int, profile, label string, decls, attribution []string, namespaces ...string) ([]string, error) {
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-%s.sha256", level, profile))
	if err != nil {
		return nil, err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return nil, err
	}
	load := func(out *api, name string) error {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		defer f.Close()
		return leeAPIEn(f, out)
	}
	src := &api{clases: map[string]*apiClase{}}
	for _, file := range decls {
		if err := load(src, profile+file); err != nil {
			return nil, err
		}
	}
	public := &api{clases: map[string]*apiClase{}}
	if err := load(public, profile+"-public-oracle.txt"); err != nil {
		return nil, err
	}
	if agregaModuloPublicoFijado(a, src, public, namespaces...) == 0 {
		return nil, fmt.Errorf("ninguna clase pública nueva de %s", label)
	}
	var notices []string
	for _, file := range attribution {
		notices = append(notices, filepath.Join(dir, profile+file))
	}
	return notices, nil
}

// Keep declarations from source only. The frozen public API is exclusively
// an allowlist, never a generator input for members or class metadata.
func agregaModuloPublicoFijado(dst, src, public *api, namespaces ...string) int {
	n := 0
	for _, key := range src.orden {
		c := src.clases[key]
		p := public.clases[key]
		inScope := slices.ContainsFunc(namespaces, func(ns string) bool { return strings.HasPrefix(key, ns) })
		if !inScope || dst.clases[key] != nil || p == nil ||
			c.interno != p.interno || c.super != p.super || !slices.Equal(c.interfaces, p.interfaces) ||
			c.access != p.access || c.innerAccess != p.innerAccess {
			continue
		}
		// Never emit an inner declaration without its parent.
		if i := strings.LastIndex(key, "."); strings.Contains(c.interno, "$") && dst.clases[key[:i]] == nil {
			continue
		}
		matched := *c
		matched.campos = nil
		matched.metodos = nil
		matched.soloConstructoresDeclarados = true
		for _, f := range c.campos {
			if f.access&5 == 0 {
				continue
			}
			for _, pf := range p.campos {
				if f.nombre == pf.nombre && f.desc == pf.desc && f.access == pf.access && f.tieneVal == pf.tieneVal && f.valor == pf.valor {
					matched.campos = append(matched.campos, f)
					break
				}
			}
		}
		for _, m := range c.metodos {
			if m.access&5 == 0 {
				continue
			}
			for _, pm := range p.metodos {
				if m.nombre == pm.nombre && m.desc == pm.desc && m.access == pm.access && m.signature == pm.signature && slices.Equal(m.exceptions, pm.exceptions) {
					matched.metodos = append(matched.metodos, m)
					break
				}
			}
		}
		dst.clases[key] = &matched
		dst.orden = append(dst.orden, key)
		n++
	}
	return n
}
