package main

import (
	"fmt"
	"sort"
	"strings"
)

// La resolución usa los miembros declarados, no los candidatos de una
// llamada: una sobrecarga aplicable no necesariamente sobrescribe un método.
type metodoObligacion struct {
	tipo, nombre, borrado, inst, firma string
	acceso                             int
	interfaz                           bool
}

type nodoObligacion struct {
	tipo       string
	argumentos []string
}

func (m metodoObligacion) clave() string {
	i := strings.IndexByte(m.inst, ')')
	if i < 0 {
		return m.nombre + m.inst
	}
	return m.nombre + m.inst[:i+1]
}

func prefijoFormalObligacion(s string) int {
	if len(s) == 0 || s[0] != '<' {
		return 0
	}
	profundidad := 0
	for i, c := range s {
		if c == '<' {
			profundidad++
		}
		if c == '>' {
			profundidad--
			if profundidad == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// Lee el tipo completo para comparar firmas de Java, no solo el borrado.
// Por ejemplo List<T> con T=String conserva List<String>; no es equivalente
// a List<Integer> aunque ambos descriptores JVM sean java/util/List.
func firmaTipoObligacion(s string, i int, vars map[string]string) (string, int, bool) {
	if i >= len(s) {
		return "", i, false
	}
	switch s[i] {
	case 'B', 'C', 'D', 'F', 'I', 'J', 'S', 'Z', 'V', '*':
		return s[i : i+1], i + 1, true
	case '[', '+', '-':
		d, j, ok := firmaTipoObligacion(s, i+1, vars)
		return s[i:i+1] + d, j, ok
	case 'T':
		j := strings.IndexByte(s[i:], ';')
		if j < 0 {
			return "", i, false
		}
		d, ok := vars[s[i+1:i+j]]
		return d, i + j + 1, ok
	case 'L':
		j := i + 1
		for j < len(s) && s[j] != '<' && s[j] != ';' {
			j++
		}
		if j >= len(s) {
			return "", i, false
		}
		nombre := "L" + strings.ReplaceAll(s[i+1:j], ".", "$")
		if s[j] == ';' {
			return nombre + ";", j + 1, true
		}
		var b strings.Builder
		b.WriteString(nombre)
		b.WriteByte('<')
		j++
		for j < len(s) && s[j] != '>' {
			d, k, ok := firmaTipoObligacion(s, j, vars)
			if !ok || k <= j {
				return "", i, false
			}
			b.WriteString(d)
			j = k
		}
		if j+1 >= len(s) || s[j] != '>' || s[j+1] != ';' {
			return "", i, false
		}
		b.WriteString(">;")
		return b.String(), j + 2, true
	}
	return "", i, false
}

func firmaMetodoObligacion(s string, vars map[string]string) (string, bool) {
	if len(s) == 0 || s[0] != '(' {
		return "", false
	}
	var b strings.Builder
	b.WriteByte('(')
	i := 1
	for i < len(s) && s[i] != ')' {
		d, j, ok := firmaTipoObligacion(s, i, vars)
		if !ok || j <= i {
			return "", false
		}
		b.WriteString(d)
		i = j
	}
	if i >= len(s) {
		return "", false
	}
	d, _, ok := firmaTipoObligacion(s, i+1, vars)
	if !ok {
		return "", false
	}
	b.WriteByte(')')
	b.WriteString(d)
	return b.String(), true
}

func parametrosFirmaObligacion(s string) string {
	i := strings.IndexByte(s, ')')
	if i < 0 {
		return s
	}
	return s[:i+1]
}

// Las firmas de supertipos conservan el mapeo posicional de variables
// entre niveles. No se inventan posiciones si la firma no está presente.
func argumentosSuperObligacion(s string, vars map[string]string) ([]nodoObligacion, error) {
	return argumentosSuperTipados(s, vars, false)
}

func argumentosSuperTipados(s string, vars map[string]string, permiteCaptura bool) ([]nodoObligacion, error) {
	i := prefijoFormalObligacion(s)
	if i < 0 {
		return nil, fmt.Errorf("Signature de clase sin cierre")
	}
	var resultado []nodoObligacion
	for i < len(s) {
		if s[i] != 'L' {
			return nil, fmt.Errorf("supertipo no medido en Signature %q", s)
		}
		ini := i
		for i < len(s) && s[i] != '<' && s[i] != ';' {
			i++
		}
		if i >= len(s) {
			return nil, fmt.Errorf("Signature de supertipo truncada")
		}
		n := nodoObligacion{tipo: strings.ReplaceAll(s[ini+1:i], ".", "$")}
		if s[i] == '<' {
			i++
			for i < len(s) && s[i] != '>' {
				d, fin, ok := firmaTipoObligacion(s, i, vars)
				if !ok || fin <= i || (!esTipoDeReferencia(d) && !(permiteCaptura && (d == "*" || strings.HasPrefix(d, "+") || strings.HasPrefix(d, "-")))) {
					return nil, fmt.Errorf("argumento de supertipo no resuelto en Signature %q", s)
				}
				n.argumentos = append(n.argumentos, d)
				i = fin
			}
			if i >= len(s) {
				return nil, fmt.Errorf("argumentos de supertipo truncados")
			}
			i++
		}
		if i >= len(s) || s[i] != ';' {
			return nil, fmt.Errorf("supertipo anidado no medido en Signature %q", s)
		}
		i++
		resultado = append(resultado, n)
	}
	return resultado, nil
}

func (ctx *contextoJava) miembrosObligacion(n nodoObligacion) (metodos []metodoObligacion, padres []nodoObligacion, interfaz, abstracta, propia bool, err error) {
	var firma string
	var basicos []string
	if c, ok := ctx.clasePropia(n.tipo); ok {
		propia = true
		interfaz, abstracta = c.esInterface, c.abstracta
		err = ctx.enAlcanceDe(c, func() error {
			p, e := ctx.padreDe(c)
			if e != nil {
				return e
			}
			if n.tipo != "java/lang/Object" {
				basicos = append(basicos, p)
			}
			for _, im := range c.implementa {
				tipo, e := ctx.tipoAInterno(im)
				if e != nil {
					return e
				}
				basicos = append(basicos, tipo)
			}
			firma, e = ctx.firmaDeClase(c)
			if e != nil {
				return e
			}
			for _, m := range c.metodos {
				if m.nombre == "<init>" || m.nombre == "<clinit>" {
					continue
				}
				d, e := ctx.descDeMetodo(m)
				if e != nil {
					return e
				}
				a := 0
				if m.esPublico || interfaz {
					a |= accPublic
				}
				if m.esPrivado {
					a |= accPrivate
				}
				if m.esProtegido {
					a |= accProtected
				}
				if m.esEstatico {
					a |= accStatic
				}
				if m.abstracto {
					a |= accAbstract
				}
				fm, e := ctx.firmaDeMetodo(m)
				if e != nil {
					return e
				}
				if fm == "" {
					fm = d
				}
				metodos = append(metodos, metodoObligacion{n.tipo, m.nombre, d, d, fm, a, interfaz})
			}
			return nil
		})
		if err != nil {
			return
		}
	} else {
		c, e := ctx.busc.claseDelJar(n.tipo)
		if e != nil {
			err = e
			return
		}
		interfaz, abstracta = c.Access&accInterface != 0, c.Access&accAbstract != 0
		if c.Super != "" {
			basicos = append(basicos, internoDeDescriptor(c.Super))
		}
		for _, im := range c.Interfaces {
			basicos = append(basicos, internoDeDescriptor(im))
		}
		firma = c.Signature
		vars := parametrosDeTipoDeFirma(firma)
		mapa := map[string]string{}
		if len(n.argumentos) > 0 && len(vars) > 0 {
			if len(vars) != len(n.argumentos) {
				err = fmt.Errorf("aridad genérica de %s no coincide", n.tipo)
				return
			}
			for i, v := range vars {
				mapa[v] = n.argumentos[i]
			}
		}
		if interfaz && len(n.argumentos) > 0 && len(vars) == 0 {
			err = fmt.Errorf("interfaz genérica %s sin Signature de parámetros; obligación no medida", n.tipo)
			return
		}
		stub := esStubSinFirma(c)
		for _, m := range c.Methods {
			if m.Name == "<init>" || m.Name == "<clinit>" || m.Access&accBridge != 0 {
				continue
			}
			d, fm := m.Desc, m.Desc
			// Una clase cruda borra sus variables; una clase no genérica
			// o instanciada conserva los tipos de la Signature.
			if (len(vars) == 0 || len(mapa) > 0) && m.Signature != "" && m.Signature[0] == '(' {
				if f, ok := firmaMetodoObligacion(m.Signature, mapa); ok {
					fm = f
					dd, e := descriptorDeFirma(fm, nil, nil)
					if e != nil {
						err = e
						return
					}
					d = dd
				} else if len(mapa) > 0 && m.Access&accAbstract != 0 {
					err = fmt.Errorf("%s.%s: Signature abstracta no medida", n.tipo, m.Name)
					return
				}
			}
			a := m.Access
			if interfaz && m.HasCode {
				a &^= accAbstract
			}
			if interfaz && esDefaultDeStub(n.tipo, m.Name, m.Desc, stub) {
				a &^= accAbstract
			}
			metodos = append(metodos, metodoObligacion{n.tipo, m.Name, m.Desc, d, fm, a, interfaz})
		}
		// Para una clase genérica usada como cruda, sus padres también se ven
		// crudos. Una clase no genérica sí puede fijar argumentos de su padre.
		if firma != "" && (len(vars) == 0 || len(mapa) > 0) {
			padres, e = argumentosSuperObligacion(firma, mapa)
			if e != nil {
				err = e
				return
			}
		}
	}
	if propia && firma != "" {
		padres, err = argumentosSuperObligacion(firma, map[string]string{})
		if err != nil {
			return
		}
	}
	if len(padres) == 0 {
		for _, p := range basicos {
			padres = append(padres, nodoObligacion{tipo: p})
		}
	} else {
		if len(padres) != len(basicos) {
			err = fmt.Errorf("Signature no coincide con supertipos de %s", n.tipo)
			return
		}
		for i, p := range padres {
			if p.tipo != basicos[i] {
				err = fmt.Errorf("Signature no coincide con supertipo %s", basicos[i])
				return
			}
		}
	}
	if interfaz && len(padres) > 0 && padres[0].tipo == "java/lang/Object" {
		padres = padres[1:]
	}
	return
}

type puenteObligacion struct {
	nombre, desc, delegado string
	acceso                 int
}

// Un puente de parámetros comprobado adapta por checkcast referencias
// estrechas. No se inventan conversiones primitivas ni boxing. El retorno
// del delegado debe ser asignable al retorno borrado del puente.
func (ctx *contextoJava) validaFormaPuente(desc, delegado string) error {
	_, r, p := splitDescriptor(desc)
	_, v, q := splitDescriptor(delegado)
	if r == "" || v == "" || len(p) != len(q) {
		return fmt.Errorf("aridad incompatible")
	}
	for i, d := range p {
		if d == q[i] {
			continue
		}
		if !esTipoDeReferencia(d) || !esTipoDeReferencia(q[i]) || !ctx.asignableEstricto(q[i], d) {
			return fmt.Errorf("parámetro %d: adaptación %s a %s no medida", i, d, q[i])
		}
	}
	if r != v && (!esTipoDeReferencia(r) || !esTipoDeReferencia(v) || !ctx.asignableEstricto(v, r)) {
		return fmt.Errorf("retorno %s a %s no convertible", v, r)
	}
	return nil
}

func (ctx *contextoJava) validaObligacionesAbstractas(c *jclas, puentes *[]puenteObligacion) error {
	if c.esInterface || c.esEnum {
		return nil
	}
	actual := internoDe(c.paquete, c.nombre)
	if c.abstracta && c.super == "" {
		concreto := false
		for _, m := range c.metodos {
			if !m.abstracto && !m.esEstatico && !m.esPrivado && m.nombre != "<init>" && m.nombre != "<clinit>" {
				concreto = true
				break
			}
		}
		if !concreto {
			return nil
		}
	}
	for _, m := range c.metodos {
		if !c.abstracta && m.abstracto {
			return fmt.Errorf("clase concreta %s declara método abstracto %s", actual, m.nombre)
		}
	}
	// Ninguna obligación heredada en una clase ordinaria sin supertipos
	// declarados; sí se detecta un abstracto declarado en una clase concreta.
	if c.super == "" && len(c.implementa) == 0 {
		return nil
	}
	type nivel struct {
		nombre  string
		metodos []metodoObligacion
	}
	var clases []nivel
	interfaces := map[string][]metodoObligacion{}
	var pendientes []nodoObligacion
	vistos := map[string]bool{}
	var n = nodoObligacion{tipo: actual}
	// Encuentra métodos de clase en orden de precedencia; recoge interfaces
	// de los niveles de fuente y de superclases abstractas. Una superclase
	// concreta de classpath ya satisface sus propias obligaciones (no
	// se revalida un artefacto externo como si fuera fuente).
	acredita := true
	var obligaciones []metodoObligacion
	for n.tipo != "" {
		if vistos[n.tipo] || len(vistos) >= 128 {
			return fmt.Errorf("jerarquía de clase circular o demasiado profunda")
		}
		vistos[n.tipo] = true
		ms, padres, esI, abstracta, propia, err := ctx.miembrosObligacion(n)
		if err != nil {
			return err
		}
		if esI {
			return fmt.Errorf("%s no es una superclase", n.tipo)
		}
		clases = append(clases, nivel{n.tipo, ms})
		if !propia && !abstracta {
			acredita = false
		}
		if acredita {
			for _, m := range ms {
				if m.acceso&accAbstract != 0 && m.acceso&(accStatic|accPrivate) == 0 {
					obligaciones = append(obligaciones, m)
				}
			}
		}
		if len(padres) == 0 {
			break
		}
		if acredita {
			pendientes = append(pendientes, padres[1:]...)
		}
		n = padres[0]
	}
	vistosI := map[string]string{}
	for len(pendientes) > 0 {
		n := pendientes[0]
		pendientes = pendientes[1:]
		args := strings.Join(n.argumentos, "|")
		if antes, ok := vistosI[n.tipo]; ok {
			if antes != args {
				return fmt.Errorf("interfaz %s heredada con diferentes argumentos de tipo", n.tipo)
			}
			continue
		}
		if len(vistosI) >= 4096 {
			return fmt.Errorf("jerarquía de interfaces demasiado grande")
		}
		vistosI[n.tipo] = args
		ms, padres, esI, _, _, err := ctx.miembrosObligacion(n)
		if err != nil {
			return err
		}
		if !esI {
			return fmt.Errorf("%s no es una interfaz", n.tipo)
		}
		for _, m := range ms {
			if m.acceso&(accStatic|accPrivate) == 0 {
				interfaces[m.clave()] = append(interfaces[m.clave()], m)
			}
		}
		pendientes = append(pendientes, padres...)
	}
	// Agrupa firmas según los parámetros (no el retorno). La clase domina
	// a cualquier default de interfaz. La implementación debe tener la
	// visibilidad y el retorno requeridos, no basta una sobrecarga aplicable.
	porClave := map[string][]metodoObligacion{}
	for _, m := range obligaciones {
		porClave[m.clave()] = append(porClave[m.clave()], m)
	}
	for k, ms := range interfaces {
		porClave[k] = append(porClave[k], ms...)
	}
	// El mismo puente es necesario al sobrescribir un método CONCRETO
	// heredado de una superclase genérica. No exige implementar los
	// demás miembros de esa clase: sólo comprueba una sobrescritura
	// cuyo descriptor instanciado difiere del método JVM heredado.
	for i, nivel := range clases[1:] {
		for _, m := range nivel.metodos {
			if m.acceso&(accAbstract|accStatic|accPrivate) != 0 || m.borrado == m.inst {
				continue
			}
			if m.acceso&(accPublic|accProtected) == 0 {
				accesible := true
				for _, h := range clases[:i+1] {
					if paqueteCampo(h.nombre) != paqueteCampo(m.tipo) {
						accesible = false
						break
					}
				}
				if !accesible {
					continue
				}
			}
			for _, propio := range clases[0].metodos {
				if propio.nombre != m.nombre {
					continue
				}
				if propio.clave() == m.clave() {
					if m.acceso&accFinal != 0 {
						return fmt.Errorf("método final %s no se puede sobrescribir en %s", m.nombre, actual)
					}
					porClave[m.clave()] = append(porClave[m.clave()], m)
				} else if parametrosFirmaObligacion(propio.borrado) == parametrosFirmaObligacion(m.borrado) {
					return fmt.Errorf("colisión por borrado de %s en %s", m.nombre, actual)
				}
			}
		}
	}
	claves := make([]string, 0, len(porClave))
	for k := range porClave {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		requeridos := porClave[k]
		var elegido *metodoObligacion
		for i, l := range clases {
			for j := range l.metodos {
				m := &l.metodos[j]
				if m.clave() != k {
					continue
				}
				if i > 0 && m.acceso&accPrivate != 0 {
					continue
				}
				if i > 0 && m.acceso&(accPublic|accProtected|accPrivate) == 0 {
					heredado := true
					for _, h := range clases[:i] {
						if paqueteCampo(h.nombre) != paqueteCampo(m.tipo) {
							heredado = false
							break
						}
					}
					if !heredado {
						continue
					}
				}
				elegido = m
				break
			}
			if elegido != nil {
				break
			}
		}
		if elegido == nil {
			// Sólo las declaraciones de interfaz más específicas pueden aportar
			// un default. Un abstracto que lo sobrescribe vuelve a exigir cuerpo.
			maximos := []metodoObligacion{}
			for _, m := range interfaces[k] {
				oculto := false
				for _, otro := range interfaces[k] {
					if m.tipo != otro.tipo && ctx.asignableEstricto("L"+otro.tipo+";", "L"+m.tipo+";") {
						oculto = true
						break
					}
				}
				if !oculto {
					maximos = append(maximos, m)
				}
			}
			if len(maximos) == 1 && maximos[0].acceso&accAbstract == 0 {
				elegido = &maximos[0]
			}
		}
		if c.abstracta && (elegido == nil || elegido.acceso&accAbstract != 0) {
			continue
		}
		if elegido == nil || elegido.acceso&(accAbstract|accPrivate|accStatic) != 0 {
			return fmt.Errorf("clase concreta %s no implementa %s declarado en %s", actual, k, requeridos[0].tipo)
		}
		for _, r := range requeridos {
			if !r.interfaz && r.acceso&(accPublic|accProtected|accPrivate) == 0 && paqueteCampo(elegido.tipo) != paqueteCampo(r.tipo) {
				// Busca un verdadero enlace de sobrescritura en el paquete del
				// declarante antes de acreditar la implementación del descendiente.
				implementada := false
				for _, nivel := range clases {
					if nivel.nombre == r.tipo {
						break
					}
					for _, m := range nivel.metodos {
						if m.clave() == k && paqueteCampo(m.tipo) == paqueteCampo(r.tipo) && m.acceso&(accAbstract|accStatic|accPrivate) == 0 {
							implementada = true
						}
					}
				}
				if !implementada {
					return fmt.Errorf("método abstracto de paquete %s no implementable fuera de %s", k, paqueteCampo(r.tipo))
				}
			}
			// Un default oculto se puede sobreescribir; todos los retornos deben
			// ser compatibles, y un miembro de interfaz exige public.
			if (r.interfaz || r.acceso&accPublic != 0) && elegido.acceso&accPublic == 0 ||
				r.acceso&accProtected != 0 && elegido.acceso&(accPublic|accProtected) == 0 {
				return fmt.Errorf("implementación de %s en %s reduce la visibilidad", k, actual)
			}
			firmaElegida, firmaRequerida := parametrosFirmaObligacion(elegido.firma), parametrosFirmaObligacion(r.firma)
			if firmaElegida != firmaRequerida && firmaElegida != parametrosFirmaObligacion(elegido.inst) {
				return fmt.Errorf("firma genérica incompatible de %s en %s", k, actual)
			}
			de, a := vueltaDe(elegido.inst), vueltaDe(r.inst)
			if de == a {
				fe, fr := vueltaDe(elegido.firma), vueltaDe(r.firma)
				if fe != fr && fe != de && fr != a {
					return fmt.Errorf("retorno genérico incompatible o no medido de %s en %s", k, actual)
				}
			}
			if de != a && (!esTipoDeReferencia(de) || !esTipoDeReferencia(a) || !ctx.asignableEstricto(de, a)) {
				return fmt.Errorf("retorno incompatible de %s en %s: %s, requiere %s", k, actual, de, a)
			}
			// La Signature Java puede coincidir aunque los descriptores JVM
			// difieran. En ese caso el puente adapta sólo las referencias
			// más estrechas y conserva los argumentos primitivos intactos.
			if !elegido.interfaz && elegido.borrado != r.borrado {
				if err := ctx.validaFormaPuente(r.borrado, elegido.borrado); err != nil {
					return fmt.Errorf("puente de %s en %s: %w", k, actual, err)
				}
				// Un método ordinario con el descriptor borrado pero una
				// firma especializada distinta es un name clash de Java.
				for i, nivel := range clases {
					for _, m := range nivel.metodos {
						if i > 0 {
							if m.acceso&accPrivate != 0 {
								continue
							}
							if m.acceso&(accPublic|accProtected) == 0 {
								accesible := true
								for _, h := range clases[:i] {
									if paqueteCampo(h.nombre) != paqueteCampo(m.tipo) {
										accesible = false
										break
									}
								}
								if !accesible {
									continue
								}
							}
						}
						if m.nombre == elegido.nombre && parametrosFirmaObligacion(m.borrado) == parametrosFirmaObligacion(r.borrado) && m.clave() != k {
							return fmt.Errorf("colisión por borrado de %s en %s", r.nombre, actual)
						}
						if nivel.nombre == actual && m.nombre == elegido.nombre && m.borrado == r.borrado {
							return fmt.Errorf("colisión por borrado de %s en %s", r.nombre, actual)
						}
					}
				}
				// Si una clase concreta superior ya implementa la obligación
				// y el delegado también es heredado, el puente se hereda.
				// Cuando este fuente aporta el delegado, se emite aquí.
				heredado := false
				if elegido.tipo != actual {
					for _, nivel := range clases[1:] {
						if !ctx.asignableEstricto("L"+nivel.nombre+";", "L"+r.tipo+";") {
							continue
						}
						if _, ok := ctx.clasePropia(nivel.nombre); ok {
							// La clase fuente superior (incluso abstracta) se
							// valida con este mismo plan y tiene un delegado
							// concreto heredado: habrá puente en su classfile.
							heredado = true
							break
						} else if base, err := ctx.busc.claseDelJar(nivel.nombre); err == nil {
							if base.Access&accAbstract == 0 {
								heredado = true
								break
							}
							for _, m := range base.Methods {
								if m.Name == elegido.nombre && m.Desc == r.borrado && m.Access&accBridge != 0 && m.Access&accAbstract == 0 {
									heredado = true
									break
								}
							}
							if heredado {
								break
							}
						}
					}
				}
				if heredado {
					continue
				}
				p := puenteObligacion{nombre: elegido.nombre, desc: r.borrado, delegado: elegido.borrado,
					acceso: elegido.acceso & (accPublic | accProtected)}
				repetido := false
				for _, prev := range *puentes {
					if prev.nombre == p.nombre && prev.desc == p.desc {
						if prev.delegado != p.delegado {
							return fmt.Errorf("puentes incompatibles para %s%s en %s", p.nombre, p.desc, actual)
						}
						repetido = true
						break
					}
				}
				if !repetido {
					*puentes = append(*puentes, p)
				}
			}
		}
	}
	return nil
}
