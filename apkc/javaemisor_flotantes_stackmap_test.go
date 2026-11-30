//go:build !js

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// El defecto que `java -Xverify:all` destapó en el banco: `p.Ver.flotantes` tiene un `double` en los
// huecos 1-2 y un `long` en los 3-4. Nuestro marco escribía cinco entradas —un `top` suelto en el
// hueco 2, la segunda mitad del doble— donde javac escribe cuatro. La JVM rechaza el exceso con
// `StackMapTable format error: bad type array size`. La sonda es el fuente real del banco, no una
// copia recortada: la muerte de ámbito que podaba el hueco 2 venía de un método anterior.
//
// La comparación no es byte a byte: javac comprime con `append_frame` y nosotros con `full_frame`.
// Se expanden los dos a la lista de locales que cada marco dice y se comparan el número de entradas
// y sus tipos. Las referencias se normalizan: javac anota la local declarada `Object o` con su tipo
// declarado y nuestro emisor con el valor asignado (`String`), y las dos formas verifican.

// tablaYPoolDeFlotantes saca el atributo StackMapTable de `flotantes` y el pool que da nombre a sus
// referencias. Recorre el fichero con el mismo `cursor` que usa el dexer para no tener un lector
// paralelo que se desincronice.
func tablaYPoolDeFlotantes(datos []byte) ([]byte, *pool, error) {
	c := &cursor{b: datos}
	if c.u4() != classMagic {
		return nil, nil, fmt.Errorf("no es una clase")
	}
	c.u2()
	c.u2()
	p, err := c.constantPool()
	if err != nil {
		return nil, nil, err
	}
	c.u2()
	c.u2()
	c.u2()
	c.u2s()
	for i, n := 0, c.u2(); i < n && !c.failed(); i++ {
		c.u2()
		c.u2()
		c.u2()
		leerAtributos(c, p)
	}
	for i, n := 0, c.u2(); i < n && !c.failed(); i++ {
		c.u2()
		nombre := p.text(c.u2())
		c.u2()
		attrs := leerAtributos(c, p)
		if nombre != "flotantes" {
			continue
		}
		codigo, ok := attrs["Code"]
		if !ok {
			return nil, nil, fmt.Errorf("flotantes no lleva Code")
		}
		cc := &cursor{b: codigo}
		cc.u2()
		cc.u2()
		cc.bytes(int(cc.u4()))
		for j, m := 0, cc.u2(); j < m && !cc.failed(); j++ {
			cc.bytes(8)
		}
		internos := leerAtributos(cc, p)
		if cc.failed() {
			return nil, nil, fmt.Errorf("flotantes: %s", cc.reason())
		}
		tabla, ok := internos["StackMapTable"]
		if !ok {
			return nil, nil, fmt.Errorf("flotantes no lleva StackMapTable")
		}
		return tabla, p, nil
	}
	if c.failed() {
		return nil, nil, fmt.Errorf("la clase se corta: %s", c.reason())
	}
	return nil, nil, fmt.Errorf("flotantes no está en la clase")
}

// localesExpandidosFlotantes expande las seis formas del JVMS a la lista de locales completa de cada
// marco. Usa el lector de tipos de la sonda anidada, que es el único que conoce `double` y `long`.
func localesExpandidosFlotantes(tabla []byte, p *pool, desc string, estatico bool) ([][]tipoVerif, error) {
	c := &cursor{b: tabla}
	args, err := tiposDeArgs(desc)
	if err != nil {
		return nil, err
	}
	locales := []tipoVerif{}
	if !estatico {
		locales = append(locales, verifRef("p/Ver"))
	}
	locales = append(locales, args...)
	out := [][]tipoVerif{}
	for n := c.u2(); n > 0 && !c.failed(); n-- {
		ft := c.u1()
		switch {
		case ft <= 63: // same_frame: los locales no cambian
		case ft <= 127: // same_locals_1_stack_item_frame
			if _, err := tipoDeMarcoAnidada(c, p); err != nil {
				return nil, err
			}
		case ft == 247:
			_ = c.u2()
			if _, err := tipoDeMarcoAnidada(c, p); err != nil {
				return nil, err
			}
		case ft >= 248 && ft <= 250:
			_ = c.u2()
			corte := 251 - int(ft)
			if corte > len(locales) {
				return nil, fmt.Errorf("un chop de %d locales con %d", corte, len(locales))
			}
			locales = locales[:len(locales)-corte]
		case ft == 251:
			_ = c.u2()
		case ft >= 252 && ft <= 254:
			_ = c.u2()
			for k := 0; k < int(ft)-251; k++ {
				t, err := tipoDeMarcoAnidada(c, p)
				if err != nil {
					return nil, err
				}
				locales = append(locales, t)
			}
		case ft == 255:
			_ = c.u2()
			locales = []tipoVerif{}
			for nl := c.u2(); nl > 0; nl-- {
				t, err := tipoDeMarcoAnidada(c, p)
				if err != nil {
					return nil, err
				}
				locales = append(locales, t)
			}
			for ns := c.u2(); ns > 0; ns-- {
				if _, err := tipoDeMarcoAnidada(c, p); err != nil {
					return nil, err
				}
			}
		default:
			return nil, fmt.Errorf("el frame_type %d no está medido", ft)
		}
		out = append(out, append([]tipoVerif(nil), locales...))
	}
	if c.failed() {
		return nil, fmt.Errorf("la tabla se corta: %s", c.reason())
	}
	return out, nil
}

