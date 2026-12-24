package main

import "fmt"

// Resolve the instance members of interfaces declared on source classes.
// This reads declarations before walking superinterfaces, so JVM methodref
// ownership remains the erased declaration and the emitter can choose the
// receiver's invokestatic/invokeinterface/invokevirtual opcode correctly.
func (ctx *contextoJava) candidatosInterfacesFuente(pendientes []string, nombre string, argc int, conVarargs bool) ([]candidato, error) {
	vistos := map[string]bool{}
	var sal []candidato
	poner := func(c candidato) {
		for i, a := range sal {
			if a.desc != c.desc {
				continue
			}
			if a.dueño != c.dueño && ctx.subclaseDe(c.dueño, a.dueño) {
				sal[i] = c
			}
			return
		}
		sal = append(sal, c)
	}
	for len(pendientes) > 0 {
		interno := pendientes[0]
		pendientes = pendientes[1:]
		if vistos[interno] {
			continue
		}
		vistos[interno] = true
		if len(vistos) > 4096 {
			return nil, fmt.Errorf("jerarquía de interfaces demasiado grande")
		}
		if c, ok := ctx.clasePropia(interno); ok {
			if !c.esInterface {
				return nil, fmt.Errorf("%s no es una interfaz", interno)
			}
			for mi := range c.metodos {
				m := &c.metodos[mi]
				if m.nombre != nombre || m.esEstatico || m.esPrivado || !(len(m.params) == argc || (conVarargs && aridadSirve(len(m.params), m.varargs, argc))) {
					continue
				}
				desc, err := ctx.descDeMetodoEn(c, *m)
				if err != nil {
					return nil, err
				}
				a := accPublic
				if m.abstracto {
					a |= accAbstract
				}
				poner(candidato{desc: desc, acceso: a, dueño: interno, varargs: m.varargs, decl: m})
			}
			if err := ctx.enAlcanceDe(c, func() error {
				for _, im := range c.implementa {
					ri, err := ctx.tipoAInterno(im)
					if err != nil {
						return err
					}
					pendientes = append(pendientes, ri)
				}
				return nil
			}); err != nil {
				return nil, err
			}
			continue
		}
		c, err := ctx.busc.claseDelJar(interno)
		if err != nil {
			return nil, err
		}
		if c.Access&accInterface == 0 {
			return nil, fmt.Errorf("%s no es una interfaz", interno)
		}
		for _, m := range c.Methods {
			if m.Name != nombre || m.Access&(accStatic|accPrivate) != 0 || puenteSinteticoDeClasspath(m) {
				continue
			}
			n := cuentaArgumentosJava(m.Desc)
			varargs := m.Access&accVarargs != 0
			if n != argc && !(conVarargs && aridadSirve(n, varargs, argc)) {
				continue
			}
			poner(candidato{desc: m.Desc, acceso: m.Access, dueño: interno, varargs: varargs})
		}
		for _, im := range c.Interfaces {
			pendientes = append(pendientes, internoDeDescriptor(im))
		}
	}
	return sal, nil
}
