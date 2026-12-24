package main

import (
	"fmt"
	"strings"
)

// The marker cannot name a Java source class. It is only an internal structural
// pattern generated from a declared method formal, never a resolved type.
const marcadorFormalMetodo = "!inferencia.metodo."

type restriccionesFormal struct {
	iguales, inferiores, superiores, capturas []string
	cotasDestino                              []tipoArgumento // wildcard containment, independent of argument constraints
	capturasSuperiores                        []string        // T selected as a fresh capture from ? super T
	sinEvidencia                              bool
}
type inferenciaAnidada struct {
	tipos              map[string]string
	activos            map[string]bool
	capturasSuperiores map[int]map[string]string // source argument that introduced each capture
}

func copiaFirmas(m map[string]string) map[string]string {
	r := map[string]string{}
	for k, v := range m {
		r[k] = v
	}
	return r
}
func formalDePatron(t tipoArgumento) string {
	if strings.HasPrefix(t.nombre, marcadorFormalMetodo) {
		return strings.TrimPrefix(t.nombre, marcadorFormalMetodo)
	}
	return ""
}
func marcaSinEvidencia(p tipoArgumento, forzados map[string]*restriccionesFormal) {
	if n := formalDePatron(p); n != "" && forzados[n] != nil {
		forzados[n].sinEvidencia = true
	}
	if p.cota != nil {
		marcaSinEvidencia(*p.cota, forzados)
	}
	for _, a := range p.args {
		marcaSinEvidencia(a, forzados)
	}
}

// Project the static actual type onto the required raw ancestor. This is the
// same Signature-based path used by generic receiver returns; no assumption
// about the positional arguments of unrelated classes is permitted.
func (ctx *contextoJava) argumentosInferencia(actual, patron tipoArgumento, permiteHerencia bool) ([]tipoArgumento, bool, error) {
	a, err := ctx.descriptorDe(actual.crudo())
	if err != nil {
		return nil, false, nil
	}
	p, err := ctx.descriptorDe(patron.crudo())
	if err != nil {
		return nil, false, nil
	}
	if a == p {
		return actual.args, true, nil
	}
	if !permiteHerencia || !ctx.asignableEstricto(a, p) {
		return nil, false, fmt.Errorf("tipo %s incompatible con %s", a, p)
	}
	if len(a) < 3 || a[0] != 'L' || len(p) < 3 || p[0] != 'L' {
		return nil, false, nil
	}
	vars, ok, err := ctx.variablesVuelta(a[1:len(a)-1], p[1:len(p)-1], &actual)
	if err != nil || !ok {
		return nil, false, nil
	}
	f, err := ctx.firmaClaseVuelta(p[1 : len(p)-1])
	if err != nil {
		return nil, false, nil
	}
	nombres := parametrosDeTipoDeFirma(f)
	if len(vars) == 0 {
		return nil, true, nil
	}
	if len(nombres) != len(patron.args) {
		return nil, false, nil
	}
	args := []tipoArgumento{}
	for _, n := range nombres {
		t, ok := tipoFirmaGenerica(vars[n])
		if !ok {
			return nil, false, nil
		}
		args = append(args, t)
	}
	return args, true, nil
}