// tipoNormalizadoFlotantes quita el nombre de la referencia: lo que se mide es el número de entradas
// y la familia de cada una, no si la local se anotó con su tipo declarado o con el valor asignado.
func tipoNormalizadoFlotantes(t tipoVerif) byte {
	if t.etiqueta == 'l' {
		return 'l'
	}
	return t.etiqueta
}

func textoTiposFlotantes(v []tipoVerif) string {
	partes := make([]string, len(v))
	for i, t := range v {
		partes[i] = string(tipoNormalizadoFlotantes(t))
	}
	return strings.Join(partes, " ")
}

// correArranqueFlotantes ejecuta `p.Arranque` con `-Xverify:all` y devuelve su salida y su código.
// El banco termine con `System.exit(5)`, así que un proceso correcto acaba con rc 5; lo que se
// compara es la salida y el rc contra los de javac, no contra cero.
func correArranqueFlotantes(java, cp string) (string, int) {
	out, err := exec.Command(java, "-Xverify:all", "-cp", cp, "p.Arranque").CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	if salida, ok := err.(*exec.ExitError); ok {
		return string(out), salida.ExitCode()
	}
	return string(out), -1
}

// TestVerEmitidaVerificaConElArranqueDeJavac es la misma punta que `banco/banco.sh:238-245`: la Ver
// emitida por nosotros se mezcla con el Arranque compilado por javac y la JVM verifica el resultado
// con `-Xverify:all`. Es la falsación que destapó el `bad type array size` del marco de `flotantes`;
// una comparación de bytes no la ve, porque el bytecode es idéntico al de javac.
func TestVerEmitidaVerificaConElArranqueDeJavac(t *testing.T) {
	ver, err := os.ReadFile(filepath.Join("..", "banco", "src", "p", "Ver.java"))
	if err != nil {
		t.Fatal(err)
	}
	arranque, err := os.ReadFile(filepath.Join("..", "banco", "src", "p", "Arranque.java"))
	if err != nil {
		t.Fatal(err)
	}
	jar := jarDelSDK(t)
	javac := javac17Exigido(t)
	java := filepath.Join(filepath.Dir(javac), "java")
	fuentes := []fuenteJava{
		{nombre: "src/p/Ver.java", contenido: string(ver)},
		{nombre: "src/p/Arranque.java", contenido: string(arranque)},
	}

	salida, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("el emisor rechazó el banco: %v", err)
	}
	raiz := t.TempDir()
	for _, f := range fuentes {
		pon(t, raiz, strings.TrimPrefix(f.nombre, "src/"), f.contenido)
	}
	compilaConJavac(t, javac, jar, raiz, fuentes)

	mezcla := filepath.Join(raiz, "mix", "p")
	if err := os.MkdirAll(mezcla, 0o755); err != nil {
		t.Fatal(err)
	}
	arranqueJavac, err := os.ReadFile(filepath.Join(raiz, "javac-out", "p", "Arranque.class"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mezcla, "Arranque.class"), arranqueJavac, 0o644); err != nil {
		t.Fatal(err)
	}
	puestas := 0
	for _, c := range salida {
		if c.interno != "p/Operable" && !strings.HasPrefix(c.interno, "p/Ver") {
			continue
		}
		nombre := c.interno[len("p/"):] + ".class"
		if err := os.WriteFile(filepath.Join(mezcla, nombre), c.datos, 0o644); err != nil {
			t.Fatal(err)
		}
		puestas++
	}
	if puestas < 2 {
		t.Fatalf("solo %d clases nuestros en la mezcla: faltan Ver y Operable", puestas)
	}

	salidaJavac, rcJavac := correArranqueFlotantes(java, filepath.Join(raiz, "javac-out"))
	salidaMixta, rcMixto := correArranqueFlotantes(java, filepath.Join(raiz, "mix"))
	if rcJavac == -1 || rcMixto == -1 {
		t.Fatalf("la JVM no arrancó: javac rc=%d, mezcla rc=%d", rcJavac, rcMixto)
	}
	if strings.Contains(salidaMixta, "VerifyError") || strings.Contains(salidaMixta, "StackMapTable") ||
		strings.Contains(salidaMixta, "Expecting a stackmap frame") {
		t.Fatalf("-Xverify:all rechazó nuestra Ver: %s", salidaMixta)
	}
	if rcMixto != rcJavac || salidaMixta != salidaJavac {
		t.Fatalf("la mezcla no corre como javac\njavac rc=%d:\n%s\nmezcla rc=%d:\n%s",
			rcJavac, salidaJavac, rcMixto, salidaMixta)
	}
}

