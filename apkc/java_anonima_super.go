package main

import (
	"fmt"
	"strings"
)

// The parser cannot decide whether a named anonymous supertype is a class or
// interface until all compilation units and the classpath are registered.
// Resolve once before obligations, signatures and bytecode inspect the tree.
func (ctx *contextoJava) preparaSupertipoAnonimo(c *jclas) error {
	if !c.anonima {
		return nil
	}
	if len(c.implementa) != 1 {
		return fmt.Errorf("clase anonima sin supertipo inequívoco")
	}
	var interno string
	err := ctx.enAlcanceDe(c, func() error { var e error; interno, e = ctx.tipoAInterno(c.implementa[0]); return e })
	if err != nil {
		return err
	}
	flags, err := ctx.accesosDe(interno)
	if err != nil {
		return err
	}
	if flags&accInterface != 0 {
		if len(c.anonimaArgumentos) != 0 {
			return fmt.Errorf("una interfaz anónima no recibe argumentos de constructor")
		}
		return nil
	}
	if flags&accFinal != 0 || flags&accEnum != 0 {
		return fmt.Errorf("una clase anonima no puede extender tipo final %s", interno)
	}
	// Only the no-explicit-argument form is measured. The anonymous constructor
	// must invoke a constructor on this direct parent, not one inherited from
	// Object; constructors are never inherited in Java.
	acceso, ok := accPublic, true
	if len(c.anonimaArgumentos) == 0 {
		acceso, ok, err = ctx.constructorAnonimoSinArgumentos(interno)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("constructor sin argumentos de clase anonima no existe en %s", interno)
		}
	} else {
		// Resolve argument types after all anonymous supertypes have been normalized.
		if strings.Contains(interno, "$") {
			return fmt.Errorf("superclase anidada con argumentos de clase anónima no medida")
		}
	}
	pkg := strings.ReplaceAll(c.paquete, ".", "/")
	padrePkg := ""
	if i := strings.LastIndex(interno, "/"); i >= 0 {
		padrePkg = interno[:i]
	}
	if acceso&accPrivate != 0 || (acceso&(accPublic|accProtected) == 0 && pkg != padrePkg) {
		return fmt.Errorf("constructor de clase anonima no accesible en %s", interno)
	}
	if flags&accPublic == 0 && pkg != padrePkg {
		return fmt.Errorf("supertipo de clase anonima no accesible: %s", interno)
	}
	c.super = c.implementa[0]
	if len(c.implementaArgs) > 0 {
		c.superArgs = c.implementaArgs[0]
	}
	c.implementa = nil
	c.implementaArgs = nil
	return nil
}

func (ctx *contextoJava) constructorAnonimoSinArgumentos(interno string) (int, bool, error) {
	if c, ok := ctx.clasePropia(interno); ok {
		if c.encierre != nil && !c.esEstatica {
			return 0, false, fmt.Errorf("superclase anonima interna no estática no medida")
		}
		tieneCtor := false
		for _, m := range c.metodos {
			if m.nombre != "<init>" {
				continue
			}
			tieneCtor = true
			if len(m.params) > 0 {
				continue
			}
			a := 0
			if m.esPublico {
				a |= accPublic
			}
			if m.esProtegido {
				a |= accProtected
			}
			if m.esPrivado {
				a |= accPrivate
			}
			return a, true, nil
		}
		if !tieneCtor {
			a := 0
			if c.esPublica {
				a = accPublic
			}
			if c.esPrivada {
				a = accPrivate
			}
			return a, true, nil
		}
		return 0, false, nil
	}
	cf, err := ctx.busc.claseDelJar(interno)
	if err != nil {
		return 0, false, err
	}
	for _, m := range cf.Methods {
		if m.Name == "<init>" && m.Desc == "()V" {
			return m.Access, true, nil
		}
	}
	return 0, false, nil
}

// Type the direct field initializer in its declaring class, without constructor
// parameters or arbitrary method locals in scope. Retain the selected exact
// parent descriptor so both callsite and emitted anonymous constructor agree.
func (ctx *contextoJava) preparaConstructorAnonimoCampo(c *jclas) error {
	if !c.anonimaEnCampo || len(c.anonimaArgumentos) == 0 {
		return nil
	}
	return ctx.enAlcanceDe(c.encierre, func() error {
		e := &emisor{ctx: ctx, pool: nuevoPool(), c: c.encierre, interno: internoDe(c.encierre.paquete, c.encierre.nombre), vistas: map[string]bool{}}
		e.preparaMetodo("()V", c.anonimaCampoEstatico)
		padre, err := ctx.padreDe(c)
		if err != nil {
			return err
		}
		tipos := make([]string, 0, len(c.anonimaArgumentos))
		for _, arg := range c.anonimaArgumentos {
			if _, ok := arg.(jlambda); ok {
				return fmt.Errorf("lambda de constructor anónimo de campo no medida")
			}
			tipo, err := e.tipoEstimado(arg)
			if err != nil {
				return err
			}
			tipos = append(tipos, tipo)
		}
		cand, err := e.buscaCtorAccesible(padre, tipos, true)
		if err != nil {
			return err
		}
		if cand.acceso&accPrivate != 0 {
			return fmt.Errorf("constructor privado de anónima de campo no medido")
		}
		if cand.empaquetar || cand.varargs {
			return fmt.Errorf("constructor variable de anónima de campo no medido")
		}
		// Checked parent exceptions require a synthesized throws contract and
		// checks against all outer constructors. Until implemented, fail closed.
		if err := e.compruebaExcepcionesInvocacion(jllamada{nombre: "<init>", args: c.anonimaArgumentos, donde: pos{linea: c.linea}}, padre, cand, nil, nil); err != nil {
			return err
		}
		c.anonimaCtorPadre = cand.desc
		return nil
	})
}
