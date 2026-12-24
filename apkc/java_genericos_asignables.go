package main

import (
	"fmt"
	"strings"
)

// Compatibility records the evidence instead of equating erased descriptors.
// Raw conversion is legal (unchecked), while a missing Signature is unknown.
type relacionGenerica uint8

const (
	genericoDesconocido relacionGenerica = iota
	genericoCompatible
	genericoCrudo
	genericoIncompatible
)

func tipoFirmaGenerica(f string) (tipoArgumento, bool) {
	t, j, ok := tipoDeVueltaFirma(f, 0)
	return t, ok && j == len(f)
}

func (ctx *contextoJava) contieneArgumentoGenerico(origen, destino tipoArgumento) relacionGenerica {
	if destino.comodin == '*' {
		return genericoCompatible
	}
	if destino.comodin == 0 {
		if origen.comodin != 0 {
			return genericoIncompatible
		}
		a, e := ctx.firmaDeArgumento(origen)
		b, e2 := ctx.firmaDeArgumento(destino)
		if e != nil || e2 != nil {
			return genericoDesconocido
		}
		if a == b {
			return genericoCompatible
		}
		return genericoIncompatible
	}
	if destino.cota == nil {
		return genericoDesconocido
	}
	switch destino.comodin {
	case '+':
		if origen.comodin == '-' { // ? super X has only Object as upper bound.
			origen = tipoArgumento{nombre: "java.lang.Object"}
		} else if origen.comodin == '*' {
			origen = tipoArgumento{nombre: "java.lang.Object"}
		} else if origen.comodin == '+' && origen.cota != nil {
			origen = *origen.cota
		}
		return ctx.subtipoGenerico(origen, *destino.cota, false)
	case '-':
		if origen.comodin == '*' || origen.comodin == '+' {
			return genericoIncompatible
		}
		if origen.comodin == '-' && origen.cota != nil {
			origen = *origen.cota
		}
		return ctx.subtipoGenerico(*destino.cota, origen, false)
	}
	return genericoDesconocido
}

// Project an actual generic type onto its expected raw ancestor. Equality of
// arguments is invariant; only the destination's explicit wildcard widens it.
func (ctx *contextoJava) subtipoGenerico(origen, destino tipoArgumento, permitirCrudo bool) relacionGenerica {
	od, e := ctx.descriptorDe(origen.crudo())
	dd, e2 := ctx.descriptorDe(destino.crudo())
	if e != nil || e2 != nil {
		return genericoDesconocido
	}
	if !ctx.asignableEstricto(od, dd) {
		return genericoIncompatible
	}
	if len(destino.args) == 0 {
		return genericoCompatible
	}
	if origen.arreglos != destino.arreglos {
		return genericoIncompatible
	}
	if origen.arreglos > 0 {
		origen.arreglos = 0
		destino.arreglos = 0
		return ctx.subtipoGenerico(origen, destino, permitirCrudo)
	}
	actuales := origen.args
	if od != dd {
		if !esTipoDeReferencia(od) || od[0] != 'L' || dd[0] != 'L' {
			return genericoIncompatible
		}
		ri, di := od[1:len(od)-1], dd[1:len(dd)-1]
		vars, ok, err := ctx.variablesVuelta(ri, di, &origen)
		if err != nil || !ok {
			return genericoDesconocido
		}
		f, err := ctx.firmaClaseVuelta(di)
		if err != nil {
			return genericoDesconocido
		}
		names := parametrosDeTipoDeFirma(f)
		if len(names) != len(destino.args) {
			return genericoDesconocido
		}
		actuales = nil
		if len(vars) > 0 {
			for _, n := range names {
				t, ok := tipoFirmaGenerica(vars[n])
				if !ok {
					return genericoDesconocido
				}
				actuales = append(actuales, t)
			}
		}
	}
	if len(actuales) == 0 {
		// A raw type converts unchecked only when the destination really declares
		// type parameters. Missing metadata is not proof of a raw declaration.
		if dd[0] != 'L' {
			return genericoDesconocido
		}
		f, err := ctx.firmaClaseVuelta(dd[1 : len(dd)-1])
		if err != nil || len(parametrosDeTipoDeFirma(f)) != len(destino.args) {
			return genericoDesconocido
		}
		if permitirCrudo {
			return genericoCrudo
		}
		return genericoIncompatible
	}
	if len(actuales) != len(destino.args) {
		return genericoIncompatible
	}
	r := genericoCompatible
	for i, d := range destino.args {
		a := ctx.contieneArgumentoGenerico(actuales[i], d)
		if a == genericoIncompatible {
			return a
		}
		if a != genericoCompatible {
			r = genericoDesconocido
		}
	}
	return r
}

