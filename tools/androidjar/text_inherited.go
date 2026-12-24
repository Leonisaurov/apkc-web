package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const textAOSP28Revision = "6549309f6c473b792ec62d1aebadec62bcf07827"

func loadTextInherited28(a *api, directory string, level int) error {
	if level != 28 {
		return fmt.Errorf("la proyección pública de texto está fijada solo para API 28")
	}
	manifest, err := aospFijado.ReadFile("aosp/28-text-inherited.sha256")
	if err != nil {
		return err
	}
	if err := verificaFuentes(directory, string(manifest)); err != nil {
		return err
	}
	lee := func(name string) (string, error) {
		b, e := os.ReadFile(filepath.Join(directory, name+".java"))
		return string(b), e
	}
	parent, err := lee("SpannableStringInternal")
	if err != nil {
		return err
	}
	const pkg = "android.text."
	if a.clases[pkg+"SpannableStringInternal"] != nil || !strings.Contains(parent, "class SpannableStringInternal") {
		return fmt.Errorf("la base interna de texto no debe emitirse")
	}
	type member struct {
		name, desc, source, signature string
		flags                         uint16
	}
	const spansDesc = "(IILjava/lang/Class;)[Ljava/lang/Object;"
	const spansSig = "<T:Ljava/lang/Object;>(IILjava/lang/Class<TT;>;)[TT;"
	members := []member{
		{"length", "()I", "public final int length()", "", 0x11},
		{"charAt", "(I)C", "public final char charAt(", "", 0x11},
		{"toString", "()Ljava/lang/String;", "public final String toString()", "", 0x11},
		{"getChars", "(II[CI)V", "public final void getChars(", "", 0x11},
		{"getSpanStart", "(Ljava/lang/Object;)I", "public int getSpanStart(", "", 1},
		{"getSpanEnd", "(Ljava/lang/Object;)I", "public int getSpanEnd(", "", 1},
		{"getSpanFlags", "(Ljava/lang/Object;)I", "public int getSpanFlags(", "", 1},
		{"nextSpanTransition", "(IILjava/lang/Class;)I", "public int nextSpanTransition(", "", 1},
		{"getSpans", spansDesc, "public <T> T[] getSpans(", spansSig, 1},
	}
	for _, m := range members {
		if strings.Count(parent, m.source) != 1 {
			return fmt.Errorf("declaración Android de texto inesperada: %s", m.name)
		}
	}
	if !strings.Contains(parent, "Class<T> kind") {
		return fmt.Errorf("tipo genérico de getSpans no comprobado")
	}
	spannedSrc, err := lee("Spanned")
	if err != nil {
		return err
	}
	spanned := a.clases[pkg+"Spanned"]
	if spanned == nil || !spanned.esInterfaz || !strings.Contains(spannedSrc, "<T> T[] getSpans(") ||
		!strings.Contains(spannedSrc, "Class<T> type") {
		return fmt.Errorf("interfaz pública Spanned no coincide")
	}
	var spans *apiMetodo
	for _, m := range spanned.metodos {
		if m.nombre == "getSpans" && m.desc == spansDesc {
			if spans != nil || m.signature != "" || m.access&1 == 0 {
				return fmt.Errorf("firma original de Spanned.getSpans no coincide")
			}
			spans = m
		}
	}
	if spans == nil {
		return fmt.Errorf("falta Spanned.getSpans en el catálogo original")
	}
	var leaves []*apiClase
	for _, name := range []string{"SpannableString", "SpannedString"} {
		source, err := lee(name)
		if err != nil {
			return err
		}
		c := a.clases[pkg+name]
		if c == nil || c.esInterfaz || c.access&1 == 0 ||
			!strings.Contains(strings.Join(strings.Fields(source), " "), "class "+name+" extends SpannableStringInternal") {
			return fmt.Errorf("clase de texto inesperada: %s", name)
		}
		for _, m := range members {
			for _, original := range c.metodos {
				if original.nombre == m.name && original.desc == m.desc {
					return fmt.Errorf("miembro de texto ya declarado: %s.%s", name, m.name)
				}
			}
		}
		leaves = append(leaves, c)
	}
	// Se conserva Object[] en el descriptor JVM por borrado de tipos, y el
	// atributo Signature suministra T[] y Class<T> al compilador Java.
	spans.signature = spansSig
	for _, c := range leaves {
		for _, m := range members {
			c.metodos = append(c.metodos, &apiMetodo{nombre: m.name, desc: m.desc, signature: m.signature, access: m.flags})
		}
	}
	return nil
}
