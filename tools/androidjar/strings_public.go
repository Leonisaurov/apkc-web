package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var encabezadoString = regexp.MustCompile(`(?m)^    (public (?:synchronized )?(?:void|int|char|String|CharSequence) [a-zA-Z]\w*)\(([^()]*)\)\s*\{$`)
var argString = regexp.MustCompile(`^(int|char|char\[\]|String) [A-Za-z]\w*$`)

func proyectaStringsPublicos(a *api, dir string, level int) error {
	if level != 27 && level != 28 {
		return fmt.Errorf("la proyección de cadenas solo se admite en API 27 y 28")
	}
	pins, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-strings.sha256", level))
	if err != nil {
		return err
	}
	if err = verificaFuentes(dir, string(pins)); err != nil {
		return err
	}
	type firma struct{ nombre, desc string }
	leidas := map[string]map[firma]*apiMetodo{}
	for _, nombre := range []string{"AbstractStringBuilder", "StringBuilder", "StringBuffer"} {
		raw, err := os.ReadFile(filepath.Join(dir, nombre+".java"))
		if err != nil {
			return err
		}
		text := string(raw)
		owner := `(?m)^ ?public final class ` + nombre + `\s+extends AbstractStringBuilder\b`
		if nombre == "AbstractStringBuilder" {
			owner = `(?m)^abstract class AbstractStringBuilder implements Appendable, CharSequence\b`
		}
		if !strings.Contains(text, "\npackage java.lang;\n") ||
			!regexp.MustCompile(owner).MatchString(text) ||
			!strings.Contains(text, "\"Classpath\" exception") {
			return fmt.Errorf("fuente o herencia de %s inesperada", nombre)
		}
		d := map[firma]*apiMetodo{}
		for _, m := range encabezadoString.FindAllStringSubmatch(text, -1) {
			var args []string
			correcto := true
			if m[2] != "" {
				for _, arg := range strings.Split(m[2], ",") {
					t := argString.FindStringSubmatch(strings.TrimSpace(arg))
					if t == nil {
						correcto = false
						break
					}
					args = append(args, t[1])
				}
			}
			if !correcto {
				continue
			}
			c := &apiClase{}
			if err := interpretaMetodo(c, m[1]+"("+strings.Join(args, ",")+")", a.clases); err != nil {
				return err
			}
			if len(c.metodos) != 1 {
				return fmt.Errorf("descriptor de %s no reconocido", nombre)
			}
			s := c.metodos[0]
			k := firma{s.nombre, s.desc}
			if d[k] != nil {
				return fmt.Errorf("declaración fuente %s.%s duplicada", nombre, s.nombre)
			}
			d[k] = s
		}
		leidas[nombre] = d
	}

	raw, err := os.ReadFile(filepath.Join(dir, "strings-public-oracle.txt"))
	if err != nil {
		return err
	}
	frozen, err := leeAPI(strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	total := 0
	for _, nombre := range []string{"StringBuilder", "StringBuffer"} {
		owner := "java.lang." + nombre
		dst, pub := a.clases[owner], frozen.clases[owner]
		if dst == nil || pub == nil || dst.access&0x11 != 0x11 || pub.access&0x11 != 0x11 {
			return fmt.Errorf("clase pública base de %s no reconocida", nombre)
		}
		presentes := map[firma]bool{}
		for _, method := range dst.metodos {
			presentes[firma{method.nombre, method.desc}] = true
		}
		for _, method := range pub.metodos {
			k := firma{method.nombre, method.desc}
			if presentes[k] {
				continue
			}
			s := leidas[nombre][k]
			if s == nil {
				s = leidas["AbstractStringBuilder"][k]
			}
			if method.access&1 == 0 || s == nil ||
				s.access != method.access || s.signature != method.signature ||
				len(s.exceptions) != 0 || len(method.exceptions) != 0 {
				return fmt.Errorf("declaración pública de %s sin coincidencia exacta: %s %s", nombre, k.nombre, k.desc)
			}
			dst.metodos = append(dst.metodos, s)
			presentes[k] = true
			total++
		}
	}
	want := 15
	if level == 27 {
		want = 21
	}
	if total != want {
		return fmt.Errorf("cantidad de descriptores de cadenas inesperada: %d (se esperaba %d)", total, want)
	}
	return nil
}