// mode: '=' is invariant equality, '+' is a lower bound, '-' an upper bound.
// Invariant nesting uses equality, while the outer method argument permits
// conversion to its declared generic ancestor. Raw/unknown arguments do not
// supply type evidence; wildcard capture cannot be invented as a concrete T.
func (ctx *contextoJava) recogeInferencia(actual, patron tipoArgumento, mode byte, herencia bool, cs map[string]*restriccionesFormal) error {
	if patron.comodin == '*' {
		return nil
	}
	if patron.comodin != 0 {
		if patron.cota == nil {
			marcaSinEvidencia(patron, cs)
			return nil
		}
		m := patron.comodin
		if actual.comodin != 0 {
			if actual.comodin != m || actual.cota == nil {
				if n := formalDePatron(*patron.cota); n != "" && cs[n] != nil {
					if m == '-' && (actual.comodin == '*' || actual.comodin == '+') {
						// A fresh capture can itself satisfy ? super T
						// when no other argument constrains T. Its lower
						// bound is not the visible upper bound: do not
						// allow another typed lower/equality constraint
						// to turn the capture into a concrete type.
						f, err := ctx.firmaDeArgumento(actual)
						if err != nil {
							return err
						}
						cs[n].capturas = append(cs[n].capturas, f)
						cs[n].capturasSuperiores = append(cs[n].capturasSuperiores, f)
						return nil
					}
					if m == '+' && (actual.comodin == '*' || actual.comodin == '-') {
						// The actual upper bound is Object, not the
						// lower bound of a ? super X capture.
						return ctx.recogeInferencia(tipoArgumento{nombre: "java.lang.Object"}, *patron.cota, '+', true, cs)
					}
				}
				if m == '-' && len(patron.cota.args) > 0 && contieneFormalMetodo(*patron.cota) &&
					(actual.comodin == '*' || actual.comodin == '+') {
					return fmt.Errorf("captura sin límite inferior compatible con tipo parametrizado")
				}
				// An unbounded or lower-bounded capture has Object as
				// its upper bound. It cannot satisfy a parameterized
				// upper bound whose outer class is narrower than Object.
				if m == '+' && len(patron.cota.args) > 0 && contieneFormalMetodo(*patron.cota) && (actual.comodin == '*' || actual.comodin == '-') {
					if d, err := ctx.descriptorDe(patron.cota.crudo()); err == nil && !ctx.asignableEstricto("Ljava/lang/Object;", d) {
						return fmt.Errorf("captura sin límite superior compatible con %s", d)
					}
				}
				marcaSinEvidencia(patron, cs)
				return nil
			}
			actual = *actual.cota
		}
		// A direct wildcard constraint is measured; deeper wildcard containment
		// is deliberately not reinterpreted as invariant equality.
		if formalDePatron(*patron.cota) == "" {
			// For ? extends C<T>, the actual upper type must project
			// onto C by its measured Signature. Its C arguments remain
			// invariant; the outer extends does not make T covariant.
			if m == '+' && len(patron.cota.args) > 0 && contieneFormalMetodo(*patron.cota) {
				return ctx.recogeInferencia(actual, *patron.cota, '+', true, cs)
			}
			marcaSinEvidencia(patron, cs)
			return nil
		}
		return ctx.recogeInferencia(actual, *patron.cota, m, true, cs)
	}
	if actual.comodin != 0 {
		// One invariant use of a wildcard introduces a fresh capture. Preserve
		// its bound as a wildcard rather than treating it as a raw conversion
		// or replacing it with its concrete upper bound inside another type.
		if n := formalDePatron(patron); n != "" && mode == '=' && patron.arreglos == 0 && cs[n] != nil {
			f, err := ctx.firmaDeArgumento(actual)
			if err != nil {
				return err
			}
			cs[n].capturas = append(cs[n].capturas, f)
			return nil
		}
		marcaSinEvidencia(patron, cs)
		return nil
	}
	if patron.arreglos > 0 {
		if actual.arreglos < patron.arreglos {
			marcaSinEvidencia(patron, cs)
			return nil
		}
		actual.arreglos -= patron.arreglos
		patron.arreglos = 0
	}
	if n := formalDePatron(patron); n != "" {
		c := cs[n]
		if c == nil {
			return nil
		}
		// T at the top level may be constrained by boxing; a type argument itself
		// is necessarily a reference.
		d, err := ctx.descriptorDe(actual.crudo())
		if err != nil {
			c.sinEvidencia = true
			return nil
		}
		if !esTipoDeReferencia(d) {
			if b, ok := boxingDe[d]; ok && herencia {
				actual, _ = tipoFirmaGenerica(b)
			} else {
				c.sinEvidencia = true
				return nil
			}
		}
		f, err := ctx.firmaDeArgumento(actual)
		if err != nil {
			c.sinEvidencia = true
			return nil
		}
		switch mode {
		case '=':
			c.iguales = append(c.iguales, f)
		case '+':
			c.inferiores = append(c.inferiores, f)
		case '-':
			c.superiores = append(c.superiores, f)
		}
		return nil
	}
	if len(patron.args) == 0 {
		return nil
	}
	aa, ok, err := ctx.argumentosInferencia(actual, patron, herencia)
	if err != nil {
		return err
	}
	if !ok || len(aa) == 0 {
		marcaSinEvidencia(patron, cs)
		return nil
	}
	if len(aa) != len(patron.args) {
		return fmt.Errorf("aridad del argumento genérico no coincide")
	}
	for i, p := range patron.args {
		if err := ctx.recogeInferencia(aa[i], p, '=', false, cs); err != nil {
			return err
		}
	}
	return nil
}

