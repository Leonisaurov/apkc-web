//go:build !js

package main

import (
	"os"
	"strings"
	"testing"
)

// El control legacy de AdapterView fija el JAR anterior sin Signature: el descriptor JVM de
// getAdapter es `()Landroid/widget/Adapter;`. La ruta API34 corregida se prueba aparte contra
// javac 17 y conserva `()TT;` como Signature de metadata, con descriptor borrado en DEX.
// Los oráculos javac van por build tag (`!js`) porque el hospedador wasm no crea procesos; sin
// javac 17 las pruebas nativas fallan, no se saltan (ver `dependencias_test.go`).

// fuenteVueltaGenerica: la expresión de `MainActivity.java:55` desnuda, sin la lambda de la línea
// 156 ni nada que pertenezca a otro frente. `item` es la llamada encadenada sobre `ListAdapter` y
// `lista` la vuelta directa, para que el descriptor elegido viaje en el `invokevirtual` del dex.
const fuenteVueltaGenerica = `package p;

import android.widget.ListAdapter;
import android.widget.ListView;

class App {
}

class Sonda {
    ListView apps;

    Object item(int positon) {
        return (App) apps.getAdapter().getItem(positon);
    }

    ListAdapter lista() {
        return apps.getAdapter();
    }
}
`

// fuenteVueltaGenericaControl: el mismo nombre sobre un receptor declarado `AdapterView<T>`, donde
// javac sí usa la declaración genérica y escribe un `checkcast` por el borrado. Prueba que el
// desempate no eligió la concreta en todas partes, solo cuando el receptor es la subclase.
const fuenteVueltaGenericaControl = `package p;

import android.widget.AdapterView;
import android.widget.BaseAdapter;

class Control {
    BaseAdapter borrado(AdapterView<BaseAdapter> vista) {
        return vista.getAdapter();
    }
}
`

// jarStubSinBorrado: fixture legacy separado del SDK corregido. La suite nativa configura su ruta
// explícitamente como APKC_LEGACY_ANDROID_JAR_STUB para que estos controles no cambien de significado
// cuando APKC_ANDROID_JAR_STUB apunta al candidato con metadata.
func jarStubSinBorrado(t *testing.T) string {
	t.Helper()
	for _, r := range []string{
		os.Getenv("APKC_LEGACY_ANDROID_JAR_STUB"),
		homeDir() + "/.cache/apkc-web/androidjar/android-stub-34-full.jar",
	} {
		if r == "" {
			continue
		}
		if _, err := os.Stat(r); err == nil {
			return r
		}
	}
	t.Skip("sin el jar stub sin borrado (android-stub-34-full.jar) bajo ~/.cache/apkc-web/androidjar")
	return ""
}

func verificaFirmaAdapterView(t *testing.T, ruta, classSig, methodSig string) {
	t.Helper()
	b, err := abrirBuscador(ruta)
	if err != nil {
		t.Fatalf("abre fixture de SDK %s: %v", ruta, err)
	}
	defer b.cerrar()
	c, err := b.claseDelJar("android/widget/AdapterView")
	if err != nil {
		t.Fatal(err)
	}
	if c.Signature != classSig {
		t.Fatalf("AdapterView class Signature = %q, want %q", c.Signature, classSig)
	}
	for _, m := range c.Methods {
		if m.Name == "getAdapter" && m.Desc == "()Landroid/widget/Adapter;" {
			if m.Signature != methodSig {
				t.Fatalf("AdapterView.getAdapter Signature = %q, want %q", m.Signature, methodSig)
			}
			return
		}
	}
	t.Fatal("falta AdapterView.getAdapter()Landroid/widget/Adapter;")
}

// TestElDexDeLaVueltaGenericaSinBorradoEsElDeJavac17: compilamos la sonda contra el jar sin borrado
// y javac 17 contra el jar del SDK. Aunque los jars difieran en el descriptor de la genérica, la
// llamada elegida es la misma y el dex de las tres clases coincide byte a byte.
func TestElDexDeLaVueltaGenericaSinBorradoEsElDeJavac17(t *testing.T) {
	jar := jarStubSinBorrado(t)
	jarJavac := jarDelSDK(t)
	javac := javac17Exigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/Sonda.java", contenido: fuenteVueltaGenerica}}

	nuestras, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("el emisor rechazó la vuelta genérica sin borrado: %v", err)
	}
	raiz := t.TempDir()
	pon(t, raiz, "p/Sonda.java", fuenteVueltaGenerica)
	deJavac := compilaConJavac(t, javac, jarJavac, raiz, fuentes)

	for _, interno := range []string{"p/App", "p/Sonda"} {
		nuestra := claseEmitidaPorNombre(t, nuestras, interno)
		suya := claseLeidaPorNombre(t, deJavac, "L"+interno+";")
		comparaDexByteAByte(t, dexDeUnaClase(t, nuestra), dexDeUnaClaseLeida(t, suya), volcadoDeClases(nuestras))
	}

	// el oráculo de javac y el nuestro nombran la concreta, no la genérica
	for _, quiere := range []struct{ dueño, nombre, desc string }{
		{"Landroid/widget/ListView;", "getAdapter", "()Landroid/widget/ListAdapter;"},
		{"Landroid/widget/ListAdapter;", "getItem", "(I)Ljava/lang/Object;"},
	} {
		if !internaEnMetodos(t, leeNuestra(t, claseEmitidaPorNombre(t, nuestras, "p/Sonda")),
			quiere.dueño, quiere.nombre, quiere.desc) {
			t.Fatalf("nuestro dex no usa %s.%s:%s", quiere.dueño, quiere.nombre, quiere.desc)
		}
	}
	// asignar la vuelta a su hueco exacto no pide ningún `check-cast`
	lista := metodoDeClaseEmitida(t, nuestras, "p/Sonda", "lista", "()Landroid/widget/ListAdapter;")
	if n := cuentaCheckcast(t, lista.Code); n != 0 {
		t.Fatalf("`lista` lleva %d `checkcast` y javac no escribe ninguno", n)
	}
}

