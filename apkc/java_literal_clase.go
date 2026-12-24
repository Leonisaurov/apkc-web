package main

import (
	"fmt"
	"strings"
)

// Resolve type names, not expression/field chains. A scalar primitive
// denotes the primitive descriptor; its Class argument is boxed separately.
func (ctx *contextoJava) descriptorLiteralDeClase(v jclase) (string, error) {
	if v.dimensiones < 0 || v.dimensiones > 255 {
		return "", fmt.Errorf("dimensiones inválidas en literal de clase")
	}
	if v.primitivo {
		d, ok := descPrimitivo[v.nombre]
		if !ok || d == "V" && v.dimensiones > 0 {
			return "", fmt.Errorf("tipo %s inválido en literal de clase", v.nombre)
		}
		return strings.Repeat("[", v.dimensiones) + d, nil
	}
	interno, err := ctx.tipoAInterno(v.nombre)
	if err != nil {
		return "", err
	}
	return strings.Repeat("[", v.dimensiones) + "L" + interno + ";", nil
}

// JLS 15.8.2: String.class has type Class<String>, int.class Class<Integer>,
// void.class Class<Void>, int[].class Class<int[]>; the JVM value is Class in
// every case. Feed the ordinary generic applicability machinery the exact
// source type instead of treating every literal as raw Class.
func (ctx *contextoJava) tipoLiteralDeClase(v jclase) (tipoArgumento, bool) {
	d, err := ctx.descriptorLiteralDeClase(v)
	if err != nil {
		return tipoArgumento{}, false
	}
	if v.primitivo && v.dimensiones == 0 {
		w, ok := envoltorioDePrimitivo[v.nombre]
		if !ok {
			return tipoArgumento{}, false
		}
		d = "L" + w + ";"
	}
	return tipoFirmaGenerica("Ljava/lang/Class<" + d + ">;")
}