func (ctx *contextoJava) relacionFirmasInferidas(a, b string) relacionGenerica {
	x, ok := tipoFirmaGenerica(a)
	y, ok2 := tipoFirmaGenerica(b)
	if !ok || !ok2 {
		return genericoDesconocido
	}
	return ctx.subtipoGenerico(x, y, false)
}
func (ctx *contextoJava) eligeFormalAnidado(n string, c *restriccionesFormal) (string, error) {
	// Missing/raw evidence cannot erase an already proven contradiction.
	// Captures from distinct invariant argument positions are fresh, even
	// when both display the same '?'. A single capture may be read at its
	// upper bound (or preserved as a wildcard inside a parameterized result).
	if len(c.capturas) > 0 {
		if len(c.capturas) > 1 || len(c.iguales)+len(c.inferiores)+len(c.superiores) > 0 {
			return "", fmt.Errorf("inferencia de %s: captura invariante no unificable con otra restricción", n)
		}
		// A single captured type can satisfy a wildcard assignment
		// through containment; it still cannot equal a concrete target
		// or unify with a second independent argument capture.
		capt, ok := tipoFirmaGenerica(c.capturas[0])
		if !ok {
			return "", fmt.Errorf("captura no medida de %s", n)
		}
		for _, d := range c.cotasDestino {
			if ctx.contieneArgumentoGenerico(capt, d) != genericoCompatible {
				return "", fmt.Errorf("inferencia de %s: captura fuera de cota de destino", n)
			}
		}
		if c.sinEvidencia {
			return "", nil
		}
		return c.capturas[0], nil
	}
	// With no capture the wildcard target supplies ordinary upper/lower
	// bounds; keep their origin distinct until capture handling above.
	copiada := *c
	copiada.inferiores = append([]string(nil), c.inferiores...)
	copiada.superiores = append([]string(nil), c.superiores...)
	c = &copiada
	for _, d := range c.cotasDestino {
		if d.cota == nil {
			continue
		}
		f, err := ctx.firmaDeArgumento(*d.cota)
		if err != nil {
			return "", err
		}
		if d.comodin == '+' {
			c.superiores = append(c.superiores, f)
		}
		if d.comodin == '-' {
			c.inferiores = append(c.inferiores, f)
		}
	}
	x := ""
	for _, a := range c.iguales {
		if x == "" {
			x = a
		} else if x != a {
			return "", fmt.Errorf("inferencia de %s: restricciones invariantes incompatibles (%s, %s)", n, x, a)
		}
	}
	if x == "" {
		for _, a := range c.inferiores {
			if x == "" || ctx.relacionFirmasInferidas(x, a) == genericoCompatible {
				x = a
			} else if ctx.relacionFirmasInferidas(a, x) != genericoCompatible {
				return "", fmt.Errorf("inferencia de %s: límite inferior común no medido", n)
			}
		}
	}
	if x == "" {
		for _, a := range c.superiores {
			if x == "" || ctx.relacionFirmasInferidas(a, x) == genericoCompatible {
				x = a
			} else if ctx.relacionFirmasInferidas(x, a) != genericoCompatible {
				return "", fmt.Errorf("inferencia de %s: límite superior común no medido", n)
			}
		}
	}
	if x == "" {
		return "", nil
	}
	for _, a := range c.inferiores {
		if ctx.relacionFirmasInferidas(a, x) != genericoCompatible {
			return "", fmt.Errorf("inferencia de %s: %s fuera de límite inferior de %s", n, a, x)
		}
	}
	for _, a := range c.superiores {
		if ctx.relacionFirmasInferidas(x, a) != genericoCompatible {
			return "", fmt.Errorf("inferencia de %s: %s fuera de límite superior %s", n, x, a)
		}
	}
	if c.sinEvidencia {
		return "", nil
	}
	return x, nil
}

