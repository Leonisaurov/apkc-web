package main

import (
	"fmt"
	"strings"
)

// Java static return type and erased JVM return are distinct. This record
// is captured from the overload actually emitted, never inferred from the
// destination alone.
type resultadoLlamada struct {
	cand     candidato
	receptor string
	generico *tipoArgumento
	llamada  jllamada
}

type vueltaInstanciada struct {
	desc string
	tipo *tipoArgumento
	// known: signature or ordinary erased return is established; target:
	// a method's own type variable can be inferred from the destination
	// only after its arguments and all bounds have been checked.
	known     bool
	target    bool
	firma     string
	variables map[string]string
}

func (e *emisor) registraVueltaLlamadaConDestino(v jllamada, receptor string, cand candidato, dest *tipoArgumento) (string, error) {
	var g *tipoArgumento
	if v.base != nil && cand.acceso&accStatic == 0 {
		_, g, _ = e.tipoSinEmitirCompleto(v.base)
	}
	// Resolve a selected method before lowering arguments: a poly call
	// may need its formal target in expA even when its standalone estimate
	// is incompatible. Check known non-call reference expressions here,
	// after the selected candidate is fixed, and before any class escapes.
	// Calls themselves already pass the target-aware expA check.
	_, _, ps := splitDescriptor(cand.desc)
	for i, x := range v.args {
		if _, esLlamada := x.(jllamada); esLlamada || esLiteralNulo(x) {
			continue
		}
		var p string
		if cand.empaquetar && len(ps) > 0 && i >= len(ps)-1 && esArreglo(ps[len(ps)-1]) {
			p = ps[len(ps)-1][1:]
		} else if i < len(ps) {
			p = ps[i]
		}
		if p == "" || !esTipoDeReferencia(p) {
			continue
		}
		d, err := e.tipoEstimado(x)
		if err == nil && esTipoDeReferencia(d) && !e.ctx.asignableEstricto(d, p) {
			return "", fmt.Errorf("linea %d: el argumento %d es %s y el parámetro %s no admite esa conversión de referencia", v.donde.linea, i+1, d, p)
		}
	}
	// Reuse the very same contextual constraints for validation only
	// when the packed array was actually proven and reified. Re-inferring
	// without target here would reject valid target-Object mixed literals.
	var destinoArgumentos *tipoArgumento
	if arr, err := e.arregloVarargsContextual(v, receptor, cand, dest); err != nil {
		return "", err
	} else if arr != "" {
		destinoArgumentos = dest
	}
	if err := e.validaArgumentosGenericosConDestino(v, receptor, cand, g, destinoArgumentos); err != nil {
		return "", err
	}
	if err := e.compruebaExcepcionesInvocacion(v, receptor, cand, g, dest); err != nil {
		return "", err
	}
	e.ultimaLlamada = &resultadoLlamada{cand, receptor, g, v}
	return vueltaDe(cand.desc), nil
}

func (ctx *contextoJava) firmaClaseVuelta(n string) (string, error) {
	if c, ok := ctx.clasePropia(n); ok {
		var f string
		err := ctx.enAlcanceDe(c, func() error { var e error; f, e = ctx.firmaDeClase(c); return e })
		return f, err
	}
	c, e := ctx.busc.claseDelJar(n)
	if e != nil {
		return "", e
	}
	return c.Signature, nil
}

func (ctx *contextoJava) firmaMetodoVuelta(cand candidato, nombre string) (string, error) {
	if cand.decl != nil {
		c, ok := ctx.clasePropia(cand.dueño)
		if !ok {
			return "", fmt.Errorf("declaración de método sin clase")
		}
		var f string
		err := ctx.enAlcanceDe(c, func() error { var e error; f, e = ctx.firmaDeMetodo(*cand.decl); return e })
		return f, err
	}
	cf, e := ctx.busc.claseDelJar(cand.dueño)
	if e != nil {
		return "", e
	}
	f, _ := firmaDelMetodoDelJar(cf, nombre, cand.desc)
	return f, nil
}

