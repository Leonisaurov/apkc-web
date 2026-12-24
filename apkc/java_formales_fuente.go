package main

import (
	"fmt"
	"strings"
)

// Formal declarations (not uses of type arguments) carry a distinct AST.
type formalTipoFuente struct {
	nombre string
	cotas  []tipoArgumento
	donde  pos
}

func (a *analizadorJava) formalesTipoFuente() ([]formalTipoFuente, error) {
	if !a.es('p', "<") {
		return nil, nil
	}
	a.avanzar()
	var fs []formalTipoFuente
	for {
		t := a.actual()
		if t.kind != 'i' {
			return nil, fmt.Errorf("linea %d: se esperaba nombre de parámetro de tipo", t.donde.linea)
		}
		f := formalTipoFuente{nombre: a.avanzar().valor, donde: t.donde}
		if a.es('k', "extends") {
			a.avanzar()
			for {
				b, err := a.argumentoDeTipoSinComodin()
				if err != nil {
					return nil, err
				}
				f.cotas = append(f.cotas, b)
				if !a.es('p', "&") {
					break
				}
				a.avanzar()
			}
		}
		fs = append(fs, f)
		if !a.es('p', ",") {
			break
		}
		a.avanzar()
	}
	if err := a.cierraAngulo(); err != nil {
		return nil, err
	}
	return fs, nil
}

// Initial semantic frontier: declaration-only compilation units. Until
// variable-aware expression typing and constructor/invocation inference are
// measured, do not erase unknown source variables and then accept bodies.
// Ordinary projects without source formals keep the existing compiler path.
type formalResueltoFuente struct {
	f           *formalTipoFuente
	ambito      map[string]*formalResueltoFuente
	borrado     string
	estado      byte
	inaccesible bool
}

type ambitoFormalesFuente map[string]*formalResueltoFuente

func ambitoFormalFuente(fs []formalTipoFuente, exterior ambitoFormalesFuente, estatico bool) (ambitoFormalesFuente, error) {
	a := ambitoFormalesFuente{}
	for n, f := range exterior {
		if estatico {
			copia := *f
			copia.inaccesible = true
			a[n] = &copia
		} else {
			a[n] = f
		}
	}
	vistos := map[string]bool{}
	for i := range fs {
		f := &fs[i]
		if vistos[f.nombre] {
			return nil, fmt.Errorf("linea %d: parámetro de tipo duplicado %s", f.donde.linea, f.nombre)
		}
		vistos[f.nombre] = true
		a[f.nombre] = &formalResueltoFuente{f: f, ambito: a}
	}
	return a, nil
}

func (ctx *contextoJava) borradoFormalFuente(f *formalResueltoFuente) (string, error) {
	if f.inaccesible {
		return "", fmt.Errorf("parámetro de tipo %s no disponible en contexto estático", f.f.nombre)
	}
	if f.estado == 2 {
		return f.borrado, nil
	}
	if f.estado == 1 {
		return "", fmt.Errorf("ciclo de cotas del parámetro de tipo %s", f.f.nombre)
	}
	f.estado = 1
	b := "java.lang.Object"
	if len(f.f.cotas) > 0 {
		t := f.f.cotas[0]
		if _, primitivo := descPrimitivo[t.nombre]; primitivo || t.arreglos != 0 || t.comodin != 0 {
			return "", fmt.Errorf("cota de %s debe ser tipo de referencia nominal o variable", f.f.nombre)
		}
		if otro, ok := f.ambito[t.nombre]; ok {
			if len(t.args) != 0 || len(f.f.cotas) != 1 {
				return "", fmt.Errorf("una cota variable %s no admite argumentos ni intersección adicional", t.nombre)
			}
			var err error
			b, err = ctx.borradoFormalFuente(otro)
			if err != nil {
				return "", err
			}
		} else {
			n, err := ctx.tipoAInterno(t.nombre)
			if err != nil {
				return "", err
			}
			b = strings.ReplaceAll(n, "/", ".")
		}
	}
	f.estado, f.borrado = 2, b
	return b, nil
}

