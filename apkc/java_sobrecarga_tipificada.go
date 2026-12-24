package main

import (
	"fmt"
	"strings"
)

// No se usa la información inferida de var ni la de campos, llamadas,
// capturas o proyecciones a un antecesor. Solo las declaraciones del AST.
func (e *emisor) buscarMetodoTipado(interno, nombre string, args []jexpr, tipos []string) (candidato, error) {
	cands, err := e.ctx.candidatosDe(interno, nombre, len(args), true)
	if err != nil {
		return candidato{}, err
	}
	return e.elegirSobrecargaTipada(interno, nombre, cands, args, tipos)
}

func (e *emisor) elegirSobrecargaTipada(interno, nombre string, cands []candidato, args []jexpr, tipos []string) (candidato, error) {
	f := e.filtraSobrecargaInvariante(nombre, cands, args, tipos)
	if len(f) == len(cands) {
		return e.ctx.elegirSobrecarga(interno, nombre, cands, len(args), tipos)
	}
	// El atajo histórico de una sola candidata no comprueba todas las
	// conversiones. No usarlo tras eliminar candidatas: comprobar las fases
	// de descriptor incluso si solo queda una.
	for _, cabe := range []func(string, string) bool{e.ctx.asignableEstricto, e.ctx.asignable} {
		a := e.ctx.aplicablesDe(f, tipos, cabe)
		if len(a) == 1 {
			return a[0], nil
		}
		if len(a) > 1 {
			return e.ctx.elegirSobrecarga(interno, nombre, f, len(args), tipos)
		}
	}
	return candidato{}, fmt.Errorf("%s.%s: ninguna sobrecarga aplicable tras comprobar parámetros genéricos invariantes", interno, nombre)
}

func (e *emisor) filtraSobrecargaInvariante(nombre string, cands []candidato, args []jexpr, tipos []string) []candidato {
	if len(cands) < 2 || len(args) != len(tipos) {
		return cands
	}
	vistos := map[string]bool{}
	for _, c := range cands {
		_, _, ps := splitDescriptor(c.desc)
		k := strings.Join(ps, "|")
		if c.varargs || len(ps) != len(args) || vistos[k] || (c.acceso&accStatic != cands[0].acceso&accStatic) {
			return cands
		}
		vistos[k] = true
	}
	firmas := make([]string, len(args))
	for i, x := range args {
		a, ok := x.(jacceso)
		if !ok || a.base != nil {
			continue
		}
		lv, ok := e.locales[a.nombre]
		if !ok || !lv.genericoDeclarado || lv.generico == nil || lv.desc != tipos[i] || len(lv.generico.args) == 0 {
			continue
		}
		f, err := e.ctx.firmaDeArgumento(*lv.generico)
		if err == nil && e.ctx.firmaInvarianteCompleta(f) {
			firmas[i] = f
		}
	}
	out := make([]candidato, 0, len(cands))
	for _, c := range cands {
		if !e.incompatibleInvariante(nombre, c, firmas, tipos) {
			out = append(out, c)
		}
	}
	return out
}

func (e *emisor) incompatibleInvariante(nombre string, c candidato, firmas, tipos []string) bool {
	f, err := e.ctx.firmaMetodoVuelta(c, nombre)
	if err != nil || !strings.HasPrefix(f, "(") {
		return false // sin firma o método con parámetros de tipo propios
	}
	if c.acceso&accStatic == 0 {
		// Una clase miembro de un outer genérico puede carecer de
		// parámetros propios: un outer crudo borra sus métodos de instancia.
		if strings.Contains(c.dueño, "$") {
			return false
		}
		fc, err := e.ctx.firmaClaseVuelta(c.dueño)
		if err != nil || len(parametrosDeTipoDeFirma(fc)) != 0 {
			return false // el receptor podría ser crudo o necesitar sustitución
		}
	}
	ps, ok := parametrosGenericosFirma(f)
	_, _, borrados := splitDescriptor(c.desc)
	if !ok || len(ps) != len(firmas) || len(borrados) != len(firmas) {
		return false
	}
	for i, p := range ps {
		if firmas[i] == "" || firmas[i] == p || !strings.HasPrefix(tipos[i], "L") || tipos[i] != borrados[i] ||
			!strings.Contains(p, "<") || !e.ctx.firmaInvarianteCompleta(p) {
			continue
		}
		origen, ok := tipoFirmaGenerica(firmas[i])
		destino, ok2 := tipoFirmaGenerica(p)
		if !ok || !ok2 {
			continue
		}
		od, err := e.ctx.descriptorDe(origen.crudo())
		dd, err2 := e.ctx.descriptorDe(destino.crudo())
		if err == nil && err2 == nil && od == tipos[i] && dd == od &&
			e.ctx.subtipoGenerico(origen, destino, false) == genericoIncompatible {
			return true
		}
	}
	return false
}

// El parser de firmas rechaza variables T; además comprobamos recursivamente
// la aridad real, también de tipos internos de argumentos. Un tipo crudo,
// un comodín o una clase sin metadatos no constituyen prueba de incompatibilidad.
func (ctx *contextoJava) firmaInvarianteCompleta(f string) bool {
	t, ok := tipoFirmaGenerica(f)
	var completa func(tipoArgumento) bool
	completa = func(t tipoArgumento) bool {
		if t.comodin != 0 || strings.Contains(t.nombre, "$") {
			return false // sin inferir argumentos de clases miembro
		}
		if p, primitivo := descPrimitivo[t.nombre]; primitivo {
			return t.arreglos > 0 && p != "V" && len(t.args) == 0
		}
		interno, err := ctx.tipoAInterno(t.nombre)
		if err != nil {
			return false
		}
		fc, err := ctx.firmaClaseVuelta(interno)
		if err != nil || len(parametrosDeTipoDeFirma(fc)) != len(t.args) {
			return false
		}
		for _, a := range t.args {
			if !completa(a) {
				return false
			}
		}
		return true
	}
	return ok && completa(t)
}