// Read every declared class/interface bound, including a bound mentioning an
// already inferred formal. No target-type fallback substitutes a bound.
func firmasCotasAnidadas(firma, nombre string, vars map[string]string) ([]string, bool) {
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
		var cotas []string
		for i < len(firma) && firma[i] == ':' {
			i++
			if i < len(firma) && firma[i] == ':' {
				continue
			}
			k, ok := saltaFirmaTipo(firma, i)
			if !ok || k <= i {
				return nil, false
			}
			if n == nombre {
				f, fin, ok := firmaTipoObligacion(firma, i, vars)
				if !ok || fin != k {
					return nil, false
				}
				cotas = append(cotas, f)
			}
			i = k
		}
		if n == nombre {
			return cotas, true
		}
	}
	return nil, false
}

// Inference for formals constrained by a parameterized argument. The prior
// direct T and genuinely target-only rules remain separate. This function
// never receives the assignment destination, so an invariant constraint
// cannot be weakened by a convenient desired return type.
func (e *emisor) infiereMetodoAnidado(firma string, args []jexpr, cand candidato, vars map[string]string) (inferenciaAnidada, error) {
	return e.infiereMetodoAnidadoConDestino(firma, args, cand, vars, nil)
}

func (e *emisor) infiereMetodoAnidadoConDestino(firma string, args []jexpr, cand candidato, vars map[string]string, dest *tipoArgumento) (inferenciaAnidada, error) {
	out := inferenciaAnidada{tipos: copiaFirmas(vars), activos: map[string]bool{}, capturasSuperiores: map[int]map[string]string{}}
	names := parametrosDeTipoDeFirma(firma)
	if len(names) == 0 {
		return out, nil
	}
	ps, ok := parametrosGenericosFirma(firma)
	if !ok {
		return out, nil
	}
	for _, n := range names {
		if vars[n] != "" {
			out.activos[n] = true
		}
		token := "T" + n + ";"
		for _, p := range ps {
			if p != token && strings.Contains(p, token) {
				out.activos[n] = true
			}
		}
	}
	// A direct method parameter constrains an invariant type argument in
	// the return. Only use contextual evidence for an explicitly typed
	// destination of the same erased class; do not guess a target for raw
	// or unrelated calls.
	directoContextual := false
	directoAnidado := ""
	retorno := ""
	if dest != nil && len(dest.args) > 0 {
		i := strings.IndexByte(firma, ')')
		d, err := e.ctx.descriptorDe(dest.crudo())
		if i >= 0 && err == nil && e.ctx.asignableEstricto(d, vueltaDe(cand.desc)) {
			for _, n := range names {
				if firma[i+1:] == "T"+n+";" && out.activos[n] {
					directoAnidado = n
				}
			}
		}
		if i >= 0 && err == nil && d == vueltaDe(cand.desc) {
			retorno = firma[i+1:]
			for _, n := range names {
				token := "T" + n + ";"
				if !strings.Contains(retorno, "<") || !strings.Contains(retorno, token) {
					continue
				}
				// Target-only formals in a parameterized return must not
				// erase its already known concrete arguments. Direct
				// argument formals still contribute their lower bounds.
				directo := len(ps) == 0
				if !directo {
					usa := false
					for _, p := range ps {
						if strings.Contains(p, token) {
							usa = true
						}
						if p == token {
							directo = true
						}
					}
					if !usa {
						directo = true
					}
				}
				// Previously active formals may carry lower bounds
				// from ? extends T. A concrete generic destination adds
				// equality independently; it cannot discard those bounds.
				if directo || out.activos[n] {
					out.activos[n] = true
					directoContextual = true
				}
			}
		}
	}
	if len(out.activos) == 0 {
		return out, nil
	}
	patrones := copiaFirmas(vars)
	cs := map[string]*restriccionesFormal{}
	for _, n := range names {
		patrones[n] = "L!inferencia/metodo/" + n + ";"
		if out.activos[n] {
			cs[n] = &restriccionesFormal{}
			if vars[n] != "" {
				cs[n].iguales = append(cs[n].iguales, vars[n])
			}
		}
	}
	if directoContextual {
		norm, _, ok := firmaTipoObligacion(retorno, 0, patrones)
		if !ok {
			return out, fmt.Errorf("firma de retorno contextual no medida")
		}
		pat, ok := tipoFirmaGenerica(norm)
		if !ok {
			return out, fmt.Errorf("patrón de retorno contextual no medido")
		}
		if err := e.ctx.recogeDestinoMetodo(*dest, pat, cs); err != nil {
			return out, err
		}
	}

	if directoAnidado != "" {
		f, err := e.ctx.firmaDeArgumento(*dest)
		if err != nil {
			return out, err
		}
		cs[directoAnidado].superiores = append(cs[directoAnidado].superiores, f)
	}
	// The synthetic contextual target supplies bounds, not equality for
	// invariant outer arguments. Keep measured nested-call evidence and
	// verify it against the real instantiated formal after all inference.
	type evidenciaContextual struct {
		firma  string
		actual tipoArgumento
	}
	var evidencia []evidenciaContextual
	for i, x := range args {
		j := i
		if j >= len(ps) {
			if !cand.empaquetar {
				break
			}
			j = len(ps) - 1
		}
		p := ps[j]
		if cand.empaquetar && j == len(ps)-1 && strings.HasPrefix(p, "[") {
			p = p[1:]
		}
		usa := false
		for n := range cs {
			if strings.Contains(p, "T"+n+";") {
				usa = true
			}
		}
		if !usa {
			continue
		}
		norm, k, ok := firmaTipoObligacion(p, 0, patrones)
		if !ok || k != len(p) {
			for n := range cs {
				if strings.Contains(p, "T"+n+";") {
					cs[n].sinEvidencia = true
				}
			}
			continue
		}
		pat, ok := tipoFirmaGenerica(norm)
		if !ok {
			continue
		}
		if esLiteralNulo(x) {
			continue
		}
		act, ok := e.tipoGenericoExpresion(x)
		// A nested poly invocation may be constrained by the instantiated
		// formal of its enclosing call. Unknown outer variables are only
		// contextual wildcards here, never inferred evidence.
		if directoAnidado != "" {
			if l, llamada := x.(jllamada); llamada && strings.Contains(p, "<") {
				contexto := copiaFirmas(vars)
				for _, n := range names {
					if contexto[n] == "" {
						contexto[n] = "*"
					}
				}
				contexto[directoAnidado], _ = e.ctx.firmaDeArgumento(*dest)
				f, k, medido := firmaTipoObligacion(p, 0, contexto)
				if t, valido := tipoFirmaGenerica(f); medido && k == len(p) && valido && len(t.args) > 0 {
					v, resuelta, err := e.vueltaGenericaSinReceptorConDestino(l, &t)
					if err != nil {
						return out, err
					}
					if resuelta && v.tipo != nil {
						act, ok = *v.tipo, true
						evidencia = append(evidencia, evidenciaContextual{p, act})
					}
				}
			}
		}
		if !ok {
			marcaSinEvidencia(pat, cs)
			continue
		}
		antes := map[string]int{}
		for n, c := range cs {
			antes[n] = len(c.capturasSuperiores)
		}
		if err := e.ctx.recogeInferencia(act, pat, '+', true, cs); err != nil {
			return out, err
		}
		for n, c := range cs {
			if len(c.capturasSuperiores) > antes[n] {
				if out.capturasSuperiores[i] == nil {
					out.capturasSuperiores[i] = map[string]string{}
				}
				out.capturasSuperiores[i][n] = c.capturasSuperiores[antes[n]]
			}
		}
	}
	for _, n := range names {
		if c := cs[n]; c != nil {
			x, err := e.ctx.eligeFormalAnidado(n, c)
			if err != nil {
				return out, err
			}
			if x != "" {
				out.tipos[n] = x
			}
		}
	}
	for _, ev := range evidencia {
		f, k, medido := firmaTipoObligacion(ev.firma, 0, out.tipos)
		formal, valido := tipoFirmaGenerica(f)
		if !medido || k != len(ev.firma) || !valido {
			return out, fmt.Errorf("no se puede comprobar el formal de invocación contextual")
		}
		if e.ctx.subtipoGenerico(ev.actual, formal, true) == genericoIncompatible {
			return out, fmt.Errorf("argumento de invocación contextual incompatible con formal instanciado")
		}
	}
	for _, n := range names {
		if !out.activos[n] || out.tipos[n] == "" {
			continue
		}
		bounds, ok := firmasCotasAnidadas(firma, n, out.tipos)
		if !ok {
			return out, fmt.Errorf("cotas de inferencia anidada de %s no medidas", n)
		}
		for _, b := range bounds {
			if e.ctx.relacionFirmasInferidas(out.tipos[n], b) != genericoCompatible {
				return out, fmt.Errorf("inferencia de %s: %s fuera de cota %s", n, out.tipos[n], b)
			}
		}
	}
	return out, nil
}

