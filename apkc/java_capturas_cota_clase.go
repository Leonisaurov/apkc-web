package main

import "strings"

type claseCota struct {
	interfaz bool
	final    bool
}

// Only use access flags from measured classes. Arrays are known final
// reference types even without a ClassFile of their own.
func (ctx *contextoJava) claseDeCota(desc string) (claseCota, bool) {
	if desc == "" {
		return claseCota{}, false
	}
	if desc[0] == '[' {
		return claseCota{final: true}, true
	}
	if desc[0] != 'L' || len(desc) < 3 || desc[len(desc)-1] != ';' {
		return claseCota{}, false
	}
	flags, err := ctx.accesosDe(desc[1 : len(desc)-1])
	if err != nil {
		return claseCota{}, false
	}
	return claseCota{interfaz: flags&accInterface != 0, final: flags&accFinal != 0}, true
}

// A wildcard upper bound forms an intersection, not a subtype assertion.
// Two incomparable classes cannot share a subclass. A final class cannot
// acquire another interface. Open class/interface combinations stay possible.
func (ctx *contextoJava) interseccionCotaImposible(a, b tipoArgumento) bool {
	if !ctx.tipoMedidoCota(a) || !ctx.tipoMedidoCota(b) {
		return false
	}
	da, err := ctx.descriptorDe(a.crudo())
	db, err2 := ctx.descriptorDe(b.crudo())
	if err != nil || err2 != nil {
		return false
	}
	ab, ba := ctx.asignableEstricto(da, db), ctx.asignableEstricto(db, da)
	ca, oka := ctx.claseDeCota(da)
	cb, okb := ctx.claseDeCota(db)
	if oka && okb && ((!ca.interfaz && !cb.interfaz && !ab && !ba) ||
		(ca.final && !ab) || (cb.final && !ba)) {
		return true
	}
	// A known parameterized ancestor cannot be inherited twice with
	// disjoint invariant arguments. An open wildcard can contain an exact
	// argument, so do not mistake CBox<?> for a contradictory parameterization.
	if ab && len(b.args) > 0 && ctx.proyeccionDisjuntaCota(a, b, db) {
		return true
	}
	if ba && len(a.args) > 0 && ctx.proyeccionDisjuntaCota(b, a, da) {
		return true
	}
	return false
}

// Return only measured, non-raw argument projections. No Signature on a
// third-party edge is unknown rather than proof of a raw inheritance.
func (ctx *contextoJava) argumentosProyectadosCota(a tipoArgumento, destino string) ([]tipoArgumento, bool) {
	da, err := ctx.descriptorDe(a.crudo())
	if err != nil || len(da) < 3 || da[0] != 'L' || len(destino) < 3 || destino[0] != 'L' {
		return nil, false
	}
	di := destino[1 : len(destino)-1]
	f, err := ctx.firmaClaseVuelta(di)
	if err != nil {
		return nil, false
	}
	n, ok := aridadFormalClase(f)
	if !ok {
		return nil, false
	}
	if da == destino {
		return a.args, len(a.args) == n
	}
	desde := da[1 : len(da)-1]
	if !ctx.proyeccionMedidaCota(desde, di) {
		return nil, false
	}
	vars, ok, err := ctx.variablesVuelta(desde, di, &a)
	if err != nil || !ok {
		return nil, false
	}
	var args []tipoArgumento
	for _, name := range parametrosDeTipoDeFirma(f) {
		t, ok := tipoFirmaGenerica(vars[name])
		if !ok || !ctx.tipoMedidoCota(t) {
			return nil, false
		}
		args = append(args, t)
	}
	return args, len(args) == n
}

func (ctx *contextoJava) proyeccionDisjuntaCota(a, b tipoArgumento, destino string) bool {
	actuales, ok := ctx.argumentosProyectadosCota(a, destino)
	if !ok || len(actuales) != len(b.args) {
		return false
	}
	for i, x := range actuales {
		y := b.args[i]
		// A pair of existential ranges may overlap. Check known exact
		// arguments or whether a measured wildcard contains an exact one.
		if x.comodin != 0 && y.comodin != 0 {
			continue
		}
		if !ctx.tipoMedidoCota(x) || !ctx.tipoMedidoCota(y) {
			continue
		}
		if x.comodin != 0 {
			x, y = y, x
		}
		switch y.comodin {
		case '*':
			continue
		case '+':
			if y.cota != nil && ctx.relacionCotaClase(x, *y.cota) == genericoIncompatible {
				return true
			}
		case '-':
			if y.cota != nil && ctx.relacionCotaClase(*y.cota, x) == genericoIncompatible {
				return true
			}
		case 0:
			xf, xerr := ctx.firmaDeArgumento(x)
			yf, yerr := ctx.firmaDeArgumento(y)
			if xerr == nil && yerr == nil && xf != yf {
				return true
			}
		}
	}
	return false
}

