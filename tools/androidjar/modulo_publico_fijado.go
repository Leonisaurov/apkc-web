package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func loadHealthPublic(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("HealthFitness solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModuleFilesResolved(a, dir, level, "health", "HealthFitness", len(completa) > 0 && completa[0],
		[]string{"-current.txt"}, []string{"-framework-license.bp", "-soong-license.bp", "-license.txt"}, "android.health.")
}

func loadWifi35Public(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 35 {
		return nil, fmt.Errorf("el perfil de Wi-Fi de Android 15 solo se admite en API 35")
	}
	return loadFrozenPublicModuleFilesResolved(a, dir, level, "wifi35", "Wi-Fi", len(completa) > 0 && completa[0],
		[]string{"-current.txt"}, []string{"-framework-license.bp", "-soong-license.bp", "-license.txt"}, "android.net.wifi.")
}

func loadConnectivity34Public(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 34 {
		return nil, fmt.Errorf("el perfil de Connectivity de Android 14 solo se admite en API 34")
	}
	return loadConnectivityFrozen(a, dir, level, "conn34", completa...)
}

func loadConnectivity35Public(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 35 {
		return nil, fmt.Errorf("el perfil de Connectivity de Android 15 solo se admite en API 35")
	}
	return loadConnectivityFrozen(a, dir, level, "conn35", completa...)
}

func loadConnectivityFrozen(a *api, dir string, level int, perfil string, completa ...bool) ([]string, error) {
	return loadFrozenPublicModuleFilesResolved(a, dir, level, perfil, "Connectivity", len(completa) > 0 && completa[0],
		[]string{"-current.txt", "-t-current.txt"}, []string{"-framework-license.bp", "-framework-t-license.bp", "-soong-license.bp", "-license.txt"},
		"android.net.", "android.app.usage.")
}

func loadMediaProviderActual(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("MediaProvider actual solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModuleFilesResolved(a, dir, level, "provider", "MediaProvider", len(completa) > 0 && completa[0],
		[]string{"-current.txt"}, []string{"-framework-license.bp", "-soong-license.bp", "-license.txt"}, "android.provider.")
}

func loadLocationPublic(a *api, dir string, level int, completa ...bool) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("Location solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModuleFilesResolved(a, dir, level, "location", "Location", len(completa) > 0 && completa[0],
		[]string{"-current.txt"}, []string{"-framework-license.bp", "-base-license.bp", "-NOTICE"}, "android.location.")
}

func loadAppPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("RoleManager y SDK Runtime solo se admiten en API 34 y 35")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "app", "RoleManager y SDK Runtime",
		[]string{"-role-current.txt", "-sandbox-current.txt"}, []string{"-role-license.bp", "-sandbox-license.bp", "-soong-license.bp", "-license.txt"},
		"android.app.role.", "android.app.sdksandbox.")
}

func loadAdServicesPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("AdServices solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModule(a, dir, level, "adservices", "AdServices", "android.adservices.")
}

func loadODPPublic(a *api, dir string, level int) ([]string, error) {
	if level != 35 {
		return nil, fmt.Errorf("OnDevicePersonalization solo se admite en API 35")
	}
	return loadFrozenPublicModule(a, dir, level, "odp", "OnDevicePersonalization", "android.adservices.ondevicepersonalization.")
}

func loadExtraAPITypesPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("los tipos adicionales solo se admiten en API 34 y 35")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "extraapitypes", "Tipos públicos adicionales",
		[]string{"-ike-current.txt", "-ssl-current.txt"},
		[]string{"-ike-license.bp", "-soong-license.bp", "-license.txt", "-ssl-license.bp", "-ssl-LICENSE", "-ssl-NOTICE", "-ssl-licenses-LICENSE.harmony.txt", "-ssl-licenses-LICENSE.netty.txt"},
		"android.net.eap.", "android.net.ipsec.ike.", "android.net.ssl.")
}

func loadRemainingTypesPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("los tipos públicos de plataforma solo se admiten en API 34 y 35")
	}
	decls := []string{"-devicelock-current.txt"}
	notices := []string{"-devicelock-license.bp", "-soong-license.bp", "-license.txt"}
	names := []string{"android.devicelock."}
	if level == 35 {
		decls = append(decls, "-profiling-current.txt")
		notices = append(notices, "-profiling-license.bp")
		names = append(names, "android.os.Profiling")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "platformtypes", "Tipos públicos de plataforma", decls, notices, names...)
}

func loadPlatformActualPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("las utilidades de plataforma actuales solo se admiten en API 34 y 35")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "platformactual", "Utilidades públicas de plataforma",
		[]string{"-graphics-current.txt", "-stats-current.txt", "-extensions-current.txt"},
		[]string{"-graphics-license.bp", "-graphics-NOTICE", "-stats-license.bp", "-extensions-license.bp", "-soong-license.bp", "-license.txt"},
		"android.graphics.ColorMatrix", "android.os.ext.SdkExtensions", "android.util.StatsLog")
}

