package main

import (
	"fmt"
	"strings"
)

// Source checked-exception scopes are independent from the lowered Code
// exception table. Only an enclosing lexical catch or the current source
// declaration can discharge a checked exception; finally handlers and
// synthetic bytecode catches must not accidentally discharge it.
type excepcionesFuente struct {
	declaradas     []string
	capturas       [][]string
	contextoMedido bool
}

func (e *emisor) iniciaExcepcionesFuente(m *jmetodo) error {
	e.checked = excepcionesFuente{contextoMedido: true}
	if m == nil {
		return nil
	}
	// Generic source method bodies currently have their own explicit gate.
	for _, t := range m.lanza {
		d, err := e.ctx.descriptorDe(t)
		if err != nil {
			return err
		}
		if !e.ctx.asignableEstricto(d, "Ljava/lang/Throwable;") {
			return fmt.Errorf("linea %d: tipo throws %s no acredita Throwable", m.linea, t)
		}
		e.checked.declaradas = append(e.checked.declaradas, d)
	}
	return nil
}

func (e *emisor) compruebaExcepcionFuente(d string, linea int) error {
	// throw null is specified to throw NullPointerException (unchecked).
	if d == tipoNulo {
		return nil
	}
	if !e.ctx.asignableEstricto(d, "Ljava/lang/Throwable;") {
		return fmt.Errorf("linea %d: excepción %s no acredita Throwable", linea, d)
	}
	if e.ctx.asignableEstricto(d, "Ljava/lang/RuntimeException;") || e.ctx.asignableEstricto(d, "Ljava/lang/Error;") {
		return nil
	}
	for _, c := range e.checked.capturas {
		for _, t := range c {
			if e.ctx.asignableEstricto(d, t) {
				return nil
			}
		}
	}
	for _, t := range e.checked.declaradas {
		if e.ctx.asignableEstricto(d, t) {
			return nil
		}
	}
	if !e.checked.contextoMedido {
		return fmt.Errorf("linea %d: excepción comprobada %s en contexto sintético no medido", linea, d)
	}
	return fmt.Errorf("linea %d: excepción comprobada %s debe capturarse o declararse", linea, d)
}

// Read the exact selected declaration, not the receiver's erased method
// name nor the emitted invocation owner (bridges/super can differ).
func (ctx *contextoJava) metadataExcepciones(c candidato, nombre string) ([]string, string, error) {
	if c.decl != nil {
		if len(c.decl.lanza) == 0 {
			return nil, "", nil
		}
		propia, ok := ctx.clasePropia(c.dueño)
		if !ok {
			return nil, "", fmt.Errorf("declaración throws sin clase")
		}
		var ds []string
		var sig string
		err := ctx.enAlcanceDe(propia, func() error {
			for _, t := range c.decl.lanza {
				d, err := ctx.descriptorDe(t)
				if err != nil {
					return err
				}
				ds = append(ds, d)
			}
			if len(c.decl.firmaThrows) == 0 {
				return nil
			}
			f, err := ctx.firmaDeMetodo(*c.decl)
			sig = f
			return err
		})
		return ds, sig, err
	}
	if _, ok := ctx.clasePropia(c.dueño); ok {
		// An implicit source constructor has no throws clause; its actual
		// implicit super invocation is verified in its own source context.
		if nombre == "<init>" {
			return nil, "", nil
		}
		return nil, "", fmt.Errorf("declaración de método propio sin metadata de excepciones")
	}
	cf, err := ctx.busc.claseDelJar(c.dueño)
	if err != nil {
		return nil, "", err
	}
	for _, m := range cf.Methods {
		if m.Name == nombre && m.Desc == c.desc {
			return append([]string(nil), m.Thrown...), m.Signature, nil
		}
	}
	return nil, "", fmt.Errorf("declaración %s.%s%s sin metadata de excepciones", c.dueño, nombre, c.desc)
}

func variablesThrowsFirma(f string) ([]string, error) {
	i := strings.IndexByte(f, ')')
	if i < 0 {
		return nil, nil
	}
	fin, ok := saltaFirmaTipo(f, i+1)
	if !ok {
		return nil, fmt.Errorf("Signature de retorno no medida para throws")
	}
	var out []string
	for fin < len(f) {
		if f[fin] != '^' {
			return nil, fmt.Errorf("Signature throws inválida")
		}
		fin++
		k, ok := saltaFirmaTipo(f, fin)
		if !ok || k <= fin {
			return nil, fmt.Errorf("tipo Signature throws inválido")
		}
		if f[fin] == 'T' {
			out = append(out, f[fin+1:k-1])
		} else if f[fin] != 'L' {
			return nil, fmt.Errorf("tipo Signature throws no medido")
		}
		fin = k
	}
	return out, nil
}

