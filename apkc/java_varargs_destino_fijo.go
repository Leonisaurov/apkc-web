package main

import "strings"

// Only an explicitly declared reference type is a raw destination. An
// erased descriptor alone (e.g. from a classpath method without Signature)
// cannot establish a contextual generic formal.
func destinoCrudoDeclarado(d string) *tipoArgumento {
	if !esTipoDeReferencia(d) {
		return nil
	}
	t, ok := tipoFirmaGenerica(d)
	if !ok {
		return nil
	}
	return &t
}

// formalesFijosInstanciados obtains source formals without changing the selected
// JVM descriptor. In particular Optional<String>.orElse(T) has source String
// even though the bytecode takes Object. Raw/captured/unknown receiver
// information is not a reason to invent a more restrictive cast.
func (e *emisor) formalesFijosInstanciados(l jllamada, receptor string, cand candidato, dest *tipoArgumento, ps []string) []string {
	f, err := e.ctx.firmaMetodoVuelta(cand, l.nombre)
	if err != nil {
		return nil
	}
	vars := map[string]string{}
	var g *tipoArgumento
	if cand.acceso&accStatic == 0 {
		// A member class can carry the enclosing generic receiver
		// without declaring its own type variables in Signature.
		// Without source information, avoid inventing that specialization.
		fc, err := e.ctx.firmaClaseVuelta(cand.dueño)
		if err != nil || (cand.decl == nil && strings.Contains(cand.dueño, "$")) {
			return nil
		}
		if strings.HasPrefix(fc, "<") {
			if l.base != nil {
				_, g, _ = e.tipoSinEmitirCompleto(l.base)
			}
			m, known, err := e.ctx.variablesVuelta(receptor, cand.dueño, g)
			if err != nil || !known || len(m) != len(parametrosDeTipoDeFirma(fc)) {
				// A raw receiver has no actual class arguments.
				return nil
			}
			vars = m
		}
	}
	// An explicit source declaration is evidence even when all parameters
	// are raw and consequently the class file has no Signature.
	if f == "" && cand.decl != nil {
		return ps
	}
	formales, ok := parametrosGenericosFirma(f)
	if !ok || len(formales) != len(ps) {
		return nil
	}
	if names := parametrosDeTipoDeFirma(f); len(names) > 0 {
		for _, n := range names {
			delete(vars, n) // a method formal can shadow a class formal
		}
		if err := e.asignaTiposExplicitosMetodo(l, f, vars); err != nil {
			return nil // the existing invocation validation diagnoses this
		}
		// Reuse proved inference results rather than treating erased Object
		// as the source target. This view is pure; it emits no operand.
		v, err := e.vistaVueltaConDestino(resultadoLlamada{cand, receptor, g, l}, "", dest)
		if err == nil {
			for n, x := range v.variables {
				vars[n] = x
			}
			// The existing direct-return inference has an independent path
			// for <T> T id(T): its measured result descriptor is T, but
			// that path does not populate the variable map. Only reuse it
			// for the exact direct formal and non-target-only inference.
			if j := strings.IndexByte(f, ')'); j >= 0 && !v.target && esTipoDeReferencia(v.desc) && v.desc != vueltaDe(cand.desc) {
				for _, n := range names {
					token := "T" + n + ";"
					if f[j+1:] != token || vars[n] != "" {
						continue
					}
					for _, p := range formales {
						if p == token {
							vars[n] = v.desc
							break
						}
					}
				}
			}
		}
	}
	for i, f := range formales {
		if norm, k, ok := firmaTipoObligacion(f, 0, vars); ok && k == len(f) {
			formales[i] = norm
		} else {
			formales[i] = ""
		}
	}
	return formales
}

// Adapt only a nested invocation while lowering its operand. The outer
// Methodref remains the selected erased descriptor; the inserted cast is
// the instantiated formal's erasure, which may be wider than the nested
// result's source type. This preserves left-to-right exception order.
func (e *emisor) argumentosFijosConDestino(l jllamada, receptor string, cand candidato, dest *tipoArgumento) (int, error) {
	_, _, ps := splitDescriptor(cand.desc)
	var formales []string
	for _, arg := range l.args {
		if _, nested := arg.(jllamada); nested {
			formales = e.formalesFijosInstanciados(l, receptor, cand, dest, ps)
			break
		}
	}
	for i, arg := range l.args {
		d := ""
		if i < len(ps) {
			d = ps[i]
		}
		var g *tipoArgumento
		if _, nested := arg.(jllamada); nested && len(formales) == len(ps) && i < len(ps) {
			// Top-level wildcard capture is not a concrete Java target:
			// List<? super String>.add(next()) uses Object, not String.
			// Only a known reference subtype of the JVM parameter can
			// tighten the adaptation; the invoke's descriptor is untouched.
			t, ok := tipoFirmaGenerica(formales[i])
			if ok && t.comodin == 0 {
				if erased, err := e.ctx.descriptorDe(t.crudo()); err == nil && (erased == d || (esTipoDeReferencia(erased) && esTipoDeReferencia(d) && e.ctx.asignableEstricto(erased, d))) {
					g = &t
					d = erased
				}
			}
		}
		if _, err := e.expAGenerico(arg, d, g); err != nil {
			return 0, err
		}
	}
	return len(l.args), nil
}
