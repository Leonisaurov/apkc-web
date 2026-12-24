package main

// La llamada encadenada como argumento de otra: `shareApp(app.apks.get(0))`, la línea 163 de
// `src/share/apps/util/MainActivity.java` del zip de ApkShare. El argumento es un `jllamada` cuyo
// receptor (`app.apks`, un `List<Apk>`) todavía no se ha emitido, y `tipoEstimado` se negaba a
// estimarlo; el `check` paraba con:
//
//	[build] MainActivity.java: linea 161: linea 162: linea 163: linea 163, columna 30: no se puede
//	estimar el tipo de get() sin emitir el receptor de la llamada
//
// La vuelta se resuelve desde el tipo estático del receptor —`tipoSinEmitirCompleto`, como el §244 con
// los campos— y el descriptor del método, que trae la aridad y la vuelta borrada; el argumento de tipo
// del `Signature` la estrecha (`List` declara `(I)TE;` y el campo es un `List<Apk>`, así que la vuelta
// es `Apk`, que es con lo que resuelve javac). No se emite ninguna instrucción de más: el orden de
// evaluación de Java queda intacto.
//
// El oráculo es el de siempre: javac 17 con `--release 8 -g:lines,source` por el mismo dexer, el dex
// entero byte a byte, y las instrucciones y los `max_stack`/`locals` método a método. Las dos
// sobrecargas de `comparte` son a propósito: con el borrado `Object` donde va el genérico `Apk` se
// elegiría `comparte(Object)` y el dex dejaría de coincidir con el de javac.

import (
	"encoding/binary"
	"strings"
	"testing"
)

// fuenteLlamadaEncadenada es el caso de `MainActivity.java:163` sin la anónima: el receptor es una
// cadena de campos sobre una local, que es lo que ya sabía leer `tipoSinEmitir`.
const fuenteLlamadaEncadenada = `package p;

import java.util.List;

class Apk {
    public String ruta;

    public Apk(String ruta) {
        this.ruta = ruta;
    }
}

class App {
    public final List<Apk> apks;

    public App(List<Apk> apks) {
        this.apks = apks;
    }
}

public class Pantalla {
    public void abreDetalle(App app) {
        comparte(app.apks.get(0));
    }

    public void comparte(Apk apk) {
        apk.ruta.toString();
    }

    public void comparte(Object objeto) {
        objeto.hashCode();
    }
}
`

// fuenteLlamadaEnAnonima es la forma exacta de la línea 163: dentro de la anónima de
// `setOnClickListener`, con `app` capturada del método que la creó (`val$app`).
const fuenteLlamadaEnAnonima = `package p;

import android.view.View;

import java.util.List;

class Apk {
    public String ruta;

    public Apk(String ruta) {
        this.ruta = ruta;
    }
}

class App {
    public final List<Apk> apks;

    public App(List<Apk> apks) {
        this.apks = apks;
    }
}

public class Pantalla {
    public void abreDetalle(App app, View boton) {
        boton.setOnClickListener(new View.OnClickListener() {
            public void onClick(View v) {
                comparte(app.apks.get(0));
            }
        });
    }

    public void comparte(Apk apk) {
        apk.ruta.toString();
    }

    public void comparte(Object objeto) {
        objeto.hashCode();
    }
}
`

// fuenteLlamadaSinTipo: el control. El receptor es el elemento de un arreglo que es campo y no local,
// así que su tipo no se sabe sin emitirlo: la ruta nueva no lo estima y el rechazo sigue siendo el de
// antes, sin adivinar.
const fuenteLlamadaSinTipo = `package p;

import java.util.List;

class Apk {
    public String ruta;
}

class App {
    public List[] cajas;
}

public class Pantalla {
    public void abreDetalle(App app) {
        comparte(app.cajas[0].get(0));
    }

    public void comparte(Apk apk) {
        apk.ruta.toString();
    }

    public void comparte(Object objeto) {
        objeto.hashCode();
    }
}
`

func fuentesLlamadaEncadenada(fuente string) []fuenteJava {
	return []fuenteJava{{nombre: "src/p/Pantalla.java", contenido: fuente}}
}

// fuenteLlamadaEncadenadaAncha: el argumento de la llamada encadenada es un `int` que llena un `long`
// (`s.f(s.n())`), el caso que la guarda de `javaemisor_ancho_argumento_test.go` rechazaba mientras el
// tipo de `s.n()` no se sabía sin emitir su receptor. Ahora se estima y el `i2l` se escribe delante de
// la llamada, como javac.
const fuenteLlamadaEncadenadaAncha = `public class S {
    int n() {
        return 1;
    }

    void f(long b) {
    }

    void t(S s) {
        s.f(s.n());
    }
}
`

