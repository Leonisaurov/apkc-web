package main

import (
	"fmt"
	"strings"
)

// The JVM invocation retains its erased descriptor, but a packed Java
// varargs array has the runtime component of the instantiated type. Only
// reify when an explicit assignment/return/fixed-parameter target and the
// actual selected candidate's Signature prove that concrete component.
// This does not guess a least common bound or an ambient target.
func (e *emisor) arregloVarargsContextual(l jllamada, receptor string, cand candidato, dest *tipoArgumento) (string, error) {
	if !cand.empaquetar || !cand.varargs || dest == nil {
		return "", nil
	}
	d, err := e.ctx.descriptorDe(dest.crudo())
	crudo := len(dest.args) == 0
	if err != nil || (!crudo && d != vueltaDe(cand.desc)) || (crudo && !e.ctx.asignableEstricto(vueltaDe(cand.desc), d)) {
		return "", nil
	}
	f, err := e.ctx.firmaMetodoVuelta(cand, l.nombre)
	if err != nil || f == "" {
		return "", nil
	}
	ps, ok := parametrosGenericosFirma(f)
	if !ok || len(ps) == 0 {
		return "", nil
	}
	p := ps[len(ps)-1]
	variable := strings.TrimLeft(p, "[")
	if len(variable) < 3 || variable[0] != 'T' || variable[len(variable)-1] != ';' || p == variable {
		return "", nil
	}
	n := variable[1 : len(variable)-1]
	formal := false
	for _, x := range parametrosDeTipoDeFirma(f) {
		if x == n {
			formal = true
			break
		}
	}
	if !formal {
		return "", nil
	}
	var g *tipoArgumento
	if l.base != nil && cand.acceso&accStatic == 0 {
		_, g, _ = e.tipoSinEmitirCompleto(l.base)
	}
	v, err := e.vistaVueltaConDestino(resultadoLlamada{cand, receptor, g, l}, d, dest)
	if err != nil {
		if crudo {
			return "", nil
		}
		return "", err
	}
	elegido := v.variables[n]
	if elegido == "" || elegido[0] == '*' || elegido[0] == '+' || elegido[0] == '-' {
		return "", nil
	}
	norm, k, ok := firmaTipoObligacion(p, 0, v.variables)
	if !ok || k != len(p) {
		if crudo {
			return "", nil
		}
		return "", fmt.Errorf("tipo de arreglo varargs contextual sin Signature completa")
	}
	reif, fin, ok := tipoDeFirma(norm, 0, map[string]string{})
	_, _, borrados := splitDescriptor(cand.desc)
	if !ok || fin != len(norm) || !esArreglo(reif) || len(borrados) == 0 || !e.ctx.asignableEstricto(reif, borrados[len(borrados)-1]) {
		if crudo {
			return "", nil
		}
		return "", fmt.Errorf("arreglo varargs contextual %s incompatible con descriptor %s", norm, cand.desc)
	}
	return reif, nil
}