// Map each formal along the actual inheritance path. Positional arguments
// on a child never stand for variables of a differently parameterized
// ancestor unless its Signature explicitly maps them.
func (ctx *contextoJava) variablesVuelta(receptor, declarante string, g *tipoArgumento) (map[string]string, bool, error) {
	type nodo struct {
		nombre string
		args   []string
	}
	inicial := nodo{nombre: receptor}
	if g != nil && len(g.args) > 0 {
		d, err := ctx.descriptorDe(g.crudo())
		if err != nil {
			return nil, false, err
		}
		if d != "L"+receptor+";" {
			return nil, false, fmt.Errorf("tipo genérico de receptor no coincide con %s", receptor)
		}
		for _, a := range g.args {
			f, err := ctx.firmaDeArgumento(a)
			if err != nil {
				return nil, false, err
			}
			inicial.args = append(inicial.args, f)
		}
	}
	q := []nodo{inicial}
	seen := map[string]bool{}
	var encontrado map[string]string
	hay := false
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		k := n.nombre + "|" + strings.Join(n.args, "|")
		if seen[k] {
			continue
		}
		seen[k] = true
		if len(seen) > 4096 {
			return nil, false, fmt.Errorf("jerarquía genérica demasiado grande")
		}
		f, err := ctx.firmaClaseVuelta(n.nombre)
		if err != nil {
			return nil, false, err
		}
		names := parametrosDeTipoDeFirma(f)
		vars := map[string]string{}
		if len(n.args) > 0 {
			if len(names) != len(n.args) {
				return nil, false, fmt.Errorf("Signature de %s no acredita sus argumentos genéricos", n.nombre)
			}
			for i, name := range names {
				vars[name] = n.args[i]
			}
		}
		if n.nombre == declarante {
			if hay {
				if len(encontrado) != len(vars) {
					return nil, false, fmt.Errorf("herencia genérica ambigua para %s", declarante)
				}
				for name, v := range encontrado {
					if vars[name] != v {
						return nil, false, fmt.Errorf("herencia genérica ambigua para %s", declarante)
					}
				}
			} else {
				encontrado = vars
				hay = true
			}
			continue
		}
		padre, ifaces, err := ctx.superEInterfaces(n.nombre)
		if err != nil {
			// Object is the terminal even with minimal classpaths.
			if n.nombre == "java/lang/Object" {
				continue
			}
			return nil, false, err
		}
		if n.nombre == "java/lang/Object" {
			continue
		}
		// Traverse only branches that can reach the selected declaration.
		var raw []string
		if padre != "" {
			raw = append(raw, padre)
		}
		raw = append(raw, ifaces...)
		if f != "" && (len(names) == 0 || len(vars) > 0) {
			ps, err := argumentosSuperTipados(f, vars, true)
			if err != nil {
				return nil, false, err
			}
			if len(ps) != len(raw) {
				return nil, false, fmt.Errorf("Signature de %s no coincide con jerarquía", n.nombre)
			}
			for i, p := range ps {
				if p.tipo != raw[i] {
					return nil, false, fmt.Errorf("Signature de %s no coincide con supertipo", n.nombre)
				}
				if p.tipo == declarante || ctx.asignableEstricto("L"+p.tipo+";", "L"+declarante+";") {
					q = append(q, nodo{p.tipo, p.argumentos})
				}
			}
		} else {
			for _, p := range raw {
				if p == declarante || ctx.asignableEstricto("L"+p+";", "L"+declarante+";") {
					q = append(q, nodo{nombre: p})
				}
			}
		}
	}
	return encontrado, hay, nil
}

// Convert a normalized type signature back to the source-type representation
// so a subsequent invocation on a parameterized return retains its args.
// A nested generic owner segment is conservatively unsupported by the
// source parser too; no guessed positional mapping.
func tipoDeVueltaFirma(s string, i int) (tipoArgumento, int, bool) {
	var t tipoArgumento
	if i >= len(s) {
		return t, i, false
	}
	switch s[i] {
	case '*':
		t.comodin = '*'
		return t, i + 1, true
	case '+', '-':
		t.comodin = s[i]
		a, j, ok := tipoDeVueltaFirma(s, i+1)
		t.cota = &a
		return t, j, ok
	}
	for i < len(s) && s[i] == '[' {
		t.arreglos++
		i++
	}
	if i >= len(s) {
		return t, i, false
	}
	if s[i] == 'L' {
		j := i + 1
		for j < len(s) && s[j] != '<' && s[j] != ';' {
			j++
		}
		if j >= len(s) {
			return t, i, false
		}
		t.nombre = strings.ReplaceAll(s[i+1:j], "/", ".")
		if s[j] == '<' {
			j++
			for j < len(s) && s[j] != '>' {
				a, k, ok := tipoDeVueltaFirma(s, j)
				if !ok || k <= j {
					return t, i, false
				}
				t.args = append(t.args, a)
				j = k
			}
			if j >= len(s) {
				return t, i, false
			}
			j++
		}
		if j >= len(s) || s[j] != ';' {
			return t, i, false
		}
		return t, j + 1, true
	}
	for name, d := range descPrimitivo {
		if d == s[i:i+1] {
			t.nombre = name
			return t, i + 1, true
		}
	}
	return t, i, false
}