// fuenteLlamadaDeLocalGenerico: el receptor de la llamada encadenada es un **parámetro** con
// argumentos de tipo (`List<Apk> m`). El analizador guarda el borrado (`List`) y los argumentos solo
// viajan en `p.generico`, así que sin propagarlos `m.get(0)` devuelve `Object`, se elige `usa(Object)`
// y se pierde el `check-cast` que escribe javac. Es la sonda del crítico.
const fuenteLlamadaDeLocalGenerico = `package p;

import java.util.List;

class Apk {
    public String ruta;

    public Apk(String ruta) {
        this.ruta = ruta;
    }
}

public class Sonda {
    void dame(List<Apk> m) {
        usa(m.get(0));
    }

    void usa(Apk apk) {
        apk.ruta.toString();
    }

    void usa(Object objeto) {
        objeto.hashCode();
    }
}
`

// fuenteLlamadaDeMapaGenerico: el mismo caso con dos parámetros de tipo y una clave que no es la
// vuelta (`Map<String,Apk>`, cuyo `get` declara `(Ljava/lang/Object;)TV;`). El tipo que decide la
// sobrecarga es el segundo, y el control comprueba que la propagación no se queda con el primero.
const fuenteLlamadaDeMapaGenerico = `package p;

import java.util.Map;

class Apk {
    public String ruta;

    public Apk(String ruta) {
        this.ruta = ruta;
    }
}

public class Sonda {
    void dame(Map<String, Apk> m) {
        usa(m.get("uno"));
    }

    void usa(Apk apk) {
        apk.ruta.toString();
    }

    void usa(Object objeto) {
        objeto.hashCode();
    }
}
`

// fuenteLlamadaDeVarGenerico conserva el tipo estático List<Apk> del
// inicializador de var; no debe escoger usa(Object) por perder la Signature.
const fuenteLlamadaDeVarGenerico = `package p;

import java.util.List;

class Apk {
    public String ruta;
}

public class Sonda {
    void dame(List<Apk> m) {
        var copia = m;
        usa(copia.get(0));
    }

    void usa(Apk apk) {
        apk.ruta.toString();
    }

    void usa(Object objeto) {
        objeto.hashCode();
    }
}
`

// TestLlamadaEncadenadaFalsificacion: apagada la ruta nueva, la sonda vuelve a fallar con el mensaje
// literal que leyó el usuario, nombrando el fuente y la línea de la llamada.
func TestLlamadaEncadenadaFalsificacion(t *testing.T) {
	const literal = "no se puede estimar el tipo de get() sin emitir el receptor de la llamada"
	jar := jarDelSDK(t)
	fuentes := fuentesLlamadaEncadenada(fuenteLlamadaEncadenada)

	if _, err := compilarProyectoJava(fuentes, jar); err != nil {
		t.Fatalf("con la ruta encendida el fuente no compila: %v", err)
	}

	anterior := estimaLlamadaEncadenada
	estimaLlamadaEncadenada = false
	t.Cleanup(func() { estimaLlamadaEncadenada = anterior })

	_, err := compilarProyectoJava(fuentes, jar)
	if err == nil {
		t.Fatal("con la ruta apagada el fuente fue aceptado: la falsificación no falsifica")
	}
	if !strings.Contains(err.Error(), literal) {
		t.Fatalf("con la ruta apagada el rechazo es %q, y el del usuario contiene %q", err, literal)
	}
	if !strings.HasPrefix(err.Error(), "Pantalla.java: ") || !strings.Contains(err.Error(), "linea 23") {
		t.Fatalf("el rechazo no nombra el fuente y la línea de la llamada: %q", err)
	}
	t.Logf("sin la ruta: %v", err)
}

// Con un List crudo no hay argumentos de tipo recuperables. El var
// debe conservar ese hecho, no inventar el tipo Apk para la llamada.
func fuenteLlamadaDeVarCrudo(conSobrecarga bool) string {
	fuente := strings.Replace(fuenteLlamadaDeVarGenerico, "List<Apk> m", "List m", 1)
	if !conSobrecarga {
		fuente = strings.Replace(fuente, "    void usa(Object objeto) {\n        objeto.hashCode();\n    }\n", "", 1)
	}
	return fuente
}

