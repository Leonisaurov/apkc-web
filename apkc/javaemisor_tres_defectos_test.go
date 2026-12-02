package main

// Tres defectos del emisor Java→dex que no estaban cubiertos: los seis opcodes de `long` para bits
// y desplazamientos, el estrechamiento de vuelta en los compuestos sobre `byte`/`short`/`char` y las
// comparaciones usadas como valor. El oráculo es javac 17 `--release 8`: se compara el `Code` del
// método `f` byte a byte, con el mismo `javap` que fija el subconjunto en las mediciones previas.
// No se compara el pool ni la tabla de líneas: solo el bytecode, que es lo que cambian estos defectos.

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

// fuenteSondaTresDefectos: una clase mínima con el método `f` que se mide.
func fuenteSondaTresDefectos(nombre, cuerpo string) string {
	return "package p;\npublic class " + nombre + " {\n    " + cuerpo + "\n}\n"
}

// codeSondaNuestroTresDefectos compila la sonda con el emisor y devuelve el `Code` de `f`.
func codeSondaNuestroTresDefectos(t *testing.T, nombre, cuerpo string) []byte {
	t.Helper()
	jar := jarDelSDKExigido(t)
	fuente := fuenteSondaTresDefectos(nombre, cuerpo)
	fuentes := []fuenteJava{{nombre: "src/p/" + nombre + ".java", contenido: fuente}}
	clases, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("nuestro emisor rechazó %s: %v", nombre, err)
	}
	for _, c := range clases {
		cf, err := readClassFull(c.datos)
		if err != nil {
			t.Fatalf("leyendo nuestra clase %s: %v", nombre, err)
		}
		for _, m := range cf.Methods {
			if m.Name == "f" {
				return m.Code
			}
		}
	}
	t.Fatalf("nuestra compilación de %s no tiene el método f", nombre)
	return nil
}

// codeSondaJavacTresDefectos compila la misma sonda con javac 17 y devuelve el `Code` de `f`.
func codeSondaJavacTresDefectos(t *testing.T, nombre, cuerpo string) []byte {
	t.Helper()
	jar := jarDelSDKExigido(t)
	javac := javac17Exigido(t)
	raiz := t.TempDir()
	fuente := fuenteSondaTresDefectos(nombre, cuerpo)
	pon(t, raiz, "p/"+nombre+".java", fuente)
	fuentes := []fuenteJava{{nombre: "src/p/" + nombre + ".java", contenido: fuente}}
	for _, cf := range compilaConJavac(t, javac, jar, raiz, fuentes) {
		for _, m := range cf.Methods {
			if m.Name == "f" {
				return m.Code
			}
		}
	}
	t.Fatalf("la compilación de javac de %s no tiene el método f", nombre)
	return nil
}

// comparaSondaTresDefectos exige que el bytecode de nuestra sonda sea el de javac, byte a byte.
func comparaSondaTresDefectos(t *testing.T, nombre, cuerpo string) {
	t.Helper()
	nuestro := codeSondaNuestroTresDefectos(t, nombre, cuerpo)
	suyo := codeSondaJavacTresDefectos(t, nombre, cuerpo)
	if !bytes.Equal(nuestro, suyo) {
		t.Errorf("%s: nuestro=% x javac=% x", nombre, nuestro, suyo)
	}
}

// emisorSondaExpresion: un emisor sin clase completa, con los locales de las sondas de bits. La
// expresión recorre la misma ruta `exp` que en una compilación entera, pero no se pasa por
// `codeAttr`: la tabla de marcos de este fork todavía no mide los seis opcodes nuevos y no debe
// impedir leer el bytecode que emite el emisor. Lo que se compara con javac es el `Code`.
var (
	buscSondaUnaVez sync.Once
	buscSonda       *classpathDeClases
	buscSondaErr    error
)

func emisorSondaExpresion(t *testing.T) *emisor {
	t.Helper()
	// Resuelve el requisito antes de entrar en sync.Once: si t.Fatalf termina la primera prueba
	// desde dentro de Do, Once queda marcado como ejecutado aunque la sonda no se haya creado.
	// Las pruebas siguientes recibirían entonces buscSonda=nil y fallarían con un panic secundario.
	rutaSDK := jarDelSDKExigido(t)
	buscSondaUnaVez.Do(func() {
		buscSonda, buscSondaErr = abrirClasspath([]string{rutaSDK})
	})
	if buscSondaErr != nil {
		t.Fatalf("abriendo el android.jar para la sonda: %v", buscSondaErr)
	}
	return &emisor{
		ctx: &contextoJava{busc: buscSonda, propias: map[string]*jclas{}},
		locales: map[string]localVar{
			"a": {indice: 0, desc: "J"},
			"b": {indice: 2, desc: "J"},
			"n": {indice: 2, desc: "I"},
		},
	}
}

// codigoExpresionSonda emite una expresión binaria y devuelve lo escrito incluso cuando hay error,
// para poder comprobar que una laguna no deja ningún `nop` detrás.
func codigoExpresionSonda(t *testing.T, izq, der jexpr, op string) ([]byte, error) {
	t.Helper()
	e := emisorSondaExpresion(t)
	_, err := e.exp(joperador{izq: izq, der: der, op: op, donde: pos{linea: 3}})
	if err == nil {
		err = e.resuelveSaltos()
	}
	return e.codigo, err
}