func (e *emisor) compruebaExcepcionesInvocacion(l jllamada, receptor string, cand candidato, g, dest *tipoArgumento) error {
	ds, f, err := e.ctx.metadataExcepciones(cand, l.nombre)
	if err != nil {
		return fmt.Errorf("linea %d: %w", l.donde.linea, err)
	}
	if len(ds) == 0 && !strings.Contains(f, "^") {
		return nil
	}
	// Declaration's erased Exceptions attribute remains authoritative for
	// concrete throws; only a proved type-variable substitution may replace
	// one corresponding erased entry.
	if strings.Contains(f, "^T") {
		names, err := variablesThrowsFirma(f)
		if err != nil {
			return err
		}
		vars := map[string]string{}
		if cand.acceso&accStatic == 0 {
			m, ok, er := e.ctx.variablesVuelta(receptor, cand.dueño, g)
			if er != nil {
				return er
			}
			if ok {
				vars = m
			}
		}
		formales := parametrosDeTipoDeFirma(f)
		for _, n := range formales {
			delete(vars, n)
		}
		if err := e.asignaTiposExplicitosMetodo(l, f, vars); err != nil {
			return err
		}
		inf, err := e.infiereMetodoAnidadoConDestino(f, l.args, cand, vars, dest)
		if err != nil {
			return err
		}
		vars = inf.tipos
		usadas := make([]bool, len(ds))
		for _, n := range names {
			// Initially this slice supports a method variable whose first bound
			// is a concrete exception class. A class variable or dependent bound
			// requires a separate erasure proof, not a guessed descriptor.
			limites, ok := firmasCotasAnidadas(f, n, map[string]string{})
			if !ok || len(limites) == 0 || !strings.HasPrefix(limites[0], "L") || strings.Contains(limites[0], "<") {
				return fmt.Errorf("linea %d: borrado de throws genérico %s no medido", l.donde.linea, n)
			}
			idx := -1
			for i, d := range ds {
				if !usadas[i] && d == limites[0] {
					idx = i
					break
				}
			}
			if idx < 0 {
				return fmt.Errorf("linea %d: throws genérico %s no coincide con Exceptions", l.donde.linea, n)
			}
			d := vars[n]
			// JLS 18.4 throws-alpha default, but only when the variable is not
			// constrained by arguments or return and every bound is the measured
			// Throwable/Exception/Object family.
			if d == "" {
				corte, inicio := strings.IndexByte(f, '^'), strings.IndexByte(f, '(')
				libre := inicio >= 0 && corte >= inicio && !strings.Contains(f[inicio:corte], "T"+n+";")
				if libre {
					for _, b := range limites {
						if b != "Ljava/lang/Throwable;" && b != "Ljava/lang/Exception;" && b != "Ljava/lang/Object;" {
							libre = false
						}
					}
				}
				if libre {
					d = "Ljava/lang/RuntimeException;"
				}
			}
			if d == "" || !strings.HasPrefix(d, "L") || strings.Contains(d, "<") || !e.ctx.asignableEstricto(d, limites[0]) {
				return fmt.Errorf("linea %d: tipo de throws genérico %s no probado", l.donde.linea, n)
			}
			usadas[idx] = true
			ds[idx] = d
		}
	}
	for _, d := range ds {
		if err := e.compruebaExcepcionFuente(d, l.donde.linea); err != nil {
			return err
		}
	}
	return nil
}

func (e *emisor) emiteTryComprobado(cuerpo jstmt, tipos []string) error {
	n := len(e.checked.capturas)
	e.checked.capturas = append(e.checked.capturas, tipos)
	defer func() { e.checked.capturas = e.checked.capturas[:n] }()
	return e.stm(cuerpo)
}
func (e *emisor) emiteFinallyComprobado(c *pendienteTry) error {
	prev := e.checked.capturas
	if c.checkedDepth > len(prev) {
		return fmt.Errorf("ámbito léxico de finally no acreditado")
	}
	e.checked.capturas = prev[:c.checkedDepth]
	defer func() { e.checked.capturas = prev }()
	return e.stm(c.bloque)
}
