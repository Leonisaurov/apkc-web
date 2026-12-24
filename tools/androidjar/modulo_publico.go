package main

import (
	"sort"
	"strings"
	"unicode"
)

// Un punto de una firma fuente puede separar paquetes o clases. La resolución
// completa conoce las clases anidadas emitidas y usa '$'. Si un descriptor aún
// tiene un segmento previo de clase en mayúscula, no presupongas su ABI.
func descriptorConTipoAnidadoIncierto(desc string) bool {
	for i := 0; i < len(desc); i++ {
		if desc[i] != 'L' {
			continue
		}
		j := strings.IndexByte(desc[i:], ';')
		if j < 0 {
			return true
		}
		partes := strings.Split(desc[i+1:i+j], "/")
		for _, parte := range partes[:len(partes)-1] {
			for _, c := range parte {
				if unicode.IsUpper(c) {
					return true
				}
				break
			}
		}
		i += j
	}
	return false
}

// No altera las clases de los perfiles que ya se han emitido sin el módulo.
func omiteMiembrosConTipoAnidadoIncierto(a *api, clasesPrevias map[string]bool) []string {
	var omitidos []string
	for nombre, c := range a.clases {
		if clasesPrevias[nombre] {
			continue
		}
		campos := c.campos[:0]
		for _, campo := range c.campos {
			if descriptorConTipoAnidadoIncierto(campo.desc) {
				omitidos = append(omitidos, nombre+"."+campo.nombre+" "+campo.desc)
			} else {
				campos = append(campos, campo)
			}
		}
		c.campos = campos
		metodos := c.metodos[:0]
		for _, metodo := range c.metodos {
			if descriptorConTipoAnidadoIncierto(metodo.desc) {
				omitidos = append(omitidos, nombre+"."+metodo.nombre+" "+metodo.desc)
			} else {
				metodos = append(metodos, metodo)
			}
		}
		c.metodos = metodos
	}
	sort.Strings(omitidos)
	return omitidos
}

func clasesExistentes(a *api) map[string]bool {
	v := make(map[string]bool, len(a.clases))
	for n := range a.clases {
		v[n] = true
	}
	return v
}
