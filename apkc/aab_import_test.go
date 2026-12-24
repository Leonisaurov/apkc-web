package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestAABGoSeConvierteEnAPKConElMismoModelo(t *testing.T) {
	build := preparaEnlaceGo(t)
	dir := filepath.Dir(build)
	// packageWithGoTo consumes build/ relative to the test directory.
	t.Chdir(dir)
	key := debugKeystore(t)
	original := filepath.Join(dir, "original.apk")
	if _, _, _, err := packageWithGoTo(original, packagePlan(false, nil, nil, nativeLibs{}), nil, nil,
		key, "android", "androiddebugkey"); err != nil {
		t.Fatalf("no se pudo escribir el APK de referencia: %v", err)
	}
	aab := filepath.Join(dir, "entrada.aab")
	if err := ensamblarAABDesdeGo(build, dexEntries(build, nil), aab); err != nil {
		t.Fatalf("no se pudo ensamblar el AAB de prueba: %v", err)
	}
	convertido := filepath.Join(dir, "convertido.apk")
	if err := convertirAAB(aab, convertido); err != nil {
		t.Fatalf("no se pudo convertir el AAB a APK: %v", err)
	}
	refBytes, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := os.ReadFile(convertido)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := modeloVistaDeAPKCon(refBytes, "", false)
	if err != nil {
		t.Fatalf("el preview rechazó el APK de referencia: %v", err)
	}
	got, err := modeloVistaDeAPKCon(gotBytes, "", false)
	if err != nil {
		t.Fatalf("el preview rechazó el APK convertido: %v", err)
	}
	refJSON, _ := json.Marshal(ref)
	gotJSON, _ := json.Marshal(got)
	if !bytes.Equal(refJSON, gotJSON) {
		t.Fatalf("el modelo del APK convertido difiere del plan original\nref: %s\ngot: %s", refJSON, gotJSON)
	}
	zipAPK, err := zip.OpenReader(convertido)
	if err != nil {
		t.Fatal(err)
	}
	defer zipAPK.Close()
	entries := map[string]*zip.File{}
	for _, f := range zipAPK.File {
		entries[f.Name] = f
	}
	for _, name := range []string{"AndroidManifest.xml", "resources.arsc", "classes.dex", "res/layout/main.xml"} {
		if entries[name] == nil {
			t.Errorf("al APK convertido le falta %s", name)
		}
	}
}

func TestAABImportadorRechazaModulosSinOmitirlos(t *testing.T) {
	aab := filepath.Join(t.TempDir(), "modulos.aab")
	f, err := os.Create(aab)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"BundleConfig.pb", "base/module.pb", "runtime/module.pb"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte{0x0a, 0x00}); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err = convertirAAB(aab, filepath.Join(t.TempDir(), "salida.apk"))
	if err == nil || !strings.Contains(err.Error(), "módulos adicionales (runtime)") {
		t.Fatalf("se omitió o no se identificó el módulo dinámico: %v", err)
	}
}

func TestAABManifiestoFeatureClasificaEntregaCondicionalYDependencias(t *testing.T) {
	dist := namespaceDistribucionAAB
	android := namespaceAndroidAAB
	maxSDK := elementoManifestTest(dist, "max-sdk", [][]byte{aabAttrTest(dist, "value", "32")})
	conditions := elementoManifestTest(dist, "conditions", nil, maxSDK)
	installTime := elementoManifestTest(dist, "install-time", nil, conditions)
	delivery := elementoManifestTest(dist, "delivery", nil, installTime)
	fusing := elementoManifestTest(dist, "fusing", [][]byte{aabAttrTest(dist, "include", "false")})
	module := elementoManifestTest(dist, "module", nil, delivery, fusing)
	usesSplit := elementoManifestTest("", "uses-split", [][]byte{aabAttrTest(android, "name", "shared")})
	manifest := documentoManifestTest(elementoManifestTest("", "manifest", nil, module, usesSplit))

	got, err := resumenManifiestoModuloAAB(manifest, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.tipo != "feature" || got.entrega != "install-time condicional" || got.fusion != "excluido" ||
		strings.Join(got.condiciones, ",") != "max-sdk=32" || strings.Join(got.dependencias, ",") != "shared" {
		t.Fatalf("el manifest de feature perdió su entrega o dependencias: %+v", got)
	}
}

func TestAABManifiestoAssetPackOnDemandYFastFollow(t *testing.T) {
	onDemand := elementoManifestTest(namespaceDistribucionAAB, "on-demand", nil)
	module := elementoManifestTest(namespaceDistribucionAAB, "module", nil,
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil, onDemand))
	got, err := resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), true)
	if err != nil {
		t.Fatal(err)
	}
	if got.tipo != "asset pack" || got.entrega != "on-demand" {
		t.Fatalf("el asset pack on-demand quedó mal clasificado: %+v", got)
	}

	fastFollow := elementoManifestTest(namespaceDistribucionAAB, "fast-follow", nil)
	module = elementoManifestTest(namespaceDistribucionAAB, "module", nil,
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil, fastFollow))
	got, err = resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), false)
	if err != nil {
		t.Fatal(err)
	}
	if got.entrega != "fast-follow" {
		t.Fatalf("fast-follow quedó mal clasificado: %+v", got)
	}
}

func TestAABFusionaManifiestosFeatureYEliminaMetadataDeSplit(t *testing.T) {
	android := namespaceAndroidAAB
	dist := namespaceDistribucionAAB
	activity := func(name string) []byte {
		return elementoManifestTest("", "activity", [][]byte{aabAttrIDTest(android, "name", name, 0x01010003)})
	}
	baseApp := elementoManifestTest("", "application", [][]byte{aabAttrIDTest(android, "name", "example.App", 0x01010003)}, activity("example.Main"))
	baseDist := elementoManifestTest(dist, "module", [][]byte{aabAttrTest(dist, "instant", "true")})
	base := documentoManifestTest(elementoManifestTest("", "manifest", [][]byte{aabAttrTest("", "package", "example.app")},
		baseDist, baseApp))
	featureApp := elementoManifestTest("", "application", [][]byte{aabAttrIDTest(android, "label", "Feature", 0x01010001)}, activity("example.Feature"))
	feature := documentoManifestTest(elementoManifestTest("", "manifest", [][]byte{aabAttrTest("", "package", "example.app")},
		elementoManifestTest("", "uses-split", [][]byte{aabAttrIDTest(android, "name", "base", 0x01010003)}),
		elementoManifestTest(dist, "module", nil), featureApp))

	merged, err := fusionaManifiestosAAB([][]byte{base, feature})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := arbolManifestProtoAAB(merged)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(tree.hijos); got != 1 || tree.hijos[0].nombre != "application" {
		t.Fatalf("el manifest fusionado conservó metadata de split o perdió application: %+v", tree.hijos)
	}
	app := tree.hijos[0]
	if len(app.hijos) != 2 || app.hijos[0].nombre != "activity" || app.hijos[1].nombre != "activity" {
		t.Fatalf("el manifest fusionado no reunió las dos actividades: %+v", app.hijos)
	}
	if _, ok := app.atributo(android, "label"); !ok {
		t.Fatal("el atributo android:label de la feature no se fusionó")
	}
	if _, err := xmlProtoAXML(merged, nil, false); err != nil {
		t.Fatalf("xmlProtoAXML rechazó el manifest fusionado: %v", err)
	}
}