// Mark each lexical type-variable reference before descriptor emission. The
// declared name is retained in Signature; the erasure is never guessed from
// a variable spelling or from its use's target type.
func (ctx *contextoJava) marcaFormalFuente(t *tipoArgumento, a ambitoFormalesFuente) error {
	if t == nil {
		return nil
	}
	if t.comodin != 0 {
		return ctx.marcaFormalFuente(t.cota, a)
	}
	if f, ok := a[t.nombre]; ok {
		if len(t.args) != 0 {
			return fmt.Errorf("la variable de tipo %s no admite argumentos", t.nombre)
		}
		b, err := ctx.borradoFormalFuente(f)
		if err != nil {
			return err
		}
		t.formalBorrado = b
		return nil
	}
	if _, primitivo := descPrimitivo[t.nombre]; !primitivo {
		if _, err := ctx.tipoAInterno(t.nombre); err != nil {
			return err
		}
	}
	if len(t.args) > 0 {
		if _, primitivo := descPrimitivo[t.nombre]; primitivo {
			return fmt.Errorf("el primitivo %s no admite argumentos", t.nombre)
		}
	}
	for i := range t.args {
		if err := ctx.marcaFormalFuente(&t.args[i], a); err != nil {
			return err
		}
	}
	return nil
}

func (ctx *contextoJava) preparaPrefijoFormalFuente(fs []formalTipoFuente, a ambitoFormalesFuente) (string, error) {
	if len(fs) == 0 {
		return "", nil
	}
	for i := range fs {
		if _, err := ctx.borradoFormalFuente(a[fs[i].nombre]); err != nil {
			return "", fmt.Errorf("linea %d: %w", fs[i].donde.linea, err)
		}
	}
	var s strings.Builder
	s.WriteByte('<')
	// Prefixes are serialized before all source formal owners are measured.
	// Validate applications in a separate pass, with the complete scopes.
	antes := ctx.validandoCotasClase
	ctx.validandoCotasClase = true
	defer func() { ctx.validandoCotasClase = antes }()
	for i := range fs {
		f := &fs[i]
		s.WriteString(f.nombre)
		s.WriteByte(':')
		if len(f.cotas) == 0 {
			s.WriteString("Ljava/lang/Object;")
			continue
		}
		usados := map[string]bool{}
		for j := range f.cotas {
			t := &f.cotas[j]
			if t.arreglos != 0 || t.comodin != 0 {
				return "", fmt.Errorf("linea %d: cota de %s no nominal", f.donde.linea, f.nombre)
			}
			if _, prim := descPrimitivo[t.nombre]; prim {
				return "", fmt.Errorf("linea %d: cota primitiva de %s", f.donde.linea, f.nombre)
			}
			if err := ctx.marcaFormalFuente(t, a); err != nil {
				return "", fmt.Errorf("linea %d: %w", f.donde.linea, err)
			}
			if t.formalBorrado != "" && (j != 0 || len(f.cotas) != 1) {
				return "", fmt.Errorf("linea %d: cota variable de %s con intersección no válida", f.donde.linea, f.nombre)
			}
			d, err := ctx.descriptorDe(t.crudo())
			if err != nil {
				return "", err
			}
			if usados[d] {
				return "", fmt.Errorf("linea %d: cotas repetidas por borrado en %s", f.donde.linea, f.nombre)
			}
			usados[d] = true
			if t.formalBorrado == "" {
				flags, err := ctx.accesosDe(internoDeDescriptor(d))
				if err != nil {
					return "", err
				}
				if j > 0 && flags&accInterface == 0 {
					return "", fmt.Errorf("linea %d: sólo interfaces pueden seguir la primera cota de %s", f.donde.linea, f.nombre)
				}
				if j > 0 || flags&accInterface != 0 {
					s.WriteByte(':')
				}
			}
			firma, err := ctx.firmaDeArgumento(*t)
			if err != nil {
				return "", err
			}
			s.WriteString(firma)
		}
	}
	s.WriteByte('>')
	return s.String(), nil
}

func contieneFormalFuente(t tipoArgumento) bool {
	if t.formalBorrado != "" {
		return true
	}
	if t.cota != nil && contieneFormalFuente(*t.cota) {
		return true
	}
	for _, a := range t.args {
		if contieneFormalFuente(a) {
			return true
		}
	}
	return false
}

// For a source declaration, the prefix is produced from its own AST,
// independent of any class-file Signature. Other owners require a measured
// class Signature as before. Return only positively known formal names.
func (ctx *contextoJava) formalesClaseFuenteMedidos(interno string) (string, []string, bool) {
	if c, propia := ctx.clasePropia(interno); propia {
		if len(c.formales) == 0 {
			return "", nil, true
		}
		if c.firmaFormales == "" {
			return "", nil, false
		}
		nombres := make([]string, len(c.formales))
		for i, f := range c.formales {
			nombres[i] = f.nombre
		}
		return c.firmaFormales, nombres, true
	}
	c, err := ctx.busc.claseDelJar(interno)
	if err != nil {
		return "", nil, false
	}
	if _, ok := aridadFormalClase(c.Signature); !ok {
		return "", nil, false
	}
	return c.Signature, parametrosDeTipoDeFirma(c.Signature), true
}