func (e *emisor) tipoGenericoExpresion(x jexpr) (tipoArgumento, bool) {
	// The ordinary estimate covers explicit receivers. The two other
	// invocation spellings also need their actual selected return Signature.
	if l, ok := x.(jllamada); ok {
		if v, known := e.vueltaGenericaSinReceptor(l); known {
			if v.tipo != nil {
				return *v.tipo, true
			}
			return tipoFirmaGenerica(v.desc)
		}
	}
	d, g, ok := e.tipoSinEmitirCompleto(x)
	if !ok {
		d2, err := e.tipoEstimado(x)
		if err != nil {
			return tipoArgumento{}, false
		}
		d = d2
	}
	// A non-parameterized source local/parameter can store its raw
	// spelling (e.g. nombre="String[]", arreglos=0). The descriptor
	// is the canonical static shape, including every array dimension.
	// Keep actual generic arguments/captures but do not lose rank for
	// an ordinary raw type when collecting T[] constraints.
	if g != nil && (len(g.args) > 0 || g.comodin != 0) {
		return *g, true
	}
	return tipoFirmaGenerica(d)
}

// Purely resolve qualified static or implicit invocations for an argument
// whose generic return would otherwise be lost at the erased descriptor.
func (e *emisor) vueltaGenericaSinReceptor(l jllamada) (vueltaInstanciada, bool) {
	v, ok, err := e.vueltaGenericaSinReceptorConDestino(l, nil)
	return v, ok && err == nil && !v.target
}

func (e *emisor) vueltaGenericaSinReceptorConDestino(l jllamada, dest *tipoArgumento) (vueltaInstanciada, bool, error) {
	var cand candidato
	var receptor string
	var err error
	if l.super {
		receptor, err = e.superDe()
		if err != nil {
			return vueltaInstanciada{}, false, nil
		}
	} else if l.base == nil {
		cands, err := e.candidatasSinReceptor(l.nombre, l.args)
		if err != nil || len(cands) != 1 {
			return vueltaInstanciada{}, false, nil
		}
		cand = cands[0]
		receptor = e.interno
		if cand.dueño != e.interno && !e.ctx.asignableEstricto("L"+e.interno+";", "L"+cand.dueño+";") {
			receptor = cand.dueño
		}
	} else if a, ok := l.base.(jacceso); ok {
		segs, base := aplanar(a)
		if base != nil || len(segs) == 0 || e.locales[segs[0]].desc != "" {
			return vueltaInstanciada{}, false, nil
		}
		r, rest, ok := e.ctx.tipoDeReferencia(segs)
		if !ok || len(rest) != 0 {
			return vueltaInstanciada{}, false, nil
		}
		receptor = r
	} else {
		return vueltaInstanciada{}, false, nil
	}
	if cand.desc == "" {
		tipos := []string{}
		for _, a := range l.args {
			t, err := e.tipoEstimado(a)
			if err != nil {
				return vueltaInstanciada{}, false, nil
			}
			tipos = append(tipos, t)
		}
		cand, err = e.buscarMetodoTipado(receptor, l.nombre, l.args, tipos)
		if err != nil {
			return vueltaInstanciada{}, false, nil
		}
		if l.base != nil && cand.acceso&accStatic == 0 {
			return vueltaInstanciada{}, false, nil
		}
	}
	d := ""
	if dest != nil {
		d, _ = e.ctx.descriptorDe(dest.crudo())
	}
	v, err := e.vistaVueltaConDestino(resultadoLlamada{cand, receptor, nil, l}, d, dest)
	return v, true, err
}

