package main

import (
	"apkc-web/androidjar/signaturemeta"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var enumCodeComments = regexp.MustCompile(`(?s)/\*.*?\*/|(?m://[^\n]*)`)
var enumSimpleName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// Only no-argument, no-constant-body declarations with no explicit
// constructor are admitted by this proof. Other enum forms need more evidence.
func pruebaEnumSimple(src, simple string) ([]string, error) {
	code := enumCodeComments.ReplaceAllString(src, "")
	header := regexp.MustCompile(`\benum\s+` + regexp.QuoteMeta(simple) + `\s*(?:implements\s+[A-Za-z0-9_.,\s]+)?\s*\{`)
	loc := header.FindAllStringIndex(code, -1)
	if len(loc) != 1 || regexp.MustCompile(`\b`+regexp.QuoteMeta(simple)+`\s*\(`).MatchString(code) {
		return nil, fmt.Errorf("enum no demostrado sin constructor explícito: %s", simple)
	}
	body := code[loc[0][1]:]
	end := strings.IndexAny(body, ";}")
	if end < 0 {
		return nil, fmt.Errorf("constantes enum no delimitadas")
	}
	var names []string
	for _, token := range strings.Split(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(body[:end]), ",")), ",") {
		n := strings.TrimSpace(token)
		if !enumSimpleName.MatchString(n) || slices.Contains(names, n) {
			return nil, fmt.Errorf("constante no simple: %q", n)
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("enum sin constantes")
	}
	return names, nil
}

func aplicaEnumSimple(c, p *apiClase, meta signaturemeta.Class, source string) error {
	if c == nil || p == nil || !c.esEnum || !p.esEnum || c.super != "" && c.super != "java/lang/Object" ||
		c.interno != meta.Name || meta.Super != "java/lang/Enum" || !slices.Equal(c.interfaces, meta.Interfaces) || !slices.Equal(p.interfaces, meta.Interfaces) ||
		c.classSignature != "" {
		return fmt.Errorf("enum no coincide con declaración: %s", meta.Name)
	}
	simple := c.interno[strings.LastIndexAny(c.interno, "/$")+1:]
	code := enumCodeComments.ReplaceAllString(source, "")
	slash := strings.LastIndex(c.interno, "/")
	if slash < 0 || !strings.Contains(code, "package "+strings.ReplaceAll(c.interno[:slash], "/", ".")+";") {
		return fmt.Errorf("paquete enum no coincide")
	}
	if nested := strings.LastIndex(c.interno, "$"); nested > slash {
		parent := c.interno[slash+1 : nested]
		if !regexp.MustCompile(`\b(?:class|interface)\s+` + regexp.QuoteMeta(parent) + `\b`).MatchString(code) {
			return fmt.Errorf("owner enum no coincide")
		}
	}
	header := regexp.MustCompile(`\benum\s+` + regexp.QuoteMeta(simple) + `\s*(?:implements\s+([A-Za-z0-9_.,\s]+))?\s*\{`).FindStringSubmatch(code)
	if header == nil {
		return fmt.Errorf("cabecera enum no coincide")
	}
	var ifaceNames []string
	if strings.TrimSpace(header[1]) != "" {
		for _, n := range strings.Split(header[1], ",") {
			ifaceNames = append(ifaceNames, strings.TrimSpace(n))
		}
	}
	var expected []string
	for _, n := range meta.Interfaces {
		expected = append(expected, n[strings.LastIndex(n, "/")+1:])
	}
	if !slices.Equal(ifaceNames, expected) {
		return fmt.Errorf("interfaces enum fuente no concordantes")
	}
	names, err := pruebaEnumSimple(source, simple)
	if err != nil {
		return err
	}
	check := func(x *apiClase) bool {
		var constants []string
		for _, f := range x.campos {
			if f.access&0x4000 != 0 {
				if f.desc != "L"+c.interno+";" || f.access&0x4019 != 0x4019 {
					return false
				}
				constants = append(constants, f.nombre)
			}
		}
		slices.Sort(constants)
		want := slices.Clone(names)
		slices.Sort(want)
		return slices.Equal(constants, want)
	}
	if !check(c) || !check(p) {
		return fmt.Errorf("constantes enum no concordantes: %s", c.interno)
	}
	for _, m := range c.metodos {
		if m.nombre == "<init>" || m.nombre == "values" || m.nombre == "valueOf" {
			return fmt.Errorf("miembro enum implícito/constructor ya declarado")
		}
	}
	c.super = "java/lang/Enum"
	c.access |= 0x10
	c.innerAccess |= 0x10
	c.classSignature = meta.Signature
	c.soloConstructoresDeclarados = true
	c.metodos = append(c.metodos,
		&apiMetodo{nombre: "<init>", desc: "(Ljava/lang/String;I)V", access: 2, stubThrowBody: true, signature: "()V"},
		&apiMetodo{nombre: "values", desc: "()[L" + c.interno + ";", access: 9, stubThrowBody: true},
		&apiMetodo{nombre: "valueOf", desc: "(Ljava/lang/String;)L" + c.interno + ";", access: 9, stubThrowBody: true})
	return nil
}