// This slice allows a source variable as an argument only at an owner slot
// with a measured unconstrained declared bound. A dependent/parameterized
// bound needs symbolic implication between the source and target formal
// scopes; checking only erasure would accept false programs.
func (ctx *contextoJava) validaAplicacionFormalFuente(t tipoArgumento) error {
	if t.comodin != 0 {
		if t.cota == nil {
			return nil
		}
		return ctx.validaAplicacionFormalFuente(*t.cota)
	}
	if len(t.args) == 0 {
		return nil
	}
	n, err := ctx.tipoAInterno(t.nombre)
	if err != nil {
		return err
	}
	firma, nombres, conocida := ctx.formalesClaseFuenteMedidos(n)
	if !conocida || len(nombres) != len(t.args) {
		return fmt.Errorf("aridad genérica de %s no acreditada o incompatible con %d argumentos", t.nombre, len(t.args))
	}
	vars := map[string]string{}
	for i, arg := range t.args {
		if err := ctx.validaAplicacionFormalFuente(arg); err != nil {
			return err
		}
		if arg.comodin == 0 {
			f, err := ctx.firmaDeArgumento(arg)
			if err != nil {
				return err
			}
			vars[nombres[i]] = f
		}
	}
	for i, arg := range t.args {
		cotas := firmasCotasClaseCrudas(firma, nombres[i])
		if len(cotas) == 0 {
			return fmt.Errorf("cotas de %s.%s sin metadata suficiente", n, nombres[i])
		}
		if contieneFormalFuente(arg) || arg.comodin != 0 {
			// This foundational source slice does not yet solve implications
			// between two formal environments or existential capture ranges.
			if len(cotas) != 1 || cotas[0] != "Ljava/lang/Object;" {
				return fmt.Errorf("implicación de cotas entre variables o captura del fuente aún no medida en %s.%s", n, nombres[i])
			}
			continue
		}
		for _, raw := range cotas {
			f, fin, ok := firmaTipoObligacion(raw, 0, vars)
			if !ok || fin != len(raw) {
				return fmt.Errorf("cota dependiente sin sustitución acreditada en %s.%s", n, nombres[i])
			}
			b, ok := tipoFirmaGenerica(f)
			if !ok || !ctx.tipoMedidoCota(arg) || !ctx.tipoMedidoCota(b) {
				return fmt.Errorf("jerarquía incompleta para acreditar el argumento de tipo de %s", n)
			}
			if r := ctx.relacionCotaClase(arg, b); r != genericoCompatible {
				if r == genericoIncompatible {
					return fmt.Errorf("argumento fuera de cota genérica de %s.%s", n, nombres[i])
				}
				return fmt.Errorf("relación de cota no acreditada de %s.%s", n, nombres[i])
			}
		}
	}
	return nil
}

func (ctx *contextoJava) tipoFormalDeclaradoFuente(raw string, gen *tipoArgumento, a ambitoFormalesFuente) (string, *tipoArgumento, error) {
	var t tipoArgumento
	if gen != nil {
		t = *gen
	} else {
		t.nombre = raw
		for strings.HasSuffix(t.nombre, "[]") {
			t.nombre = strings.TrimSuffix(t.nombre, "[]")
			t.arreglos++
		}
	}
	if t.nombre == "void" {
		return "", nil, fmt.Errorf("void no es tipo declarable de campo, parámetro ni excepción")
	}
	if err := ctx.marcaFormalFuente(&t, a); err != nil {
		return "", nil, err
	}
	if err := ctx.validaAplicacionFormalFuente(t); err != nil {
		return "", nil, err
	}
	if t.formalBorrado != "" || len(t.args) > 0 {
		return t.crudo(), &t, nil
	}
	return t.crudo(), nil, nil
}

// Verify intersections by walking the measured erased parent graph of every
// constituent. A shared generic ancestor must have the same arguments from
// every path; an erased/unknown projection cannot license an intersection.
func (ctx *contextoJava) ancestrosCotaFuente(t tipoArgumento) (map[string]bool, error) {
	d, err := ctx.descriptorDe(t.crudo())
	if err != nil {
		return nil, err
	}
	if len(d) < 3 || d[0] != 'L' {
		return nil, fmt.Errorf("cota no nominal %s", d)
	}
	q := []string{internoDeDescriptor(d)}
	vistos := map[string]bool{}
	for len(q) > 0 {
		n := q[len(q)-1]
		q = q[:len(q)-1]
		if n == "" || n == "java/lang/Object" || vistos[n] {
			continue
		}
		vistos[n] = true
		p, is, err := ctx.superEInterfaces(n)
		if err != nil {
			return nil, err
		}
		q = append(q, p)
		q = append(q, is...)
	}
	return vistos, nil
}