// TestStackMapFlotantesEsElDeJavac17 compila el `Ver.java` del banco por los dos caminos y exige que
// el marco de `flotantes` tenga las mismas entradas y los mismos tipos que el de javac 17. Antes del
// arreglo falla con cinco entradas (`i d t j l`) frente a las cuatro de javac (`i d j l`).
func TestStackMapFlotantesEsElDeJavac17(t *testing.T) {
	crudo, err := os.ReadFile(filepath.Join("..", "banco", "src", "p", "Ver.java"))
	if err != nil {
		t.Fatalf("leyendo el Ver.java del banco: %v", err)
	}
	fuente := string(crudo)
	jar := jarDelSDK(t)
	javac := javac17Exigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/Ver.java", contenido: fuente}}

	salida, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("el emisor rechazó el banco: %v", err)
	}
	var datosNuestros []byte
	for _, c := range salida {
		if c.interno == "p/Ver" {
			datosNuestros = c.datos
			break
		}
	}
	if datosNuestros == nil {
		t.Fatal("el emisor no produjo p/Ver")
	}
	tablaNuestra, poolNuestro, err := tablaYPoolDeFlotantes(datosNuestros)
	if err != nil {
		t.Fatalf("nuestra Ver: %v", err)
	}
	nuestra, err := localesExpandidosFlotantes(tablaNuestra, poolNuestro, "(I)I", true)
	if err != nil {
		t.Fatalf("expandiendo nuestros marcos: %v", err)
	}

	raiz := t.TempDir()
	pon(t, raiz, "p/Ver.java", fuente)
	compilaConJavac(t, javac, jar, raiz, fuentes)
	datosJavac, err := os.ReadFile(filepath.Join(raiz, "javac-out", "p", "Ver.class"))
	if err != nil {
		t.Fatalf("leyendo la Ver de javac: %v", err)
	}
	tablaJavac, poolJavac, err := tablaYPoolDeFlotantes(datosJavac)
	if err != nil {
		t.Fatalf("la Ver de javac: %v", err)
	}
	esperada, err := localesExpandidosFlotantes(tablaJavac, poolJavac, "(I)I", true)
	if err != nil {
		t.Fatalf("expandiendo los marcos de javac: %v", err)
	}

	if len(nuestra) == 0 || len(esperada) == 0 {
		t.Fatalf("sin marcos para comparar: nuestros %d, javac %d", len(nuestra), len(esperada))
	}
	if len(nuestra) != len(esperada) {
		t.Fatalf("flotantes: %d marcos nuestros y %d de javac", len(nuestra), len(esperada))
	}
	for i := range esperada {
		if len(nuestra[i]) != len(esperada[i]) {
			t.Errorf("marco %d: %d entradas en nuestro StackMapTable y %d en javac\nnuestro: %s\njavac:   %s",
				i, len(nuestra[i]), len(esperada[i]), textoTiposFlotantes(nuestra[i]), textoTiposFlotantes(esperada[i]))
			continue
		}
		for k := range esperada[i] {
			if tipoNormalizadoFlotantes(nuestra[i][k]) != tipoNormalizadoFlotantes(esperada[i][k]) {
				t.Errorf("marco %d, entrada %d: nuestro tipo es %c y javac %c\nnuestro: %s\njavac:   %s",
					i, k, tipoNormalizadoFlotantes(nuestra[i][k]), tipoNormalizadoFlotantes(esperada[i][k]),
					textoTiposFlotantes(nuestra[i]), textoTiposFlotantes(esperada[i]))
			}
		}
	}
}
