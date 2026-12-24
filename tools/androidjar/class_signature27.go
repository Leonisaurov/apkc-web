package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Scope: a single source-confirmed type parameter, not a claim of general
// generic class signature support.
func restauraClassGenerica27(a *api, baseDir, annotationDir string, level int) error {
	for _, input := range [][2]string{{baseDir, fmt.Sprintf("aosp/%d.sha256", level)}, {annotationDir, fmt.Sprintf("aosp/%d-jdkannotations27.sha256", level)}} {
		manifest, err := aospFijado.ReadFile(input[1])
		if err != nil {
			return err
		}
		if err := verificaFuentes(input[0], string(manifest)); err != nil {
			return err
		}
	}
	src, err := os.ReadFile(filepath.Join(baseDir, "current.txt"))
	if err != nil {
		return err
	}
	pub, err := os.ReadFile(filepath.Join(annotationDir, "jdkannotations27-public-oracle.txt"))
	if err != nil {
		return err
	}
	const header = "  public final class Class<T> implements java.lang.reflect.AnnotatedElement java.lang.reflect.GenericDeclaration java.io.Serializable java.lang.reflect.Type {"
	for _, r := range []string{string(src), string(pub)} {
		_, pkg, ok := strings.Cut(r, "\npackage java.lang {\n")
		if !ok {
			return fmt.Errorf("paquete java.lang ausente")
		}
		pkg, _, _ = strings.Cut(pkg, "\n}\n")
		if strings.Count(pkg, "\n"+header+"\n") != 1 {
			return fmt.Errorf("declaración Class<T> no concordante")
		}
	}
	c := a.clases["java.lang.Class"]
	if c == nil || c.interno != "java/lang/Class" || c.esInterfaz || len(c.vars) != 1 || c.vars["T"] != "java.lang.Object" ||
		!slices.Equal(c.interfaces, []string{"java/lang/reflect/AnnotatedElement", "java/lang/reflect/GenericDeclaration", "java/io/Serializable", "java/lang/reflect/Type"}) ||
		(c.super != "" && c.super != "java/lang/Object") {
		return fmt.Errorf("modelo Class<T> no concordante")
	}
	c.classSignature = "<T:Ljava/lang/Object;>Ljava/lang/Object;"
	for _, i := range c.interfaces {
		c.classSignature += "L" + i + ";"
	}
	return nil
}