func (ctx *contextoJava) validaCotasFormalesFuente(fs []formalTipoFuente) error {
	for _, f := range fs {
		for _, b := range f.cotas {
			if err := ctx.validaAplicacionFormalFuente(b); err != nil {
				return err
			}
		}
		if len(f.cotas) < 2 {
			continue
		}
		var grafos []map[string]bool
		for _, b := range f.cotas {
			g, err := ctx.ancestrosCotaFuente(b)
			if err != nil {
				return fmt.Errorf("intersección de %s no acreditada: %w", f.nombre, err)
			}
			grafos = append(grafos, g)
		}
		for i, a := range f.cotas {
			for j := i + 1; j < len(f.cotas); j++ {
				b := f.cotas[j]
				if ctx.interseccionCotaImposible(a, b) {
					return fmt.Errorf("intersección imposible de cotas en %s", f.nombre)
				}
				for n := range grafos[i] {
					if !grafos[j][n] {
						continue
					}
					_, names, ok := ctx.formalesClaseFuenteMedidos(n)
					if ok && len(names) == 0 {
						continue
					}
					if !ok {
						if ctx.sinFormalesMedidoCota(n) {
							continue
						}
						return fmt.Errorf("intersección de %s no acreditada: formales de %s desconocidos", f.nombre, n)
					}
					desc := "L" + n + ";"
					x, xok := ctx.argumentosProyectadosCota(a, desc)
					y, yok := ctx.argumentosProyectadosCota(b, desc)
					if !xok || !yok || len(x) != len(y) {
						return fmt.Errorf("intersección de %s no acreditada: proyección de %s", f.nombre, n)
					}
					for k := range x {
						xf, xe := ctx.firmaDeArgumento(x[k])
						yf, ye := ctx.firmaDeArgumento(y[k])
						if xe != nil || ye != nil || xf != yf {
							return fmt.Errorf("intersección de cotas incompatibles de %s en %s", f.nombre, n)
						}
					}
				}
			}
		}
	}
	return nil
}

