package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var jdkAnnotationHeader = regexp.MustCompile(`(?m)^public @interface (\w+) \{$`)
var jdkAnnotationRetention = regexp.MustCompile(`(?m)^@Retention\(RetentionPolicy\.([A-Z_]+)\)$`)
var jdkAnnotationTarget = regexp.MustCompile(`(?m)^@Target\(([^\n]+)\)$`)
var jdkAnnotationElement = regexp.MustCompile(`(?m)^    ([A-Za-z0-9_.$\[\]<>? ]+) value\(\);$`)

func loadJDKAnnotations27(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("anotaciones estándar fijadas solo para API27/28")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-jdkannotations27.sha256", level))
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(manifest)); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "jdkannotations27-public-oracle.txt"))
	if err != nil {
		return err
	}
	public, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	normalizeTargets := func(s string) []string {
		s = strings.Trim(s, "{}")
		var out []string
		for _, v := range strings.Split(s, ",") {
			v = strings.TrimSpace(v)
			v = strings.TrimPrefix(v, "java.lang.annotation.")
			v = strings.TrimPrefix(v, "ElementType.")
			out = append(out, v)
		}
		return out
	}
	for _, item := range []struct{ name, pkg, sourceType, publicType, signature string }{
		{"SuppressWarnings", "java.lang", "String[]", "String[]", ""},
		{"Repeatable", "java.lang.annotation", "Class<? extends Annotation>", "Class<? extends java.lang.annotation.Annotation>", "()Ljava/lang/Class<+Ljava/lang/annotation/Annotation;>;"},
		{"Retention", "java.lang.annotation", "RetentionPolicy", "java.lang.annotation.RetentionPolicy", ""},
		{"Target", "java.lang.annotation", "ElementType[]", "java.lang.annotation.ElementType[]", ""},
		{"Documented", "java.lang.annotation", "", "", ""},
		{"Inherited", "java.lang.annotation", "", "", ""},
	} {
		input, err := os.ReadFile(filepath.Join(dir, item.name+".java"))
		if err != nil {
			return err
		}
		src := string(input)
		h, r, t := jdkAnnotationHeader.FindStringSubmatch(src), jdkAnnotationRetention.FindStringSubmatch(src), jdkAnnotationTarget.FindStringSubmatch(src)
		if h == nil || h[1] != item.name || r == nil || t == nil || !strings.Contains(src, "\npackage "+item.pkg+";\n") || !strings.Contains(src, "Classpath") {
			return fmt.Errorf("fuente de anotación no reconocida: %s", item.name)
		}
		_, pkg, ok := strings.Cut(string(raw), "\npackage "+item.pkg+" {\n")
		if !ok {
			return fmt.Errorf("paquete ausente")
		}
		pkg, _, _ = strings.Cut(pkg, "\n}\n")
		pattern := regexp.MustCompile(`(?m)^  (.+) public @interface ` + item.name + ` \{$`)
		ph := pattern.FindStringSubmatch(pkg)
		if ph == nil {
			return fmt.Errorf("cabecera pública ausente: %s", item.name)
		}
		doc := strings.Contains(src, "\n@Documented\n")
		pubDoc := strings.Contains(ph[1], "@java.lang.annotation.Documented")
		pubRetention := regexp.MustCompile(`@java\.lang\.annotation\.Retention\(java\.lang\.annotation\.RetentionPolicy\.([A-Z_]+)\)`).FindStringSubmatch(ph[1])
		pubTarget := regexp.MustCompile(`@java\.lang\.annotation\.Target\(([^)]+)\)`).FindStringSubmatch(ph[1])
		if pubRetention == nil || pubTarget == nil || pubRetention[1] != r[1] || !slices.Equal(normalizeTargets(t[1]), normalizeTargets(pubTarget[1])) || doc != pubDoc {
			return fmt.Errorf("metadatos no concordantes: %s", item.name)
		}
		key := item.pkg + "." + item.name
		c, p := a.clases[key], public.clases[key]
		if c == nil || p == nil || c.esInterfaz || c.esAnotacion || len(c.campos) != 0 || len(c.metodos) != 0 || !slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"}) || !p.esAnotacion || len(p.campos) != 0 {
			return fmt.Errorf("clase de anotación inesperada: %s", item.name)
		}
		elements := jdkAnnotationElement.FindAllStringSubmatch(src, -1)
		if item.sourceType == "" {
			if len(elements) != 0 || len(p.metodos) != 0 {
				return fmt.Errorf("elemento inesperado")
			}
		} else {
			if len(elements) != 1 || elements[0][1] != item.sourceType || len(p.metodos) != 1 || !strings.Contains(pkg, "method public abstract "+item.publicType+" value();") {
				return fmt.Errorf("elemento no concordante: %s", item.name)
			}
			if err := interpretaMetodo(c, "public abstract "+item.publicType+" value()", a.clases); err != nil {
				return err
			}
			m := c.metodos[0]
			if m.nombre != p.metodos[0].nombre || m.desc != p.metodos[0].desc || m.access != p.metodos[0].access {
				return fmt.Errorf("descriptor no concordante: %s", item.name)
			}
			m.signature = item.signature
		}
		c.access = 0x2601
		c.esInterfaz = true
		c.esAnotacion = true
		c.metaAnotacion = &metaAnotacionAndroid{retention: r[1], target: normalizeTargets(t[1]), documented: doc}
	}
	return nil
}
