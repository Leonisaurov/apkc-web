package main

import (
	"fmt"
	"sort"
	"strings"
)

const descriptorTarget = "Ljava/lang/annotation/Target;"
const descriptorElementType = "Ljava/lang/annotation/ElementType;"
const descriptorRetention = "Ljava/lang/annotation/Retention;"
const descriptorRetentionPolicy = "Ljava/lang/annotation/RetentionPolicy;"

type retencionAnotacion uint8

const (
	retencionClass retencionAnotacion = iota // JLS default when @Retention absent
	retencionSource
	retencionRuntime
)

func politicaRetencion(nombre string) (retencionAnotacion, error) {
	switch nombre {
	case "CLASS":
		return retencionClass, nil
	case "SOURCE":
		return retencionSource, nil
	case "RUNTIME":
		return retencionRuntime, nil
	default:
		return retencionClass, fmt.Errorf("@Retention inválida: %s", nombre)
	}
}

type elementoAnotacionJava struct {
	desc    string
	defecto bool
}

type esquemaAnotacionJava struct {
	elementos      map[string]elementoAnotacionJava
	tieneTarget    bool
	targets        map[string]bool
	retencion      retencionAnotacion
	tieneRetention bool
}

// El descriptor y los defaults provienen de la declaración de fuente o del
// ClassFile del classpath. No se deducen de la forma del valor que usa el cliente.
func (ctx *contextoJava) esquemaAnotacion(desc string) (esquemaAnotacionJava, error) {
	s := esquemaAnotacionJava{elementos: map[string]elementoAnotacionJava{}, targets: map[string]bool{}}
	if !strings.HasPrefix(desc, "L") || !strings.HasSuffix(desc, ";") {
		return s, fmt.Errorf("%s no es un tipo de anotación", desc)
	}
	interno := desc[1 : len(desc)-1]
	agregar := func(nombre, d string, defecto bool) error {
		if !strings.HasPrefix(d, "()") || len(d) < 3 || d[2:] == "V" {
			return fmt.Errorf("elemento de anotación %s con descriptor inválido %s", nombre, d)
		}
		if _, ok := s.elementos[nombre]; ok {
			return fmt.Errorf("elemento de anotación duplicado %s", nombre)
		}
		s.elementos[nombre] = elementoAnotacionJava{d[2:], defecto}
		return nil
	}
	if c, ok := ctx.clasePropia(interno); ok {
		if !c.esAnotacion {
			return s, fmt.Errorf("%s no es un tipo de anotación", desc)
		}
		for _, m := range c.metodos {
			d, err := ctx.descDeMetodoEn(c, m)
			if err != nil {
				return s, err
			}
			if err = agregar(m.nombre, d, m.defecto != nil); err != nil {
				return s, err
			}
		}
		err := ctx.enAlcanceDe(c, func() error {
			for _, an := range c.anotaciones {
				// Resolve using the declaration's imports, not those of the use site.
				d, err := ctx.descriptorDe(an.nombre)
				if err != nil {
					return err
				}
				if d == descriptorRetention {
					if s.tieneRetention || len(an.elementos) != 1 || an.elementos[0].nombre != "value" {
						return fmt.Errorf("@Retention inválida")
					}
					v := an.elementos[0].valor
					if v.kind != 'e' {
						return fmt.Errorf("@Retention requiere RetentionPolicy")
					}
					t, err := ctx.descriptorDe(v.texto)
					if err != nil {
						return err
					}
					if t != descriptorRetentionPolicy {
						return fmt.Errorf("@Retention requiere RetentionPolicy")
					}
					s.retencion, err = politicaRetencion(v.nombre)
					if err != nil {
						return err
					}
					s.tieneRetention = true
					continue
				}
				if d != descriptorTarget {
					continue
				}
				if s.tieneTarget || len(an.elementos) != 1 || an.elementos[0].nombre != "value" {
					return fmt.Errorf("@Target inválido")
				}
				s.tieneTarget = true
				v := an.elementos[0].valor
				vs := []anotValorJ{v}
				if v.kind == 'a' {
					vs = v.lista
				}
				for _, x := range vs {
					if x.kind != 'e' {
						return fmt.Errorf("@Target requiere ElementType")
					}
					d, err := ctx.descriptorDe(x.texto)
					if err != nil {
						return err
					}
					if d != descriptorElementType || s.targets[x.nombre] {
						return fmt.Errorf("@Target inválido: %s", x.nombre)
					}
					s.targets[x.nombre] = true
				}
			}
			return nil
		})
		return s, err
	}
	cf, err := ctx.busc.claseDelJar(interno)
	if err != nil {
		return s, err
	}
	if cf.Access&accAnnotation == 0 {
		return s, fmt.Errorf("%s no es un tipo de anotación", desc)
	}
	for _, m := range cf.Methods {
		if m.Name == "<clinit>" {
			continue
		}
		if err := agregar(m.Name, m.Desc, m.Default != nil); err != nil {
			return s, err
		}
	}
	for _, an := range append(append([]anotacion{}, cf.Anotaciones...), cf.AnotacionesInvisibles...) {
		if an.tipo == descriptorRetention {
			if s.tieneRetention || len(an.elementos) != 1 || an.elementos[0].nombre != "value" {
				return s, fmt.Errorf("@Retention de ClassFile inválida")
			}
			v := an.elementos[0].valor
			if v.clase != valueEnum || v.duenio != descriptorRetentionPolicy {
				return s, fmt.Errorf("@Retention de ClassFile inválida")
			}
			s.retencion, err = politicaRetencion(v.nombre)
			if err != nil {
				return s, err
			}
			s.tieneRetention = true
			continue
		}
		if an.tipo != descriptorTarget {
			continue
		}
		if s.tieneTarget || len(an.elementos) != 1 || an.elementos[0].nombre != "value" || an.elementos[0].valor.clase != valueArray {
			return s, fmt.Errorf("@Target de ClassFile inválido")
		}
		s.tieneTarget = true
		for _, v := range an.elementos[0].valor.lista {
			if v.clase != valueEnum || v.duenio != descriptorElementType || s.targets[v.nombre] {
				return s, fmt.Errorf("@Target de ClassFile inválido")
			}
			s.targets[v.nombre] = true
		}
	}
	return s, nil
}

