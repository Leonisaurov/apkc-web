//go:build !js

package main

import (
	"os"
	"strings"
	"testing"
)

// La misma forma de una lista genérica de un adaptador Android: el JAR
// distribuido, no un cast inventado por el emisor, debe acreditar List.get.
func TestPagesSDKConservaRetornoLista(t *testing.T) {
	candidato := stubJarCorregidoExigido(t)
	const fuente = `package prueba;
import java.util.List;
class Elemento {}
class S {
    final List<Elemento> elementos;
    S(List<Elemento> elementos) { this.elementos = elementos; }
    Elemento get(int i) { return elementos.get(i); }
}`
	clases, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, []string{candidato})
	if err != nil || len(clases) != 2 {
		t.Fatalf("el SDK candidato pierde el retorno genérico: clases=%d err=%v", len(clases), err)
	}
	if len(dexDeNuestrasClases(t, clases)) == 0 {
		t.Fatal("DEX vacío")
	}
	for _, malo := range []string{
		strings.Replace(fuente, "final List<Elemento> elementos;", "final List elementos;", 1),
		strings.ReplaceAll(fuente, "List<Elemento>", "List<String>"),
	} {
		salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: malo}}, []string{candidato})
		if err == nil || len(salida) != 0 {
			t.Fatalf("acepta retorno no acreditado: clases=%d err=%v", len(salida), err)
		}
	}
	// Pages descarga también el artefacto anterior para comprobar la
	// falsificación exacta. El gate nativo no necesita esa segunda descarga.
	if anterior := os.Getenv("APKC_PAGES_LEGACY_STUB"); anterior != "" {
		salida, err := compilarProyectoJavaConClasspath([]fuenteJava{{nombre: "S.java", contenido: fuente}}, []string{anterior})
		if err == nil || !strings.Contains(err.Error(), "retorno de llamada Ljava/lang/Object;") || len(salida) != 0 {
			t.Fatalf("la falsificación con el JAR publicado no reproduce el rechazo: clases=%d err=%v", len(salida), err)
		}
	}
}
