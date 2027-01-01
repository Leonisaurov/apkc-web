package main

// Evaluador de ConstantValue para literales y referencias directas a otra
// variable constante. No ejecuta inicializadores ni infiere expresiones no
// medidas; las conversiones se deciden con su tipo Java, no con el tag JVM.
import (
	"fmt"
	"math"
	"strings"
)

func literalConstanteCampo(l jlit) (campoResuelto, bool) {
	c := campoResuelto{constante: true}
	switch l.tipoJ {
	case 'i':
		c.desc, c.valor = "I", l.entero
	case 'c':
		c.desc, c.valor = "C", l.entero
	case 'b':
		c.desc = "Z"
		if l.booleano {
			c.valor = 1
		}
	case 'j':
		c.desc, c.valorLargo = "J", l.largo
	case 'f':
		c.desc, c.valor = "F", int32(math.Float32bits(float32(l.flotante)))
	case 'd':
		c.desc, c.valorLargo = "D", int64(math.Float64bits(l.flotante))
	case 's':
		c.desc, c.esCadena, c.cadena = "Ljava/lang/String;", true, l.texto
	default:
		return campoResuelto{}, false
	}
	return c, true
}

func convertirConstanteCampo(c campoResuelto, hasta string) (campoResuelto, error) {
	rechazo := func() (campoResuelto, error) {
		return campoResuelto{}, fmt.Errorf("la constante %s no cabe en %s", c.desc, hasta)
	}
	if !c.constante {
		return rechazo()
	}
	if c.desc == hasta {
		return c, nil
	}
	r := campoResuelto{desc: hasta, constante: true}
	// JLS 5.2: las constantes int/byte/short/char pueden estrecharse
	// al tipo byte, short o char, únicamente si caben.
	if esConstanteEntera(c.desc) {
		switch hasta {
		case "B":
			if c.valor >= -128 && c.valor <= 127 {
				r.valor = c.valor
				return r, nil
			}
		case "S":
			if c.valor >= -32768 && c.valor <= 32767 {
				r.valor = c.valor
				return r, nil
			}
		case "C":
			if c.valor >= 0 && c.valor <= 65535 {
				r.valor = c.valor
				return r, nil
			}
		}
	}
	if !ampliacionPrimitiva[c.desc+">"+hasta] {
		return rechazo()
	}
	switch hasta {
	case "S", "I":
		r.valor = c.valor
	case "J":
		r.valorLargo = int64(c.valor)
	case "F":
		if c.desc == "J" {
			r.valor = int32(math.Float32bits(float32(c.valorLargo)))
		} else {
			r.valor = int32(math.Float32bits(float32(c.valor)))
		}
	case "D":
		var d float64
		switch c.desc {
		case "F":
			d = float64(math.Float32frombits(uint32(c.valor)))
		case "J":
			d = float64(c.valorLargo)
		default:
			d = float64(c.valor)
		}
		r.valorLargo = int64(math.Float64bits(d))
	default:
		return rechazo()
	}
	return r, nil
}

func (c campoResuelto) indiceConstante(p *poolBuilder) (int, error) {
	switch c.desc {
	case "I", "B", "C", "S", "Z":
		return p.entero(c.valor), nil
	case "J":
		return p.largo8(c.valorLargo), nil
	case "F":
		return p.flotante4(float64(math.Float32frombits(uint32(c.valor)))), nil
	case "D":
		return p.doble8(math.Float64frombits(uint64(c.valorLargo))), nil
	case "Ljava/lang/String;":
		if c.esCadena {
			return p.cadena(c.cadena), nil
		}
	}
	return 0, fmt.Errorf("ConstantValue incompatible con el descriptor %s", c.desc)
}

func (c campoResuelto) numeroConstante() (constNum, bool) {
	if !c.constante {
		return constNum{}, false
	}
	if esConstanteEntera(c.desc) {
		return constNum{tipo: 'I', entero: int64(c.valor)}, true
	}
	switch c.desc {
	case "J":
		return constNum{tipo: 'J', entero: c.valorLargo}, true
	case "F":
		return constNum{tipo: 'F', real: float64(math.Float32frombits(uint32(c.valor)))}, true
	case "D":
		return constNum{tipo: 'D', real: math.Float64frombits(uint64(c.valorLargo))}, true
	}
	return constNum{}, false
}