func TestAABFusionaManifiestosReales(t *testing.T) {
	entrada := os.Getenv("APKC_AAB_MULTI_MODULE")
	if entrada == "" {
		t.Skip("requiere AAB externo vía APKC_AAB_MULTI_MODULE")
	}
	zr, err := zip.OpenReader(entrada)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	manifests := map[string][]byte{}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/manifest/AndroidManifest.xml") {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r)
			_ = r.Close()
			if err != nil {
				t.Fatal(err)
			}
			parts := strings.Split(f.Name, "/")
			manifests[parts[0]] = data
		}
	}
	base, ok := manifests["base"]
	if !ok {
		t.Fatal("el AAB no contiene manifest base")
	}
	feature := manifests["initialInstall"]
	if len(feature) == 0 {
		t.Skip("el AAB de la fixture no contiene initialInstall")
	}
	merged, err := fusionaManifiestosAAB([][]byte{base, feature})
	if err != nil {
		t.Fatal(err)
	}
	if output := os.Getenv("APKC_AAB_MERGED_MANIFEST_OUTPUT"); output != "" {
		if err := os.WriteFile(output+".pb", merged, 0o600); err != nil {
			t.Fatal(err)
		}
		axml, err := xmlProtoAXML(merged, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := leeAXML(axml)
		if err != nil {
			t.Fatal(err)
		}
		prefixes := map[string]string{}
		for _, node := range parsed.nodos {
			if node.tipo == trozoInicioNS {
				prefixes[parsed.nombreDe(int32(node.ns))] = parsed.nombreDe(node.nombre)
			}
		}
		if prefixes["android"] != namespaceAndroidAAB || prefixes["dist"] != namespaceDistribucionAAB {
			t.Fatalf("el AXML fusionado perdió namespaces: %v", prefixes)
		}
		if err := os.WriteFile(output, axml, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAABConversionMultiModuloConPerfilReal(t *testing.T) {
	entrada := os.Getenv("APKC_AAB_MULTI_MODULE")
	if entrada == "" {
		t.Skip("requiere AAB externo vía APKC_AAB_MULTI_MODULE")
	}
	salida := os.Getenv("APKC_AAB_MULTI_MODULE_OUTPUT")
	if salida == "" {
		salida = filepath.Join(t.TempDir(), "seleccionada.apk")
	}
	if err := convertirAABConPerfil(entrada, salida, 35, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(salida)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	seen := map[string]bool{}
	for _, f := range zr.File {
		seen[f.Name] = true
	}
	for _, required := range []string{"AndroidManifest.xml", "resources.arsc", "classes.dex", "classes2.dex", "res/layout/activity_initial_install.xml"} {
		if !seen[required] {
			t.Errorf("la APK seleccionada no contiene %s", required)
		}
	}
	if seen["res/layout/activity_feature_java.xml"] {
		t.Error("la APK seleccionada incorporó el módulo java on-demand que el perfil no solicitó")
	}
	apk, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	model, err := modeloVistaDeAPKCon(apk, "", false)
	if err != nil {
		t.Fatalf("el preview Go rechazó la APK fusionada: %v", err)
	}
	if model.Actividad != "com.google.android.samples.dynamicfeatures.MainActivity" ||
		model.Layout != "res/layout/activity_main.xml" || model.Nodos != 18 {
		t.Fatalf("el preview de la APK fusionada no coincide con la portada del bundletool: actividad=%q layout=%q nodos=%d", model.Actividad, model.Layout, model.Nodos)
	}
	javaAPK := salida + ".java.apk"
	if err := convertirAABConPerfil(entrada, javaAPK, 35, []string{"java"}); err != nil {
		t.Fatalf("no se pudo convertir la feature on-demand solicitada: %v", err)
	}
	javaZip, err := zip.OpenReader(javaAPK)
	if err != nil {
		t.Fatal(err)
	}
	javaSeen := map[string]bool{}
	for _, f := range javaZip.File {
		javaSeen[f.Name] = true
	}
	if err := javaZip.Close(); err != nil {
		t.Fatal(err)
	}
	if !javaSeen["res/layout/activity_feature_java.xml"] {
		t.Fatal("la selección explícita de java no incorporó activity_feature_java.xml")
	}
	assetAPK := salida + ".assets.apk"
	err = convertirAABConPerfil(entrada, assetAPK, 35, []string{"assets"})
	if err == nil || !strings.Contains(err.Error(), "aún no admite asset packs") {
		t.Fatalf("la selección de asset pack no se rechazó con su límite: %v", err)
	}
	if _, statErr := os.Stat(assetAPK); !os.IsNotExist(statErr) {
		t.Fatalf("el rechazo del asset pack dejó una APK escrita: stat=%v", statErr)
	}
}

func TestAABConversionRuntimeConBibliotecasNativasReales(t *testing.T) {
	entrada := os.Getenv("APKC_AAB_RUNTIME_NATIVE")
	if entrada == "" {
		t.Skip("requiere AAB real vía APKC_AAB_RUNTIME_NATIVE")
	}
	salida := filepath.Join(t.TempDir(), "watch-sdk32.apk")
	if err := convertirAABConPerfil(entrada, salida, 32, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(salida)
	if err != nil {
		t.Fatal(err)
	}
	manifestBytes, err := entradaDeZip(&zr.Reader, "AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	axml, err := leeAXML(manifestBytes)
	if err != nil {
		t.Fatalf("el manifiesto fusionado del Watch no se pudo leer: %v", err)
	}
	ctx := &contextoVista{axml: axml}
	arbol, err := ctx.arbol()
	if err != nil {
		t.Fatalf("el manifiesto fusionado del Watch no formó árbol: %v", err)
	}
	app := arbol.hijo("application")
	servicioWatchDeclarado := false
	if app != nil {
		for _, hijo := range app.hijos {
			if hijo.nombre != "service" ||
				ctx.textoDeAtributo(hijo, uriDeRecursos, "name") !=
					"com.samsung.android.wearable.watchfacestudio.WatchFaceStudioRuntime" {
				continue
			}
			for _, filtro := range hijo.hijos {
				if filtro.nombre != "intent-filter" {
					continue
				}
				for _, accion := range filtro.hijos {
					if accion.nombre == "action" &&
						ctx.textoDeAtributo(accion, uriDeRecursos, "name") ==
							"android.service.wallpaper.WallpaperService" {
						servicioWatchDeclarado = true
					}
				}
			}
		}
	}
	if !servicioWatchDeclarado {
		t.Fatal("la APK fusionada perdió WatchFaceStudioRuntime o su acción WallpaperService")
	}
	seen := map[string]bool{}
	for _, f := range zr.File {
		seen[f.Name] = true
	}
	if err := zr.Close(); err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"AndroidManifest.xml", "resources.arsc", "classes.dex", "classes2.dex", "classes3.dex",
		"lib/arm64-v8a/libglide-webp.so", "lib/armeabi-v7a/libglide-webp.so",
		"lib/armeabi/libglide-webp.so", "lib/x86/libglide-webp.so", "lib/x86_64/libglide-webp.so",
	} {
		if !seen[required] {
			t.Errorf("la APK de base+runtime no contiene %s", required)
		}
	}
	apk, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	model, err := modeloVistaDeAPKCon(apk, "", false)
	if err != nil {
		t.Fatalf("el preview Go rechazó la APK con runtime: %v", err)
	}
	if model.Paquete != "com.watchfacestudio.testinstall" ||
		model.Actividad != "com.samsung.android.wearable.watchfacestudio.editor.EditorActivity" {
		t.Fatalf("el preview perdió el manifiesto base del watch: paquete=%q actividad=%q", model.Paquete, model.Actividad)
	}
	apkZip, err := zip.NewReader(bytes.NewReader(apk), int64(len(apk)))
	if err != nil {
		t.Fatalf("el ZIP de la APK convertida no se pudo releer: %v", err)
	}
	arsc, err := entradaDeZip(apkZip, "resources.arsc")
	if err != nil {
		t.Fatalf("la APK convertida perdió la tabla de recursos del Watch: %v", err)
	}
	watchTable, err := leeTabla(arsc)
	if err != nil {
		t.Fatalf("la tabla de recursos del Watch no se pudo leer: %v", err)
	}
	watchFaceID, ok := watchTable.idDeNombre("raw", "watchface")
	if !ok {
		t.Fatal("resources.arsc perdió el recurso raw/watchface declarado por el AAB real")
	}
	watchFaceValue, ok := watchTable.valorDeId(watchFaceID)
	if !ok || watchFaceValue.tipo != tipoCadena || int(watchFaceValue.datos) >= len(watchTable.global.cadenas) {
		t.Fatalf("raw/watchface no conserva la ruta de su archivo: valor=%+v existe=%v", watchFaceValue, ok)
	}
	ctx.tabla = watchTable
	watchFacePath := watchTable.global.cadenas[watchFaceValue.datos]
	if _, err := entradaDeZip(apkZip, watchFacePath); err != nil {
		t.Fatalf("la ruta declarada por raw/watchface no está en la APK: %s: %v", watchFacePath, err)
	}
	dxs, _, _, err := dexDelApkConNombres(apkZip)
	if err != nil {
		t.Fatalf("los DEX fusionados del Watch no se pudieron cargar: %v", err)
	}
	prog, err := cargaPrograma(dxs...)
	if err != nil {
		t.Fatalf("no se pudo indexar el runtime del Watch: %v", err)
	}
	if prog.clases["Lcom/samsung/android/wearable/watchfacestudio/WatchFaceStudioRuntime;"] == nil {
		t.Fatal("la APK fusionada declara WatchFaceStudioRuntime pero perdió su clase DEX")
	}
	const serviceClass = "Lcom/samsung/android/wearable/watchfacestudio/WatchFaceStudioRuntime;"
	service := &objetoDalvik{clase: serviceClass, campos: map[string]any{"esContexto": true}}
	machine := nuevaMaquina(prog, watchTable)
	machine.apk = apkZip
	machine.apkPackage = model.Paquete
	machine.manifest = ctx
	serviceInfo := machine.infoServicioSintetico(&objetoDalvik{clase: "Landroid/content/ComponentName;", campos: map[string]any{
		"component.package": model.Paquete,
		"component.class":   serviceClass,
	}})
	metadata, _ := serviceInfo.campos["Landroid/content/pm/ServiceInfo;.metaData"].(*objetoDalvik)
	metadataID, metadataExiste := metadata.bundle["android.service.wallpaper"].(int32)
	if !metadataExiste {
		t.Fatalf("el PackageManager sintético no leyó android.service.wallpaper del servicio Watch: bundle=%v", metadata.bundle)
	}
	metadataTipo, _, metadataRecursoExiste := watchTable.nombreDeId(uint32(metadataID))
	if !metadataRecursoExiste || metadataTipo != "xml" {
		t.Fatalf("la metadata del servicio Watch no apunta a un recurso XML real: id=%#08x tipo=%q existe=%v",
			uint32(metadataID), metadataTipo, metadataRecursoExiste)
	}
	machine.wallpaperVisible = true
	ctor := machine.buscaMetodo(serviceClass, "<init>", "()V")
	if ctor == nil {
		t.Fatal("WatchFaceStudioRuntime perdió su constructor DEX")
	}
	if _, err := machine.ejecutaCuerpo(serviceClass, ctor, []any{service}, []string{serviceClass}); err != nil {
		t.Fatalf("el constructor del servicio Watch real falló: %v", err)
	}
	engineEntry := machine.buscaMetodo(serviceClass, "onCreateEngine",
		"()Landroid/service/wallpaper/WallpaperService$Engine;")
	if engineEntry == nil {
		t.Fatal("la jerarquía del servicio Watch no resolvió WallpaperService.onCreateEngine")
	}
	engineValue, err := machine.ejecutaCuerpo(serviceClass, engineEntry,
		[]any{service}, []string{serviceClass})
	if err != nil {
		t.Fatalf("onCreateEngine del Watch real falló: %v", err)
	}
	engine, ok := engineValue.(*objetoDalvik)
	if !ok || engine.clase != "Lg1/q0$c;" {
		t.Fatalf("onCreateEngine devolvió %T (%v), se esperaba el Engine DEX g1.q0$c", engineValue, engineValue)
	}
	onCreateEngine := machine.buscaMetodo(engine.clase, "onCreate", "(Landroid/view/SurfaceHolder;)V")
	if onCreateEngine == nil {
		t.Fatal("el Engine DEX del Watch perdió onCreate(SurfaceHolder)")
	}
	holder := &objetoDalvik{clase: "Landroid/view/SurfaceHolder;", campos: map[string]any{}}
	if _, err := machine.ejecutaCuerpo(engine.clase, onCreateEngine,
		[]any{engine, holder}, []string{engine.clase, holder.clase}); err != nil {
		t.Fatalf("onCreate(SurfaceHolder) del Engine Watch falló: %v", err)
	}
	callbacks, ok := holder.campos["surface.callbacks"].([]*objetoDalvik)
	if !ok || len(callbacks) != 1 || callbacks[0].clase != "Lg1/q0$c$r;" {
		t.Fatalf("Engine.onCreate no registró el callback de superficie DEX: %v", holder.campos["surface.callbacks"])
	}
	callback := callbacks[0]
	for _, evento := range []struct {
		nombre string
		proto  string
		args   []any
		tipos  []string
	}{
		{"surfaceCreated", "(Landroid/view/SurfaceHolder;)V", []any{holder}, []string{holder.clase}},
		{"surfaceChanged", "(Landroid/view/SurfaceHolder;III)V", []any{holder, int32(0), int32(320), int32(320)}, []string{holder.clase, "I", "I", "I"}},
	} {
		met := machine.buscaMetodo(callback.clase, evento.nombre, evento.proto)
		if met == nil {
			t.Fatalf("el callback real perdió %s%s", evento.nombre, evento.proto)
		}
		if _, err := machine.ejecutaCuerpo(callback.clase, met,
			append([]any{callback}, evento.args...), append([]string{callback.clase}, evento.tipos...)); err != nil {
			t.Fatalf("%s del callback de superficie falló: %v", evento.nombre, err)
		}
	}
	visibilityChanged := machine.buscaMetodo(engine.clase, "onVisibilityChanged", "(Z)V")
	if visibilityChanged == nil {
		t.Fatal("el Engine DEX del Watch perdió onVisibilityChanged(boolean)")
	}
	if _, err := machine.ejecutaCuerpo(engine.clase, visibilityChanged,
		[]any{engine, int32(1)}, []string{engine.clase, "Z"}); err != nil {
		t.Fatalf("onVisibilityChanged(true) del Engine Watch falló: %v", err)
	}
	deviceConfig := &objetoDalvik{clase: "Landroidx/wear/watchface/data/DeviceConfig;", campos: map[string]any{}}
	deviceCtor := machine.buscaMetodo(deviceConfig.clase, "<init>", "(ZZJJ)V")
	if deviceCtor == nil {
		t.Fatal("DeviceConfig perdió su constructor Parcelable del runtime Watch")
	}
	if _, err := machine.ejecutaCuerpo(deviceConfig.clase, deviceCtor,
		[]any{deviceConfig, int32(0), int32(0), int64(0), int64(0)},
		[]string{deviceConfig.clase, "Z", "Z", "J", "J"}); err != nil {
		t.Fatalf("DeviceConfig sintético del perfil falló: %v", err)
	}
	uiState := &objetoDalvik{clase: "Landroidx/wear/watchface/data/WatchUiState;", campos: map[string]any{}}
	uiCtor := machine.buscaMetodo(uiState.clase, "<init>", "(IZ)V")
	if uiCtor == nil {
		t.Fatal("WatchUiState perdió su constructor Parcelable del runtime Watch")
	}
	if _, err := machine.ejecutaCuerpo(uiState.clase, uiCtor,
		[]any{uiState, int32(0), int32(0)}, []string{uiState.clase, "I", "Z"}); err != nil {
		t.Fatalf("WatchUiState sintético del perfil falló: %v", err)
	}
	style := &objetoDalvik{clase: "Landroidx/wear/watchface/style/data/UserStyleWireFormat;", campos: map[string]any{}}
	styleCtor := machine.buscaMetodo(style.clase, "<init>", "()V")
	if styleCtor == nil {
		t.Fatal("UserStyleWireFormat perdió su constructor vacío")
	}
	if _, err := machine.ejecutaCuerpo(style.clase, styleCtor,
		[]any{style}, []string{style.clase}); err != nil {
		t.Fatalf("UserStyleWireFormat sintético del perfil falló: %v", err)
	}
	paramsClass := "Landroidx/wear/watchface/control/data/WallpaperInteractiveWatchFaceInstanceParams;"
	params := &objetoDalvik{clase: paramsClass, campos: map[string]any{}}
	paramsCtor := machine.buscaMetodo(paramsClass, "<init>", "()V")
	if paramsCtor == nil {
		t.Fatal("WallpaperInteractiveWatchFaceInstanceParams perdió su constructor vacío")
	}
	if _, err := machine.ejecutaCuerpo(paramsClass, paramsCtor,
		[]any{params}, []string{paramsClass}); err != nil {
		t.Fatalf("params sintéticos del perfil Watch fallaron: %v", err)
	}
	params.campos[paramsClass+".f"] = cadenaObjeto("preview-instance")
	params.campos[paramsClass+".g"] = deviceConfig
	params.campos[paramsClass+".h"] = uiState
	params.campos[paramsClass+".i"] = style
	createInstance := machine.buscaMetodo(engine.clase, "u", "(Landroidx/wear/watchface/control/data/WallpaperInteractiveWatchFaceInstanceParams;Ljava/lang/String;)Lk1/f0;")
	if createInstance == nil {
		t.Fatal("el Engine DEX del Watch perdió createInteractiveInstance")
	}
	if _, err := machine.ejecutaCuerpo(engine.clase, createInstance,
		[]any{engine, params, cadenaObjeto("preview")}, []string{engine.clase, paramsClass, "Ljava/lang/String;"}); err != nil {
		t.Fatalf("createInteractiveInstance DEX del Watch falló: %v", err)
	}
	requestFrame := machine.buscaMetodo(engine.clase, "e", "()V")
	if requestFrame == nil {
		t.Fatal("el Engine DEX del Watch perdió su solicitud de frame")
	}
	if _, err := machine.ejecutaCuerpo(engine.clase, requestFrame,
		[]any{engine}, []string{engine.clase}); err != nil {
		t.Fatalf("la solicitud DEX de frame del Engine Watch falló: %v", err)
	}
	frameEncolado := false
	for _, tarea := range machine.cola {
		if tarea.origen == "Choreographer.doFrame" {
			frameEncolado = true
			break
		}
	}
	if !frameEncolado {
		t.Fatal("el Engine DEX no programó su callback Choreographer.doFrame")
	}
	if err := machine.avanza(16); err != nil {
		t.Fatalf("el reloj no alcanzó el primer frame del Engine Watch: %v", err)
	}
	for machine.vence(machine.ahora()) {
	}
	if machine.tareas == 0 {
		t.Fatal("Choreographer.doFrame no ejecutó el callback DEX del Engine Watch")
	}
	if machine.intentosSAX != 1 || machine.elementosSAX != 15 || machine.callbacksSAX == 0 || machine.errorSAX != "" {
		t.Fatalf("el parser SAX no ejecutó elementos del watchface.xml del AAB: intentos=%d error=%q raw abiertos=%v tareas=%d avisos=%v",
			machine.intentosSAX, machine.errorSAX, machine.recursosRawAbiertos, machine.tareas, machine.avisos)
	}
	if len(machine.recursosRawAbiertos) == 0 || machine.recursosRawAbiertos[len(machine.recursosRawAbiertos)-1] != watchFacePath {
		t.Fatalf("el Engine no abrió el recurso raw del AAB: rutas=%v esperada=%s",
			machine.recursosRawAbiertos, watchFacePath)
	}
	t.Logf("Engine Watch: instancia=%s raw=%s elementos XML=%d callbacks DEX SAX=%d callbacks superficie=%d frames=%d intentos JNI=%+v avisos=%v",
		engine.clase, watchFacePath, machine.elementosSAX, machine.callbacksSAX, len(callbacks), machine.tareas,
		machine.intentosNativos, machine.avisos)
	if model.Ejecucion == nil || model.Ejecucion.Error != "" {
		if model.Ejecucion == nil {
			t.Fatal("el preview del AAB real no publicó la ejecución de onCreate")
		}
		t.Fatalf("el onCreate del AAB real terminó con error tras %d pasos: %s",
			model.Ejecucion.Pasos, model.Ejecucion.Error)
	}
	if len(model.Nativos) != 5 {
		t.Fatalf("el preview enumera %d bibliotecas nativas; se esperaban 5: %+v", len(model.Nativos), model.Nativos)
	}
	for _, lib := range model.Nativos {
		if lib.Inspeccion.Estado != "compatible" {
			t.Errorf("la cabecera ELF de %s no coincide con su ABI: %+v", lib.Ruta, lib.Inspeccion)
		}
	}
	const featureWearConfig = "com.samsung.android.watch.watchface.config.vi.launching"
	perfilWear, err := modeloVistaDeAPKConOpciones(apk, opcionesPreview{
		caracteristicas: []string{featureWearConfig},
	})
	if err != nil {
		t.Fatalf("el preview con la feature Wear declarada falló: %v", err)
	}
	if perfilWear.Layout != "res/layout/config_activity_main.xml" || perfilWear.Nodos != 4 {
		t.Fatalf("la feature Wear no abrió la pantalla de configuración: layout=%q nodos=%d",
			perfilWear.Layout, perfilWear.Nodos)
	}
	if perfilWear.Configuracion == nil || len(perfilWear.Configuracion.Caracteristicas) != 1 ||
		perfilWear.Configuracion.Caracteristicas[0] != featureWearConfig {
		t.Fatalf("el modelo no publicó la característica del dispositivo: %+v", perfilWear.Configuracion)
	}
	if perfilWear.Ejecucion == nil || perfilWear.Ejecucion.Error != "" {
		t.Fatalf("la ruta de configuración Wear terminó con error: %+v", perfilWear.Ejecucion)
	}
	if perfilWear.Ejecucion.Actividad != perfilWear.Actividad {
		t.Fatalf("el intérprete ejecutó %s aunque la actividad declarada es %s",
			perfilWear.Ejecucion.Actividad, perfilWear.Actividad)
	}
}

func TestAABManifiestoProtoRechazaArbolProfundo(t *testing.T) {
	var child []byte = elementoManifestTest("", "leaf", nil)
	for i := 0; i < maxProfundidadManifestAAB+2; i++ {
		child = elementoManifestTest("", "node", nil, child)
	}
	err := func() error {
		_, err := arbolManifestProtoAAB(documentoManifestTest(child))
		return err
	}()
	if err == nil || !strings.Contains(err.Error(), "supera") {
		t.Fatalf("el manifest con profundidad excesiva no se rechazó: %v", err)
	}
}

func TestAABManifiestoRechazaDeclaracionesDeEntregaDuplicadas(t *testing.T) {
	module := elementoManifestTest(namespaceDistribucionAAB, "module",
		[][]byte{aabAttrTest(namespaceDistribucionAAB, "onDemand", "true")},
		elementoManifestTest(namespaceDistribucionAAB, "delivery", nil,
			elementoManifestTest(namespaceDistribucionAAB, "on-demand", nil)))
	_, err := resumenManifiestoModuloAAB(documentoManifestTest(
		elementoManifestTest("", "manifest", nil, module)), false)
	if err == nil || !strings.Contains(err.Error(), "combina") {
		t.Fatalf("se aceptaron las sintaxis de entrega antigua y nueva juntas: %v", err)
	}
}

func TestAABPlanSeleccionaInstallTimePorSDKYOnDemandBajoPeticion(t *testing.T) {
	modules := map[string]resumenModuloAAB{
		"runtime":        {tipo: "feature", entrega: "install-time condicional", condiciones: []string{"max-sdk=32"}, fusion: "excluido"},
		"initialInstall": {tipo: "feature", entrega: "install-time", fusion: "incluido"},
		"java":           {tipo: "feature", entrega: "on-demand", dependencias: []string{"initialInstall"}},
	}

	plan, err := planificarModulosAAB(modules, 32, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Seleccionados, ",") != "base,initialInstall,runtime" {
		t.Fatalf("SDK 32 no incluyó la feature conditional esperada: %+v", plan)
	}
	if fusion := fusingModuloPlan(plan, "runtime"); fusion != "excluido" {
		t.Fatalf("el plan perdió el fusing del módulo runtime: %q", fusion)
	}
	if included, reason := includedModulePlan(plan, "java"); included || reason != "requiere selección explícita" {
		t.Fatalf("el on-demand se incluyó sin solicitud: incluido=%t motivo=%q", included, reason)
	}

	plan, err = planificarModulosAAB(modules, 33, []string{"java"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Seleccionados, ",") != "base,initialInstall,java" {
		t.Fatalf("SDK 33 no excluyó max-sdk=32 o perdió la selección/dependencia: %+v", plan)
	}
	if included, reason := includedModulePlan(plan, "runtime"); included || reason != "SDK 33 mayor que max-sdk=32" {
		t.Fatalf("el módulo max-sdk=32 no quedó fuera del perfil: incluido=%t motivo=%q", included, reason)
	}
}

func TestAABPlanEvaluaMinSDKEnSuLimite(t *testing.T) {
	modules := map[string]resumenModuloAAB{
		"modern": {tipo: "feature", entrega: "install-time condicional", condiciones: []string{"min-sdk=34"}},
	}
	plan, err := planificarModulosAAB(modules, 33, nil)
	if err != nil {
		t.Fatal(err)
	}
	if included, reason := includedModulePlan(plan, "modern"); included || reason != "SDK 33 menor que min-sdk=34" {
		t.Fatalf("min-sdk no excluyó SDK 33: incluido=%t motivo=%q", included, reason)
	}
	plan, err = planificarModulosAAB(modules, 34, nil)
	if err != nil {
		t.Fatal(err)
	}
	if included, _ := includedModulePlan(plan, "modern"); !included {
		t.Fatalf("min-sdk=34 no incluyó SDK 34: %+v", plan)
	}
}

func TestAABPlanRechazaDependenciaCondicionalIncompatible(t *testing.T) {
	modules := map[string]resumenModuloAAB{
		"runtime": {tipo: "feature", entrega: "install-time condicional", condiciones: []string{"max-sdk=32"}},
		"java":    {tipo: "feature", entrega: "on-demand", dependencias: []string{"runtime"}},
	}
	_, err := planificarModulosAAB(modules, 33, []string{"java"})
	if err == nil || !strings.Contains(err.Error(), "requiere runtime") {
		t.Fatalf("se planeó un módulo cuya dependencia no coincide con el perfil: %v", err)
	}
}

func TestAABPlanFallaAnteDependenciasAusentesOCiclicas(t *testing.T) {
	_, err := planificarModulosAAB(map[string]resumenModuloAAB{
		"java": {tipo: "feature", entrega: "on-demand", dependencias: []string{"missing"}},
	}, 35, []string{"java"})
	if err == nil || !strings.Contains(err.Error(), "inexistente missing") {
		t.Fatalf("no se detectó dependencia ausente: %v", err)
	}

	_, err = planificarModulosAAB(map[string]resumenModuloAAB{
		"one": {tipo: "feature", entrega: "on-demand", dependencias: []string{"two"}},
		"two": {tipo: "feature", entrega: "on-demand", dependencias: []string{"one"}},
	}, 35, []string{"one"})
	if err == nil || !strings.Contains(err.Error(), "ciclo") {
		t.Fatalf("no se detectó ciclo en dependencias: %v", err)
	}
}

func TestAABPlanNoSuponeCondicionesDeDispositivoQueNoEvalua(t *testing.T) {
	plan, err := planificarModulosAAB(map[string]resumenModuloAAB{
		"ar": {tipo: "feature", entrega: "install-time condicional", condiciones: []string{"device-feature=android.hardware.camera.ar"}},
	}, 35, nil)
	if err != nil {
		t.Fatal(err)
	}
	if included, reason := includedModulePlan(plan, "ar"); included || !strings.Contains(reason, "condición no evaluada") {
		t.Fatalf("se seleccionó una condición sin perfil de hardware: incluido=%t motivo=%q", included, reason)
	}
}

func TestAABPlanSoloPermiteFastFollowEnAssetPack(t *testing.T) {
	modules := map[string]resumenModuloAAB{
		"feature": {tipo: "feature", entrega: "fast-follow"},
		"assets":  {tipo: "asset pack", entrega: "fast-follow"},
	}
	plan, err := planificarModulosAAB(modules, 35, []string{"assets"})
	if err != nil {
		t.Fatal(err)
	}
	if included, _ := includedModulePlan(plan, "assets"); !included {
		t.Fatalf("asset pack fast-follow solicitado no fue seleccionado: %+v", plan)
	}
	_, err = planificarModulosAAB(modules, 35, []string{"feature"})
	if err == nil || !strings.Contains(err.Error(), "entrega sin regla") {
		t.Fatalf("fast-follow de feature no válido fue aceptado: %v", err)
	}
}

func TestAABInventarioCreaPlanDesdeZIPConModuloAssetPack(t *testing.T) {
	aab := filepath.Join(t.TempDir(), "plan.aab")
	f, err := os.Create(aab)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entries := []struct {
		name string
		data []byte
	}{
		{"BundleConfig.pb", []byte{1}},
		{"base/manifest/AndroidManifest.xml", []byte{1}},
		{"assets/manifest/AndroidManifest.xml", func() []byte {
			onDemand := elementoManifestTest(namespaceDistribucionAAB, "on-demand", nil)
			delivery := elementoManifestTest(namespaceDistribucionAAB, "delivery", nil, onDemand)
			module := elementoManifestTest(namespaceDistribucionAAB, "module", nil, delivery)
			return documentoManifestTest(elementoManifestTest("", "manifest", nil, module))
		}()},
		{"assets/assets.pb", []byte{1}},
	}
	for _, entry := range entries {
		writer, err := w.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	modules, err := inventarioModulosAAB(aab)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planificarModulosAAB(modules, 35, []string{"assets"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Seleccionados, ",") != "assets,base" {
		t.Fatalf("el inventario no alimentó el plan del asset pack: %+v", plan)
	}
}

func includedModulePlan(plan planAAB, name string) (bool, string) {
	for _, module := range plan.Modulos {
		if module.Nombre == name {
			return module.Incluido, module.Motivo
		}
	}
	return false, "módulo ausente del plan"
}

func fusingModuloPlan(plan planAAB, name string) string {
	for _, module := range plan.Modulos {
		if module.Nombre == name {
			return module.Fusing
		}
	}
	return "módulo ausente del plan"
}

func TestAABFusionaResourceTablesDeVariosModulos(t *testing.T) {
	base := recursoTableAABTest(0x7f, "com.test.app", "title", "base string")
	feature := recursoTableAABTest(0x80, "com.test.app.feature", "title", "feature string")
	assets := recursoTableAABTest(0x7e, "com.test.app.assets", "", "")
	arsc, names, fileRefs, err := fusionaRecursosModulosAAB([]recursosModuloAAB{
		{nombre: "base", datos: base},
		{nombre: "feature", datos: feature},
		{nombre: "assets", datos: assets},
	})
	if err != nil {
		t.Fatalf("no se fusionaron los recursos de tres módulos: %v", err)
	}
	tr, err := leeTabla(arsc)
	if err != nil {
		t.Fatalf("la tabla fusionada no se pudo leer: %v", err)
	}
	if len(tr.paquetes) != 3 || tr.paquetes[0].id != 0x7f || tr.paquetes[1].id != 0x80 || tr.paquetes[2].id != 0x7e {
		t.Fatalf("paquetes fusionados = %#v", tr.paquetes)
	}
	for id, want := range map[uint32]string{0x7f010000: "base string", 0x80010000: "feature string"} {
		value, ok := tr.valorDeId(id)
		if !ok || value.tipo != tipoCadena || int(value.datos) >= len(tr.global.cadenas) || tr.global.cadenas[value.datos] != want {
			t.Errorf("valor %#08x = %#v, want %q", id, value, want)
		}
	}
	if got := names[0x7f010000]; got != "base:string/title" {
		t.Errorf("nombre del recurso base = %q", got)
	}
	if got := names[0x80010000]; got != "feature:string/title" {
		t.Errorf("nombre del recurso feature = %q", got)
	}
	if len(fileRefs) != 3 || len(fileRefs[0]) != 0 || len(fileRefs[1]) != 0 || len(fileRefs[2]) != 0 {
		t.Errorf("FileReferences por módulo = %#v", fileRefs)
	}
}

func TestAABFusionDeRecursosRechazaPackageIDDuplicado(t *testing.T) {
	_, _, _, err := fusionaRecursosModulosAAB([]recursosModuloAAB{
		{nombre: "base", datos: recursoTableAABTest(0x7f, "com.test.app", "title", "base")},
		{nombre: "feature", datos: recursoTableAABTest(0x7f, "com.test.app.feature", "title", "feature")},
	})
	if err == nil || !strings.Contains(err.Error(), "mismo package_id") {
		t.Fatalf("no se rechazó el package_id duplicado: %v", err)
	}
}

func TestAABCompoundValuesPreservanMapasDeAttrStyleArrayYPlural(t *testing.T) {
	stringItem := func(value string) []byte {
		stringValue := aabBytesFieldTest(1, []byte(value))
		return aabBytesFieldTest(2, stringValue)
	}
	reference := func(id uint32) []byte {
		var out []byte
		out = append(out, aabVarintFieldResourceTest(1, 1)...)
		out = append(out, aabVarintFieldResourceTest(2, uint64(id))...)
		return out
	}
	cases := []struct {
		name       string
		kind       int
		value      []byte
		wantParent uint32
		wantName   uint32
		wantType   byte
		wantData   uint32
	}{
		{
			name: "attr",
			kind: 1,
			value: func() []byte {
				var attr []byte
				attr = append(attr, aabVarintFieldResourceTest(1, 0x00010000)...)
				symbol := aabBytesFieldTest(3, reference(0x7f080001))
				symbol = append(symbol, aabVarintFieldResourceTest(4, 2)...)
				symbol = append(symbol, aabVarintFieldResourceTest(5, 0x10)...)
				attr = append(attr, aabBytesFieldTest(4, symbol)...)
				return attr
			}(),
			wantName: 0x7f080001, wantType: tipoEnteroDec, wantData: 2,
		},
		{
			name: "style",
			kind: 2,
			value: func() []byte {
				var style []byte
				style = append(style, aabBytesFieldTest(1, reference(0x01030012))...)
				entry := aabBytesFieldTest(3, reference(0x01010000))
				entry = append(entry, aabBytesFieldTest(4, stringItem("style value"))...)
				style = append(style, aabBytesFieldTest(3, entry)...)
				return style
			}(),
			wantParent: 0x01030012, wantName: 0x01010000, wantType: tipoCadena,
		},
		{
			name: "array",
			kind: 4,
			value: func() []byte {
				element := aabBytesFieldTest(3, stringItem("array value"))
				return aabBytesFieldTest(1, element)
			}(),
			wantName: 0x01000001, wantType: tipoCadena,
		},
		{
			name: "plural",
			kind: 5,
			value: func() []byte {
				entry := aabVarintFieldResourceTest(3, 1) // Arity.ONE
				entry = append(entry, aabBytesFieldTest(4, stringItem("one item"))...)
				return aabBytesFieldTest(1, entry)
			}(),
			wantName: 0x01000006, wantType: tipoCadena,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := nuevoPoolGlobalAAB()
			files := map[string]uint32{}
			compound, err := compoundARSCDesdeProto(aabBytesFieldTest(tc.kind, tc.value), pool.agrega, files)
			if err != nil {
				t.Fatal(err)
			}
			wantRecords := 1
			if tc.name == "attr" {
				wantRecords = 2 // ATTR_TYPE plus the enum symbol.
			}
			if !compound.compleja || compound.padre != tc.wantParent || len(compound.registros) != wantRecords {
				t.Fatalf("compound = %#v", compound)
			}
			var got registroEscribir
			found := false
			for _, record := range compound.registros {
				if record.nombre == tc.wantName {
					got, found = record, true
					break
				}
			}
			if !found {
				t.Fatalf("compound has no record %#08x: %#v", tc.wantName, compound.registros)
			}
			if got.nombre != tc.wantName || got.valor.tipo != tc.wantType || tc.wantType == tipoEnteroDec && got.valor.datos != tc.wantData {
				t.Fatalf("map record = %#v; want key %#08x, type %#02x, data %#08x", got, tc.wantName, tc.wantType, tc.wantData)
			}
		})
	}
}

func TestAABFusionaResourceTablesDeBundleReal(t *testing.T) {
	aab := os.Getenv("APKC_AAB_MULTI_MODULE")
	if aab == "" {
		t.Skip("set APKC_AAB_MULTI_MODULE to a real multi-module Android App Bundle")
	}
	z, err := zip.OpenReader(aab)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var modulos []recursosModuloAAB
	for _, f := range z.File {
		module, rel, ok := strings.Cut(f.Name, "/")
		if !ok || rel != "resources.pb" {
			continue
		}
		if f.UncompressedSize64 > maxEntradaAAB {
			t.Fatalf("%s/resources.pb excede el límite de fixture", module)
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(io.LimitReader(r, maxEntradaAAB+1))
		closeErr := r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
		if uint64(len(data)) != f.UncompressedSize64 {
			t.Fatalf("%s/resources.pb no coincide con el tamaño del ZIP", module)
		}
		modulos = append(modulos, recursosModuloAAB{nombre: module, datos: data})
	}
	if len(modulos) < 2 {
		t.Fatalf("el fixture solo contiene %d tabla(s) resources.pb", len(modulos))
	}
	sort.Slice(modulos, func(i, j int) bool {
		if modulos[i].nombre == "base" {
			return true
		}
		if modulos[j].nombre == "base" {
			return false
		}
		return modulos[i].nombre < modulos[j].nombre
	})
	arsc, _, _, err := fusionaRecursosModulosAAB(modulos)
	if err != nil {
		t.Fatalf("no se fusionaron las tablas reales: %v", err)
	}
	tr, err := leeTabla(arsc)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.paquetes) != len(modulos) {
		t.Fatalf("la tabla tiene %d paquetes; el bundle tiene %d módulos con recursos", len(tr.paquetes), len(modulos))
	}
	if output := os.Getenv("APKC_AAB_MULTI_MODULE_OUTPUT"); output != "" {
		if err := os.WriteFile(output, arsc, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func recursoTableAABTest(packageID uint32, packageName, entryName, value string) []byte {
	packageIDMessage := aabVarintFieldResourceTest(1, uint64(packageID))
	var packageMessage []byte
	packageMessage = append(packageMessage, aabBytesFieldTest(1, packageIDMessage)...)
	packageMessage = append(packageMessage, aabBytesFieldTest(2, []byte(packageName))...)
	if entryName != "" {
		resourceString := aabBytesFieldTest(1, []byte(value))
		item := aabBytesFieldTest(2, resourceString)
		resourceValue := aabBytesFieldTest(4, item)
		configValue := aabBytesFieldTest(2, resourceValue)
		entryID := aabVarintFieldResourceTest(1, 0)
		var entry []byte
		entry = append(entry, aabBytesFieldTest(1, entryID)...)
		entry = append(entry, aabBytesFieldTest(2, []byte(entryName))...)
		entry = append(entry, aabBytesFieldTest(6, configValue)...)
		typeID := aabVarintFieldResourceTest(1, 1)
		var resourceType []byte
		resourceType = append(resourceType, aabBytesFieldTest(1, typeID)...)
		resourceType = append(resourceType, aabBytesFieldTest(2, []byte("string"))...)
		resourceType = append(resourceType, aabBytesFieldTest(3, entry)...)
		packageMessage = append(packageMessage, aabBytesFieldTest(3, resourceType)...)
	}
	return aabBytesFieldTest(2, packageMessage)
}

func aabVarintFieldResourceTest(number int, value uint64) []byte {
	return append(aabVarintTest(uint64(number<<3)), aabVarintTest(value)...)
}

func aabVarintTest(v uint64) []byte {
	var b []byte
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func aabBytesFieldTest(number int, value []byte) []byte {
	b := aabVarintTest(uint64(number<<3 | 2))
	b = append(b, aabVarintTest(uint64(len(value)))...)
	return append(b, value...)
}

func aabAttrTest(namespace, name, value string) []byte {
	var out []byte
	if namespace != "" {
		out = append(out, aabBytesFieldTest(1, []byte(namespace))...)
	}
	out = append(out, aabBytesFieldTest(2, []byte(name))...)
	return append(out, aabBytesFieldTest(3, []byte(value))...)
}

func aabAttrIDTest(namespace, name, value string, id uint32) []byte {
	attr := aabAttrTest(namespace, name, value)
	return append(attr, aabU32FieldTest(5, id)...)
}

func aabU32FieldTest(number int, value uint32) []byte {
	return append(aabVarintTest(uint64(number<<3)), aabVarintTest(uint64(value))...)
}

func elementoManifestTest(namespace, name string, attrs [][]byte, children ...[]byte) []byte {
	var element []byte
	if namespace != "" {
		element = append(element, aabBytesFieldTest(2, []byte(namespace))...)
	}
	element = append(element, aabBytesFieldTest(3, []byte(name))...)
	for _, attr := range attrs {
		element = append(element, aabBytesFieldTest(4, attr)...)
	}
	for _, child := range children {
		element = append(element, aabBytesFieldTest(5, aabBytesFieldTest(1, child))...)
	}
	return element
}

func documentoManifestTest(element []byte) []byte {
	return aabBytesFieldTest(1, element)
}

func TestAABImportadorRechazaRutaZipHostil(t *testing.T) {
	aab := filepath.Join(t.TempDir(), "hostil.aab")
	f, err := os.Create(aab)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("base/../fuera")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("x"))
	_ = z.Close()
	_ = f.Close()
	err = convertirAAB(aab, filepath.Join(t.TempDir(), "salida.apk"))
	if err == nil || !strings.Contains(err.Error(), "ruta insegura") {
		t.Fatalf("la ruta ZIP hostil no se rechazó: %v", err)
	}
}

func TestLectorProtobufRechazaVarintsYLongitudesTruncados(t *testing.T) {
	for _, raw := range [][]byte{{0x08, 0x80}, {0x0a, 0x02, 0x01}, {0x0d, 0x01}} {
		if _, err := camposProto(raw); err == nil {
			t.Errorf("se aceptó protobuf truncado %x", raw)
		}
	}
}