// A capture introduced while matching this very argument to ? super T
// satisfies that occurrence by identity. Substitute its own wildcard
// instead of constructing the invalid Signature -+X or -*. No other
// argument receives this exception; the inference step already rejects
// multiple captures or other independent argument constraints.
func (inf inferenciaAnidada) firmaArgumentoCapturado(f string, i int) string {
	for n, c := range inf.capturasSuperiores[i] {
		if inf.tipos[n] == c {
			f = strings.ReplaceAll(f, "-T"+n+";", "T"+n+";")
		}
	}
	return f
}

// The destination is not a wildcard-captured argument. A concrete target
// type argument is an invariant equality; ? extends/super sets an upper/
// lower bound, respectively. Preserve the independent argument evidence.
func (ctx *contextoJava) recogeDestinoMetodo(dest, pat tipoArgumento, cs map[string]*restriccionesFormal) error {
	if n := formalDePatron(pat); n != "" && cs[n] != nil {
		if pat.arreglos != 0 {
			return nil
		}
		if dest.comodin == '*' {
			return nil
		}
		if dest.comodin != 0 {
			if dest.cota != nil {
				cs[n].cotasDestino = append(cs[n].cotasDestino, dest)
			}
			return nil
		}
		return ctx.recogeInferencia(dest, pat, '=', false, cs)
	}
	// Even when a target wildcard leaves another formal unresolved, a
	// fixed return argument (for example Long) is not an erased unknown.
	if !contieneFormalMetodo(pat) {
		if ctx.contieneArgumentoGenerico(pat, dest) == genericoIncompatible {
			return fmt.Errorf("argumento fijo del retorno genérico incompatible con el destino")
		}
		return nil
	}

	if dest.comodin != 0 || pat.comodin != 0 || len(pat.args) == 0 || len(dest.args) != len(pat.args) {
		return nil
	}
	a, err := ctx.descriptorDe(dest.crudo())
	b, err2 := ctx.descriptorDe(pat.crudo())
	if err != nil || err2 != nil || a != b {
		return nil
	}
	for i, p := range pat.args {
		if err := ctx.recogeDestinoMetodo(dest.args[i], p, cs); err != nil {
			return err
		}
	}
	return nil
}

func contieneFormalMetodo(t tipoArgumento) bool {
	if formalDePatron(t) != "" {
		return true
	}
	if t.cota != nil && contieneFormalMetodo(*t.cota) {
		return true
	}
	for _, a := range t.args {
		if contieneFormalMetodo(a) {
			return true
		}
	}
	return false
}