func (e *emisor) cargaConstanteCampo(c campoResuelto) error {
	if n, ok := c.numeroConstante(); ok {
		e.cargaConstante(n)
		return nil
	}
	if c.desc == "Z" {
		e.cargaEntero(c.valor)
		return nil
	}
	if c.desc == "Ljava/lang/String;" && c.esCadena {
		e.ldc(e.pool.cadena(c.cadena))
		e.sube()
		return nil
	}
	return fmt.Errorf("no se puede doblar la constante con descriptor %s", c.desc)
}

func (ctx *contextoJava) evaluarConstanteCampo(cl *jclas, f jcampo, desc string) (campoResuelto, error) {
	if l, ok := f.valor.(jlit); ok {
		if c, ok := literalConstanteCampo(l); ok {
			return convertirConstanteCampo(c, desc)
		}
	}
	if !f.esEstatico && !cl.esInterface {
		return campoResuelto{}, fmt.Errorf("el ConstantValue de un campo final de instancia no literal no está medido")
	}
	a, ok := f.valor.(jacceso)
	if !ok {
		return campoResuelto{}, fmt.Errorf("el ConstantValue de un campo final cuyo inicializador no es un literal ni una referencia directa a una constante no está medido")
	}
	seg, base := aplanar(a)
	if base != nil || len(seg) == 0 {
		return campoResuelto{}, fmt.Errorf("el ConstantValue no admite una referencia con receptor")
	}
	duenio := internoDe(cl.paquete, cl.nombre)
	clave := duenio + "." + f.nombre
	if ctx.constantesActivas == nil {
		ctx.constantesActivas = map[string]bool{}
	}
	if ctx.constantesActivas[clave] || len(ctx.constantesActivas) >= 128 {
		return campoResuelto{}, fmt.Errorf("referencia circular o demasiado profunda de ConstantValue: %s", clave)
	}
	ctx.constantesActivas[clave] = true
	defer delete(ctx.constantesActivas, clave)
	var ref campoResuelto
	err := ctx.enAlcanceDe(cl, func() error {
		tipo := duenio
		nombre := seg[len(seg)-1]
		if len(seg) == 1 {
			// JLS 8.3.3: no se permite una referencia simple hacia un
			// campo declarado después en esa misma clase, aun si es final.
			encontradoF := false
			for _, campo := range cl.campos {
				if campo.nombre == f.nombre {
					encontradoF = true
				}
				if campo.nombre == nombre && encontradoF {
					return fmt.Errorf("referencia simple hacia una constante aún no declarada: %s", nombre)
				}
			}
		} else {
			var resto []string
			var ok bool
			tipo, resto, ok = ctx.tipoDeReferencia(seg)
			if !ok || len(resto) == 0 {
				return fmt.Errorf("no se resuelve la referencia a constante %s", strings.Join(seg, "."))
			}
			for _, s := range resto[:len(resto)-1] {
				tipo += "$" + s
				if !ctx.hay(tipo) {
					return fmt.Errorf("tipo de constante no resuelto: %s", tipo)
				}
			}
		}
		var err error
		ref, err = ctx.buscarCampo(tipo, nombre)
		if err != nil {
			return err
		}
		if !ref.constante || ref.acceso&(accStatic|accFinal) != (accStatic|accFinal) {
			return fmt.Errorf("%s no es una variable constante estática", nombre)
		}
		// No ampliar los accesos admitidos por el resolutor: el alias
		// no puede convertir un miembro privado o de otro paquete en público.
		decl := ref.declarante
		if decl == "" {
			decl = tipo
		}
		nido := func(n string) string { return strings.SplitN(n, "$", 2)[0] }
		paquete := func(n string) string {
			if i := strings.LastIndex(n, "/"); i >= 0 {
				return n[:i]
			}
			return ""
		}
		if ref.acceso&accPrivate != 0 && nido(decl) != nido(duenio) {
			return fmt.Errorf("constante privada fuera de su clase")
		}
		if ref.acceso&(accPublic|accPrivate) == 0 && paquete(decl) != paquete(duenio) &&
			!(ref.acceso&accProtected != 0 && ctx.asignableEstricto("L"+duenio+";", "L"+decl+";")) {
			return fmt.Errorf("constante no accesible desde este paquete")
		}
		return nil
	})
	if err != nil {
		return campoResuelto{}, err
	}
	return convertirConstanteCampo(ref, desc)
}

// JLS 4.12.4: only primitives and String can be constant variables.
// Final reference fields still retain ACC_FINAL, but their initializers
// execute in <init> or <clinit> and do not carry ConstantValue.
func esTipoConstanteJava(desc string) bool {
	return desc == "Ljava/lang/String;" || (len(desc) == 1 && strings.ContainsRune("BCSIJFDZ", rune(desc[0])))
}