// TestElReceptorAdapterViewSigueUsandoLaGenerica: en el fixture legacy sin Signature, el descriptor
// JVM de AdapterView.getAdapter sigue borrado como Adapter. Para AdapterView<BaseAdapter>, APKC y
// javac 17 deben emitir ese invoke y un checkcast BaseAdapter; el siguiente test comprueba la ruta
// con Signature API34.
func TestElReceptorAdapterViewSigueUsandoLaGenerica(t *testing.T) {
	jar := jarStubSinBorrado(t)
	verificaFirmaAdapterView(t, jar, "", "")
	jarJavac := jarDelSDK(t)
	javac := javac17Exigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/Control.java", contenido: fuenteVueltaGenericaControl}}

	nuestras, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("el emisor rechazó el receptor genérico: %v", err)
	}
	raiz := t.TempDir()
	pon(t, raiz, "p/Control.java", fuenteVueltaGenericaControl)
	deJavac := compilaConJavac(t, javac, jarJavac, raiz, fuentes)

	desc := "(Landroid/widget/AdapterView;)Landroid/widget/BaseAdapter;"
	suyo := metodoDeClaseLeida(t, deJavac, "Lp/Control;", "borrado", desc)
	if n := cuentaCheckcast(t, suyo.Code); n != 1 {
		t.Fatalf("javac escribe %d `checkcast` en `borrado` y la sonda ya no mide lo que dice", n)
	}
	nuestra := leeNuestra(t, claseEmitidaPorNombre(t, nuestras, "p/Control"))
	if !internaEnMetodos(t, nuestra,
		"Landroid/widget/AdapterView;", "getAdapter", "()Landroid/widget/Adapter;") {
		t.Fatal("el fixture legacy no usó el descriptor borrado de AdapterView.getAdapter")
	}
	if n := cuentaCheckcast(t, metodoDeClaseEmitida(t, nuestras, "p/Control", "borrado", desc).Code); n != 1 {
		t.Fatalf("el camino legacy escribió %d checkcast; se esperaba el cast a BaseAdapter", n)
	}
	if !internaEnMetodos(t, claseLeidaPorNombre(t, deJavac, "Lp/Control;"),
		"Landroid/widget/AdapterView;", "getAdapter", "()Landroid/widget/Adapter;") {
		t.Fatalf("javac no usa la genérica borrada de `AdapterView.getAdapter`")
	}
	comparaDexByteAByte(t, dexDeUnaClase(t, claseEmitidaPorNombre(t, nuestras, "p/Control")),
		dexDeUnaClaseLeida(t, claseLeidaPorNombre(t, deJavac, "Lp/Control;")), "AdapterView legacy")
}