// The method type variable's own formal prefix is parsed independently of
// class formals. This prevents a method <T> from being substituted with
// the receiver's T. Only target-only direct returns are inferred here.
func cotasVueltaMetodo(firma, nombre string, vars map[string]string) ([]string, bool) {
	if len(firma) == 0 || firma[0] != '<' {
		return nil, false
	}
	i := 1
	for i < len(firma) && firma[i] != '>' {
		j := strings.IndexByte(firma[i:], ':')
		if j < 0 {
			return nil, false
		}
		n := firma[i : i+j]
		i += j
		var limites []string
		for i < len(firma) && firma[i] == ':' {
			i++
			if i < len(firma) && firma[i] == ':' {
				continue
			}
			d, k, ok := tipoDeFirma(firma, i, vars)
			if !ok || k <= i || strings.Contains(firma[i:k], "<") {
				return nil, false
			}
			limites = append(limites, d)
			i = k
		}
		if n == nombre {
			return limites, true
		}
	}
	return nil, false
}

func (e *emisor) vistaVuelta(r resultadoLlamada, deseado string) (vueltaInstanciada, error) {
	return e.vistaVueltaConDestino(r, deseado, nil)
}

func (e *emisor) vistaVueltaConDestino(r resultadoLlamada, deseado string, dest *tipoArgumento) (vueltaInstanciada, error) {
	raw := vueltaDe(r.cand.desc)
	result := vueltaInstanciada{desc: raw, known: true}
	if !esTipoDeReferencia(raw) {
		return result, nil
	}
	firma, err := e.ctx.firmaMetodoVuelta(r.cand, r.llamada.nombre)
	if err != nil {
		return result, err
	}
	if firma == "" {
		return result, nil
	}
	result.firma = firma
	i := strings.IndexByte(firma, ')')
	if i < 0 {
		return result, fmt.Errorf("Signature de método inválida")
	}
	ret := firma[i+1:]
	// The normalizer reads the return type only and leaves throws suffix.
	vars := map[string]string{}
	if r.cand.acceso&accStatic == 0 {
		m, ok, err := e.ctx.variablesVuelta(r.receptor, r.cand.dueño, r.generico)
		if err != nil {
			return result, err
		}
		if ok {
			vars = m
		}
	}
	formal := parametrosDeTipoDeFirma(firma)
	for _, n := range formal {
		delete(vars, n)
	}
	if err := e.asignaTiposExplicitosMetodo(r.llamada, firma, vars); err != nil {
		return result, err
	}
	inferencia, err := e.infiereMetodoAnidadoConDestino(firma, r.llamada.args, r.cand, vars, dest)
	if err != nil {
		return result, err
	}
	vars = inferencia.tipos
	result.variables = vars
	// An unchecked/unknown nested parameter cannot prove a target-specific
	// return. Keep its erasure rather than selecting the assignment type.
	for n := range inferencia.activos {
		if vars[n] == "" && strings.Contains(ret, "T"+n+";") {
			return result, nil
		}
	}
	// A direct method type variable is independent of class specialization.
	if len(ret) > 2 && ret[0] == 'T' {
		fin := strings.IndexByte(ret, ';')
		if fin > 1 {
			n := ret[1:fin]
			for _, nombre := range formal {
				if nombre == n && !inferencia.activos[n] {
					limites, ok := cotasVueltaMetodo(firma, n, vars)
					if !ok {
						return result, fmt.Errorf("cotas de retorno genérico no medidas")
					}
					inicio := prefijoFormalObligacion(firma)
					if inicio < 0 || inicio > i || inicio >= len(firma) || firma[inicio] != '(' {
						return result, fmt.Errorf("firma de retorno genérico no válida")
					}
					parametros := firma[inicio:i]
					if strings.Contains(parametros, "T"+n+";") {
						// Only direct evidence from parameters of precisely T can infer T.
						ps := parametros[1:]
						pos := 0
						inferido := ""
						directo := false
						for len(ps) > 0 {
							_, k, ok := tipoDeFirma(ps, 0, map[string]string{n: raw})
							if !ok || k <= 0 {
								return result, fmt.Errorf("inferencia de tipo de método %s no medida", n)
							}
							if ps[:k] == "T"+n+";" && pos < len(r.llamada.args) {
								directo = true
								d, err := e.tipoEstimado(r.llamada.args[pos])
								if err != nil {
									return result, err
								}
								if d != tipoNulo {
									if b, ok := boxingDe[d]; ok {
										d = b
									}
									if !esTipoDeReferencia(d) {
										return result, fmt.Errorf("argumento genérico no referencial %s", d)
									}
									if inferido == "" || e.ctx.asignableEstricto(inferido, d) {
										inferido = d
									} else if !e.ctx.asignableEstricto(d, inferido) {
										// No adivinar una LUB. El destino puede
										// satisfacer ambas cotas si es referencia.
										if esTipoDeReferencia(deseado) && e.ctx.asignableEstricto(d, deseado) && e.ctx.asignableEstricto(inferido, deseado) {
											inferido = deseado
										} else {
											return result, fmt.Errorf("inferencia de tipo de método %s no medida", n)
										}
									}
								}
							} else if strings.Contains(ps[:k], "T"+n+";") {
								return result, fmt.Errorf("inferencia anidada de tipo de método %s no medida", n)
							}
							ps = ps[k:]
							pos++
						}
						if !directo {
							return result, fmt.Errorf("inferencia de tipo de método %s no medida", n)
						}
						if inferido != "" {
							for _, lim := range limites {
								if !e.ctx.asignableEstricto(inferido, lim) {
									return result, fmt.Errorf("argumento %s fuera de cota %s", inferido, lim)
								}
							}
							result.desc = inferido
							return result, nil
						}
						// Todos null: no aportan cota inferior. Se aplica
						// la misma regla de inferencia por destino.
					}
					// No argument constrains this method formal. Java target typing can
					// pick a subtype only if it meets every declared bound.
					result.target = true
					if esTipoDeReferencia(deseado) && e.ctx.asignableEstricto(deseado, raw) {
						for _, lim := range limites {
							if !e.ctx.asignableEstricto(deseado, lim) {
								return result, fmt.Errorf("destino %s fuera de cota %s", deseado, lim)
							}
						}
						result.desc = deseado
					}
					return result, nil
				}
			}
		}
	}
	// A raw receiver legitimately uses erasure; a parameterized ancestor
	// supplies actual variables. No destination-based cast is guessed.
	if len(vars) == 0 && vueltaConVariable(firma) {
		return result, nil
	}
	completo, _, ok := firmaTipoObligacion(firma, i+1, vars)
	if !ok {
		return result, fmt.Errorf("no se puede sustituir el retorno genérico de %s", r.llamada.nombre)
	}
	// Capture of ? extends X is readable as X; ? super X/unbounded is
	// readable only as its erased upper bound.
	dimensiones := 0
	for dimensiones < len(completo) && completo[dimensiones] == '[' {
		dimensiones++
	}
	if dimensiones < len(completo) && completo[dimensiones] == '+' {
		completo = completo[:dimensiones] + completo[dimensiones+1:]
	}
	if dimensiones < len(completo) && (completo[dimensiones] == '-' || completo[dimensiones] == '*') {
		return result, nil
	}
	d, fin, ok := tipoDeFirma(completo, 0, map[string]string{})
	if !ok || fin != len(completo) || !e.ctx.asignableEstricto(d, raw) {
		return result, fmt.Errorf("retorno instanciado %q no coincide con borrado %s", completo, raw)
	}
	result.desc = d
	if t, j, ok := tipoDeVueltaFirma(completo, 0); ok && j == len(completo) {
		result.tipo = &t
	}
	return result, nil
}

