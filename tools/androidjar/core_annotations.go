package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var api34CoreAnnotationDecl = regexp.MustCompile(`(?m)^  (.+) public @interface (Documented|Inherited|Retention|Target) \{$`)

// Apply the annotation metadata which is part of API 34's pinned libcore API
// inventory. The generator needs the metadata of these meta-annotations when
// emitting user annotation declarations; otherwise @Retention(RUNTIME) itself
// is written as invisible metadata and the resulting annotation defaults to
// CLASS when inspected by a JVM.
func applyAPI34CoreAnnotationMetadata(a *api, public string) error {
	if a == nil {
		return fmt.Errorf("API ausente al validar anotaciones estándar")
	}
	want := map[string]struct {
		documented bool
		method     string
		desc       string
	}{
		"Documented": {true, "", ""},
		"Inherited":  {true, "", ""},
		"Retention":  {true, "value", "()Ljava/lang/annotation/RetentionPolicy;"},
		"Target":     {true, "value", "()[Ljava/lang/annotation/ElementType;"},
	}
	seen := map[string]bool{}
	for _, match := range api34CoreAnnotationDecl.FindAllStringSubmatch(public, -1) {
		prefix, name := match[1], match[2]
		expect, ok := want[name]
		if !ok || seen[name] {
			return fmt.Errorf("declaración estándar repetida o inesperada: %s", name)
		}
		if !strings.Contains(prefix, "@java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME)") ||
			!strings.Contains(prefix, "@java.lang.annotation.Target(java.lang.annotation.ElementType.ANNOTATION_TYPE)") ||
			strings.Contains(prefix, "@java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.CLASS)") ||
			strings.Contains(prefix, "@java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.SOURCE)") ||
			(strings.Contains(prefix, "@java.lang.annotation.Documented") != expect.documented) {
			return fmt.Errorf("metadatos públicos inesperados para java.lang.annotation.%s", name)
		}
		key := "java.lang.annotation." + name
		c := a.clases[key]
		if c == nil || !c.esAnotacion || !c.esInterfaz || len(c.campos) != 0 ||
			(len(c.interfaces) != 0 && !slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"})) {
			return fmt.Errorf("forma API inesperada para %s: clase=%+v", key, c)
		}
		if len(c.interfaces) == 0 {
			c.interfaces = []string{"java/lang/annotation/Annotation"}
		}
		if expect.method == "" {
			if len(c.metodos) != 0 {
				return fmt.Errorf("métodos inesperados para %s", key)
			}
		} else if len(c.metodos) != 1 || c.metodos[0].nombre != expect.method || c.metodos[0].desc != expect.desc {
			return fmt.Errorf("elemento público inesperado para %s", key)
		}
		c.metaAnotacion = &metaAnotacionAndroid{
			retention: "RUNTIME", target: []string{"ANNOTATION_TYPE"}, documented: expect.documented,
		}
		seen[name] = true
	}
	if len(seen) != len(want) {
		return fmt.Errorf("faltan declaraciones estándar: se vieron %v", seen)
	}
	return nil
}