func (e *emisor) expAGenerico(x jexpr, d string, g *tipoArgumento) (string, error) {
	r, err := e.expAConDestinoGenerico(x, d, g)
	if err != nil {
		return r, err
	}
	if g == nil || len(g.args) == 0 || esLiteralNulo(x) {
		return r, nil
	}
	var t tipoArgumento
	var ok bool
	// Use the selected overload, not the expected erased type, to check calls.
	if _, es := x.(jllamada); es && e.ultimaLlamada != nil {
		v, err := e.vistaVueltaConDestino(*e.ultimaLlamada, d, g)
		if err != nil {
			return "", err
		}
		if v.tipo != nil {
			t, ok = *v.tipo, true
		} else {
			t, ok = tipoFirmaGenerica(v.desc)
		}
	} else {
		t, ok = e.tipoGenericoExpresion(x)
	}
	if ok && e.ctx.subtipoGenerico(t, *g, true) == genericoIncompatible {
		a, _ := e.ctx.firmaDeArgumento(t)
		b, _ := e.ctx.firmaDeArgumento(*g)
		return "", fmt.Errorf("linea %d: tipo genérico %s no asignable a %s", lineaDeExpr(x), a, b)
	}
	return r, nil
}

// Signature method parameter shapes can be scanned even when some method
// formals are not inferred. Their names are never borrowed from the receiver.
func parametrosGenericosFirma(f string) ([]string, bool) {
	i := strings.IndexByte(f, '(')
	if i < 0 {
		return nil, false
	}
	i++
	// A temporary substitution is only for measuring boundaries, never for compatibility.
	vars := map[string]string{}
	for j := 0; j < len(f); j++ {
		if f[j] == 'T' {
			k := strings.IndexByte(f[j:], ';')
			if k > 1 {
				vars[f[j+1:j+k]] = "Ljava/lang/Object;"
			}
		}
	}
	var ps []string
	for i < len(f) && f[i] != ')' {
		_, j, ok := firmaTipoObligacion(f, i, vars)
		if !ok || j <= i {
			return nil, false
		}
		ps = append(ps, f[i:j])
		i = j
	}
	return ps, i < len(f) && f[i] == ')'
}