// TestLlamadaEncadenadaDeLocalSinArgumentosSeRechaza mantiene el control
// negativo con una local realmente cruda. Una local var inicializada con
// List<Apk> ya no carece de argumentos: el caso válido se mide abajo.
func TestLlamadaEncadenadaDeLocalSinArgumentosSeRechaza(t *testing.T) {
	jar := jarDelSDK(t)
	fuentes := []fuenteJava{{nombre: "src/p/Sonda.java", contenido: fuenteLlamadaDeVarCrudo(false)}}
	clases, err := compilarProyectoJava(fuentes, jar)
	if err == nil || len(clases) != 0 {
		t.Fatal("una local cruda se convirtió en Apk sin cast explícito")
	}
	if !strings.Contains(err.Error(), "Lp/Apk;") || !strings.Contains(err.Error(), "Ljava/lang/Object;") {
		t.Fatalf("rechazo sin tipos concretos: %v", err)
	}
	t.Logf("local cruda sin argumento declarado: %v", err)
}

// No basta con comparar opcodes: comprueba también los destinos de pool del
// cast y de la sobrecarga. Un invokevirtual usa(Object) no es equivalente.
func verificaDespachoVar(t *testing.T, cf classFull, esperado string, cast bool) {
	t.Helper()
	for _, m := range cf.Methods {
		if m.Name != "dame" {
			continue
		}
		ins, err := walkJvmCode(m.Code)
		if err != nil {
			t.Fatal(err)
		}
		pool := poolIndex{cf.p}
		calls, casts := 0, 0
		for _, in := range ins {
			if in.op == opCheckcast {
				casts++
				if !cast || pool.classDescriptor(int(binary.BigEndian.Uint16(in.ops))) != "Lp/Apk;" {
					t.Fatal("cast incorrecto")
				}
			}
			if in.op == opInvokevirt {
				owner, name, desc, _ := pool.refOf(int(binary.BigEndian.Uint16(in.ops)))
				if name == "usa" {
					calls++
					if owner != "Lp/Sonda;" || desc != esperado {
						t.Fatalf("sobrecarga incorrecta: %s.%s%s", owner, name, desc)
					}
				}
			}
		}
		if calls != 1 || (casts == 1) != cast || casts > 1 {
			t.Fatalf("invocaciones=%d casts=%d", calls, casts)
		}
		return
	}
	t.Fatal("falta método dame")
}

func TestLlamadaEncadenadaDeVarConservaTipoSinJavac(t *testing.T) {
	jar := jarDelSDK(t)
	for _, caso := range []struct {
		nombre, fuente, desc string
		cast                 bool
	}{
		{"generica", fuenteLlamadaDeVarGenerico, "(Lp/Apk;)V", true},
		{"cruda", fuenteLlamadaDeVarCrudo(true), "(Ljava/lang/Object;)V", false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			clases, err := compilarProyectoJava([]fuenteJava{{nombre: "src/p/Sonda.java", contenido: caso.fuente}}, jar)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range clases {
				if c.interno == "p/Sonda" {
					cf, err := readClassFull(c.datos)
					if err != nil {
						t.Fatal(err)
					}
					verificaDespachoVar(t, cf, caso.desc, caso.cast)
					return
				}
			}
			t.Fatal("falta Sonda")
		})
	}
}

// llevaCheckcast y cuentaInstrucciones: las dos vistas del código desarmado que usan las
// falsificaciones, para nombrar el opcode que desaparece sin depender del volcado entero.
func llevaCheckcast(t *testing.T, code []byte) bool {
	t.Helper()
	instr, err := walkJvmCode(code)
	if err != nil {
		t.Fatalf("no se desarma el código: %v", err)
	}
	for _, in := range instr {
		if in.op == opCheckcast {
			return true
		}
	}
	return false
}

func cuentaInstrucciones(t *testing.T, code []byte) int {
	t.Helper()
	instr, err := walkJvmCode(code)
	if err != nil {
		t.Fatalf("no se desarma el código: %v", err)
	}
	return len(instr)
}

// TestLlamadaEncadenadaSinTipoSigueRechazando: el control. Con la ruta encendida, un `get()` sobre un
// receptor cuyo tipo no se sabe sin código (`app.cajas[0]`, un elemento de un arreglo que es campo) se
// rechaza con el mismo mensaje: la ruta no adivina.
func TestLlamadaEncadenadaSinTipoSigueRechazando(t *testing.T) {
	const literal = "no se puede estimar el tipo de get() sin emitir el receptor de la llamada"
	jar := jarDelSDK(t)
	fuentes := fuentesLlamadaEncadenada(fuenteLlamadaSinTipo)

	_, err := compilarProyectoJava(fuentes, jar)
	if err == nil {
		t.Fatal("un receptor sin tipo se aceptó: la ruta adivina")
	}
	if !strings.Contains(err.Error(), literal) {
		t.Fatalf("el rechazo del receptor sin tipo es %q, y se esperaba el de siempre %q", err, literal)
	}
	t.Logf("receptor sin tipo: %v", err)
}
