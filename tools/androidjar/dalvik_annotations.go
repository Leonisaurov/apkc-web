package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var dalvikAnnotationSource = regexp.MustCompile(`(?ms)^@Retention\(RetentionPolicy\.(\w+)\)\n@Target\(\{ (ElementType\.\w+) \}\)\n@Deprecated\npublic @interface (\w+) \{\n(.*?)^\}`)
var dalvikAnnotationPublic = regexp.MustCompile(`(?ms)^  @Deprecated @java\.lang\.annotation\.Retention\(java\.lang\.annotation\.RetentionPolicy\.(\w+)\) @java\.lang\.annotation\.Target\(\{(java\.lang\.annotation\.ElementType\.\w+)\}\) public @interface (TestTarget(?:Class)?) \{\n(.*?)^  \}`)
var dalvikAnnotationMember = regexp.MustCompile(`^(String|Class<\?>(?:\[\])?) (\w+)\(\)(?: default (""|\{\}))?;$`)

func loadDalvikPublicAnnotations(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("las anotaciones Dalvik verificadas solo se admiten en API 27 y 28")
	}
	m, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-dalvik-annotations.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(m)); err != nil {
		return err
	}
	read := func(name string) (string, error) {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		return string(raw), err
	}
	frozen, err := read("dalvik-public-oracle.txt")
	if err != nil {
		return err
	}
	// Scope same-named entries to the actual declared Dalvik package.
	_, dalvik, ok := strings.Cut(frozen, "\npackage dalvik.annotation {\n")
	if !ok {
		return fmt.Errorf("el inventario público no contiene dalvik.annotation")
	}
	dalvik, _, _ = strings.Cut(dalvik, "\n}\n")
	refs := map[string][]string{}
	for _, p := range dalvikAnnotationPublic.FindAllStringSubmatch(dalvik, -1) {
		if refs[p[3]] != nil {
			return fmt.Errorf("anotación pública Dalvik repetida: %s", p[3])
		}
		refs[p[3]] = p
	}
	for _, name := range []string{"TestTarget", "TestTargetClass"} {
		source, err := read(name + ".java")
		if err != nil {
			return err
		}
		src, ref := dalvikAnnotationSource.FindStringSubmatch(source), refs[name]
		if !strings.Contains(source, "Licensed under the Apache License, Version 2.0") ||
			!strings.Contains(source, "\npackage dalvik.annotation;\n") || src == nil || ref == nil ||
			src[3] != name || src[1] != ref[1] || "java.lang.annotation."+src[2] != ref[2] {
			return fmt.Errorf("la anotación Dalvik no coincide con su declaración pública: %s", name)
		}
		parse := func(body, prefix string) (map[string]string, error) {
			out := map[string]string{}
			for _, line := range strings.Split(body, "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "/**") || strings.HasPrefix(line, "*") {
					continue
				}
				decl, ok := strings.CutPrefix(line, prefix)
				el := dalvikAnnotationMember.FindStringSubmatch(decl)
				if !ok || el == nil || out[el[2]] != "" {
					return nil, fmt.Errorf("elemento Dalvik no reconocido: %q", line)
				}
				out[el[2]] = decl
			}
			return out, nil
		}
		srcElements, err := parse(src[4], "")
		if err != nil {
			return err
		}
		refElements, err := parse(ref[4], "method public abstract ")
		if err != nil {
			return err
		}
		need := 1
		if name == "TestTarget" {
			need = 3
		}
		c := a.clases["dalvik.annotation."+name]
		if c == nil || c.esInterfaz || c.esAnotacion || len(c.campos) != 0 || len(c.metodos) != 0 ||
			!slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"}) ||
			len(srcElements) != need || len(refElements) != need {
			return fmt.Errorf("base o inventario inesperado de %s", name)
		}
		for _, key := range []string{"conceptName", "methodArgs", "methodName", "value"} {
			decl, ok := srcElements[key]
			if !ok {
				continue
			}
			if decl != refElements[key] {
				return fmt.Errorf("elemento público Dalvik no coincide: %s.%s", name, key)
			}
			el := dalvikAnnotationMember.FindStringSubmatch(decl)
			before := len(c.metodos)
			if err := interpretaMetodo(c, "public abstract "+el[1]+" "+el[2]+"()", a.clases); err != nil {
				return err
			}
			if len(c.metodos) != before+1 {
				return fmt.Errorf("no se obtuvo el descriptor de %s.%s", name, key)
			}
			method := c.metodos[before]
			switch method.desc {
			case "()Ljava/lang/String;":
				if el[3] != `""` {
					return fmt.Errorf("predeterminado de texto Dalvik inesperado")
				}
			case "()[Ljava/lang/Class;":
				if el[3] != "{}" {
					return fmt.Errorf("predeterminado de arreglo Dalvik inesperado")
				}
				method.signature = "()[Ljava/lang/Class<*>;"
			case "()Ljava/lang/Class;":
				if el[3] != "" {
					return fmt.Errorf("predeterminado de clase Dalvik inesperado")
				}
				method.signature = "()Ljava/lang/Class<*>;"
			default:
				return fmt.Errorf("descriptor Dalvik fuera del alcance: %q", method.desc)
			}
			method.annotationDefault = el[3]
		}
		if len(c.metodos) != need {
			return fmt.Errorf("elementos Dalvik faltantes en %s", name)
		}
		c.access = 0x2601
		c.esInterfaz, c.esAnotacion = true, true
		c.metaAnotacion = &metaAnotacionAndroid{retention: src[1], target: []string{strings.TrimPrefix(src[2], "ElementType.")}, deprecated: true}
	}
	return nil
}
