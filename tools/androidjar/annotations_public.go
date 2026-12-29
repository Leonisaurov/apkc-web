package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type metaAnotacionAndroid struct {
	retention  string
	target     []string
	deprecated bool
	documented bool
}

var (
	anotacionFuente   = regexp.MustCompile(`(?m)^@Target\(\{([A-Z_, ]+)\}\)\s+@Retention\(RetentionPolicy\.([A-Z_]+)\)\s+public @interface (\w+) \{$`)
	anotacionElemento = regexp.MustCompile(`(?m)^    ([A-Za-z0-9_.$\[\]]+) (\w+)\(\);$`)
	anotacionOraculo  = regexp.MustCompile(`(?m)^  @java\.lang\.annotation\.Target\(\{([^}]+)\}\) @java\.lang\.annotation\.Retention\(java\.lang\.annotation\.RetentionPolicy\.([A-Z_]+)\) public @interface (\w+) \{$`)
)

var deprecatedAPI34Declaration = regexp.MustCompile(`(?m)^  @java\.lang\.annotation\.Documented @java\.lang\.annotation\.Retention\(java\.lang\.annotation\.RetentionPolicy\.([A-Z_]+)\) @java\.lang\.annotation\.Target\(\{([^}]+)\}\) public @interface Deprecated \{$`)

func applyDeprecatedAPI34Metadata(a *api, public string) error {
	if a == nil || a.clases["java.lang.Deprecated"] == nil {
		return fmt.Errorf("falta java.lang.Deprecated en la API pública")
	}
	matches := deprecatedAPI34Declaration.FindAllStringSubmatch(public, -1)
	if len(matches) != 1 || matches[0][1] != "RUNTIME" {
		return fmt.Errorf("declaración pública @Deprecated ausente o no única")
	}
	var targets []string
	for _, raw := range strings.Split(matches[0][2], ",") {
		target, ok := strings.CutPrefix(strings.TrimSpace(raw), "java.lang.annotation.ElementType.")
		if !ok || target == "" || slices.Contains(targets, target) {
			return fmt.Errorf("target público @Deprecated inválido: %q", raw)
		}
		targets = append(targets, target)
	}
	wantTargets := []string{"CONSTRUCTOR", "FIELD", "LOCAL_VARIABLE", "METHOD", "PACKAGE", "MODULE", "PARAMETER", "TYPE"}
	if !slices.Equal(targets, wantTargets) {
		return fmt.Errorf("targets públicos @Deprecated cambiaron: %v", targets)
	}
	c := a.clases["java.lang.Deprecated"]
	if !c.esAnotacion || !c.esInterfaz || c.metaAnotacion != nil || len(c.campos) != 0 || len(c.metodos) != 2 ||
		(len(c.interfaces) != 0 && !slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"})) {
		return fmt.Errorf("forma API de java.lang.Deprecated no reconocida")
	}
	defaults := map[string]string{}
	for _, m := range c.metodos {
		defaults[m.nombre] = m.annotationDefault
	}
	if defaults["forRemoval"] != "false" || defaults["since"] != `""` || len(defaults) != 2 {
		return fmt.Errorf("defaults API de java.lang.Deprecated no coinciden: %v", defaults)
	}
	if len(c.interfaces) == 0 {
		c.interfaces = []string{"java/lang/annotation/Annotation"}
	}
	c.metaAnotacion = &metaAnotacionAndroid{retention: "RUNTIME", target: targets, documented: true}
	return nil
}

func loadDeprecatedAPI34Metadata(a *api, dir string, level int) error {
	if level != 34 {
		return fmt.Errorf("metadatos de @Deprecated fijados solo para API34")
	}
	data, err := os.ReadFile(filepath.Join(dir, "libcore-current.txt"))
	if err != nil {
		return err
	}
	return applyDeprecatedAPI34Metadata(a, string(data))
}