// Pure view of an explicit receiver call for type estimation and chaining.
func (e *emisor) estimaVueltaCompleta(v jllamada) (vueltaInstanciada, bool, error) {
	if v.base == nil || v.super {
		return vueltaInstanciada{}, false, nil
	}
	d, g, ok := e.tipoSinEmitirCompleto(v.base)
	if !ok || len(d) == 0 || d[0] != 'L' {
		return vueltaInstanciada{}, false, nil
	}
	receptor := d[1 : len(d)-1]
	tipos := []string{}
	for _, a := range v.args {
		t, err := e.tipoEstimado(a)
		if err != nil {
			return vueltaInstanciada{}, false, nil
		}
		tipos = append(tipos, t)
	}
	cand, err := e.buscarMetodoTipado(receptor, v.nombre, v.args, tipos)
	if err != nil {
		return vueltaInstanciada{}, true, err
	}
	if !propagaGenericoDeLocal {
		return vueltaInstanciada{desc: vueltaDe(cand.desc)}, true, nil
	}
	vv, err := e.vistaVuelta(resultadoLlamada{cand, receptor, g, v}, "")
	if vv.target && err == nil {
		return vv, false, nil
	}
	return vv, true, err
}

// A method invocation used as a receiver needs the erased stack reference
// converted to its proven static type before choosing the next method.
func (e *emisor) expReceptor(x jexpr) (string, error) {
	d, err := e.exp(x)
	if err != nil {
		return "", err
	}
	if _, ok := x.(jllamada); ok && e.ultimaLlamada != nil {
		v, err := e.vistaVuelta(*e.ultimaLlamada, "")
		if err != nil {
			return "", err
		}
		if v.desc != d && esTipoDeReferencia(v.desc) && esTipoDeReferencia(d) && insertaCheckcast {
			if !e.ctx.asignableEstricto(v.desc, d) {
				return "", fmt.Errorf("receptor genérico incompatible")
			}
			e.checkcastDe(v.desc)
			return v.desc, nil
		}
	}
	return d, nil
}
