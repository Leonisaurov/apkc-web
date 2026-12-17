package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var legacy27Import = regexp.MustCompile(`(?m)^import ([\w.]+)\.([A-Za-z_$][\w$]*);$`)
var legacy27Identifier = regexp.MustCompile(`[A-Za-z_$][\w$]*`)
var legacy27Leaf = regexp.MustCompile(`(?m)^public (?:final )?class (\w+)\s+extends\s+(\w+)\b`)

func loadLegacy27Public(dst *api, dir string, level int) error {
	if level != 27 {
		return fmt.Errorf("la proyección pública NFC/texto de Android 8.1 solo se admite en API 27")
	}
	man, err := aospFijado.ReadFile("aosp/27-legacy27.sha256")
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	load := func(name string) (string, error) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		return string(b), err
	}
	f, err := os.Open(filepath.Join(dir, "legacy27-public-oracle.txt"))
	if err != nil {
		return err
	}
	defer f.Close()
	public, err := leeAPI(f)
	if err != nil {
		return err
	}

	type group struct {
		prefix, pkg, parent string
		additions           int
	}
	for _, g := range []group{
		{"nfc-", "android.nfc.tech.", "BasicTagTechnology", 40},
		{"text-", "android.text.", "SpannableStringInternal", 17},
	} {
		root, err := load(g.prefix + g.parent + ".java")
		if err != nil {
			return err
		}
		inherited, err := publicLegacy27Methods(root, dst.clases)
		if err != nil {
			return err
		}
		parent := dst.clases[g.pkg+g.parent]
		if parent == nil || len(inherited) == 0 {
			return fmt.Errorf("base histórica de %s ausente", g.parent)
		}
		added := 0
		for _, line := range strings.Split(strings.TrimSpace(string(man)), "\n") {
			exact := strings.Fields(line)
			if len(exact) != 2 {
				return fmt.Errorf("manifiesto legado inválido")
			}
			file := exact[1]
			if !strings.HasPrefix(file, g.prefix) {
				continue
			}
			source, err := load(file)
			if err != nil {
				return err
			}
			leaf := legacy27Leaf.FindStringSubmatch(source)
			if leaf == nil || leaf[2] != g.parent {
				continue
			}
			key := g.pkg + leaf[1]
			c, frozen := dst.clases[key], public.clases[key]
			if c == nil || c.super != parent.interno || frozen == nil {
				return fmt.Errorf("subclase histórica no coincide: %s", key)
			}
			direct, err := publicLegacy27Methods(source, dst.clases)
			if err != nil {
				return err
			}
			for _, method := range inherited {
				if legacy27Method(c.metodos, method) != nil ||
					legacy27Method(direct, method) != nil ||
					legacy27Method(frozen.metodos, method) == nil {
					continue
				}
				c.metodos = append(c.metodos, method)
				added++
			}
		}
		if added != g.additions {
			return fmt.Errorf("proyección inesperada para %s: %d declaraciones", g.parent, added)
		}
	}

	// Historic Doclava erased generics in the interface declaration. Restore
	// signatures from the exact, separately pinned public interface only.
	source, err := load("text-Spanned.java")
	if err != nil {
		return err
	}
	actualMethods, err := publicLegacy27Methods(source, dst.clases)
	if err != nil {
		return err
	}
	c := dst.clases["android.text.Spanned"]
	p := public.clases["android.text.Spanned"]
	if c == nil || p == nil || !c.esInterfaz || !p.esInterfaz {
		return fmt.Errorf("interfaz pública Spanned no coincide")
	}
	generic := 0
	for _, m := range actualMethods {
		old := legacy27Method(c.metodos, m)
		if old != nil && old.signature == "" && m.signature != "" && legacy27Method(p.metodos, m) != nil {
			old.signature = m.signature
			generic++
		}
	}
	if generic != 1 {
		return fmt.Errorf("proyección inesperada de firmas genéricas de Spanned: %d", generic)
	}
	return nil
}

