package main

import (
	"fmt"
	"strings"
)

// Only count formal parameters when a class's own generic Signature supplies
// them. A bytecode stub may omit that attribute, so lack of formals is not
// evidence that a class is non-generic. Raw uses and diamond inference are
// intentionally unchanged.
func (ctx *contextoJava) validaAridadClase(interno string, argumentos int) error {
	if argumentos == 0 || ctx.busc == nil {
		return nil
	}
	// Source declarations take precedence over dependencies of the same name.
	if c, propia := ctx.clasePropia(interno); propia {
		// Source formals are declared explicitly, rather than inferred from
		// a possibly stripped Signature attribute.
		if len(c.formales) != argumentos {
			return fmt.Errorf("aridad genérica de %s no coincide: espera %d argumentos de tipo y recibe %d", interno, len(c.formales), argumentos)
		}
		return nil
	}
	c, err := ctx.busc.claseDelJar(interno)
	if err != nil {
		return nil
	}
	n, conocida := aridadFormalClase(c.Signature)
	if conocida && n != argumentos {
		return fmt.Errorf("aridad genérica de %s no coincide: espera %d argumentos de tipo y recibe %d", interno, n, argumentos)
	}
	return nil
}

func aridadFormalClase(firma string) (int, bool) {
	// Check the complete prefix before interpreting its formals. In particular
	// a truncated attribute cannot provide a measured parameter count.
	fin := prefijoFormalObligacion(firma)
	if fin <= 0 || fin == len(firma) || firma[fin] != 'L' {
		return 0, false
	}
	// A class Signature always has a superclass followed by zero or more
	// superinterfaces. Treat an incomplete tail as unknown metadata as well.
	for i := fin; i < len(firma); {
		if firma[i] != 'L' {
			return 0, false
		}
		j, ok := saltaFirmaTipo(firma, i)
		if !ok || j <= i {
			return 0, false
		}
		i = j
	}
	formales := parametrosDeTipoDeFirma(firma[:fin])
	if len(formales) == 0 {
		return 0, false
	}
	for _, nombre := range formales {
		if nombre == "" || strings.ContainsAny(nombre, ".;[/<>:") {
			return 0, false
		}
	}
	return len(formales), true
}

// Local declarations and explicit construction arguments do not necessarily
// produce a Signature attribute. Apply the same arity rule recursively there,
// but do not infer any properties from a missing attribute or unresolved type.
func (ctx *contextoJava) validaAridadTipo(t *tipoArgumento) error {
	if t == nil {
		return nil
	}
	if t.cota != nil {
		if err := ctx.validaAridadTipo(t.cota); err != nil {
			return err
		}
	}
	if len(t.args) == 0 {
		return nil
	}
	if interno, err := ctx.tipoAInterno(t.nombre); err == nil {
		if err := ctx.validaAridadClase(interno, len(t.args)); err != nil {
			return err
		}
		if err := ctx.validaCotasClase(interno, t.args); err != nil {
			return err
		}
	}
	for i := range t.args {
		if err := ctx.validaAridadTipo(&t.args[i]); err != nil {
			return err
		}
	}
	return nil
}