// TestElReceptorAdapterViewUsaLaFirmaAPI34: contra el candidato exacto del SDK, la clase conserva
// `<T extends Adapter>` y getAdapter conserva `()TT;`. El emisor aplica BaseAdapter al receptor y
// escribe el descriptor borrado y el checkcast que también deja javac 17.
func TestElReceptorAdapterViewUsaLaFirmaAPI34(t *testing.T) {
	jar := jarDelSDKExigido(t)
	verificaFirmaAdapterView(t, jar, "<T::Landroid/widget/Adapter;>Landroid/view/ViewGroup;", "()TT;")
	javac := javac17Exigido(t)
	fuentes := []fuenteJava{{nombre: "src/p/Control.java", contenido: fuenteVueltaGenericaControl}}
	nuestras, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("emisor sobre metadata API34: %v", err)
	}
	raiz := t.TempDir()
	pon(t, raiz, "p/Control.java", fuenteVueltaGenericaControl)
	deJavac := compilaConJavac(t, javac, jar, raiz, fuentes)
	desc := "(Landroid/widget/AdapterView;)Landroid/widget/BaseAdapter;"
	suyo := metodoDeClaseLeida(t, deJavac, "Lp/Control;", "borrado", desc)
	nuestro := metodoDeClaseEmitida(t, nuestras, "p/Control", "borrado", desc)
	if n := cuentaCheckcast(t, nuestro.Code); n != 1 || n != cuentaCheckcast(t, suyo.Code) {
		t.Fatalf("checkcast metadata path nuestro=%d javac17=%d, expected 1", cuentaCheckcast(t, nuestro.Code), cuentaCheckcast(t, suyo.Code))
	}
	if !internaEnMetodos(t, leeNuestra(t, claseEmitidaPorNombre(t, nuestras, "p/Control")),
		"Landroid/widget/AdapterView;", "getAdapter", "()Landroid/widget/Adapter;") {
		t.Fatal("metadata path no emitió el descriptor borrado de AdapterView.getAdapter")
	}
	comparaDexByteAByte(t, dexDeUnaClase(t, claseEmitidaPorNombre(t, nuestras, "p/Control")),
		dexDeUnaClaseLeida(t, claseLeidaPorNombre(t, deJavac, "Lp/Control;")), "AdapterView API34 metadata")
}

// TestFalsificacionDeLaVueltaGenerica: apagados los dos desempates heurísticos, el fixture legacy
// ambiguo vuelve a rechazarse con su diagnóstico literal. Así el control no depende de que uno de
// los pasos siga encendido por otra prueba.
func TestFalsificacionDeLaVueltaGenerica(t *testing.T) {
	jar := jarStubSinBorrado(t)
	verificaFirmaAdapterView(t, jar, "", "")
	fuentes := []fuenteJava{{nombre: "src/p/Sonda.java", contenido: fuenteVueltaGenerica}}

	anteriorGenerica, anteriorVuelta := desempataGenerica, desempataPorVuelta
	desempataGenerica = false
	desempataPorVuelta = false
	defer func() {
		desempataGenerica = anteriorGenerica
		desempataPorVuelta = anteriorVuelta
	}()
	_, err := compilarProyectoJava(fuentes, jar)
	if err == nil {
		t.Fatal("con el desempate apagado se aceptó el `getAdapter` con vuelta sin borrar")
	}
	for _, pista := range []string{
		"android/widget/ListView.getAdapter tiene 2 sobrecargas aplicables en la fase estricta a",
		"(()Landroid/widget/ListAdapter; ()Landroid/widget/Adapter;)",
		"ninguna es la mas especifica para este subconjunto",
	} {
		if !strings.Contains(err.Error(), pista) {
			t.Fatalf("el error no trae %q: %v", pista, err)
		}
	}
	t.Logf("error con el desempate apagado: %v", err)
}

// TestElDesempateGenericoSeAbstieneSinPrueba: fail-safe. Sin dueños, con dueños iguales o sin
// parentesco probado, `masEstrictaSobreGenerica` no elige nada y el rechazo sigue en pie; nunca se
// toma la primera candidata por el orden en que llegaron.
func TestElDesempateGenericoSeAbstieneSinPrueba(t *testing.T) {
	jar := jarStubSinBorrado(t)
	busc, err := abrirClasspath([]string{jar})
	if err != nil {
		t.Fatal(err)
	}
	defer busc.cerrar()
	ctx := &contextoJava{busc: busc}

	concreta := candidato{desc: "()Landroid/widget/ListAdapter;"}
	generica := candidato{desc: "()LT;"}
	for _, caso := range []struct {
		nombre string
		cands  []candidato
	}{
		{"sin dueño", []candidato{concreta, generica}},
		{"el mismo dueño", []candidato{
			{desc: concreta.desc, dueño: "android/widget/ListView"},
			{desc: generica.desc, dueño: "android/widget/ListView"},
		}},
		{"sin parentesco", []candidato{
			{desc: concreta.desc, dueño: "java/lang/String"},
			{desc: generica.desc, dueño: "java/lang/Runnable"},
		}},
		{"tres candidatas", []candidato{
			{desc: concreta.desc, dueño: "android/widget/ListView"},
			{desc: generica.desc, dueño: "android/widget/AdapterView"},
			{desc: "()Ljava/lang/Object;", dueño: "java/lang/Object"},
		}},
	} {
		if c, ok := ctx.masEstrictaSobreGenerica(caso.cands); ok {
			t.Errorf("%s: se eligió %q sin prueba suficiente", caso.nombre, c.desc)
		}
	}

	// y con la jerarquía real sí decide, para que el control no pase por abstención constante
	reales := []candidato{
		{desc: concreta.desc, dueño: "android/widget/ListView"},
		{desc: generica.desc, dueño: "android/widget/AdapterView"},
	}
	if c, ok := ctx.masEstrictaSobreGenerica(reales); !ok || c.desc != concreta.desc {
		t.Fatalf("con la jerarquía real no se eligió la concreta: %q %v", c.desc, ok)
	}
}