func loadEnumShapePilot(a *api, base, dir string, level int) error {
	if level != 34 && level != 35 {
		return fmt.Errorf("piloto enum solo API34/35")
	}
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-enum-pilot.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(man)); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "enum-public-oracle.txt"))
	if err != nil {
		return err
	}
	pub, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	raw, err = os.ReadFile(filepath.Join(base, "libcore-current.txt"))
	if err != nil {
		return err
	}
	report, err := signaturemeta.Extract([]signaturemeta.Input{{Name: "libcore-current.txt", Reader: strings.NewReader(string(raw))}})
	if err != nil {
		return err
	}
	if len(report.Issues) > 0 {
		return fmt.Errorf("declaración genérica incompleta")
	}
	candidates := map[string]signaturemeta.Class{}
	for _, m := range report.Classes {
		candidates[m.Name] = m
	}
	for _, x := range []struct{ name, file string }{{"java.time.Month", "Month.java"}, {"java.util.stream.Collector.Characteristics", "Collector.java"}} {
		c := a.clases[x.name]
		if c == nil {
			return fmt.Errorf("enum no presente")
		}
		source, err := os.ReadFile(filepath.Join(dir, x.file))
		if err != nil {
			return err
		}
		if err = aplicaEnumSimple(c, pub.clases[x.name], candidates[c.interno], string(source)); err != nil {
			return err
		}
	}
	// Generic superclass and Comparable class signatures are required for
	// the repaired enum class hierarchy. Apply only declarations proven by
	// the same exact source; leave unrelated method signatures untouched.
	for _, key := range []string{"java.lang.Enum", "java.lang.Comparable"} {
		c := a.clases[key]
		if c == nil {
			return fmt.Errorf("prerrequisito enum ausente")
		}
		meta := candidates[c.interno]
		super := c.super
		if super == "" {
			super = "java/lang/Object"
		}
		oracle := pub.clases[key]
		if oracle == nil || !slices.Equal(oracle.interfaces, meta.Interfaces) || meta.Name != c.interno || meta.Super != super || !slices.Equal(meta.Interfaces, c.interfaces) || c.classSignature != "" {
			return fmt.Errorf("jerarquía prerrequisito enum incorrecta")
		}
		c.classSignature = meta.Signature
		for _, m := range c.metodos {
			if m.nombre != "compareTo" {
				continue
			}
			for _, candidate := range report.Methods {
				if candidate.Owner == c.interno && candidate.Name == m.nombre && candidate.Descriptor == m.desc {
					if m.signature != "" && m.signature != candidate.Signature {
						return fmt.Errorf("conflicto compareTo")
					}
					m.signature = candidate.Signature
				}
			}
		}
	}
	return nil
}

// Derive top-level public enum owner from a pinned Java filename/package,
// rather than choosing a descriptor or Signature by hand.
func enumOwnerFromSource(file, source string) (string, error) {
	code := enumCodeComments.ReplaceAllString(source, "")
	name := strings.TrimSuffix(file, ".java")
	if name == file || filepath.Base(file) != file {
		return "", fmt.Errorf("fuente enum no válida")
	}
	pkg := regexp.MustCompile(`(?m)^package\s+([A-Za-z0-9_.]+);\s*$`).FindStringSubmatch(code)
	matches := regexp.MustCompile(`(?m)^public\s+enum\s+([A-Za-z0-9_]+)\b`).FindAllStringSubmatch(code, -1)
	if pkg == nil || len(matches) != 1 || matches[0][1] != name {
		return "", fmt.Errorf("declaración enum pública top-level no demostrada")
	}
	return pkg[1] + "." + name, nil
}

func loadEnumShapeExtra(a *api, base, dir string, level int) error {
	if level != 34 && level != 35 {
		return fmt.Errorf("enum extra solo API34/35")
	}
	manifest, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-enum-extra.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(manifest)); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "enum-public-oracle.txt"))
	if err != nil {
		return err
	}
	pub, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	raw, err = os.ReadFile(filepath.Join(base, "libcore-current.txt"))
	if err != nil {
		return err
	}
	report, err := signaturemeta.Extract([]signaturemeta.Input{{Name: "libcore-current.txt", Reader: strings.NewReader(string(raw))}})
	if err != nil {
		return err
	}
	if len(report.Issues) > 0 {
		return fmt.Errorf("declaración genérica incompleta")
	}
	candidates := map[string]signaturemeta.Class{}
	for _, m := range report.Classes {
		candidates[m.Name] = m
	}
	for _, key := range []string{"java.lang.Enum", "java.lang.Comparable"} {
		c := a.clases[key]
		if c == nil || c.classSignature == "" || c.classSignature != candidates[c.interno].Signature {
			return fmt.Errorf("falta prerrequisito enum piloto: %s", key)
		}
	}
	admitted := 0
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 2 {
			return fmt.Errorf("manifest enum extra inválido")
		}
		file := parts[1]
		if !strings.HasSuffix(file, ".java") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return err
		}
		name, err := enumOwnerFromSource(file, string(data))
		if err != nil {
			fmt.Fprintf(os.Stderr, "enum extra excluido %s: %v\n", file, err)
			continue
		}
		c := a.clases[name]
		if c == nil {
			fmt.Fprintf(os.Stderr, "enum extra excluido %s: clase ausente\n", name)
			continue
		}
		// aplicaEnumSimple performs all checks before any mutation, including
		// source constant shapes, ordered interfaces and no explicit ctor.
		if err = aplicaEnumSimple(c, pub.clases[name], candidates[c.interno], string(data)); err != nil {
			fmt.Fprintf(os.Stderr, "enum extra excluido %s: %v\n", name, err)
			continue
		}
		fmt.Fprintf(os.Stderr, "enum extra admitido %s\n", name)
		admitted++
	}
	if admitted == 0 {
		return fmt.Errorf("ningún enum extra con prueba completa")
	}
	return nil
}