func (s esquemaAnotacionJava) permite(target string) bool {
	if !s.tieneTarget {
		return true
	}
	if s.targets[target] {
		return true
	}
	switch target {
	case "ANNOTATION_TYPE":
		return s.targets["TYPE"] || s.targets["TYPE_USE"]
	case "TYPE":
		return s.targets["TYPE_USE"]
	}
	// El parser aún no representa las anotaciones de uso de tipo en métodos y campos.
	return false
}

func (ctx *contextoJava) constanteEnumAnotacion(desc, nombre string) bool {
	if len(desc) < 3 || desc[0] != 'L' || desc[len(desc)-1] != ';' {
		return false
	}
	interno := desc[1 : len(desc)-1]
	if c, ok := ctx.clasePropia(interno); ok {
		if !c.esEnum {
			return false
		}
		for _, n := range c.constantes {
			if n == nombre {
				return true
			}
		}
		return false
	}
	cf, err := ctx.busc.claseDelJar(interno)
	if err != nil || cf.Access&accEnum == 0 {
		return false
	}
	for _, f := range cf.Fields {
		if f.Name == nombre && f.Desc == desc && f.Access&accEnum != 0 {
			return true
		}
	}
	return false
}

// Normaliza la abreviatura de arreglo de un valor y las conversiones constantes
// primitivas admitidas por el parser; no emite un tag incompatible con el método.
func (ctx *contextoJava) valorAnotacionTipado(v anotValorJ, d string) (anotValorJ, error) {
	invalido := func() (anotValorJ, error) {
		return v, fmt.Errorf("valor de anotación incompatible con %s (tipo %c)", d, v.kind)
	}
	if strings.HasPrefix(d, "[") {
		if strings.HasPrefix(d, "[[") {
			return invalido()
		}
		vs := v.lista
		if v.kind != 'a' {
			vs = []anotValorJ{v}
		}
		out := anotValorJ{kind: 'a', lista: make([]anotValorJ, 0, len(vs))}
		for _, x := range vs {
			y, err := ctx.valorAnotacionTipado(x, d[1:])
			if err != nil {
				return v, err
			}
			out.lista = append(out.lista, y)
		}
		return out, nil
	}
	switch d {
	case "Z":
		if v.kind == 'b' {
			return v, nil
		}
	case "I":
		if v.kind == 'i' {
			return v, nil
		}
	case "B", "S", "C":
		if v.kind == 'i' && ((d == "B" && v.entero >= -128 && v.entero <= 127) || (d == "S" && v.entero >= -32768 && v.entero <= 32767) || (d == "C" && v.entero >= 0 && v.entero <= 65535)) {
			v.kind = d[0]
			return v, nil
		}
	case "J", "F", "D":
		if v.kind == 'i' {
			v.kind = d[0]
			return v, nil
		}
	case "Ljava/lang/String;":
		if v.kind == 's' {
			return v, nil
		}
	case "Ljava/lang/Class;":
		if v.kind == 'c' {
			if _, err := ctx.descriptorDe(v.texto); err != nil {
				return v, err
			}
			return v, nil
		}
	default:
		if v.kind == 'e' {
			tipo, err := ctx.descriptorDe(v.texto)
			if err != nil {
				return v, err
			}
			if tipo == d && ctx.constanteEnumAnotacion(d, v.nombre) {
				return v, nil
			}
		}
	}
	return invalido()
}

func (e *emisor) compruebaAnotacionConEsquema(an anotacionJ, target string, s esquemaAnotacionJava) ([]anotElemJ, error) {
	if !s.permite(target) {
		return nil, fmt.Errorf("@%s no se puede aplicar a %s", an.nombre, target)
	}
	usados := map[string]bool{}
	out := make([]anotElemJ, 0, len(an.elementos))
	for _, par := range an.elementos {
		elem, ok := s.elementos[par.nombre]
		if !ok {
			return nil, fmt.Errorf("@%s no declara elemento %s", an.nombre, par.nombre)
		}
		if usados[par.nombre] {
			return nil, fmt.Errorf("@%s repite elemento %s", an.nombre, par.nombre)
		}
		usados[par.nombre] = true
		v, err := e.ctx.valorAnotacionTipado(par.valor, elem.desc)
		if err != nil {
			return nil, fmt.Errorf("@%s.%s: %w", an.nombre, par.nombre, err)
		}
		out = append(out, anotElemJ{nombre: par.nombre, valor: v})
	}
	// Iterate deterministically for diagnostics across runs.
	faltan := []string{}
	for n, elem := range s.elementos {
		if !elem.defecto && !usados[n] {
			faltan = append(faltan, n)
		}
	}
	if len(faltan) > 0 {
		sort.Strings(faltan)
		return nil, fmt.Errorf("@%s requiere elemento(s) %s", an.nombre, strings.Join(faltan, ", "))
	}
	return out, nil
}

func destinoAnotacionClase(c *jclas) string {
	if c.esAnotacion {
		return "ANNOTATION_TYPE"
	}
	return "TYPE"
}
func destinoAnotacionMetodo(m jmetodo) string {
	if m.nombre == "<init>" {
		return "CONSTRUCTOR"
	}
	return "METHOD"
}
