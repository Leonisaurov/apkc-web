package main

import (
	"fmt"
	"strings"
)

// Check class formals only when their own class-file Signature supplies them.
// Raw usage, missing metadata and unsupported wildcard capture remain unknown;
// no bound is guessed from a method Signature or an erased declaration.
func (ctx *contextoJava) validaCotasClase(interno string, args []tipoArgumento) error {
	if len(args) == 0 || ctx.busc == nil || ctx.validandoCotasClase {
		return nil
	}
	firma, formales, conocida := ctx.formalesClaseFuenteMedidos(interno)
	if !conocida || len(formales) != len(args) {
		return nil
	}
	ctx.validandoCotasClase = true
	defer func() { ctx.validandoCotasClase = false }()
	// Collect the independent argument evidence first, so a bound may refer
	// to an earlier or later formal, including itself (an F-bound).
	vars := map[string]string{}
	for i, arg := range args {
		if arg.comodin != 0 {
			continue
		}
		if f, err := ctx.firmaDeArgumento(arg); err == nil {
			vars[formales[i]] = f
		}
	}
	for i, arg := range args {
		actual := arg
		if (arg.comodin == '-' || arg.comodin == '+') && arg.cota != nil {
			actual = *arg.cota
		} else if arg.comodin != 0 || vars[formales[i]] == "" {
			continue
		}
		medida, err := ctx.firmaDeArgumento(actual)
		if err != nil {
			continue
		}
		for _, raw := range firmasCotasClaseCrudas(firma, formales[i]) {
			rechazar := false
			f, fin, ok := firmaTipoObligacion(raw, 0, vars)
			if ok && fin == len(raw) {
				if b, ok := tipoFirmaGenerica(f); ok {
					if arg.comodin == '+' {
						rechazar = ctx.interseccionCotaImposible(actual, b)
					} else {
						rechazar = ctx.relacionCotaClase(actual, b) == genericoIncompatible
					}
				}
			} else {
				// An unknown formal is a fresh capture, not Object or a
				// textual wildcard. Only independently proved constraints
				// are allowed to reject it.
				rechazar = ctx.dependenciaCapturaImposible(arg, actual, raw, formales, args, firma) ||
					ctx.capturaFImposible(arg, actual, raw, formales[i], vars)
			}
			if rechazar {
				return fmt.Errorf("argumento de tipo %s fuera de cota genérica de %s.%s (%s)", medida, interno, formales[i], raw)
			}
		}
	}
	return nil
}

// Process independent bounds even when another refers to an unknown capture.
// Return the exact measured Signature spans; resolution is performed per bound.
func firmasCotasClaseCrudas(firma, nombre string) []string {
	i := 1 // caller has already checked the complete formal prefix
	for i < len(firma) && firma[i] != '>' {
		j := strings.IndexByte(firma[i:], ':')
		if j < 0 {
			return nil
		}
		n := firma[i : i+j]
		i += j
		var cotas []string
		for i < len(firma) && firma[i] == ':' {
			i++
			if i < len(firma) && firma[i] == ':' {
				continue
			}
			k, ok := saltaFirmaTipo(firma, i)
			if !ok || k <= i {
				return nil
			}
			if n == nombre {
				cotas = append(cotas, firma[i:k])
			}
			i = k
		}
		if n == nombre {
			return cotas
		}
	}
	return nil
}

// The ordinary assignment checker returns false when a hierarchy edge is
// unavailable. That is not proof that a declared bound has been violated.
// Walk the complete measured erased hierarchy, including source declarations,
// before turning such an absence into a diagnostic.
func (ctx *contextoJava) jerarquiaMedidaCota(desc string) bool {
	if desc == "" {
		return false
	}
	if desc[0] == '[' {
		return ctx.jerarquiaMedidaCota(desc[1:])
	}
	if desc[0] != 'L' {
		return len(desc) == 1 && desc[0] != 'V'
	}
	if len(desc) < 3 || desc[len(desc)-1] != ';' {
		return false
	}
	pila := []string{desc[1 : len(desc)-1]}
	vistos := map[string]bool{}
	for len(pila) > 0 {
		n := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		if n == "" || n == "java/lang/Object" || vistos[n] {
			continue
		}
		vistos[n] = true
		p, is, err := ctx.superEInterfaces(n)
		if err != nil {
			return false
		}
		pila = append(pila, p)
		pila = append(pila, is...)
	}
	return true
}