func loadPDFPublic(a *api, dir string, level int) ([]string, error) {
	if level != 35 {
		return nil, fmt.Errorf("PDF actual solo se admite en API 35")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "pdf35", "PDF público",
		[]string{"-current.txt", "-v-current.txt"}, []string{"-framework-license.bp", "-framework-v-license.bp", "-soong-license.bp", "-license.txt"}, "android.graphics.pdf.")
}

func loadMediaActualPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("Media actual solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModule(a, dir, level, "mediaactual", "Media público", "android.media.")
}

func loadNFCActualPublic(a *api, dir string, level int) ([]string, error) {
	if level != 34 && level != 35 {
		return nil, fmt.Errorf("NFC actual solo se admite en API 34 y 35")
	}
	return loadFrozenPublicModuleFiles(a, dir, level, "nfcactual", "NFC público",
		[]string{"-current.txt"}, []string{"-framework-license.bp", "-base-license.bp", "-NOTICE"}, "android.nfc.")
}

func loadFrozenPublicModule(a *api, dir string, level int, profile, label, namespace string) ([]string, error) {
	return loadFrozenPublicModuleFiles(a, dir, level, profile, label, []string{"-current.txt"},
		[]string{"-framework-license.bp", "-soong-license.bp", "-license.txt"}, namespace)
}

func loadFrozenPublicModuleFiles(a *api, dir string, level int, profile, label string, decls, attribution []string, namespaces ...string) ([]string, error) {
	return loadFrozenPublicModuleFilesResolved(a, dir, level, profile, label, false, decls, attribution, namespaces...)
}

func loadFrozenPublicModuleFilesResolved(a *api, dir string, level int, profile, label string, complete bool, decls, attribution []string, namespaces ...string) ([]string, error) {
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
	if !complete && (profile == "app" || profile == "adservices" || profile == "odp" || profile == "nfcactual" || profile == "mediaactual" || profile == "pdf35" || profile == "platformactual" || profile == "platformtypes" || profile == "extraapitypes") {
		resuelveDescriptoresModulo(src, a)
	}
	public := &api{clases: map[string]*apiClase{}}
	if err := load(public, profile+"-public-oracle.txt"); err != nil {
		return nil, err
	}
	added := agregaModuloPublicoFijado(a, src, public, namespaces...)
	if complete {
		for k, orig := range src.clases {
			c := *orig
			c.campos = make([]*apiCampo, 0, len(orig.campos))
			c.metodos = make([]*apiMetodo, 0, len(orig.metodos))
			for _, f := range orig.campos {
				copy := *f
				c.campos = append(c.campos, &copy)
			}
			for _, m := range orig.metodos {
				copy := *m
				c.metodos = append(c.metodos, &copy)
			}
			src.clases[k] = &c
		}
		resuelveDescriptoresModulo(src, a)
		agregaMiembrosPublicosFijados(a, src, public, namespaces...)
	}
	if added == 0 {
		return nil, fmt.Errorf("ninguna clase pública nueva de %s", label)
	}
	var notices []string
	for _, file := range attribution {
		notices = append(notices, filepath.Join(dir, profile+file))
	}
	return notices, nil
}

