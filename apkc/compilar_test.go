package main

// Tests de `apkc compile`: el camino de disco, que es el que usa la página. El oráculo otra vez no necesita
// el JDK: las seis clases de javac viajan como base64 (classreader_test.go) y lo que escribimos desde los
// mismos fuentes tiene que dar el mismo dex byte a byte.

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAABCompanionFlagRequiresAABAndGoToolchain(t *testing.T) {
	set := flag.NewFlagSet("build", flag.ContinueOnError)
	flags := registerBuildFlags(set, true, true)
	if err := set.Parse([]string{"--aab", "--aab-apk", "--linker=go", "--signer=go"}); err != nil {
		t.Fatal(err)
	}
	if opts := flags.opts(); !opts.useAAB || !opts.aabAPK || opts.linker != linkerGo || opts.signer != signerGo {
		t.Fatalf("las opciones no se conservaron: %+v", opts)
	} else if err := validarAPKCompaneraAAB(opts); err != nil {
		t.Fatalf("se rechazó la combinación medida: %v", err)
	}

	setWatch := flag.NewFlagSet("watch", flag.ContinueOnError)
	registerBuildFlags(setWatch, true, false)
	if setWatch.Lookup("aab-apk") != nil {
		t.Fatal("watch no debe anunciar la opción de APK compañera")
	}

	for _, opts := range []buildOpts{
		{aabAPK: true, linker: linkerGo, signer: signerGo},
		{aabAPK: true, useAAB: true, linker: linkerGo, signer: signerJVM},
		{aabAPK: true, useAAB: true, linker: "aapt2", signer: signerGo},
	} {
		if err := validarAPKCompaneraAAB(opts); err == nil {
			t.Errorf("se aceptó combinación no soportada: %+v", opts)
		}
	}
}

