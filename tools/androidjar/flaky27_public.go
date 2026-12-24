package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func proyectaFlaky27(a *api, dir string, level int) error {
	if level != 27 {
		return fmt.Errorf("FlakyTest solo fijado para API27")
	}
	man, err := aospFijado.ReadFile("aosp/27-flaky27.sha256")
	if err != nil {
		return err
	}
	if err := verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	read := func(n string) (string, error) { b, e := os.ReadFile(filepath.Join(dir, n)); return string(b), e }
	src, err := read("FlakyTest.java")
	if err != nil {
		return err
	}
	raw, err := read("flaky27-public-oracle.txt")
	if err != nil {
		return err
	}
	if !strings.Contains(src, "\npackage android.test;\n") ||
		!strings.Contains(src, "Licensed under the Apache License") ||
		!strings.Contains(src, "\n@Deprecated\n@Target(ElementType.METHOD)\n@Retention(RetentionPolicy.RUNTIME)\npublic @interface FlakyTest {\n") ||
		strings.Count(src, "\n    int tolerance() default 1;\n") != 1 ||
		!strings.Contains(raw, "\n  @Deprecated @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.RUNTIME) @java.lang.annotation.Target({java.lang.annotation.ElementType.METHOD}) public @interface FlakyTest {\n    method public abstract int tolerance() default 1;\n  }\n") {
		return fmt.Errorf("FlakyTest fuente e inventario no concordantes")
	}
	pub, err := leeAPI(strings.NewReader(raw))
	if err != nil {
		return err
	}
	const key = "android.test.FlakyTest"
	c, p := a.clases[key], pub.clases[key]
	if c == nil || p == nil || c.esInterfaz || c.esAnotacion || len(c.campos) != 0 || len(c.metodos) != 0 ||
		!slices.Equal(c.interfaces, []string{"java/lang/annotation/Annotation"}) || !p.esAnotacion || len(p.metodos) != 1 {
		return fmt.Errorf("FlakyTest clase inesperada")
	}
	m := p.metodos[0]
	if m.nombre != "tolerance" || m.desc != "()I" || m.access != 0x401 {
		return fmt.Errorf("FlakyTest descriptor inesperado")
	}
	c.access = 0x2601
	c.esInterfaz, c.esAnotacion = true, true
	c.metaAnotacion = &metaAnotacionAndroid{retention: "RUNTIME", target: []string{"METHOD"}, deprecated: true}
	c.metodos = append(c.metodos, &apiMetodo{nombre: m.nombre, desc: m.desc, access: m.access, annotationDefault: "1"})
	return nil
}
