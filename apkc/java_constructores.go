package main

import (
	"fmt"
	"strings"
)

// A constructor is accessible by its declaring type, not a parent found by
// overload resolution. Preserve the measured source-nested synthetic bridge.
func (e *emisor) validaAccesoCtor(interno string, c candidato, super bool) error {
	if c.acceso&accPublic != 0 {
		return nil
	}
	if c.acceso&accPrivate != 0 {
		if interno == e.interno {
			return nil
		}
		if _, own := e.ctx.clasePropia(interno); !super && own && strings.SplitN(interno, "$", 2)[0] == strings.SplitN(e.interno, "$", 2)[0] {
			return nil
		}
	} else if paqueteCampo(interno) == paqueteCampo(e.interno) || (super && c.acceso&accProtected != 0) {
		return nil
	}
	return fmt.Errorf("constructor %s%s no accesible desde %s", interno, c.desc, e.interno)
}

// Emit a real direct parent constructor, including an empty array if the
// only accessible applicable parent constructor is variable arity.
func (e *emisor) invocaSuperImplicito(interno string) error {
	if interno == "java/lang/Object" && e.c.super == "" {
		e.invoca(opInvokespec, interno, "<init>", "()V", 1)
		return nil
	}
	c, err := e.buscaCtorAccesible(interno, nil, true)
	if err != nil {
		return err
	}
	if err := e.compruebaExcepcionesInvocacion(jllamada{nombre: "<init>"}, interno, c, nil, nil); err != nil {
		return err
	}
	n, err := e.argumentosDeLlamada(nil, c)
	if err != nil {
		return err
	}
	e.invoca(opInvokespec, interno, "<init>", c.desc, n+1)
	return nil
}

// Keep the field path (notably R.layout) untouched; for a method receiver use
// the longest actual nested class name provided by the classpath.
func (ctx *contextoJava) tipoDeReceptorEstatico(segs []string) (string, []string, bool) {
	if interno, rest, ok := ctx.tipoDeReferencia(segs); ok {
		for len(rest) > 0 && ctx.anidadaDeclarada(interno, interno+"$"+rest[0], rest[0]) {
			interno += "$" + rest[0]
			rest = rest[1:]
		}
		return interno, rest, true
	}
	return "", nil, false
}

// Java picks among accessible constructors. A narrower but inaccessible
// overload cannot suppress an accessible wider candidate.
func (e *emisor) candidatosCtorAccesibles(interno string, tipos []string, super, conVarargs bool) ([]candidato, error) {
	cs, err := e.ctx.candidatosDe(interno, "<init>", len(tipos), conVarargs)
	if err != nil {
		return nil, err
	}
	visibles := make([]candidato, 0, len(cs))
	for _, c := range cs {
		if e.validaAccesoCtor(interno, c, super) == nil {
			visibles = append(visibles, c)
		}
	}
	if len(visibles) == 0 && len(cs) > 0 {
		return nil, fmt.Errorf("constructor %s no accesible desde %s", interno, e.interno)
	}
	return visibles, nil
}

func (e *emisor) buscaCtorAccesible(interno string, tipos []string, super bool) (candidato, error) {
	cs, err := e.candidatosCtorAccesibles(interno, tipos, super, true)
	if err != nil {
		return candidato{}, err
	}
	c, err := e.ctx.eligeCtor(interno, cs, tipos)
	if err != nil {
		return candidato{}, err
	}
	// elegirSobrecarga traditionally trusts a single candidate for methods.
	// Constructor calls never skip applicability, even when only one exists.
	_, _, ps := splitDescriptor(c.desc)
	if c.empaquetar {
		if len(ps) == 0 || !esArreglo(ps[len(ps)-1]) || len(tipos) < len(ps)-1 {
			return candidato{}, fmt.Errorf("constructor varargs inválido %s%s", interno, c.desc)
		}
	} else if len(ps) != len(tipos) {
		return candidato{}, fmt.Errorf("aridad de constructor inválida %s%s", interno, c.desc)
	}
	for i, t := range tipos {
		var p string
		if c.empaquetar && i >= len(ps)-1 {
			p = ps[len(ps)-1][1:]
		} else {
			p = ps[i]
		}
		if !e.ctx.asignable(t, p) {
			return candidato{}, fmt.Errorf("constructor %s%s: argumento %d %s incompatible con %s", interno, c.desc, i+1, t, p)
		}
	}
	return c, nil
}

