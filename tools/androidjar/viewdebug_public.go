package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var viewdebugSource = regexp.MustCompile(`(?ms)^    @Target\(\{ ([A-Za-z0-9_., ]+) \}\)\n    @Retention\(RetentionPolicy\.([A-Z_]+)\)\n    public @interface (\w+) \{\n(.*?)^    \}`)
var viewdebugFrozen = regexp.MustCompile(`(?ms)^  @java\.lang\.annotation\.Target\(\{([^}]+)\}\) @java\.lang\.annotation\.Retention\(java\.lang\.annotation\.RetentionPolicy\.([A-Z_]+)\) public static @interface ViewDebug\.(\w+) \{\n(.*?)^  \}`)
var viewdebugMethod = regexp.MustCompile(`^([A-Za-z0-9_.$\[\]]+) (\w+)\(\)(?: default (.+))?;$`)

func viewdebugTargets(s, prefix string) ([]string, error) {
	var out []string
	for _, tok := range strings.Split(s, ",") {
		name, ok := strings.CutPrefix(strings.TrimSpace(tok), prefix)
		if !ok || name == "" || slices.Contains(out, name) {
			return nil, fmt.Errorf("destino ViewDebug no reconocido: %q", tok)
		}
		out = append(out, name)
	}
	return out, nil
}

func loadViewDebugPublic(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("ViewDebug público solo se admite en API 27 y 28")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-viewdebug.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(manifest)); err != nil {
		return err
	}
	source, err := os.ReadFile(filepath.Join(dir, "ViewDebug.java"))
	if err != nil {
		return err
	}
	frozen, err := os.ReadFile(filepath.Join(dir, "viewdebug-public-oracle.txt"))
	if err != nil {
		return err
	}
	if !strings.Contains(string(source), "\npackage android.view;\n") ||
		!strings.Contains(string(source), "Licensed under the Apache License, Version 2.0") ||
		!strings.Contains(string(source), "\nimport java.lang.annotation.ElementType;\n") ||
		!strings.Contains(string(source), "\nimport java.lang.annotation.RetentionPolicy;\n") {
		return fmt.Errorf("fuente ViewDebug no reconocida")
	}
	orig, pub := viewdebugSource.FindAllStringSubmatch(string(source), -1), viewdebugFrozen.FindAllStringSubmatch(string(frozen), -1)
	if len(orig) != 4 || len(pub) != 4 {
		return fmt.Errorf("inventario de anotaciones ViewDebug inesperado")
	}
	public := map[string][]string{}
	for _, p := range pub {
		if public[p[3]] != nil {
			return fmt.Errorf("anotación pública repetida")
		}
		public[p[3]] = p
	}
	qualify := func(typ string) string {
		base := strings.TrimSuffix(typ, "[]")
		if a.clases["android.view.ViewDebug."+base] != nil {
			return strings.Replace(typ, base, "android.view.ViewDebug."+base, 1)
		}
		return typ
	}
	elements := 0
	for _, src := range orig {
		name := src[3]
		ref, ok := public[name]
		if !ok {
			return fmt.Errorf("falta anotación pública %s", name)
		}
		delete(public, name)
		st, err := viewdebugTargets(src[1], "ElementType.")
		if err != nil {
			return err
		}
		rt, err := viewdebugTargets(ref[1], "java.lang.annotation.ElementType.")
		if err != nil {
			return err
		}
		if src[2] != ref[2] || !slices.Equal(st, rt) {
			return fmt.Errorf("metadatos ViewDebug no coinciden para %s", name)
		}
		mk := func(t string) (*apiMetodo, error) {
			m := viewdebugMethod.FindStringSubmatch(t)
			if m == nil {
				return nil, fmt.Errorf("elemento ViewDebug inesperado: %q", t)
			}
			tmp := &apiClase{}
			if err := interpretaMetodo(tmp, "public abstract "+qualify(m[1])+" "+m[2]+"()", a.clases); err != nil {
				return nil, err
			}
			e := tmp.metodos[0]
			value := strings.TrimSpace(m[3])
			switch value {
			case "":
			case "false", "true":
				if e.desc != "()Z" {
					return nil, fmt.Errorf("predeterminado booleano incorrecto")
				}
				e.annotationDefault = value
			case `""`:
				if e.desc != "()Ljava/lang/String;" {
					return nil, fmt.Errorf("predeterminado de texto incorrecto")
				}
				e.annotationDefault = value
			default:
				if strings.Join(strings.Fields(value), "") != "{}" || !strings.HasPrefix(e.desc, "()[") {
					return nil, fmt.Errorf("predeterminado ViewDebug no reconocido: %q", value)
				}
				e.annotationDefault = "{}"
			}
			return e, nil
		}
		reference := map[string]*apiMetodo{}
		for _, line := range strings.Split(ref[4], "\n") {
			v := strings.TrimSpace(line)
			if v == "" {
				continue
			}
			header, ok := strings.CutPrefix(v, "method public abstract ")
			if !ok {
				return fmt.Errorf("elemento de inventario inesperado")
			}
			m, err := mk(header)
			if err != nil {
				return err
			}
			if reference[m.nombre] != nil {
				return fmt.Errorf("elemento de inventario repetido")
			}
			reference[m.nombre] = m
		}
		c := a.clases["android.view.ViewDebug."+name]
		if c == nil || c.esInterfaz || c.esAnotacion || len(c.campos) != 0 || len(c.metodos) != 0 ||
			!slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"}) || c.innerAccess&8 == 0 {
			return fmt.Errorf("clase base anotación ViewDebug no coincide: %s", name)
		}
		for _, line := range strings.Split(src[4], "\n") {
			if !strings.HasPrefix(line, "        ") || !viewdebugMethod.MatchString(strings.TrimSpace(line)) {
				continue
			}
			m, err := mk(strings.TrimSpace(line))
			if err != nil {
				return err
			}
			expected := reference[m.nombre]
			if expected == nil || m.desc != expected.desc || m.annotationDefault != expected.annotationDefault {
				return fmt.Errorf("elemento ViewDebug no coincide: %s.%s", name, m.nombre)
			}
			delete(reference, m.nombre)
			c.metodos = append(c.metodos, m)
			elements++
		}
		if len(reference) != 0 {
			return fmt.Errorf("faltan elementos desde la fuente: %s", name)
		}
		c.access, c.innerAccess = 0x2601, 0x2609
		c.esInterfaz, c.esAnotacion = true, true
		c.metaAnotacion = &metaAnotacionAndroid{retention: src[2], target: st}
	}
	if len(public) != 0 || elements != 16 {
		return fmt.Errorf("cantidad de elementos de ViewDebug no coincide")
	}
	return nil
}

// Only the forms present in the pinned public annotation sources are admitted.
func attrAnnotationDefault(pool *poolBuilder, value string) []byte {
	var body []byte
	switch value {
	case "false", "true":
		n := int32(0)
		if value == "true" {
			n = 1
		}
		body = append([]byte{'Z'}, u2be(uint16(pool.entero(n)))...)
	case `""`:
		body = append([]byte{'s'}, u2be(uint16(pool.utf8("")))...)
	case "{}":
		body = append([]byte{'['}, u2be(0)...)
	default:
		n, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return nil
		}
		body = append([]byte{'I'}, u2be(uint16(pool.entero(int32(n))))...)
	}
	return attr(pool, "AnnotationDefault", body)
}