func TestCompileEscribeLasClasesDelProyecto(t *testing.T) {
	jar := jarDelSDK(t)
	proyecto := t.TempDir()
	src := filepath.Join(proyecto, "src", "com", "hola", "apkcstudio")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	for nombre, contenido := range map[string]string{
		"MainActivity.java": fuenteMainActivityStudio,
		"R.java":            fuenteRStudio,
	} {
		if err := os.WriteFile(filepath.Join(src, nombre), []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fuentes, err := fuentesJava([]string{filepath.Join(proyecto, "src")})
	if err != nil {
		t.Fatalf("leer el arbol: %v", err)
	}
	if len(fuentes) != 2 {
		t.Fatalf("%d fuentes leidos, medidos dos", len(fuentes))
	}
	for _, f := range fuentes {
		if filepath.Base(f.nombre) != "MainActivity.java" && filepath.Base(f.nombre) != "R.java" {
			t.Errorf("el nombre del fuente sale con ruta de proyecto: %q", f.nombre)
		}
	}

	clases, err := compilarProyectoJava(fuentes, jar)
	if err != nil {
		t.Fatalf("el compile rechazo el proyecto: %v", err)
	}
	out := filepath.Join(proyecto, "build", "classes")
	if err := escribirClases(out, clases); err != nil {
		t.Fatalf("escribir las clases: %v", err)
	}

	// el orden del vector es el de las rutas: `apkc dex` sobre este directorio tiene que leer las seis
	// listas en el orden en que javac las dejo
	vuelta, err := leeClases([]string{out})
	if err != nil {
		t.Fatalf("el dexer no leeria lo que escribimos: %v", err)
	}
	if len(vuelta) != 6 {
		t.Fatalf("%d clases releidas, medidas seis", len(vuelta))
	}
	dexNuestro, err := dexDeClases(vuelta)
	if err != nil {
		t.Fatalf("dexando nuestras clases desde disco: %v", err)
	}
	dexJavac, err := dexDeClases(leeLasSeisDeJavac17(t))
	if err != nil {
		t.Fatalf("dexando las clases de javac: %v", err)
	}
	if len(dexNuestro) != len(dexJavac) {
		t.Fatalf("el dex desde disco mide %d bytes y el de javac %d", len(dexNuestro), len(dexJavac))
	}
	for i := range dexNuestro {
		if dexNuestro[i] != dexJavac[i] {
			t.Fatalf("el dex desde disco difiere en el byte %d: %#02x frente a %#02x", i, dexNuestro[i], dexJavac[i])
		}
	}

	// y el fichero se llama como lo nombra javac: con el `$` de la anidada en el nombre interno
	if _, err := os.Stat(filepath.Join(out, "com", "hola", "apkcstudio", "MainActivity$1.class")); err != nil {
		t.Errorf("falta la anonima escrita en su propio fichero: %v", err)
	}
}

func TestCompileRechazaSinEscribirNada(t *testing.T) {
	jar := jarDelSDK(t)
	proyecto := t.TempDir()
	src := filepath.Join(proyecto, "src", "p")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "C.java"), []byte("package p;\npublic class C {\n    void f() { if (true) return; }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fuentes, err := fuentesJava([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	if len(fuentes) != 1 {
		t.Fatalf("%d fuentes", len(fuentes))
	}
	clases, err := compilarProyectoJava(fuentes, jar)
	if err == nil {
		t.Fatalf("el compile acepto un `if` y devolvio %d clases", len(clases))
	}
	out := filepath.Join(proyecto, "build", "classes")
	if err := escribirClases(out, clases); err != nil {
		t.Fatalf("escribir sin clases deberia ser un no-op: %v", err)
	}
	if _, err := os.Stat(out); err == nil {
		t.Errorf("se creo el arbol de salida pese al rechazo")
	}
}

func TestFuentesJavaIgnoraLoQueNoEsJava(t *testing.T) {
	raiz := t.TempDir()
	for nombre, contenido := range map[string]string{
		"src/p/A.java":        "package p;\npublic class A {}\n",
		"src/p/B.kt":          "package p\n",
		"src/p/notas.txt":     "hola\n",
		"src/p/sub/C.java":    "package p.sub;\npublic class C {}\n",
		"build/p/D.java":      "package p;\npublic class D {}\n",
		"UnFicheroSuelt.java": "package p;\npublic class E {}\n",
	} {
		ruta := filepath.Join(raiz, filepath.FromSlash(nombre))
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fuentes, err := fuentesJava([]string{filepath.Join(raiz, "src"), filepath.Join(raiz, "UnFicheroSuelt.java")})
	if err != nil {
		t.Fatal(err)
	}
	if len(fuentes) != 3 {
		t.Fatalf("%d fuentes leidos: %v", len(fuentes), nombres(fuentes))
	}
	// un directorio que no existe se nombra, no se calla
	if _, err := fuentesJava([]string{filepath.Join(raiz, "noexiste")}); err == nil {
		t.Errorf("acepto una raiz que no existe")
	}
}

func nombres(f []fuenteJava) []string {
	out := []string{}
	for _, x := range f {
		out = append(out, x.nombre)
	}
	return out
}

// TestPorteroDelCompilerNombraLoQueNoMide cubre las negaciones de `--compiler go`: un portero que solo
// vive dentro de un LogF no se puede probar, y aqui si.
func TestPorteroDelCompilerNombraLoQueNoMide(t *testing.T) {
	casos := []struct {
		nombre string
		monta  func(t *testing.T, raiz string)
		useAAB bool
		espera string
	}{
		{"kotlin en src", func(_ *testing.T, raiz string) {
			pon(t, raiz, "src/p/A.kt", "package p\n")
		}, false, "Kotlin"},
		{"jars de dependencia", func(_ *testing.T, raiz string) {
			pon(t, raiz, "jar/dep.jar", "PK")
		}, false, ""},
		{"aar de dependencia", func(_ *testing.T, raiz string) {
			pon(t, raiz, "jar/dep.aar", "PK")
		}, false, ""},
		{"bundle pedido", func(_ *testing.T, raiz string) {
			pon(t, raiz, "src/p/A.java", "package p;\npublic class A {}\n")
		}, true, ""},
		{"proyecto medido", func(_ *testing.T, raiz string) {
			pon(t, raiz, "src/p/A.java", "package p;\npublic class A {}\n")
		}, false, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			raiz := t.TempDir()
			c.monta(t, raiz)
			t.Chdir(raiz)
			err := revisarCompilerGo(buildOpts{compiler: compilerGo, useAAB: c.useAAB})
			if c.espera == "" {
				if err != nil {
					t.Fatalf("el portero rechazo un proyecto que si mide: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("el portero acepto %s en silencio", c.nombre)
			}
			if !strings.Contains(err.Error(), c.espera) {
				t.Errorf("el error no nombra la construccion (%q)", err)
			}
		})
	}
}

// TestEtapasDeBuildEnGo es el camino de `apkc build --compiler go` sin pasar por el resto de la
// herramienta: las dos etapas, una detras de otra, sobre un proyecto en disco. El oraculo vuelve a ser
// el dex de las seis clases que javac dejo para estos mismos fuentes.
func TestEtapasDeBuildEnGo(t *testing.T) {
	t.Setenv("APKC_EXPERIMENTAL_JAVA_MANIFEST", "1")
	androidJar = jarDelSDK(t)
	raiz := t.TempDir()
	pon(t, raiz, "src/com/hola/apkcstudio/MainActivity.java", fuenteMainActivityStudio)
	pon(t, raiz, "src/com/hola/apkcstudio/R.java", fuenteRStudio)
	t.Chdir(raiz)

	fuente, ran := compilarFuentesEnGo(false)
	if !ran {
		t.Fatal("la etapa de compilacion no corro")
	}
	if len(fuente) != 2 {
		t.Errorf("%d fuentes paso la etapa, medidos dos", len(fuente))
	}
	manifest, err := readGoJavaManifest(goJavaManifestPath)
	if err != nil {
		t.Fatalf("la compilacion Go completa no guardo un manifiesto legible: %v", err)
	}
	if len(manifest.Sources) != 2 || len(manifest.Classes) != 6 {
		t.Fatalf("manifiesto de compilacion real incompleto: %d fuentes y %d clases", len(manifest.Sources), len(manifest.Classes))
	}
	entradas, err := entradasDelClasspath(androidJar)
	if err != nil {
		t.Fatal(err)
	}
	if want := huellaDelClasspath(entradas); manifest.Classpath != want {
		t.Fatalf("huella de classpath del manifiesto %q, esperada %q", manifest.Classpath, want)
	}
	dexarClasesEnGo()
	dato, err := os.ReadFile(filepath.Join("build", "classes.dex"))
	if err != nil {
		t.Fatalf("no hay build/classes.dex: %v", err)
	}
	esperado, err := dexDeClases(leeLasSeisDeJavac17(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(dato) != len(esperado) {
		t.Fatalf("el dex de las etapas mide %d bytes y el de javac %d", len(dato), len(esperado))
	}
	for i := range dato {
		if dato[i] != esperado[i] {
			t.Fatalf("dex distinto en el byte %d: %#02x frente a %#02x", i, dato[i], esperado[i])
		}
	}
}

func TestGoJavaManifestRecordingIsOptIn(t *testing.T) {
	t.Setenv("APKC_EXPERIMENTAL_JAVA_MANIFEST", "")
	androidJar = jarDelSDK(t)
	raiz := t.TempDir()
	pon(t, raiz, "src/com/hola/apkcstudio/MainActivity.java", fuenteMainActivityStudio)
	pon(t, raiz, "src/com/hola/apkcstudio/R.java", fuenteRStudio)
	t.Chdir(raiz)
	if _, ran := compilarFuentesEnGo(false); !ran {
		t.Fatal("la etapa de compilacion no corrio")
	}
	if _, err := os.Stat(goJavaManifestPath); !os.IsNotExist(err) {
		t.Fatalf("el build normal debe omitir el manifiesto experimental, stat error = %v", err)
	}
}

// TestCompilarEnGoReutilizaLasClasesSinFuentesCambiados cierra el atajo de `--inc`: una vuelta sin
// fuentes cambiados no vuelve a emitir, un fuente editado la abre otra vez, y una clase borrada a mano
// también, porque el roster es lo que dice si build/classes sigue siendo el que la compilación dejó.
func TestCompilarEnGoReutilizaLasClasesSinFuentesCambiados(t *testing.T) {
	androidJar = jarDelSDK(t)
	raiz := t.TempDir()
	pon(t, raiz, "src/com/hola/apkcstudio/MainActivity.java", fuenteMainActivityStudio)
	pon(t, raiz, "src/com/hola/apkcstudio/R.java", fuenteRStudio)
	t.Chdir(raiz)
	DataTable = Data{}
	t.Cleanup(func() { DataTable = Data{} })

	if _, ran := compilarFuentesEnGo(true); !ran {
		t.Fatal("con el estado vacío la etapa tiene que compilar")
	}
	saveTable()
	antes := classRosterSHA()
	if antes == "" {
		t.Fatal("la compilación no dejó clases que reutilizar")
	}

	if _, ran := compilarFuentesEnGo(true); ran {
		t.Fatal("sin fuentes cambiados la etapa no puede volver a compilar")
	}
	if classRosterSHA() != antes {
		t.Fatal("la vuelta reutilizada cambió las clases")
	}

	// una clase que desaparece de build/classes no se puede suponer: vuelve a compilar y la repone
	clases, _ := getFiles(filepath.Join("build", "classes"), ".class", false)
	if err := os.Remove(clases[0]); err != nil {
		t.Fatal(err)
	}
	if _, ran := compilarFuentesEnGo(true); !ran {
		t.Fatal("con una clase menos que las registradas la etapa tiene que compilar")
	}
	if classRosterSHA() != antes {
		t.Fatal("la recompilación no repuso las mismas clases")
	}

	// y un fuente con otros bytes abre el atajo por su lado
	pon(t, raiz, "src/com/hola/apkcstudio/MainActivity.java",
		fuenteMainActivityStudio+"\nclass ExtraDeLaPrueba { static int n() { return 7; } }\n")
	if _, ran := compilarFuentesEnGo(true); !ran {
		t.Fatal("un fuente editado tiene que compilar")
	}

	// Al retirar una declaración top-level, su salida anterior no puede quedarse en build/classes:
	// si se conserva, el siguiente estado registra el roster obsoleto y el DEX incluye una clase que
	// ya no emite el fuente actual.
	extra := filepath.Join("build", "classes", "com", "hola", "apkcstudio", "ExtraDeLaPrueba.class")
	if _, err := os.Stat(extra); err != nil {
		t.Fatalf("la clase de control no se emitió: %v", err)
	}
	pon(t, raiz, "src/com/hola/apkcstudio/MainActivity.java", fuenteMainActivityStudio)
	if _, ran := compilarFuentesEnGo(true); !ran {
		t.Fatal("al revertir el fuente tiene que recompilar")
	}
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatalf("la clase de una declaración retirada sigue en build/classes: stat err = %v", err)
	}
	if classRosterSHA() != antes {
		t.Fatal("el roster tras retirar la clase no volvió al del compile limpio inicial")
	}
	actualClasses, err := leeClases([]string{filepath.Join("build", "classes")})
	if err != nil {
		t.Fatal(err)
	}
	actualDex, err := dexDeClases(actualClasses)
	if err != nil {
		t.Fatalf("dex incremental tras retirar clase: %v", err)
	}
	fuentesActuales, err := fuentesJava([]string{"src"})
	if err != nil {
		t.Fatal(err)
	}
	classpath, err := entradasDelClasspath(androidJar)
	if err != nil {
		t.Fatal(err)
	}
	clasesLimpias, err := compilarProyectoJavaConClasspath(fuentesActuales, rutasDelClasspath(classpath))
	if err != nil {
		t.Fatalf("compile limpio de oráculo: %v", err)
	}
	dirLimpio := filepath.Join(t.TempDir(), "classes")
	if err := escribirClases(dirLimpio, clasesLimpias); err != nil {
		t.Fatal(err)
	}
	clasesLimpiasLeidas, err := leeClases([]string{dirLimpio})
	if err != nil {
		t.Fatal(err)
	}
	dexLimpio, err := dexDeClases(clasesLimpiasLeidas)
	if err != nil {
		t.Fatalf("dex del compile limpio: %v", err)
	}
	if !bytes.Equal(actualDex, dexLimpio) {
		t.Fatal("classes.dex tras retirar clase no coincide byte a byte con compile limpio")
	}
	saveTable()
	if _, ran := compilarFuentesEnGo(true); ran {
		t.Fatal("el siguiente build sin cambios no debe recompilar ni registrar un roster obsoleto")
	}
}

func pon(t *testing.T, raiz, ruta, contenido string) {
	t.Helper()
	full := filepath.Join(raiz, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}