// Strict fixed arity, then loose fixed arity, then variable arity. For the
// third phase compare substituted element types, not array descriptors:
// int... is more specific than long..., despite int[] not subtype long[].
func (ctx *contextoJava) eligeCtor(interno string, cs []candidato, tipos []string) (candidato, error) {
	for _, cabe := range []func(string, string) bool{ctx.asignableEstricto, ctx.asignable} {
		apl := ctx.aplicablesDe(cs, tipos, cabe)
		if len(apl) == 1 {
			return apl[0], nil
		}
		if len(apl) > 1 {
			if c, ok := ctx.masEspecificaDe(apl); ok {
				return c, nil
			}
			return candidato{}, fmt.Errorf("constructor ambiguo %s con argumentos (%s)", interno, strings.Join(tipos, " "))
		}
	}
	var apl []candidato
	for _, c := range cs {
		if !c.varargs {
			continue
		}
		_, _, ps := splitDescriptor(c.desc)
		if len(ps) == 0 || !esArreglo(ps[len(ps)-1]) || len(tipos) < len(ps)-1 {
			continue
		}
		ok := true
		for i, t := range tipos {
			if !ctx.asignable(t, elementoCtorVarargs(ps, i)) {
				ok = false
				break
			}
		}
		if ok {
			c.empaquetar = true
			apl = append(apl, c)
		}
	}
	if len(apl) == 1 {
		return apl[0], nil
	}
	var maximos []candidato
	for _, a := range apl {
		_, _, pa := splitDescriptor(a.desc)
		maximo := true
		for _, b := range apl {
			if a.desc == b.desc {
				continue
			}
			_, _, pb := splitDescriptor(b.desc)
			n := len(tipos)
			if len(pb) == n+1 {
				n++
			}
			for i := 0; i < n; i++ {
				if !ctx.asignableEstricto(elementoCtorVarargs(pa, i), elementoCtorVarargs(pb, i)) {
					maximo = false
					break
				}
			}
			if !maximo {
				break
			}
		}
		if maximo {
			maximos = append(maximos, a)
		}
	}
	if len(maximos) == 1 {
		return maximos[0], nil
	}
	if len(apl) > 0 {
		return candidato{}, fmt.Errorf("constructor varargs ambiguo %s con argumentos (%s)", interno, strings.Join(tipos, " "))
	}
	// Preserve the historical array diagnostic for a single candidate whose
	// applicability failed specifically on an array conversion. This changes
	// no overload choice: all phases have already failed.
	if len(cs) == 1 {
		_, _, ps := splitDescriptor(cs[0].desc)
		for i, desde := range tipos {
			var hasta string
			if cs[0].varargs && len(ps) > 0 && i >= len(ps)-1 && esArreglo(ps[len(ps)-1]) {
				hasta = ps[len(ps)-1][1:]
				if len(tipos) == len(ps) && i == len(ps)-1 && esArreglo(desde) && !ctx.asignableEstricto(desde, ps[i]) {
					// Both fixed and variable arity were inapplicable.
					// Prefer the actual declared array type for diagnostics.
					hasta = ps[i]
				}
			} else if i < len(ps) {
				hasta = ps[i]
			}
			if hasta != "" && (esArreglo(desde) || esArreglo(hasta)) && !ctx.asignable(desde, hasta) {
				return candidato{}, fmt.Errorf("el argumento %d es %s y el parámetro %s no admite esa conversión de arreglo", i+1, desde, hasta)
			}
		}
	}
	// Preserve the historical error shape for unresolved overloads.
	return candidato{}, fmt.Errorf("el metodo %s.<init> con %d argumentos no esta en %s o no tiene sobrecargas aplicables a (%s)", interno, len(tipos), interno, strings.Join(tipos, " "))
}

func elementoCtorVarargs(ps []string, i int) string {
	if i < len(ps)-1 {
		return ps[i]
	}
	return ps[len(ps)-1][1:]
}

func (e *emisor) delegaConstructor(interno string, l jllamada, super bool) (string, error) {
	if e.estatico || !e.esCtor {
		return "", fmt.Errorf("delegación de constructor fuera de constructor")
	}
	tipos := make([]string, 0, len(l.args))
	for _, a := range l.args {
		t, err := e.tipoEstimado(a)
		if err != nil {
			return "", err
		}
		tipos = append(tipos, t)
	}
	c, err := e.buscaCtorAccesible(interno, tipos, super)
	if err != nil {
		return "", err
	}
	if err := e.compruebaExcepcionesInvocacion(l, interno, c, nil, nil); err != nil {
		return "", err
	}
	e.cargaDe(0, "L")
	n, err := e.argumentosDeLlamada(l.args, c)
	if err != nil {
		return "", err
	}
	e.invoca(opInvokespec, interno, "<init>", c.desc, n+1)
	return "V", nil
}

// Resolve a complete source type name without recursing into the import
// resolver. Keep every package segment and use '$' only after a class exists.
func (ctx *contextoJava) tipoCalificadoReal(nombre string) (string, bool) {
	bits := strings.Split(nombre, ".")
	resuelto := ""
	for corte := len(bits); corte > 0; corte-- {
		c := strings.Join(bits[:corte], "/")
		if !ctx.hay(c) {
			continue
		}
		valido := true
		for _, b := range bits[corte:] {
			anidada := c + "$" + b
			if !ctx.anidadaDeclarada(c, anidada, b) {
				valido = false
				break
			}
			c = anidada
		}
		if valido {
			if resuelto != "" && resuelto != c {
				return "", false
			}
			resuelto = c
		}
	}
	return resuelto, resuelto != ""
}

// The name alone is not proof of source nesting: a top-level binary class can
// legally contain '$'. Require the actual source declaration or InnerClasses.
func (ctx *contextoJava) anidadaDeclarada(exterior, interior, simple string) bool {
	if c, ok := ctx.clasePropia(interior); ok {
		return c.encierre != nil && internoDe(c.encierre.paquete, c.encierre.nombre) == exterior && simpleDeClase(c) == simple
	}
	c, err := ctx.busc.claseDelJar(interior)
	if err != nil {
		return false
	}
	for _, in := range c.Inners {
		if in.inner == "L"+interior+";" && in.outer == "L"+exterior+";" && in.name == simple {
			return true
		}
	}
	return false
}
