package main

import (
	"errors"
	"fmt"
	"strings"
)

var campoAusente = errors.New("campo no declarado")
var campoBloqueado = errors.New("campo no resoluble")

func bloqueaCampoExterior(err error) bool { return errors.Is(err, campoBloqueado) }

func paqueteCampo(n string) string {
	if i := strings.LastIndex(n, "/"); i >= 0 {
		return n[:i]
	}
	return ""
}

// La búsqueda reúne declaraciones distintas en todos los caminos directos
// de herencia. Cada declaración local oculta las de su rama; un diamante
// que llega a la misma declaración cuenta una vez. No se desempata por
// orden del classpath ni se prefiere arbitrariamente la superclase.
func (ctx *contextoJava) buscarCampo(duenio, nombre string) (campoResuelto, error) {
	memo := map[string][]campoResuelto{}
	visitando := map[string]bool{}
	var rec func(string) ([]campoResuelto, error)
	rec = func(actual string) ([]campoResuelto, error) {
		if v, ok := memo[actual]; ok {
			return v, nil
		}
		if visitando[actual] || len(visitando) >= 128 || len(memo) >= 4096 {
			return nil, fmt.Errorf("jerarquía de campos circular o demasiado grande")
		}
		visitando[actual] = true
		defer delete(visitando, actual)
		c, err := ctx.campoDeclarado(actual, duenio, nombre)
		if err == nil {
			v := []campoResuelto{c}
			memo[actual] = v
			return v, nil
		}
		if !errors.Is(err, campoAusente) {
			return nil, err
		}
		padre, interfaces, err := ctx.superEInterfaces(actual)
		if err != nil {
			return nil, err
		}
		// En Java una interfaz no hereda campos de Object.
		if propia, ok := ctx.clasePropia(actual); ok && propia.esInterface {
			padre = ""
		} else if !ok {
			cl, err := ctx.busc.claseDelJar(actual)
			if err != nil {
				return nil, err
			}
			if cl.Access&accInterface != 0 {
				padre = ""
			}
		}
		if actual == "java/lang/Object" {
			padre = ""
		}
		if padre != "" {
			interfaces = append(interfaces, padre)
		}
		var resultado []campoResuelto
		vistos := map[string]bool{}
		for _, p := range interfaces {
			miembros, err := rec(p)
			if err != nil {
				return nil, err
			}
			for _, m := range miembros {
				if m.acceso&accPrivate != 0 {
					continue
				}
				if m.acceso&(accPublic|accProtected) == 0 && paqueteCampo(m.declarante) != paqueteCampo(actual) {
					continue
				}
				if !vistos[m.declarante] {
					vistos[m.declarante] = true
					resultado = append(resultado, m)
				}
			}
		}
		memo[actual] = resultado
		return resultado, nil
	}
	miembros, err := rec(duenio)
	if err != nil {
		return campoResuelto{}, err
	}
	if len(miembros) == 0 {
		return campoResuelto{}, fmt.Errorf("el campo %s no esta en %s ni en sus padres: %w", nombre, duenio, campoAusente)
	}
	if len(miembros) > 1 {
		return campoResuelto{}, fmt.Errorf("campo ambiguo %s.%s: %s y %s: %w", duenio, nombre, miembros[0].declarante, miembros[1].declarante, campoBloqueado)
	}
	return miembros[0], nil
}

func (e *emisor) buscarCampo(duenio, nombre string) (campoResuelto, error) {
	c, err := e.ctx.buscarCampo(duenio, nombre)
	if err != nil {
		return c, err
	}
	if c.acceso&accPublic != 0 {
		return c, nil
	}
	if c.acceso&accPrivate != 0 {
		nido := func(n string) string { return strings.SplitN(n, "$", 2)[0] }
		if nido(c.declarante) == nido(e.interno) {
			return c, nil
		}
	} else if paqueteCampo(c.declarante) == paqueteCampo(e.interno) {
		return c, nil
	} else if c.acceso&accProtected != 0 {
		for cl := e.c; cl != nil; cl = cl.encierre {
			interno := internoDe(cl.paquete, cl.nombre)
			if e.ctx.asignableEstricto("L"+interno+";", "L"+c.declarante+";") &&
				(c.acceso&accStatic != 0 || e.ctx.asignableEstricto("L"+duenio+";", "L"+interno+";")) {
				return c, nil
			}
		}
	}
	return campoResuelto{}, fmt.Errorf("campo %s.%s no accesible desde %s: %w", duenio, nombre, e.interno, campoBloqueado)
}