func legacy27Method(methods []*apiMetodo, m *apiMetodo) *apiMetodo {
	for _, x := range methods {
		if x.access&1 != 0 && x.nombre == m.nombre && x.desc == m.desc {
			return x
		}
	}
	return nil
}

// Parse just the top-level, one-line public method headers in the hash-pinned
// AOSP source files. The release oracle only authorizes existing descriptors.
func publicLegacy27Methods(source string, classes map[string]*apiClase) ([]*apiMetodo, error) {
	imports := map[string]string{}
	for _, parts := range legacy27Import.FindAllStringSubmatch(source, -1) {
		imports[parts[2]] = parts[1] + "." + parts[2]
	}
	qualify := func(in string) string {
		return legacy27Identifier.ReplaceAllStringFunc(in, func(s string) string {
			if explicit := imports[s]; explicit != "" {
				return explicit
			}
			return s
		})
	}
	c := &apiClase{}
	for _, line := range strings.Split(source, "\n") {
		if !strings.HasPrefix(line, "    public ") {
			continue
		}
		header := strings.TrimSpace(line)
		if !strings.HasSuffix(header, "{") && !strings.HasSuffix(header, ";") {
			continue
		}
		header = strings.TrimSpace(header[:len(header)-1])
		left := strings.IndexByte(header, '(')
		if left < 0 || strings.Contains(header[:left], "=") {
			continue
		}
		right := cierreParentesis(header, left)
		if right < 0 {
			return nil, fmt.Errorf("cabecera pública histórica inválida: %q", header)
		}
		var params []string
		for _, p := range parteLista(header[left+1 : right]) {
			if strings.TrimSpace(p) == "" && strings.TrimSpace(header[left+1:right]) == "" {
				continue
			}
			name, typ := ultimaPalabra(p)
			if typ == "" || legacy27Identifier.FindString(name) != name {
				return nil, fmt.Errorf("parámetro histórico no reconocido: %q", p)
			}
			params = append(params, qualify(typ))
		}
		methodHeader := qualify(header[:left]) + "(" + strings.Join(params, ",") + ")"
		// Constructors on public leaf classes are deliberately not projected.
		_, body := separaMods(methodHeader[:strings.IndexByte(methodHeader, '(')])
		if !strings.Contains(body, " ") {
			continue
		}
		if err := interpretaMetodo(c, methodHeader, classes); err != nil {
			return nil, err
		}
		m := c.metodos[len(c.metodos)-1]
		if m.signature == "" {
			m.signature = legacy27GenericSignature(body, params, classes)
		}
		suffix := strings.TrimSpace(header[right+1:])
		if suffix != "" {
			types, ok := strings.CutPrefix(suffix, "throws ")
			if !ok {
				return nil, fmt.Errorf("sufijo de método histórico no reconocido: %q", suffix)
			}
			for _, x := range parteLista(types) {
				m.exceptions = append(m.exceptions, internoDe(qualify(strings.TrimSpace(x)), classes))
			}
		}
	}
	return c.metodos, nil
}

// The historical spans declaration has one type variable and one Class<T>
// parameter. Preserve that exact form without broadening the default emitter.
func legacy27GenericSignature(head string, params []string, classes map[string]*apiClase) string {
	method, vars := quitaGenericosDeMetodoConVars(head)
	if len(vars) != 1 {
		return ""
	}
	_, ret := ultimaPalabra(method)
	params = append([]string(nil), params...)
	pos := -1
	var variable string
	for v := range vars {
		variable = v
	}
	for i, p := range params {
		if p != "Class<"+variable+">" && p != "java.lang.Class<"+variable+">" {
			continue
		}
		if pos >= 0 {
			return ""
		}
		pos = i
		params[i] = "java.lang.Class"
	}
	if pos < 0 {
		return ""
	}
	sig := methodSignatureD18(ret, strings.Join(params, ","), classes, vars)
	const erased = "Ljava/lang/Class;"
	if strings.Count(sig, erased) != 1 {
		return ""
	}
	return strings.Replace(sig, erased, "Ljava/lang/Class<T"+variable+";>;", 1)
}