// A direct dependent bound B extends A may name a different capture.
// This rule covers A whose declared bound is Object. It never substitutes an
// unknown capture with Object; instead use a lower witness when supplied or
// compare the upper constraints admitted by the actual declaration.
func (ctx *contextoJava) dependenciaCapturaImposible(arg, actual tipoArgumento, raw string, formales []string, args []tipoArgumento, firma string) bool {
	if len(raw) < 3 || raw[0] != 'T' || raw[len(raw)-1] != ';' || !ctx.tipoMedidoCota(actual) {
		return false
	}
	ref := raw[1 : len(raw)-1]
	for j, n := range formales {
		if n != ref {
			continue
		}
		d := args[j]
		cotas := firmasCotasClaseCrudas(firma, n)
		if d.comodin == 0 || !ctx.tipoMedidoCota(d) || len(cotas) != 1 || cotas[0] != "Ljava/lang/Object;" {
			return false
		}
		if d.comodin == '-' && d.cota != nil {
			if arg.comodin == '+' {
				return ctx.interseccionCotaImposible(actual, *d.cota)
			}
			return ctx.relacionCotaClase(actual, *d.cota) == genericoIncompatible
		}
		if d.comodin != '*' && d.comodin != '+' {
			return false
		}
		// An independent exact or lower argument is not a subtype of a
		// fresh upper-only capture. For an upper wildcard the upper bound
		// may already enclose the capture, or an interface can intersect it.
		if arg.comodin != '+' {
			return true
		}
		sup := tipoArgumento{nombre: "java.lang.Object"}
		if d.cota != nil {
			sup = *d.cota
		}
		desc, err := ctx.descriptorDe(actual.crudo())
		if err != nil {
			return false
		}
		clase, ok := ctx.claseDeCota(desc)
		if !ok {
			return false
		}
		if clase.interfaz {
			return ctx.interseccionCotaImposible(sup, actual)
		}
		return ctx.relacionCotaClase(sup, actual) == genericoIncompatible
	}
	return false
}

const marcadorCotaCaptura = "L!apkc-captura!;"
const nombreCotaCaptura = "!apkc-captura!"

// For a direct invariant self occurrence F<CAP>, the measured projection of
// the wildcard bound onto F can identify an exact witness for CAP. Upper
// capture requires witness <: upper; lower capture requires lower <: witness.
// The marker never enters emitted or resolved types. Nested existential
// patterns and missing/raw projections remain unknown.
func (ctx *contextoJava) capturaFImposible(arg, actual tipoArgumento, raw, formal string, vars map[string]string) bool {
	if arg.comodin != '+' && arg.comodin != '-' {
		return false
	}
	copias := map[string]string{}
	for n, f := range vars {
		copias[n] = f
	}
	copias[formal] = marcadorCotaCaptura
	pf, fin, ok := firmaTipoObligacion(raw, 0, copias)
	if !ok || fin != len(raw) {
		return false
	}
	patron, ok := tipoFirmaGenerica(pf)
	if !ok || patron.arreglos != 0 || patron.comodin != 0 || len(patron.args) == 0 {
		return false
	}
	indices := []int{}
	for i, t := range patron.args {
		if t.nombre == nombreCotaCaptura && t.comodin == 0 && t.arreglos == 0 && len(t.args) == 0 {
			indices = append(indices, i)
		} else if contieneMarcaCota(t) {
			return false
		}
	}
	if len(indices) == 0 {
		return false
	}
	erased := tipoArgumento{nombre: patron.nombre}
	if arg.comodin == '+' {
		if ctx.interseccionCotaImposible(actual, erased) {
			return true
		}
	} else if ctx.relacionCotaClase(actual, erased) == genericoIncompatible {
		return true
	}
	dest, err := ctx.descriptorDe(erased.crudo())
	if err != nil {
		return false
	}
	origen, err := ctx.descriptorDe(actual.crudo())
	if err != nil || !ctx.asignableEstricto(origen, dest) {
		return false
	}
	proy, ok := ctx.argumentosProyectadosCota(actual, dest)
	if !ok || len(proy) != len(patron.args) {
		return false
	}
	var testigo string
	var tipoTestigo tipoArgumento
	for _, i := range indices {
		x := proy[i]
		if x.comodin != 0 || !ctx.tipoMedidoCota(x) {
			return false
		}
		f, err := ctx.firmaDeArgumento(x)
		if err != nil {
			return false
		}
		if testigo != "" && testigo != f {
			return true
		}
		testigo, tipoTestigo = f, x
	}
	if arg.comodin == '+' {
		if ctx.relacionCotaClase(tipoTestigo, actual) == genericoIncompatible {
			return true
		}
	} else if ctx.relacionCotaClase(actual, tipoTestigo) == genericoIncompatible {
		return true
	}
	// Only now substitute the measured witness into the complete original
	// bound. Other invariant positions still have to agree.
	copias[formal] = testigo
	f, fin, ok := firmaTipoObligacion(raw, 0, copias)
	if !ok || fin != len(raw) {
		return false
	}
	b, ok := tipoFirmaGenerica(f)
	if !ok {
		return false
	}
	if arg.comodin == '+' {
		return ctx.interseccionCotaImposible(actual, b)
	}
	return ctx.relacionCotaClase(actual, b) == genericoIncompatible
}

func contieneMarcaCota(t tipoArgumento) bool {
	if strings.Contains(t.nombre, nombreCotaCaptura) {
		return true
	}
	if t.cota != nil && contieneMarcaCota(*t.cota) {
		return true
	}
	for _, a := range t.args {
		if contieneMarcaCota(a) {
			return true
		}
	}
	return false
}