// Some modular signatures use unqualified java.lang names. Normalize source
// descriptors against the already-built API; never consult the oracle here.
func resuelveDescriptoresModulo(src, base *api) {
	for _, c := range src.clases {
		for _, f := range c.campos {
			f.desc = arreglaDescriptor(f.desc, base.clases)
		}
		for _, m := range c.metodos {
			m.desc = arreglaDescriptor(m.desc, base.clases)
		}
	}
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

// Existing declarations are never replaced. Only append new source members
// matching the public inventory exactly; avoid a duplicate field name or
// method parameter list with conflicting return type.
func agregaMiembrosPublicosFijados(dst, src, public *api, namespaces ...string) int {
	n := 0
	for _, key := range src.orden {
		c, p, d := src.clases[key], public.clases[key], dst.clases[key]
		if !slices.ContainsFunc(namespaces, func(ns string) bool { return strings.HasPrefix(key, ns) }) || p == nil || d == nil ||
			c.interno != p.interno || c.super != p.super || !slices.Equal(c.interfaces, p.interfaces) ||
			c.access != p.access || c.innerAccess != p.innerAccess ||
			d.interno != c.interno || d.super != c.super || !slices.Equal(d.interfaces, c.interfaces) ||
			d.access != c.access || d.innerAccess != c.innerAccess {
			continue
		}
		for _, f := range c.campos {
			if f.access&5 == 0 || slices.ContainsFunc(d.campos, func(df *apiCampo) bool { return df.nombre == f.nombre }) {
				continue
			}
			for _, pf := range p.campos {
				if f.nombre == pf.nombre && f.desc == pf.desc && f.access == pf.access && f.tieneVal == pf.tieneVal && f.valor == pf.valor {
					d.campos = append(d.campos, f)
					n++
					break
				}
			}
		}
		for _, m := range c.metodos {
			params, _, valid := strings.Cut(m.desc, ")")
			if !valid || m.access&5 == 0 || slices.ContainsFunc(d.metodos, func(dm *apiMetodo) bool {
				dp, _, ok := strings.Cut(dm.desc, ")")
				return ok && dm.nombre == m.nombre && dp == params
			}) {
				continue
			}
			for _, pm := range p.metodos {
				if m.nombre == pm.nombre && m.desc == pm.desc && m.access == pm.access && m.signature == pm.signature && slices.Equal(m.exceptions, pm.exceptions) {
					d.metodos = append(d.metodos, m)
					n++
					break
				}
			}
		}
	}
	return n
}

// Wi-Fi is read before Connectivity. Retry exact source declarations once the
// latter's public nested types are known, without changing earlier members.
func completaWifi35DespuesDeConnectivity(a *api, dir string) error {
	man, err := aospFijado.ReadFile("aosp/35-wifi35.sha256")
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	load := func(name string) (*api, error) {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return leeAPI(f)
	}
	src, err := load("wifi35-current.txt")
	if err != nil {
		return err
	}
	pub, err := load("wifi35-public-oracle.txt")
	if err != nil {
		return err
	}
	resuelveDescriptoresModulo(src, a)
	agregaMiembrosPublicosFijados(a, src, pub, "android.net.wifi.")
	return nil
}

// Correct one descriptor proven by independently pinned source and public
// inventory. Refuse changing a real existing binary type or any metadata.
func corrigeDescriptorAnidado(a, src, pub *api, key, method string) error {
	d, c, p := a.clases[key], src.clases[key], pub.clases[key]
	if d == nil || c == nil || p == nil || d.interno != c.interno || c.interno != p.interno {
		return fmt.Errorf("clase de corrección no concordante")
	}
	matches := 0
	var target *apiMetodo
	var replacement string
	for _, s := range c.metodos {
		if s.nombre != method {
			continue
		}
		fixed := arreglaDescriptor(s.desc, a.clases)
		if fixed == s.desc {
			continue
		}
		for _, pm := range p.metodos {
			if pm.nombre != s.nombre || pm.desc != fixed || pm.access != s.access || pm.signature != s.signature || !slices.Equal(pm.exceptions, s.exceptions) {
				continue
			}
			for _, old := range d.metodos {
				if old.nombre != s.nombre || old.desc != s.desc || old.access != s.access || old.signature != s.signature || !slices.Equal(old.exceptions, s.exceptions) {
					continue
				}
				if slices.ContainsFunc(d.metodos, func(m *apiMetodo) bool { return m.nombre == s.nombre && m.desc == fixed }) {
					return fmt.Errorf("el descriptor correcto ya existe")
				}
				// The changed type must be a real nested class present in the
				// catalog, not a substitute guessed from the inventory.
				oldParams, oldReturn, ok := strings.Cut(old.desc, ")")
				newParams, newReturn, ok2 := strings.Cut(fixed, ")")
				if !ok || !ok2 || oldParams != newParams || !strings.Contains(newReturn, "$") || strings.ReplaceAll(newReturn, "$", "/") != oldReturn {
					return fmt.Errorf("la corrección no es un retorno anidado")
				}
				typeName := strings.TrimSuffix(strings.TrimPrefix(newReturn, "L"), ";")
				typeKey := strings.ReplaceAll(strings.ReplaceAll(typeName, "/", "."), "$", ".")
				if t := a.clases[typeKey]; t == nil || t.interno != typeName {
					return fmt.Errorf("tipo anidado ausente")
				}
				target, replacement = old, fixed
				matches++
			}
		}
	}
	if matches != 1 {
		return fmt.Errorf("se esperaba una única corrección de descriptor, obtenidas %d", matches)
	}
	target.desc = replacement
	return nil
}

func corrigeWifi34(a *api, baseDir, connDir string) error {
	for _, input := range [][2]string{{baseDir, "aosp/34.sha256"}, {connDir, "aosp/34-conn34.sha256"}} {
		man, err := aospFijado.ReadFile(input[1])
		if err != nil {
			return err
		}
		if err := verificaFuentes(input[0], string(man)); err != nil {
			return err
		}
	}
	load := func(path string) (*api, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return leeAPI(f)
	}
	src, err := load(filepath.Join(baseDir, "wifi-current.txt"))
	if err != nil {
		return err
	}
	pub, err := load(filepath.Join(connDir, "conn34-public-oracle.txt"))
	if err != nil {
		return err
	}
	return corrigeDescriptorAnidado(a, src, pub, "android.net.wifi.WifiInfo", "getDetailedStateOf")
}