func (ctx *contextoJava) preparaFormalesFuente() error {
	hay := false
	for _, c := range ctx.orden {
		hay = hay || len(c.formales) > 0
		for _, m := range c.metodos {
			hay = hay || len(m.formales) > 0
		}
	}
	if !hay {
		return nil
	}
	// A compile containing own source formals is declaration-only today.
	// Prohibit bodies across the unit, including non-generic caller bodies,
	// until use-site inference and type-variable-aware expression semantics
	// are proved. No generic source call or new is accepted by erasure.
	ambitos := map[*jclas]ambitoFormalesFuente{}
	for _, c := range ctx.orden {
		falla := func(err error) error {
			return &errorDeFuente{fuente: ctx.origen[internoDe(c.paquete, c.nombre)], etapa: "registro", err: err}
		}
		if c.encierre != nil || len(c.interior) > 0 || c.esEnum || c.esAnotacion {
			return falla(fmt.Errorf("linea %d: declaraciones genéricas propias sólo en tipos de primer nivel sin anidadas (fase declarativa)", c.linea))
		}
		if c.super != "" || len(c.implementa) > 0 {
			return falla(fmt.Errorf("linea %d: herencia con declaraciones genéricas propias aún no medida (fase declarativa)", c.linea))
		}
		if c.abstracta && c.final {
			return falla(fmt.Errorf("linea %d: clase abstracta no puede ser final", c.linea))
		}
		campos := map[string]bool{}
		for _, f := range c.campos {
			if campos[f.nombre] {
				return falla(fmt.Errorf("linea %d: campo duplicado %s", f.donde.linea, f.nombre))
			}
			campos[f.nombre] = true
			if f.valor != nil || f.esFinal || c.esInterface {
				return falla(fmt.Errorf("linea %d: inicializadores y campos final de proyectos con genéricos propios aún no medidos (fase declarativa)", f.donde.linea))
			}
		}
		for _, m := range c.metodos {
			if m.nombre == "<init>" || m.lineaFin != 0 || len(m.cuerpo) > 0 || (!m.abstracto && !m.nativo) {
				return falla(fmt.Errorf("linea %d: cuerpos y llamadas con declaraciones genéricas propias aún no medidos (fase declarativa)", m.linea))
			}
			if m.abstracto && (m.esEstatico || m.esPrivado || m.esFinal || m.nativo) {
				return falla(fmt.Errorf("linea %d: modificadores incompatibles con método abstracto", m.linea))
			}
			if m.nativo && c.esInterface {
				return falla(fmt.Errorf("linea %d: método native en interface no válido", m.linea))
			}
			if !c.esInterface && !c.abstracta && m.abstracto {
				return falla(fmt.Errorf("linea %d: clase concreta declara método abstracto", m.linea))
			}
			params := map[string]bool{}
			for _, p := range m.params {
				if params[p.nombre] {
					return falla(fmt.Errorf("linea %d: parámetro duplicado %s", m.linea, p.nombre))
				}
				params[p.nombre] = true
			}
		}
		a, err := ambitoFormalFuente(c.formales, nil, false)
		if err != nil {
			return falla(err)
		}
		ambitos[c] = a
		if err := ctx.enAlcanceDe(c, func() error {
			f, err := ctx.preparaPrefijoFormalFuente(c.formales, a)
			c.firmaFormales = f
			return err
		}); err != nil {
			return falla(err)
		}
	}
	for _, c := range ctx.orden {
		if err := ctx.enAlcanceDe(c, func() error {
			a := ambitos[c]
			if err := ctx.validaCotasFormalesFuente(c.formales); err != nil {
				return err
			}
			for i := range c.campos {
				f := &c.campos[i]
				scope := a
				if f.esEstatico {
					var err error
					scope, err = ambitoFormalFuente(nil, a, true)
					if err != nil {
						return err
					}
				}
				d, g, err := ctx.tipoFormalDeclaradoFuente(f.tipo, f.generico, scope)
				if err != nil {
					return fmt.Errorf("linea %d: campo %s: %w", f.donde.linea, f.nombre, err)
				}
				f.tipo, f.generico = d, g
			}
			vistos := map[string]bool{}
			for i := range c.metodos {
				m := &c.metodos[i]
				scope, err := ambitoFormalFuente(m.formales, a, m.esEstatico)
				if err != nil {
					return err
				}
				m.firmaFormales, err = ctx.preparaPrefijoFormalFuente(m.formales, scope)
				if err != nil {
					return err
				}
				if err := ctx.validaCotasFormalesFuente(m.formales); err != nil {
					return err
				}
				if m.retorno != "" && m.retorno != "void" {
					m.retorno, m.retornoGenerico, err = ctx.tipoFormalDeclaradoFuente(m.retorno, m.retornoGenerico, scope)
					if err != nil {
						return fmt.Errorf("linea %d: retorno: %w", m.linea, err)
					}
				}
				for j := range m.params {
					p := &m.params[j]
					p.tipo, p.generico, err = ctx.tipoFormalDeclaradoFuente(p.tipo, p.generico, scope)
					if err != nil {
						return fmt.Errorf("linea %d: parámetro %s: %w", m.linea, p.nombre, err)
					}
				}
				var throws []string
				var tieneVarThrow bool
				for j, n := range m.lanza {
					d, g, err := ctx.tipoFormalDeclaradoFuente(n, nil, scope)
					if err != nil {
						return fmt.Errorf("linea %d: throws: %w", m.linea, err)
					}
					dd, err := ctx.descriptorDe(d)
					if err != nil || !ctx.asignableEstricto(dd, "Ljava/lang/Throwable;") {
						return fmt.Errorf("linea %d: tipo throws %s no acredita Throwable", m.linea, n)
					}
					m.lanza[j] = d
					if g != nil {
						f, err := ctx.firmaDeArgumento(*g)
						if err != nil {
							return err
						}
						throws = append(throws, f)
						tieneVarThrow = true
					} else {
						throws = append(throws, dd)
					}
				}
				if tieneVarThrow {
					m.firmaThrows = throws
				}
				d, err := ctx.descDeMetodo(*m)
				if err != nil {
					return err
				}
				k := m.nombre + parametrosFirmaObligacion(d)
				if vistos[k] {
					return fmt.Errorf("linea %d: métodos con mismo borrado %s", m.linea, k)
				}
				vistos[k] = true
			}
			return nil
		}); err != nil {
			return &errorDeFuente{fuente: ctx.origen[internoDe(c.paquete, c.nombre)], etapa: "registro", err: err}
		}
	}
	return nil
}