// comparaExpresionSonda: el bytecode de la expresión contra el prefijo del método de javac, que
// añade una sola instrucción de retorno detrás.
func comparaExpresionSonda(t *testing.T, nombre, cuerpo, op string, izq, der jexpr) {
	t.Helper()
	nuestro, err := codigoExpresionSonda(t, izq, der, op)
	if err != nil {
		t.Fatalf("nuestro emisor rechazó %s: %v", nombre, err)
	}
	suyo := codeSondaJavacTresDefectos(t, nombre, cuerpo)
	if len(suyo) <= len(nuestro) {
		t.Fatalf("%s: javac escribió % x, demasiado corto para comparar % x", nombre, suyo, nuestro)
	}
	if !bytes.Equal(nuestro, suyo[:len(nuestro)]) {
		t.Errorf("%s: nuestro=% x javac=% x", nombre, nuestro, suyo)
	}
}

// accesoLargo y accesoContador son los operandos de las sondas de bits.
func accesoLargo(nombre string) jacceso {
	return jacceso{nombre: nombre, donde: pos{linea: 3}}
}

// TestLosBitsYDesplazamientosLargosSeDexanIgualQueJavac17 cubre las seis formas que antes
// escribían el opcode 0x00: las tres operaciones bit a bit y los tres desplazamientos. En estos
// últimos el contador sigue siendo `int` (`lload; iload; lshl`), sin `i2l`.
func TestLosBitsYDesplazamientosLargosSeDexanIgualQueJavac17(t *testing.T) {
	a, b := accesoLargo("a"), accesoLargo("b")
	n := jacceso{nombre: "n", donde: pos{linea: 3}}
	casos := []struct {
		nombre, cuerpo, op string
		izq, der           jexpr
	}{
		{"BitsYAnd", "static long f(long a, long b) { return a & b; }", "&", a, b},
		{"BitsYOr", "static long f(long a, long b) { return a | b; }", "|", a, b},
		{"BitsYXor", "static long f(long a, long b) { return a ^ b; }", "^", a, b},
		{"BitsYShl", "static long f(long a, int n) { return a << n; }", "<<", a, n},
		{"BitsYShr", "static long f(long a, int n) { return a >> n; }", ">>", a, n},
		{"BitsYUshr", "static long f(long a, int n) { return a >>> n; }", ">>>", a, n},
	}
	for _, c := range casos {
		comparaExpresionSonda(t, c.nombre, c.cuerpo, c.op, c.izq, c.der)
	}
}

// TestFalsificacionDelOpcodeAusenteNoEscribeNop apaga la tabla de los seis opcodes nuevos y exige
// que la laguna se rechace por nombre sin escribir ni un solo byte. Antes el mapa devolvía el cero
// y el verificador interno abortaba con «opcode outside the table».
func TestFalsificacionDelOpcodeAusenteNoEscribeNop(t *testing.T) {
	anterior := opcodeLargoMedido
	opcodeLargoMedido = false
	codigo, err := codigoExpresionSonda(t, accesoLargo("a"), accesoLargo("b"), "&")
	opcodeLargoMedido = anterior

	if err == nil {
		t.Fatalf("con la tabla apagada el emisor aceptó `long &` y escribió % x", codigo)
	}
	if !strings.Contains(err.Error(), "`&` sobre J no esta medido") {
		t.Errorf("el rechazo no nombra la laguna: %v", err)
	}
	if len(codigo) != 0 {
		t.Errorf("la laguna escribió % x antes de rechazarse: no debe quedar ningún nop", codigo)
	}
}

// TestElCompuestoEstrechoConVariableSeDexaIgualQueJavac17 cubre `r += b` cuando el derecho es una
// variable: javac cuenta en `int` y estrecha el resultado con `i2b`/`i2s`/`i2c` antes de guardar.
func TestElCompuestoEstrechoConVariableSeDexaIgualQueJavac17(t *testing.T) {
	casos := []struct{ nombre, cuerpo string }{
		{"EstrechoByte", "static byte f(byte a, byte b) { byte r = 0; r += b; return r; }"},
		{"EstrechoShort", "static short f(short a, short b) { short r = 0; r += b; return r; }"},
		{"EstrechoChar", "static char f(char a, char b) { char r = 0; r += b; return r; }"},
	}
	for _, c := range casos {
		comparaSondaTresDefectos(t, c.nombre, c.cuerpo)
	}
}

// TestLaComparacionEnteraComoValorSeDexaIgualQueJavac17 cubre las seis relaciones sobre enteros,
// la comparación contra cero (que ahorra el segundo operando) y dos anchos que pasan por `cmp`:
// todas dejan un booleano con `iconst_1`, `goto` y `iconst_0`, no un salto de `if`.
func TestLaComparacionEnteraComoValorSeDexaIgualQueJavac17(t *testing.T) {
	casos := []struct{ nombre, cuerpo string }{
		{"ComparaIgualValor", "static boolean f(int a, int b) { return a == b; }"},
		{"ComparaDistintoValor", "static boolean f(int a, int b) { return a != b; }"},
		{"ComparaMenorValor", "static boolean f(int a, int b) { return a < b; }"},
		{"ComparaMayorValor", "static boolean f(int a, int b) { return a > b; }"},
		{"ComparaMenorIgualValor", "static boolean f(int a, int b) { return a <= b; }"},
		{"ComparaMayorIgualValor", "static boolean f(int a, int b) { return a >= b; }"},
		{"ComparaCeroValor", "static boolean f(int a) { return a == 0; }"},
		{"ComparaLargoValor", "static boolean f(long a, long b) { return a < b; }"},
		{"ComparaFlotanteValor", "static boolean f(float a, float b) { return a >= b; }"},
	}
	for _, c := range casos {
		comparaSondaTresDefectos(t, c.nombre, c.cuerpo)
	}
}