func (ctx *contextoJava) tipoMedidoCota(t tipoArgumento) bool {
	if t.comodin != 0 {
		return t.cota == nil || ctx.tipoMedidoCota(*t.cota)
	}
	d, err := ctx.descriptorDe(t.crudo())
	if err != nil || !ctx.jerarquiaMedidaCota(d) {
		return false
	}
	for _, arg := range t.args {
		if !ctx.tipoMedidoCota(arg) {
			return false
		}
	}
	return true
}

// A generic supertype projection with a missing class Signature may represent
// an erased stub, not a raw source declaration. Only source edges (whose
// declarations we have), or class-file edges with actual Signature metadata,
// may be used to prove a parameterized bound incompatible.
func (ctx *contextoJava) proyeccionMedidaCota(desde, hasta string) bool {
	pila := []string{desde}
	vistos := map[string]bool{}
	for len(pila) > 0 {
		n := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		if n == hasta || vistos[n] {
			continue
		}
		vistos[n] = true
		p, is, err := ctx.superEInterfaces(n)
		if err != nil {
			return false
		}
		faltaFirma := false
		if _, propia := ctx.clasePropia(n); !propia {
			c, err := ctx.busc.claseDelJar(n)
			if err != nil {
				return false
			}
			faltaFirma = c.Signature == ""
		}
		for _, padre := range append([]string{p}, is...) {
			if padre == hasta || (padre != "" && ctx.asignableEstricto("L"+padre+";", "L"+hasta+";")) {
				// No generic arguments can have been lost on an edge to
				// a positively known non-generic parent. Its own complete
				// Signature can still fix the next parameterized ancestor.
				// In contrast, absence on an edge to a generic/unknown
				// parent remains unknown (e.g. stripped Raw -> Self<T>).
				if faltaFirma && !ctx.sinFormalesMedidoCota(padre) {
					return false
				}
				pila = append(pila, padre)
			}
		}
	}
	return true
}

// A missing Signature alone never proves zero formals. The full
// present class Signature beginning with a superclass (not a formal prefix)
// establishes that this declaration has zero own type parameters.
func (ctx *contextoJava) sinFormalesMedidoCota(interno string) bool {
	if c, propia := ctx.clasePropia(interno); propia {
		return len(c.formales) == 0
	}
	c, err := ctx.busc.claseDelJar(interno)
	if err != nil || c.Signature == "" || c.Signature[0] != 'L' {
		return false
	}
	for i := 0; i < len(c.Signature); {
		if c.Signature[i] != 'L' {
			return false
		}
		j, ok := saltaFirmaTipo(c.Signature, i)
		if !ok || j <= i {
			return false
		}
		i = j
	}
	return true
}

func (ctx *contextoJava) relacionCotaClase(a, b tipoArgumento) relacionGenerica {
	r := ctx.subtipoGenerico(a, b, false)
	if r != genericoIncompatible {
		return r
	}
	if !ctx.tipoMedidoCota(a) || !ctx.tipoMedidoCota(b) {
		return genericoDesconocido
	}
	da, err := ctx.descriptorDe(a.crudo())
	db, err2 := ctx.descriptorDe(b.crudo())
	if err != nil || err2 != nil {
		return genericoDesconocido
	}
	if len(b.args) > 0 && da != db && ctx.asignableEstricto(da, db) {
		if da[0] != 'L' || db[0] != 'L' ||
			!ctx.proyeccionMedidaCota(da[1:len(da)-1], db[1:len(db)-1]) {
			return genericoDesconocido
		}
		// The projected arguments may themselves mention a stripped or
		// incomplete hierarchy. Do not treat that absence as a contradiction.
		vars, ok, err := ctx.variablesVuelta(da[1:len(da)-1], db[1:len(db)-1], &a)
		if err != nil || !ok {
			return genericoDesconocido
		}
		for _, f := range vars {
			t, ok := tipoFirmaGenerica(f)
			if !ok || !ctx.tipoMedidoCota(t) {
				return genericoDesconocido
			}
		}
	}
	return r
}