func loadPublicAnnotations(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("el perfil de anotaciones Android solo se admite en API 27 y 28")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-annotations.sha256", level))
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(manifest)); err != nil {
		return err
	}
	oracle, err := os.ReadFile(filepath.Join(dir, "annotations-public-oracle.txt"))
	if err != nil {
		return err
	}
	allowed, err := leeAPI(strings.NewReader(string(oracle)))
	if err != nil {
		return err
	}
	for _, name := range []string{"SuppressLint", "TargetApi"} {
		input, err := os.ReadFile(filepath.Join(dir, name+".java"))
		if err != nil {
			return err
		}
		raw := string(input)
		matches := anotacionFuente.FindAllStringSubmatch(raw, -1)
		elements := anotacionElemento.FindAllStringSubmatch(raw, -1)
		if len(matches) != 1 || matches[0][3] != name || len(elements) != 1 ||
			strings.Count(raw, " * Licensed under the Apache License, Version 2.0") != 1 ||
			!strings.Contains(raw, "\npackage android.annotation;\n") ||
			!strings.Contains(raw, "\nimport java.lang.annotation.Retention;\n") ||
			!strings.Contains(raw, "\nimport java.lang.annotation.RetentionPolicy;\n") ||
			!strings.Contains(raw, "\nimport java.lang.annotation.Target;\n") {
			return fmt.Errorf("forma de anotación no reconocida: %s", name)
		}
		sourceMeta := metaAnotacionAndroid{retention: matches[0][2]}
		for _, t := range strings.Split(matches[0][1], ",") {
			t = strings.TrimSpace(t)
			if !strings.Contains(raw, "\nimport static java.lang.annotation.ElementType."+t+";\n") ||
				slices.Contains(sourceMeta.target, t) {
				return fmt.Errorf("destino de anotación no reconocido: %s", t)
			}
			sourceMeta.target = append(sourceMeta.target, t)
		}
		// Counts and structural match prevent admitting implicit defaults or
		// meta-annotation values that differ from the frozen release public API.
		var frozenMeta *metaAnotacionAndroid
		for _, m := range anotacionOraculo.FindAllStringSubmatch(string(oracle), -1) {
			if m[3] != name {
				continue
			}
			if frozenMeta != nil {
				return fmt.Errorf("metadatos repetidos: %s", name)
			}
			frozenMeta = &metaAnotacionAndroid{retention: m[2]}
			for _, t := range strings.Split(m[1], ",") {
				t, ok := strings.CutPrefix(strings.TrimSpace(t), "java.lang.annotation.ElementType.")
				if !ok {
					return fmt.Errorf("destino de inventario inválido: %s", name)
				}
				frozenMeta.target = append(frozenMeta.target, t)
			}
		}
		if frozenMeta == nil || sourceMeta.retention != frozenMeta.retention ||
			!slices.Equal(sourceMeta.target, frozenMeta.target) {
			return fmt.Errorf("metadatos no coinciden con la API pública fijada: %s", name)
		}
		key := "android.annotation." + name
		c, p := a.clases[key], allowed.clases[key]
		candidate := &apiClase{}
		if err := interpretaMetodo(candidate, "public abstract "+elements[0][1]+" "+elements[0][2]+"()", a.clases); err != nil {
			return err
		}
		if c == nil || c.esAnotacion || c.esInterfaz || len(c.metodos) != 0 || len(c.campos) != 0 ||
			!slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"}) ||
			p == nil || !p.esAnotacion || len(p.metodos) != 1 || len(p.campos) != 0 ||
			candidate.metodos[0].nombre != p.metodos[0].nombre || candidate.metodos[0].desc != p.metodos[0].desc ||
			candidate.metodos[0].access != p.metodos[0].access || p.metodos[0].signature != "" {
			return fmt.Errorf("elemento de anotación no coincide con la API pública fijada: %s", name)
		}
		// The old Doclava placeholder was a class and attracted a synthetic
		// constructor. The real annotation interface has no constructor.
		c.access = 0x2601
		c.esInterfaz, c.esAnotacion = true, true
		c.metodos = candidate.metodos
		c.metaAnotacion = &sourceMeta
	}
	return nil
}

func atributosMetaAnotacion(pool *poolBuilder, m *metaAnotacionAndroid) []byte {
	u := func(s string) []byte { return u2be(uint16(pool.utf8(s))) }
	enum := func(out []byte, descriptor, value string) []byte {
		out = append(out, 'e')
		out = append(out, u(descriptor)...)
		return append(out, u(value)...)
	}
	n := uint16(2)
	if m.deprecated {
		n++
	}
	if m.documented {
		n++
	}
	body := u2be(n)
	body = append(body, u("Ljava/lang/annotation/Retention;")...)
	body = append(body, u2be(1)...)
	body = append(body, u("value")...)
	body = enum(body, "Ljava/lang/annotation/RetentionPolicy;", m.retention)
	body = append(body, u("Ljava/lang/annotation/Target;")...)
	body = append(body, u2be(1)...)
	body = append(body, u("value")...)
	body = append(body, '[')
	body = append(body, u2be(uint16(len(m.target)))...)
	for _, target := range m.target {
		body = enum(body, "Ljava/lang/annotation/ElementType;", target)
	}
	if m.deprecated {
		body = append(body, u("Ljava/lang/Deprecated;")...)
		body = append(body, u2be(0)...)
	}
	if m.documented {
		body = append(body, u("Ljava/lang/annotation/Documented;")...)
		body = append(body, u2be(0)...)
	}
	return attr(pool, "RuntimeVisibleAnnotations", body)
}
