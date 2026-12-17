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

func loadFrozenPublicModule(a *api, dir string, level int, profile, label, namespace string) ([]string, error) {
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-%s.sha256", level, profile))
	if err != nil {
		return nil, err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return nil, err
	}
	load := func(name string) (*api, error) {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return leeAPI(f)
	}
	src, err := load(profile + "-current.txt")
	if err != nil {
		return nil, err
	}
	public, err := load(profile + "-public-oracle.txt")
	if err != nil {
		return nil, err
	}
	if agregaModuloPublicoFijado(a, src, public, namespace) == 0 {
		return nil, fmt.Errorf("ninguna clase pública nueva de %s", label)
	}
	var notices []string
	for _, file := range []string{"-framework-license.bp", "-soong-license.bp", "-license.txt"} {
		notices = append(notices, filepath.Join(dir, profile+file))
	}
	return notices, nil
}

// Keep declarations from source only. The frozen public API is exclusively
// an allowlist, never a generator input for members or class metadata.
func agregaModuloPublicoFijado(dst, src, public *api, namespace string) int {
	n := 0
	for _, key := range src.orden {
		c := src.clases[key]
		p := public.clases[key]
		if !strings.HasPrefix(key, namespace) || dst.clases[key] != nil || p == nil ||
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
