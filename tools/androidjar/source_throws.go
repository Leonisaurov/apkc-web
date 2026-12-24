package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"apkc-web/androidjar/signaturemeta"
)

// Keep unrelated suffixes (annotation defaults) unchanged.
func varsThrowsConstructor(resto string, base map[string]string) map[string]string {
	_, scope := quitaGenericosDeMetodoConVars(resto)
	return mergeVarsD18(base, scope)
}

func sufijoThrows(s string) string {
	s = strings.TrimSpace(s)
	if s == "throws" || strings.HasPrefix(s, "throws ") || strings.HasPrefix(s, "throws\t") {
		return s
	}
	return ""
}

var nombreThrows = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*(\.[A-Za-z_$][A-Za-z0-9_$]*)*$`)
var tipoParamThrows = regexp.MustCompile(`L([A-Za-z0-9_$/]+)<`)

func resolverThrowsNominal(c *apiClase, tipo string, vars map[string]string, todas map[string]*apiClase) (string, error) {
	tipo = strings.TrimSpace(tipo)
	seen := map[string]bool{}
	for vars[tipo] != "" {
		if seen[tipo] {
			return "", fmt.Errorf("cota throws cíclica %s", tipo)
		}
		seen[tipo] = true
		tipo = strings.TrimSpace(vars[tipo])
	}
	if !nombreThrows.MatchString(tipo) {
		return "", fmt.Errorf("tipo throws no nominal %q", tipo)
	}
	candidates := map[string]bool{}
	add := func(n string) {
		if x := todas[n]; x != nil {
			candidates[x.interno] = true
		}
	}
	add(tipo)
	if !strings.Contains(tipo, ".") {
		pkg := c.interno
		if i := strings.LastIndexByte(pkg, '/'); i >= 0 {
			add(strings.ReplaceAll(pkg[:i], "/", ".") + "." + tipo)
		}
		for owner := c.nombre; todas[owner] != nil; {
			add(owner + "." + tipo)
			i := strings.LastIndexByte(owner, '.')
			if i < 0 {
				break
			}
			owner = owner[:i]
		}
		add("java.lang." + tipo)
	}
	if len(candidates) != 1 {
		return "", fmt.Errorf("tipo throws no resuelto o ambiguo %s", tipo)
	}
	for n := range candidates {
		return n, nil
	}
	panic("unreachable")
}

func sourceThrowsThrowable(n string, internas map[string]*apiClase) bool {
	visitados := map[string]bool{}
	for n != "" && !visitados[n] {
		c := internas[n]
		if c == nil {
			return false
		}
		if n == "java/lang/Throwable" {
			return true
		}
		visitados[n] = true
		n = c.super
	}
	return false
}

type sourceThrowsEdit struct {
	method     *apiMetodo
	exceptions []string
	signature  string
}

// Opt-in historical profile only; resolve after the complete graph exists,
// and stage all edits before modifying one method. Generic signatures use
// the stricter existing extractor, never the legacy erased descriptor guess.
func preparaSourceThrows(path string, seleccion []*apiClase, todas map[string]*apiClase) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	report, err := signaturemeta.Extract([]signaturemeta.Input{{Name: "current.txt", Reader: f}})
	if err != nil {
		return 0, 0, err
	}
	generic := map[string]signaturemeta.Method{}
	for _, x := range report.Methods {
		generic[x.Owner+"\x00"+x.Name+x.Descriptor] = x
	}
	internas := map[string]*apiClase{}
	for _, c := range seleccion {
		if internas[c.interno] != nil {
			return 0, 0, fmt.Errorf("owner throws duplicado %s", c.interno)
		}
		internas[c.interno] = c
	}
	var edits []sourceThrowsEdit
	withheld := 0
	for _, c := range seleccion {
		for _, m := range c.metodos {
			if m.throwsText == "" || m.access&5 == 0 {
				continue
			}
			var ex []string
			var variables []string
			for _, raw := range strings.Split(strings.TrimSpace(strings.TrimPrefix(m.throwsText, "throws")), ",") {
				t := strings.TrimSpace(raw)
				name, e := resolverThrowsNominal(c, t, m.throwsVars, todas)
				if e != nil || !sourceThrowsThrowable(name, internas) || slices.Contains(ex, name) {
					return 0, 0, fmt.Errorf("%s.%s%s: throws inválido %q: %v", c.interno, m.nombre, m.desc, t, e)
				}
				ex = append(ex, name)
				if _, exists := m.throwsVars[t]; exists {
					variables = append(variables, t)
				}
			}
			if len(m.exceptions) > 0 && !slices.Equal(m.exceptions, ex) {
				return 0, 0, fmt.Errorf("Exceptions existente en conflicto %s.%s", c.interno, m.nombre)
			}
			var sig string
			if len(variables) > 0 {
				x, ok := generic[c.interno+"\x00"+m.nombre+m.desc]
				good := ok && x.OwnerSignature == c.classSignature && len(x.Enclosing) == 0
				for _, v := range variables {
					good = good && strings.Contains(x.Signature, "^T"+v+";")
				}
				for _, ref := range x.References {
					good = good && internas[ref] != nil
				}
				for _, match := range tipoParamThrows.FindAllStringSubmatch(x.Signature, -1) {
					target := internas[match[1]]
					good = good && target != nil && target.classSignature != ""
				}
				// Never publish only erased Throwable for a generic declaration
				// with unavailable Signature/owner prerequisites.
				if !good {
					withheld++
					continue
				}
				if m.signature != "" && m.signature != x.Signature {
					return 0, 0, fmt.Errorf("Signature existente en conflicto %s.%s", c.interno, m.nombre)
				}
				sig = x.Signature
			}
			edits = append(edits, sourceThrowsEdit{m, ex, sig})
		}
	}
	for _, e := range edits {
		e.method.exceptions = e.exceptions
		e.method.sourceThrowsApplied = true
		if e.signature != "" {
			e.method.signature = e.signature
		}
	}
	return len(edits), withheld, nil
}
