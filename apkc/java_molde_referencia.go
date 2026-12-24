package main

// compatibilidadMoldeReferencia checks the erased nominal casting
// conversion, rather than mistaking every JVM checkcast instruction for
// a Java source conversion. "medida" means the required hierarchy is
// available. Unknown metadata must not manufacture an incompatibility
// (or enable new conversions that were not supported before).
//
// JLS 5.5 / 5.1.6: incomparable classes cannot share a subclass;
// a non-final class can share a subtype with an unrelated interface.
// A final class cannot add interfaces. Array casts recurse over reference
// component types; primitive components must agree exactly, and array
// to scalar conversions are limited to Object and the two marker interfaces.
func (ctx *contextoJava) compatibilidadMoldeReferencia(desde, hasta string) (posible, medida bool) {
	if !esTipoDeReferencia(desde) || !esTipoDeReferencia(hasta) {
		return false, true
	}
	if ctx.asignableEstricto(desde, hasta) || ctx.asignableEstricto(hasta, desde) {
		return true, true
	}
	if esArreglo(desde) || esArreglo(hasta) {
		if !esArreglo(desde) || !esArreglo(hasta) {
			return false, true
		}
		a, b := desde[1:], hasta[1:]
		if !esTipoDeReferencia(a) || !esTipoDeReferencia(b) {
			return a == b, true
		}
		return ctx.compatibilidadMoldeReferencia(a, b)
	}
	a, okA := ctx.claseDeCota(desde)
	b, okB := ctx.claseDeCota(hasta)
	if !okA || !okB || !ctx.jerarquiaMedidaCota(desde) || !ctx.jerarquiaMedidaCota(hasta) {
		return false, false
	}
	// Widening/narrowing by subtyping was already checked. Two interfaces
	// can have an implementing class; an open class can gain an interface.
	return (a.interfaz || b.interfaz) && !a.final && !b.final, true
}