func (e *emisor) validaArgumentosGenericos(l jllamada, receptor string, cand candidato, g *tipoArgumento) error {
	return e.validaArgumentosGenericosConDestino(l, receptor, cand, g, nil)
}
func (e *emisor) validaArgumentosGenericosConDestino(l jllamada, receptor string, cand candidato, g, destino *tipoArgumento) error {
	if len(l.args) == 0 && len(l.tiposExplicitos) == 0 {
		return nil
	}
	f, err := e.ctx.firmaMetodoVuelta(cand, l.nombre)
	if err != nil || f == "" {
		if len(l.tiposExplicitos) > 0 {
			return fmt.Errorf("linea %d: los argumentos explícitos requieren Signature de método genérico", l.donde.linea)
		}
		return nil
	}
	ps, ok := parametrosGenericosFirma(f)
	if !ok {
		return nil
	}
	if !cand.empaquetar && len(ps) != len(l.args) {
		return nil
	}
	vars := map[string]string{}
	if cand.acceso&accStatic == 0 {
		v, ok, err := e.ctx.variablesVuelta(receptor, cand.dueño, g)
		if ok && err == nil {
			vars = v
		}
		// Calling a member through a genuinely raw receiver erases member parameter types.
		fc, er := e.ctx.firmaClaseVuelta(cand.dueño)
		if er == nil && len(parametrosDeTipoDeFirma(fc)) > 0 && len(vars) == 0 && len(l.tiposExplicitos) == 0 {
			return nil
		}
	}
	for _, n := range parametrosDeTipoDeFirma(f) {
		delete(vars, n)
	}
	if err := e.asignaTiposExplicitosMetodo(l, f, vars); err != nil {
		return err
	}
	inferencia, err := e.infiereMetodoAnidadoConDestino(f, l.args, cand, vars, destino)
	if err != nil {
		return fmt.Errorf("linea %d: %w", l.donde.linea, err)
	}
	vars = inferencia.tipos
	for i, x := range l.args {
		if esLiteralNulo(x) {
			continue
		}
		j := i
		if j >= len(ps) {
			if !cand.empaquetar {
				return nil
			}
			j = len(ps) - 1
		}
		p := ps[j]
		if cand.empaquetar && j == len(ps)-1 && strings.HasPrefix(p, "[") {
			p = p[1:]
		}
		pCapturado := inferencia.firmaArgumentoCapturado(p, i)
		norm, k, ok := firmaTipoObligacion(pCapturado, 0, vars)
		if !ok || k != len(pCapturado) {
			continue
		} // unsupported method-level inference
		if !strings.Contains(p, "<") && !strings.HasPrefix(p, "T") && !strings.HasPrefix(p, "[T") {
			continue
		}
		dest, ok := tipoFirmaGenerica(norm)
		if !ok {
			continue
		}
		src, ok := e.tipoGenericoExpresion(x)
		if l, llamada := x.(jllamada); llamada && dest.comodin == 0 && len(dest.args) > 0 {
			v, resuelta, err := e.vueltaGenericaSinReceptorConDestino(l, &dest)
			if err != nil {
				return err
			}
			if resuelta {
				if v.tipo != nil {
					src, ok = *v.tipo, true
				} else if len(parametrosDeTipoDeFirma(v.firma)) > 0 && vueltaConVariable(v.firma) {
					return fmt.Errorf("linea %d: argumento genérico de invocación sin tipo contextual comprobado", l.donde.linea)
				}
			}
		}
		if !ok {
			continue
		}
		sd, _ := e.ctx.descriptorDe(src.crudo())
		if box, ok := boxingDe[sd]; ok {
			src, _ = tipoFirmaGenerica(box)
		}
		r := genericoDesconocido
		// A captured ? extends T / ? may only receive null; ? super T may
		// receive T or any subtype. A wildcard argument of a nested type is
		// handled by the containment rule, not by erasure.
		switch dest.comodin {
		case '+', '*':
			r = genericoIncompatible
		case '-':
			if dest.cota != nil {
				r = e.ctx.subtipoGenerico(src, *dest.cota, true)
			}
		default:
			r = e.ctx.subtipoGenerico(src, dest, true)
		}
		if r == genericoIncompatible {
			a, _ := e.ctx.firmaDeArgumento(src)
			return fmt.Errorf("linea %d: argumento %d de %s: tipo genérico %s incompatible con %s", l.donde.linea, i+1, l.nombre, a, norm)
		}
	}
	return nil
}

// Type witnesses belong to method formals, not receiver type variables.
// They become equality constraints and are checked against every declared
// bound and actual argument by the same inference engine.
func (e *emisor) asignaTiposExplicitosMetodo(l jllamada, firma string, vars map[string]string) error {
	if len(l.tiposExplicitos) == 0 {
		return nil
	}
	names := parametrosDeTipoDeFirma(firma)
	if len(names) != len(l.tiposExplicitos) {
		return fmt.Errorf("linea %d: aridad de argumentos explícitos del método incompatible", l.donde.linea)
	}
	for i, t := range l.tiposExplicitos {
		d, err := e.ctx.descriptorDe(t.crudo())
		if err != nil {
			return err
		}
		if t.comodin != 0 || !esTipoDeReferencia(d) {
			return fmt.Errorf("linea %d: argumento explícito de método no referencial", l.donde.linea)
		}
		f, err := e.ctx.firmaDeArgumento(t)
		if err != nil {
			return err
		}
		vars[names[i]] = f
	}
	return nil
}
