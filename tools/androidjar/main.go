package main

// Genera un android-stub.jar desde las definiciones publicas de AOSP. No abre
// el android.jar de la SDK: las clases se escriben desde current.txt y la tabla
// de recursos desde public-final.xml y attrs.xml.

import (
	"archive/zip"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	var (
		auditAPI      = flag.String("audit-api", "", "inventario Metalava público solo para auditar el JAR")
		auditJSON     = flag.Bool("audit-json", false, "devuelve el inventario de firmas como JSON")
		auditDetalle  = flag.Bool("audit-detalle", false, "incluye clases y descriptores faltantes en -audit-json")
		auditExigir   = flag.Bool("audit-exigir", false, "termina con error si falta una clase o un descriptor del oráculo")
		auditBaseline = flag.String("audit-jar-base", "", "compara dos JAR con el mismo oráculo y falla si hay regresiones (requiere -audit-json)")
		auditJar      = flag.String("audit-jar", "", "JAR a auditar (solo lectura)")
		temasXML      = flag.String("estilos-aosp", "", "proyección opcional de styles.xml público fijado (API 29)")
		material      = flag.String("temas-material-aosp", "", "proyección opcional de themes_material.xml fijado (API 29)")
		legacy27Dir   = flag.String("nfc-text-aosp27", "", "firmas públicas heredadas de NFC y texto (API 27)")
		conn34Dir     = flag.String("connectivity34-aosp", "", "firmas públicas y licencias fijadas de Connectivity para Android 14 (API 34)")
		wifi35Dir     = flag.String("wifi35-aosp", "", "firmas públicas y licencias fijadas de Wi-Fi para Android 15 (API 35)")
		healthDir     = flag.String("health-aosp", "", "firmas públicas y licencias fijadas de HealthFitness (API 34 y 35)")
		icuDir        = flag.String("icu-aosp", "", "directorio opcional con las firmas y avisos públicos fijados de ICU (API 31 a 35)")
		mediaDir      = flag.String("media-aosp", "", "firmas públicas y licencia fijadas de framework-media (API 31 a 33)")
		providerDir   = flag.String("mediaprovider-aosp", "", "firmas públicas y licencia fijadas de framework-mediaprovider (API 31 a 33)")
		appSearchDir  = flag.String("appsearch-aosp12", "", "firmas públicas y avisos fijados de AppSearch (API 31 y 32)")
		ikeDir        = flag.String("ike-aosp", "", "firmas públicas y licencia fijadas de IKE/EAP (API 31 a 33)")
		conscryptDir  = flag.String("conscrypt-aosp", "", "firmas públicas y avisos fijados de android.net.ssl (API 31 a 33)")
		textInherited = flag.String("text-inherited-aosp", "", "proyección opcional de firmas de texto (API 28)")
		nfcInherited  = flag.String("nfc-inherited-aosp", "", "proyección opcional de firmas NFC públicas (API 28)")
		platformDir   = flag.String("platform-modules-aosp", "", "firmas públicas de módulos de plataforma fijadas (API 31 a 33)")
		connDir       = flag.String("connectivity-aosp", "", "firmas públicas y licencias fijadas de Connectivity (API 31 a 33; Connectivity-T solo en 33)")
		wifiDir       = flag.String("wifi-aosp", "", "directorio opcional con firmas públicas y licencia fijadas de Wi-Fi (API 31, 32 y 33)")
		entrada       = flag.String("in", "", "directorio con current.txt, public-final.xml, attrs.xml y attrs_manifest.xml")
		salida        = flag.String("out", "dist", "directorio de salida")
		apiNum        = flag.Int("api", 34, "nivel de API que se declara en PROCEDENCIA.md")
		tag           = flag.String("tag", "android-14.0.0_r75", "etiqueta de AOSP")
		only          = flag.String("only", "", "lista de clases separadas por comas; vacio = toda la API publica")
		notice        = flag.String("notice", "", "fichero NOTICE de AOSP que se copia al jar")
		license       = flag.String("license", "", "texto de la licencia Apache-2.0 que se copia al jar")
	)
	conn35Dir := flag.String("connectivity35-aosp", "", "firmas públicas y licencias fijadas de Connectivity para Android 15 (API 35)")
	enumShapeExtra := flag.String("enum-shape-extra-aosp", "", "enum top-level seleccionados automáticamente por prueba fuente API34/35")
	enumShapePilot := flag.String("enum-shape-aosp", "", "piloto de forma enum con prueba fuente API34/35")
	flaky27 := flag.String("flaky27-aosp", "", "declaración pública FlakyTest API27")
	legacyWebSync := flag.String("legacy-websync-aosp", "", "proyección de firma pública heredada de WebSyncManager (API 27/28)")
	legacyBackup := flag.String("legacy-backup-aosp", "", "proyección de firmas públicas heredadas de helpers históricos (API 27/28)")
	legacyKeySet := flag.String("legacy-keyset-aosp", "", "proyección de firma pública heredada de KeySetView (API 27/28)")
	classSignature27 := flag.Bool("restore-class-typevar27", false, "restaurar parámetro de tipo auténtico de Java Class<T> API27/28")
	jdkAnnotations27 := flag.String("jdk-annotations27-aosp", "", "declaraciones y metadatos de anotaciones estándar Java API27/28 fijadas")
	sourceThrows := flag.Bool("source-throws", false, "proyección experimental de Exceptions desde current.txt histórico 27–30")
	interfaceCode := flag.Bool("preserve-interface-code", false, "preservar firmas default/static de interfaces con cuerpo de stub no ejecutable funcionalmente")
	repairWifi34 := flag.Bool("repair-wifi34-nested", false, "corregir el descriptor anidado de Wi-Fi API34 comprobado contra fuente pública")
	completeConnectivity := flag.Bool("complete-connectivity-wifi", false, "completar miembros declarativos de Connectivity y Wi-Fi fijados sin reemplazarlos (API 34/35)")
	extraAPITypesDir := flag.String("extra-api-types-aosp", "", "tipos declarativos de módulos públicos de red (API 34/35)")
	remainingTypesDir := flag.String("platform-types-aosp", "", "tipos públicos de DeviceLock y Profiling fijados (API 34/35)")
	completeMediaProvider := flag.Bool("complete-mediaprovider", false, "completar miembros declarativos públicos de MediaProvider sin reemplazarlos (API 34/35)")
	completeHealthLocation := flag.Bool("complete-health-location", false, "completar miembros declarativos públicos de Health y Location sin reemplazarlos (API 34/35)")
	platformActualDir := flag.String("platform-actual-aosp", "", "firmas públicas y licencias de ColorMatrix, SdkExtensions y StatsLog (API 34/35)")
	pdfDir := flag.String("pdf35-aosp", "", "firmas públicas y licencias de PDF (API 35)")
	mediaActualDir := flag.String("media-actual-aosp", "", "firmas públicas y licencias de Media (API 34 y 35)")
	nfcActualDir := flag.String("nfc-actual-aosp", "", "firmas públicas y licencia de NFC (API 34 y 35)")
	odpDir := flag.String("odp-aosp", "", "firmas públicas y licencias fijadas de OnDevicePersonalization (API 35)")
	adservicesDir := flag.String("adservices-aosp", "", "firmas públicas y licencias AOSP de AdServices (API 34 y 35)")
	appDir := flag.String("app-aosp", "", "firmas públicas y licencias fijadas de RoleManager y SDK Runtime (API 34 y 35)")
	locationDir := flag.String("location-aosp", "", "firmas públicas y licencia fijadas de framework-location (API 34 y 35)")
	providerActualDir := flag.String("mediaprovider-actual-aosp", "", "firmas públicas y licencias fijadas de MediaProvider (API 34 y 35)")
	annotationsDir := flag.String("annotations-aosp", "", "anotaciones públicas verificadas de Android 8.1 y 9 (API 27 y 28)")
	viewdebugDir := flag.String("viewdebug-aosp", "", "anotaciones públicas ViewDebug verificadas (API 27 y 28)")
	dalvikAnnotationsDir := flag.String("dalvik-annotations-aosp", "", "anotaciones de pruebas Dalvik verificadas (API 27 y 28)")
	stringsDir := flag.String("strings-aosp", "", "firmas públicas verificadas de StringBuilder y StringBuffer (API 27 y 28)")
	flag.Parse()
	if *auditAPI != "" || *auditJar != "" || *auditJSON || *auditDetalle || *auditExigir || *auditBaseline != "" {
		if *auditAPI == "" || *auditJar == "" {
			fatal("la auditoría requiere -audit-api y -audit-jar")
		}
		if *auditDetalle && !*auditJSON {
			fatal("-audit-detalle requiere -audit-json")
		}
		if *auditBaseline != "" && !*auditJSON {
			fatal("-audit-jar-base requiere -audit-json")
		}
		if err := auditaMiembros(*auditAPI, *auditJar, *auditBaseline, *auditJSON, *auditDetalle, *auditExigir); err != nil {
			fatal(err.Error())
		}
		return
	}
	if *entrada == "" {
		fatal("-in es obligatorio")
	}
	if err := verificaAOSP(*entrada, *apiNum, *tag); err != nil {
		fatal(err.Error())
	}
	if *icuDir != "" {
		if err := verificaICUAOSP(*icuDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *mediaDir != "" {
		if err := verificaMediaAOSP(*mediaDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *providerDir != "" {
		if err := verificaMediaProviderAOSP(*providerDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *connDir != "" {
		if err := verificaConnectivityAOSP(*connDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *appSearchDir != "" {
		if err := verificaAppSearchAOSP12(*appSearchDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *ikeDir != "" {
		if err := verificaIKEAOSP(*ikeDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *conscryptDir != "" {
		if err := verificaConscryptAOSP(*conscryptDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *wifiDir != "" {
		if err := verificaWiFiAOSP(*wifiDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *healthDir == "" && *wifi35Dir == "" && *conn34Dir == "" && *conn35Dir == "" && *providerActualDir == "" && *locationDir == "" && *appDir == "" && *adservicesDir == "" && *odpDir == "" && *nfcActualDir == "" && *mediaActualDir == "" && *pdfDir == "" && *platformActualDir == "" && *remainingTypesDir == "" && *extraAPITypesDir == "" && *jdkAnnotations27 == "" && *legacyKeySet == "" && *legacyBackup == "" && *enumShapeExtra == "" && *enumShapePilot == "" && *flaky27 == "" && *legacyWebSync == "" && *legacy27Dir == "" && *annotationsDir == "" && *viewdebugDir == "" && *dalvikAnnotationsDir == "" && *stringsDir == "" {
		if err := os.MkdirAll(*salida, 0o755); err != nil {
			fatal(err.Error())
		}
	}

	recursos, err := leePublic(filepath.Join(*entrada, "public-final.xml"))
	if err != nil {
		fatal("public-final.xml: " + err.Error())
	}
	attrs := map[string]*defAtributo{}
	for _, n := range []string{"attrs.xml", "attrs_manifest.xml"} {
		if err := leeAttrs(filepath.Join(*entrada, n), attrs); err != nil {
			fatal(n + ": " + err.Error())
		}
	}
	publicos := recursos
	recursos = anadeIdsDeItems(recursos, attrs)

	temas := map[uint32]temaARSC{}
	var fuentesEstilo []fuenteEstilo
	for i, ruta := range []string{*temasXML, *material} {
		if ruta == "" {
			continue
		}
		grupo, err := estilosAOSP29(ruta, *apiNum, publicos, attrs, i == 1)
		if err != nil {
			fatal(err.Error())
		}
		if len(grupo) == 0 {
			fatal("la proyección AOSP no produjo estilos")
		}
		for id, tema := range grupo {
			if _, duplicado := temas[id]; duplicado {
				fatal("un estilo está proyectado en dos fuentes")
			}
			temas[id] = tema
		}
		fuente := fuenteEstilo{"styles.xml", hashTemas29, len(grupo)}
		if i == 1 {
			fuente = fuenteEstilo{"themes_material.xml", hashMaterial29, len(grupo)}
		}
		fuentesEstilo = append(fuentesEstilo, fuente)
	}
	arsc, err := escribeARSCConTemas(recursos, attrs, temas)
	if err != nil {
		fatal("resources.arsc: " + err.Error())
	}

	// libcore/api/current.txt va primero: java.*, javax.* y los paquetes de
	// org.* que el framework no declara. Asi, cuando se lee
	// android.widget.TextView, `CharSequence` ya se puede convertir a
	// `java/lang/CharSequence`. Los dos ficheros son Apache-2.0.
	apiCompleta := &api{clases: map[string]*apiClase{}}
	firmas := []string{"current.txt"}
	atribucion := []string{"NOTICE-libcore", "NOTICE-core-res"}
	if *apiNum >= 31 {
		firmas = []string{"libcore-current.txt", "current.txt"}
	}
	if *apiNum >= 33 {
		firmas = append(firmas, "bluetooth-current.txt")
		atribucion = append(atribucion, "NOTICE-bluetooth")
	}
	if *apiNum == 33 {
		firmas = append(firmas, "appsearch-current.txt")
		atribucion = append(atribucion, "NOTICE-appsearch")
	}
	if *apiNum >= 34 {
		firmas = append(firmas, "appsearch-current.txt")
		atribucion = []string{"NOTICE-bluetooth", "NOTICE-libcore", "NOTICE-core-res", "NOTICE-appsearch"}
	}
	if *apiNum == 34 {
		firmas = append(firmas, "wifi-current.txt")
		atribucion = append(atribucion, "wifi-framework-license.bp", "wifi-soong-license.bp", "wifi-license.txt")
	}
	for _, n := range firmas {
		f, err := os.Open(filepath.Join(*entrada, n))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal(n + ": " + err.Error())
		}
	}
	if *apiNum == 34 {
		libcore, err := os.ReadFile(filepath.Join(*entrada, "libcore-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		if err := applyAPI34CoreAnnotationMetadata(apiCompleta, string(libcore)); err != nil {
			fatal(err.Error())
		}
		if err := loadDeprecatedAPI34Metadata(apiCompleta, *entrada, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *icuDir != "" {
		f, err := os.Open(filepath.Join(*icuDir, "icu-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("icu-current.txt: " + err.Error())
		}
	}
	var omitidosConn []string
	if *connDir != "" {
		antes := clasesExistentes(apiCompleta)
		nombres := []string{"connectivity-current.txt"}
		if *apiNum == 33 {
			nombres = append(nombres, "connectivity-t-current.txt")
		}
		for _, nombre := range nombres {
			f, err := os.Open(filepath.Join(*connDir, nombre))
			if err != nil {
				fatal(err.Error())
			}
			err = leeAPIEn(f, apiCompleta)
			_ = f.Close()
			if err != nil {
				fatal(nombre + ": " + err.Error())
			}
		}
		omitidosConn = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		if *apiNum < 33 {
			for nombre, c := range apiCompleta.clases {
				if !antes[nombre] {
					c.soloConstructoresDeclarados = true
				}
			}
		}
	}
	var omitidosWiFi []string
	if *wifiDir != "" {
		f, err := os.Open(filepath.Join(*wifiDir, "wifi-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		antes := clasesExistentes(apiCompleta)
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("wifi-current.txt: " + err.Error())
		}
		omitidosWiFi = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
	}
	var omitidosMedia []string
	if *mediaDir != "" {
		antes := clasesExistentes(apiCompleta)
		f, err := os.Open(filepath.Join(*mediaDir, "media-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("media-current.txt: " + err.Error())
		}
		omitidosMedia = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		if *apiNum < 33 {
			for nombre, c := range apiCompleta.clases {
				if !antes[nombre] {
					c.soloConstructoresDeclarados = true
				}
			}
		}
	}
	var omitidosProvider []string
	if *providerDir != "" {
		antes := clasesExistentes(apiCompleta)
		f, err := os.Open(filepath.Join(*providerDir, "mediaprovider-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("mediaprovider-current.txt: " + err.Error())
		}
		omitidosProvider = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		if *apiNum < 33 {
			for nombre, c := range apiCompleta.clases {
				if !antes[nombre] {
					c.soloConstructoresDeclarados = true
				}
			}
		}
	}
	var omitidosAppSearch []string
	if *appSearchDir != "" {
		antes := clasesExistentes(apiCompleta)
		f, err := os.Open(filepath.Join(*appSearchDir, "appsearch-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("appsearch-current.txt: " + err.Error())
		}
		omitidosAppSearch = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		for nombre, c := range apiCompleta.clases {
			if !antes[nombre] {
				c.soloConstructoresDeclarados = true
			}
		}
	}
	var omitidosIKE []string
	if *ikeDir != "" {
		antes := clasesExistentes(apiCompleta)
		f, err := os.Open(filepath.Join(*ikeDir, "ike-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("ike-current.txt: " + err.Error())
		}
		omitidosIKE = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		// Android 12/12L has an exact IKE/EAP signature inventory. Keep
		// inaccessible constructors inaccessible, without changing other profiles.
		if *apiNum < 33 {
			for nombre, c := range apiCompleta.clases {
				if !antes[nombre] {
					c.soloConstructoresDeclarados = true
				}
			}
		}
	}
	var omitidosConscrypt []string
	if *conscryptDir != "" {
		antes := clasesExistentes(apiCompleta)
		f, err := os.Open(filepath.Join(*conscryptDir, "conscrypt-current.txt"))
		if err != nil {
			fatal(err.Error())
		}
		err = leeAPIEn(f, apiCompleta)
		_ = f.Close()
		if err != nil {
			fatal("conscrypt-current.txt: " + err.Error())
		}
		omitidosConscrypt = omiteMiembrosConTipoAnidadoIncierto(apiCompleta, antes)
		if *apiNum < 33 {
			for nombre, c := range apiCompleta.clases {
				if !antes[nombre] {
					c.soloConstructoresDeclarados = true
				}
			}
		}
	}
	if *completeHealthLocation && (*healthDir == "" || *locationDir == "" || (*apiNum != 34 && *apiNum != 35)) {
		fatal("complete-health-location requiere Health y Location fijados para API 34/35")
	}
	var healthNotices []string
	if *healthDir != "" {
		healthNotices, err = loadHealthPublic(apiCompleta, *healthDir, *apiNum, *completeHealthLocation)
		if err != nil {
			fatal(err.Error())
		}
	}
	if *completeConnectivity && ((*apiNum == 34 && *conn34Dir == "") || (*apiNum == 35 && (*conn35Dir == "" || *wifi35Dir == "")) || (*apiNum != 34 && *apiNum != 35)) {
		fatal("complete-connectivity-wifi requiere los perfiles fijados correspondientes a API 34/35")
	}
	var wifi35Notices []string
	if *wifi35Dir != "" {
		wifi35Notices, err = loadWifi35Public(apiCompleta, *wifi35Dir, *apiNum, *completeConnectivity)
		if err != nil {
			fatal(err.Error())
		}
	}
	if *completeMediaProvider && (*providerActualDir == "" || (*apiNum != 34 && *apiNum != 35)) {
		fatal("complete-mediaprovider requiere MediaProvider fijado para API 34/35")
	}
	var providerActualNotices []string
	if *providerActualDir != "" {
		providerActualNotices, err = loadMediaProviderActual(apiCompleta, *providerActualDir, *apiNum, *completeMediaProvider)
		if err != nil {
			fatal(err.Error())
		}
	}
	var locationNotices []string
	if *locationDir != "" {
		locationNotices, err = loadLocationPublic(apiCompleta, *locationDir, *apiNum, *completeHealthLocation)
		if err != nil {
			fatal(err.Error())
		}
	}
	var appNotices []string
	if *appDir != "" {
		appNotices, err = loadAppPublic(apiCompleta, *appDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var adservicesNotices []string
	if *adservicesDir != "" {
		adservicesNotices, err = loadAdServicesPublic(apiCompleta, *adservicesDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var odpNotices []string
	if *odpDir != "" {
		odpNotices, err = loadODPPublic(apiCompleta, *odpDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var extraAPITypesNotices []string
	if *extraAPITypesDir != "" {
		extraAPITypesNotices, err = loadExtraAPITypesPublic(apiCompleta, *extraAPITypesDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var remainingTypesNotices []string
	if *remainingTypesDir != "" {
		remainingTypesNotices, err = loadRemainingTypesPublic(apiCompleta, *remainingTypesDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var platformActualNotices []string
	if *platformActualDir != "" {
		platformActualNotices, err = loadPlatformActualPublic(apiCompleta, *platformActualDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var pdfNotices []string
	if *pdfDir != "" {
		pdfNotices, err = loadPDFPublic(apiCompleta, *pdfDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var mediaActualNotices []string
	if *mediaActualDir != "" {
		mediaActualNotices, err = loadMediaActualPublic(apiCompleta, *mediaActualDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var nfcActualNotices []string
	if *nfcActualDir != "" {
		nfcActualNotices, err = loadNFCActualPublic(apiCompleta, *nfcActualDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	var conn35Notices []string
	if *conn35Dir != "" {
		conn35Notices, err = loadConnectivity35Public(apiCompleta, *conn35Dir, *apiNum, *completeConnectivity)
		if err != nil {
			fatal(err.Error())
		}
	}
	var conn34Notices []string
	if *conn34Dir != "" {
		conn34Notices, err = loadConnectivity34Public(apiCompleta, *conn34Dir, *apiNum, *completeConnectivity)
		if err != nil {
			fatal(err.Error())
		}
	}
	if *repairWifi34 {
		if *apiNum != 34 || !*completeConnectivity {
			fatal("repair-wifi34-nested requiere complete-connectivity-wifi y API34")
		}
		if err := corrigeWifi34(apiCompleta, *entrada, *conn34Dir); err != nil {
			fatal(err.Error())
		}
	}
	if *completeConnectivity && *apiNum == 35 {
		if err := completaWifi35DespuesDeConnectivity(apiCompleta, *wifi35Dir); err != nil {
			fatal(err.Error())
		}
	}
	if *flaky27 != "" {
		if err := proyectaFlaky27(apiCompleta, *flaky27, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *legacyWebSync != "" {
		if err := proyectaWebSyncPublico(apiCompleta, *legacyWebSync, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *legacyBackup != "" {
		if err := proyectaBackupPublico(apiCompleta, *legacyBackup, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *legacyKeySet != "" {
		if err := proyectaKeySetPublico(apiCompleta, *legacyKeySet, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *classSignature27 {
		if (*apiNum != 27 && *apiNum != 28) || *jdkAnnotations27 == "" {
			fatal("restore-class-typevar27 requiere API27/28 y jdk-annotations27-aosp")
		}
		if err := restauraClassGenerica27(apiCompleta, *entrada, *jdkAnnotations27, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *jdkAnnotations27 != "" {
		if err := loadJDKAnnotations27(apiCompleta, *jdkAnnotations27, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *legacy27Dir != "" {
		if err := loadLegacy27Public(apiCompleta, *legacy27Dir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *annotationsDir != "" {
		if err := loadPublicAnnotations(apiCompleta, *annotationsDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *dalvikAnnotationsDir != "" {
		if err := loadDalvikPublicAnnotations(apiCompleta, *dalvikAnnotationsDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}

	if *stringsDir != "" {
		if err := proyectaStringsPublicos(apiCompleta, *stringsDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}

	if *viewdebugDir != "" {
		if err := loadViewDebugPublic(apiCompleta, *viewdebugDir, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	var platformNotices []string
	if *platformDir != "" {
		var err error
		platformNotices, err = loadPlatformModules(apiCompleta, *platformDir, *apiNum)
		if err != nil {
			fatal(err.Error())
		}
	}
	if *nfcInherited != "" {
		if err := loadNFCInherited28(apiCompleta, *nfcInherited, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *textInherited != "" {
		if err := loadTextInherited28(apiCompleta, *textInherited, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *enumShapePilot != "" {
		if err := loadEnumShapePilot(apiCompleta, *entrada, *enumShapePilot, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	if *enumShapeExtra != "" {
		if *enumShapePilot == "" {
			fatal("enum-shape-extra-aosp requiere enum-shape-aosp")
		}
		if err := loadEnumShapeExtra(apiCompleta, *entrada, *enumShapeExtra, *apiNum); err != nil {
			fatal(err.Error())
		}
	}
	seleccion := map[string]bool{}
	if *only != "" {
		for _, n := range strings.Split(*only, ",") {
			n = strings.TrimSpace(n)
			if n != "" {
				seleccion[n] = true
			}
		}
	}
	clases, err := cierreClasesD19(apiCompleta, seleccion)
	if err != nil {
		fatal(err.Error())
	}
	if len(clases) == 0 {
		fatal("no hay clases que generar")
	}
	sort.Slice(clases, func(i, j int) bool { return clases[i].interno < clases[j].interno })

	jar := filepath.Join(*salida, fmt.Sprintf("android-stub-%d.jar", *apiNum))
	if *notice == "" {
		*notice = filepath.Join(*entrada, "NOTICE-frameworks-base")
	}
	for i, n := range atribucion {
		atribucion[i] = filepath.Join(*entrada, n)
	}
	if *connDir != "" {
		nombres := []string{"connectivity-framework-license.bp"}
		if *apiNum == 33 {
			nombres = append(nombres, "connectivity-framework-t-license.bp")
		}
		nombres = append(nombres, "connectivity-soong-license.bp", "connectivity-license.txt")
		for _, nombre := range nombres {
			atribucion = append(atribucion, filepath.Join(*connDir, nombre))
		}
	}
	if *icuDir != "" {
		atribucion = append(atribucion, filepath.Join(*icuDir, avisoICU(*apiNum)))
	}
	if *wifiDir != "" {
		for _, nombre := range []string{"wifi-framework-license.bp", "wifi-soong-license.bp", "wifi-license.txt"} {
			atribucion = append(atribucion, filepath.Join(*wifiDir, nombre))
		}
	}
	if *mediaDir != "" {
		nombres := []string{"media-framework-license.bp"}
		if *apiNum == 33 {
			nombres = append(nombres, "media-soong-license.bp", "media-license.txt")
		} else {
			nombres = append(nombres, "media-apex-license.bp", "media-base-license.bp", "NOTICE-media12")
		}
		for _, nombre := range nombres {
			atribucion = append(atribucion, filepath.Join(*mediaDir, nombre))
		}
	}
	if *providerDir != "" {
		nombres := []string{"mediaprovider-framework-license.bp"}
		if *apiNum == 33 {
			nombres = append(nombres, "mediaprovider-soong-license.bp", "mediaprovider-license.txt")
		} else {
			nombres = append(nombres, "mediaprovider-root-Android.bp", "NOTICE-mediaprovider12")
		}
		for _, nombre := range nombres {
			atribucion = append(atribucion, filepath.Join(*providerDir, nombre))
		}
	}
	if *appSearchDir != "" {
		for _, nombre := range []string{"appsearch-framework-license.bp", "appsearch-apex-license.bp", "appsearch-base-license.bp", "NOTICE-appsearch12"} {
			atribucion = append(atribucion, filepath.Join(*appSearchDir, nombre))
		}
	}
	if *ikeDir != "" {
		for _, nombre := range []string{"ike-framework-license.bp", "ike-soong-license.bp", "ike-license.txt"} {
			atribucion = append(atribucion, filepath.Join(*ikeDir, nombre))
		}
	}
	if *conscryptDir != "" {
		for _, nombre := range []string{"conscrypt-Android.bp", "conscrypt-LICENSE.txt", "conscrypt-NOTICE.txt", "conscrypt-LICENSE.harmony.txt", "conscrypt-LICENSE.netty.txt"} {
			atribucion = append(atribucion, filepath.Join(*conscryptDir, nombre))
		}
	}
	atribucion = append(atribucion, platformNotices...)
	atribucion = append(atribucion, healthNotices...)
	atribucion = append(atribucion, wifi35Notices...)
	atribucion = append(atribucion, conn34Notices...)
	atribucion = append(atribucion, conn35Notices...)
	atribucion = append(atribucion, providerActualNotices...)
	atribucion = append(atribucion, locationNotices...)
	atribucion = append(atribucion, appNotices...)
	atribucion = append(atribucion, adservicesNotices...)
	atribucion = append(atribucion, odpNotices...)
	atribucion = append(atribucion, nfcActualNotices...)
	atribucion = append(atribucion, mediaActualNotices...)
	atribucion = append(atribucion, pdfNotices...)
	atribucion = append(atribucion, platformActualNotices...)
	atribucion = append(atribucion, remainingTypesNotices...)
	atribucion = append(atribucion, extraAPITypesNotices...)
	if *legacyKeySet != "" {
		atribucion = append(atribucion, filepath.Join(*legacyKeySet, "NOTICE-keyset"))
	}
	if *jdkAnnotations27 != "" {
		atribucion = append(atribucion, filepath.Join(*jdkAnnotations27, "NOTICE-jdk-annotations"))
	}
	if *stringsDir != "" {
		atribucion = append(atribucion, filepath.Join(*stringsDir, "NOTICE-ojluni"))
	}

	if *healthDir != "" || *wifi35Dir != "" || *conn34Dir != "" || *conn35Dir != "" || *providerActualDir != "" || *locationDir != "" || *appDir != "" || *adservicesDir != "" || *odpDir != "" || *nfcActualDir != "" || *mediaActualDir != "" || *pdfDir != "" || *platformActualDir != "" || *remainingTypesDir != "" || *extraAPITypesDir != "" || *jdkAnnotations27 != "" || *legacyKeySet != "" || *legacyBackup != "" || *enumShapeExtra != "" || *enumShapePilot != "" || *flaky27 != "" || *legacyWebSync != "" || *legacy27Dir != "" || *annotationsDir != "" || *viewdebugDir != "" || *dalvikAnnotationsDir != "" || *stringsDir != "" {
		if err := os.MkdirAll(*salida, 0o755); err != nil {
			fatal(err.Error())
		}
	}
	if *sourceThrows {
		if *apiNum < 27 || *apiNum > 30 {
			fatal("-source-throws requiere perfil histórico API27–30 combinado")
		}
		count, withheld, err := preparaSourceThrows(filepath.Join(*entrada, "current.txt"), clases, apiCompleta.clases)
		if err != nil {
			fatal(err.Error())
		}
		fmt.Printf("source throws: %d métodos/constructores; %d firmas genéricas en cuarentena\n", count, withheld)
	}
	if err := escribeJar(jar, clases, apiCompleta.clases, arsc, *notice, *license, *interfaceCode, atribucion...); err != nil {
		fatal("jar: " + err.Error())
	}
	prov := filepath.Join(*salida, "PROCEDENCIA.md")
	if err := escribeProcedencia(prov, *tag, *apiNum, clases, len(recursos), len(attrs), fuentesEstilo, *icuDir != "", *wifiDir != "", omitidosWiFi, *connDir != "", omitidosConn, *mediaDir != "", omitidosMedia, *providerDir != "", omitidosProvider, *ikeDir != "", omitidosIKE, *appSearchDir != "", omitidosAppSearch, *conscryptDir != "", omitidosConscrypt, *platformDir != "", *nfcInherited != "", *textInherited != "", *healthDir != "", *wifi35Dir != "", *conn34Dir != "", *conn35Dir != "", *providerActualDir != "", *locationDir != "", *appDir != "", *adservicesDir != "", *odpDir != "", *nfcActualDir != "", *mediaActualDir != "", *pdfDir != "", *platformActualDir != "", *remainingTypesDir != "", *extraAPITypesDir != "", *completeHealthLocation, *completeMediaProvider, *completeConnectivity, *repairWifi34, *interfaceCode, *jdkAnnotations27 != "", *classSignature27, *legacyKeySet != "", *legacyBackup != "", *legacyWebSync != "", *flaky27 != "", *enumShapePilot != "", *enumShapeExtra != "", *legacy27Dir != "", *annotationsDir != "", *viewdebugDir != "", *dalvikAnnotationsDir != "", *stringsDir != ""); err != nil {
		fatal("PROCEDENCIA.md: " + err.Error())
	}
	fmt.Printf("android-stub-%d.jar: %d clases, %d recursos, %d atributos\n", *apiNum, len(clases), len(recursos), len(attrs))
}

func fatal(s string) {
	fmt.Fprintln(os.Stderr, "androidjar:", s)
	os.Exit(1)
}

type publicXML struct {
	Type string `xml:"type,attr"`
	Name string `xml:"name,attr"`
	ID   string `xml:"id,attr"`
}

func leePublic(ruta string) ([]recurso, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	salida := []recurso{}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "public" {
			continue
		}
		var p publicXML
		if err := dec.DecodeElement(&p, &se); err != nil {
			return nil, err
		}
		if p.Type == "" || p.Name == "" {
			continue // los <public name="..."/> de los grupos staging no traen tipo
		}
		id := uint32(0)
		if p.ID != "" {
			v, err := strconv.ParseUint(p.ID, 0, 32)
			if err != nil {
				return nil, fmt.Errorf("%s/%s: id %q: %w", p.Type, p.Name, p.ID, err)
			}
			id = uint32(v)
			if id>>24 != 1 || int(byte(id>>16)) > len(tiposDelFramework) {
				continue // recurso de producto o de un tipo que no emitimos
			}
		}
		salida = append(salida, recurso{tipo: p.Type, nombre: p.Name, id: id})
	}
	// las entradas sin id toman el siguiente hueco de su tipo, en el orden del
	// fichero. Medido contra el jar de la SDK en el plan: 2.924/2.926.
	maxPorTipo := map[string]uint32{}
	for _, r := range salida {
		if r.id != 0 && r.id&0xffff > maxPorTipo[r.tipo]&0xffff {
			maxPorTipo[r.tipo] = r.id
		}
	}
	for i := range salida {
		if salida[i].id != 0 {
			continue
		}
		base := maxPorTipo[salida[i].tipo]
		if base == 0 {
			base = 0x01000000 | uint32(indiceTipo(salida[i].tipo)+1)<<16
		}
		base++
		for usado(salida, base) {
			base++
		}
		salida[i].id = base
		maxPorTipo[salida[i].tipo] = base
	}
	return salida, nil
}

func usado(r []recurso, id uint32) bool {
	for _, e := range r {
		if e.id == id {
			return true
		}
	}
	return false
}

func indiceTipo(t string) int {
	for i, n := range tiposDelFramework {
		if n == t {
			return i
		}
	}
	return -1
}

func anadeIdsDeItems(recursos []recurso, attrs map[string]*defAtributo) []recurso {
	tiene := map[string]bool{}
	max := uint32(0x01020000)
	for _, r := range recursos {
		if r.tipo == "id" {
			tiene[r.nombre] = true
			if r.id&0xffff > max&0xffff {
				max = r.id
			}
		}
	}
	nombres := []string{}
	for _, d := range attrs {
		for n := range d.items {
			if !tiene[n] {
				nombres = append(nombres, n)
			}
		}
	}
	sort.Strings(nombres)
	for _, n := range nombres {
		if tiene[n] {
			continue
		}
		max++
		for usado(recursos, max) {
			max++
		}
		recursos = append(recursos, recurso{tipo: "id", nombre: n, id: max})
		tiene[n] = true
	}
	return recursos
}

type itemXML struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type attrXML struct {
	Name   string    `xml:"name,attr"`
	Format string    `xml:"format,attr"`
	Enums  []itemXML `xml:"enum"`
	Flags  []itemXML `xml:"flag"`
}

func leeAttrs(ruta string, defs map[string]*defAtributo) error {
	f, err := os.Open(ruta)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "attr" {
			continue
		}
		var a attrXML
		if err := dec.DecodeElement(&a, &se); err != nil {
			return err
		}
		if a.Name == "" {
			continue
		}
		d := defs[a.Name]
		if d == nil {
			d = &defAtributo{items: map[string]int64{}}
			defs[a.Name] = d
		}
		if a.Format != "" {
			d.formato = formatoDe(a.Format)
			if strings.Contains(a.Format, "flags") {
				d.flags = true
			}
		}
		if len(a.Flags) > 0 {
			d.flags = true
			d.formato |= 0x00020000
		}
		for _, it := range append(a.Enums, a.Flags...) {
			v, err := strconv.ParseInt(strings.TrimSpace(it.Value), 0, 64)
			if err != nil {
				continue // valores simbolicos (?attr/...), no medidos
			}
			d.items[it.Name] = v
		}
	}
}

func escribeJar(ruta string, clases []*apiClase, todas map[string]*apiClase, arsc []byte, notice, license string, interfaceCode bool, adicionales ...string) error {
	f, err := os.Create(ruta)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for _, c := range clases {
		b, err := claseDeStub(c, todas, interfaceCode)
		if err != nil {
			_ = zw.Close()
			_ = f.Close()
			return fmt.Errorf("%s: %w", c.nombre, err)
		}
		w, err := creaEntrada(zw, c.interno+".class")
		if err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
	}
	w, err := creaEntrada(zw, "resources.arsc")
	if err != nil {
		return err
	}
	if _, err := w.Write(arsc); err != nil {
		return err
	}
	avisos := []struct{ ruta, destino string }{{notice, "NOTICE"}, {license, "LICENSE"}}
	for _, ruta := range adicionales {
		avisos = append(avisos, struct{ ruta, destino string }{ruta, filepath.Base(ruta)})
	}
	for _, par := range avisos {
		var b []byte
		if par.ruta != "" {
			b, err = os.ReadFile(par.ruta)
			if err != nil {
				return err
			}
		} else if par.destino == "LICENSE" {
			b = licenciaApache
		} else {
			continue
		}
		w, err := creaEntrada(zw, par.destino)
		if err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

// creaEntrada fija la fecha para que dos ejecuciones del mismo árbol den el
// mismo jar: `zip.Create` pone time.Now y el hash del artifact cambiaria en
// cada run.
func creaEntrada(zw *zip.Writer, nombre string) (io.Writer, error) {
	h := &zip.FileHeader{Name: nombre, Method: zip.Deflate}
	h.Modified = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	return zw.CreateHeader(h)
}

type fuenteEstilo struct {
	nombre, hash string
	cantidad     int
}

func avisoICU(api int) string {
	if api == 35 {
		return "LICENSE-icu"
	}
	return "NOTICE-icu"
}

func escribeProcedenciaModuloAndroid12(b *strings.Builder, api int, modulo, etiqueta, alcance string, omitidos []string) error {
	fmt.Fprintf(b, "\n## Firmas opcionales de %s para API %d\n\n", etiqueta, api)
	fmt.Fprintf(b, "%s El JAR conserva las declaraciones de licencia y el texto original asociado.\n\n", alcance)
	fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-%s.fuentes", api, modulo))
	if err != nil {
		return err
	}
	hashes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-%s.sha256", api, modulo))
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "```\n%s```\n\n", hashes)
	for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
		f := strings.Fields(linea)
		if len(f) != 4 {
			return fmt.Errorf("ruta de origen de %s no válida", etiqueta)
		}
		fmt.Fprintf(b, "- `%s`: https://android.googlesource.com/platform/%s/+/%s/%s\n", f[0], f[1], f[2], f[3])
	}
	for _, firma := range omitidos {
		fmt.Fprintf(b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
	}
	return nil
}

func escribeProcedencia(ruta, tag string, api int, clases []*apiClase, recursos, attrs int, estilos []fuenteEstilo, icu, wifi bool, omitidosWiFi []string, conn bool, omitidosConn []string, media bool, omitidosMedia []string, provider bool, omitidosProvider []string, ike bool, omitidosIKE []string, appSearch bool, omitidosAppSearch []string, conscrypt bool, omitidosConscrypt []string, platformModules, nfcInherited, textInherited, health, wifi35, conn34, conn35, providerActual, location, appPublic, adservicesPublic, odpPublic, nfcActualPublic, mediaActualPublic, pdfPublic, platformActualPublic, remainingTypesPublic, extraAPITypesPublic, completeHealthLocation, completeMediaProvider, completeConnectivity, repairWifi34, interfaceCode, jdkAnnotations27, classSignature27, legacyKeySet, legacyBackup, legacyWebSync, flaky27, enumShapePilot, enumShapeExtra, legacy27, annotations, viewdebug, dalvikAnnotations, stringsProfile bool) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Procedencia del android-stub-%d.jar\n\n", api)
	if icu {
		fmt.Fprintf(&b, "Generado por `tools/androidjar` desde firmas públicas de AOSP con sus avisos originales (incluido ICU).\n\n")
	} else {
		fmt.Fprintf(&b, "Generado por `tools/androidjar` desde fuentes Apache-2.0 de AOSP.\n\n")
	}
	fmt.Fprintf(&b, "- etiqueta: `%s`\n", tag)
	fmt.Fprintf(&b, "- API: %d\n", api)
	fmt.Fprintf(&b, "- clases: %d\n", len(clases))
	fmt.Fprintf(&b, "- recursos publicos: %d\n", recursos)
	fmt.Fprintf(&b, "- atributos: %d\n\n", attrs)
	fmt.Fprintf(&b, "## SHA-256 de las entradas\n\n")
	man, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d.sha256", api))
	if err != nil {
		return err
	}
	for _, linea := range strings.Split(strings.TrimSpace(string(man)), "\n") {
		h, n, ok := strings.Cut(linea, "  ")
		if !ok {
			return fmt.Errorf("entrada de procedencia no válida")
		}
		fmt.Fprintf(&b, "- `%s`: `%s`\n", n, h)
	}
	if fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d.fuentes", api)); err == nil {
		fmt.Fprintf(&b, "\n## Rutas de origen\n\n")
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n",
				f[0], f[1], tag, f[2])
		}
	}
	if len(estilos) > 0 {
		fmt.Fprintf(&b, "\n## Proyección opcional de estilos AOSP\n\n")
		for _, fuente := range estilos {
			fmt.Fprintf(&b, "- origen: https://android.googlesource.com/platform/frameworks/base/+/refs/tags/%s/core/res/res/values/%s\n", tag, fuente.nombre)
			fmt.Fprintf(&b, "- SHA-256: `%s`\n- estilos proyectados: %d\n", fuente.hash, fuente.cantidad)
		}
	}

	if icu {
		fmt.Fprintf(&b, "\n## Firmas opcionales de ICU para API %d\n\n", api)
		fmt.Fprintf(&b, "Solo API pública. `%s` es el aviso original completo declarado por el módulo; no se incluye código, datos Unicode ni binarios originales de ICU.\n\n", avisoICU(api))
		fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-icu.fuentes", api))
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-icu.sha256", api))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de ICU no válida")
			}
			revision := "refs/tags/" + tag
			switch api {
			case 32:
				revision = "ad6f46bf612dd9babe50f6ba3382b5509f32d7a9"
			case 34:
				// The launch branch holds the API34 frozen ICU public surface.
				revision = "29f149a06ec84c4da6da53f36a354042140a7af6"
			case 35:
				revision = "cf305aeb6df416fa81cfc98bd73d913ee781175d"
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/%s/%s\n", f[0], f[1], revision, f[2])
		}
	}

	if wifi {
		fmt.Fprintf(&b, "\n## Firmas opcionales de Wi-Fi para API %d\n\n", api)
		fmt.Fprintf(&b, "Solo API pública. Sigue la declaración Android-Apache-2.0 del framework de Wi-Fi; el JAR conserva ambas declaraciones y la licencia original indicada, sin suplantar un NOTICE.\n\n")
		fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-wifi.fuentes", api))
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-wifi.sha256", api))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de Wi-Fi no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
		for _, firma := range omitidosWiFi {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}

	if conn && api < 33 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "connectivity", "Connectivity",
			"Firmas públicas de framework-connectivity, sin Connectivity-T ni implementación de red.", omitidosConn); err != nil {
			return err
		}
	} else if conn {
		fmt.Fprint(&b, "\n## Firmas opcionales de Connectivity para API 33\n\n")
		fmt.Fprint(&b, "API pública de framework-connectivity y framework-connectivity-t. El JAR conserva las dos declaraciones Android-Apache-2.0 y la licencia original indicada; no incluye implementación de red.\n\n")
		fuentes, err := aospFijado.ReadFile("aosp/33-connectivity.fuentes")
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile("aosp/33-connectivity.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de Connectivity no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
		for _, firma := range omitidosConn {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}
	if media && api < 33 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "media", "Media",
			"Firmas públicas de framework-media; no incluye implementación ni códecs.", omitidosMedia); err != nil {
			return err
		}
	} else if media {
		fmt.Fprint(&b, "\n## Firmas opcionales de Media para API 33\n\n")
		fmt.Fprint(&b, "API pública de framework-media. El JAR conserva la declaración Android-Apache-2.0 y la licencia original indicada; no incluye implementación ni codecs.\n\n")
		fuentes, err := aospFijado.ReadFile("aosp/33-media.fuentes")
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile("aosp/33-media.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de Media no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
		for _, firma := range omitidosMedia {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}
	if provider && api < 33 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "mediaprovider", "MediaProvider",
			"Firmas públicas de framework-mediaprovider, sin implementación ni servicios.", omitidosProvider); err != nil {
			return err
		}
	} else if provider {
		fmt.Fprint(&b, "\n## Firmas opcionales de MediaProvider para API 33\n\n")
		fmt.Fprint(&b, "API pública de framework-mediaprovider. El JAR conserva la declaración Android-Apache-2.0 y la licencia original indicada; no incluye implementación ni servicios.\n\n")
		fuentes, err := aospFijado.ReadFile("aosp/33-mediaprovider.fuentes")
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile("aosp/33-mediaprovider.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de MediaProvider no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
		for _, firma := range omitidosProvider {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}
	if appSearch {
		fmt.Fprintf(&b, "\n## Firmas opcionales de AppSearch para API %d\n\n", api)
		fmt.Fprint(&b, "Firmas públicas de framework-appsearch. Conserva la declaración de licencia heredada y el NOTICE original de frameworks/base. No incluye el servicio AppSearch.\n\n")
		fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-appsearch.fuentes", api))
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-appsearch.sha256", api))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 4 {
				return fmt.Errorf("ruta de origen de AppSearch no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/%s/%s\n", f[0], f[1], f[2], f[3])
		}
		for _, firma := range omitidosAppSearch {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}
	if ike {
		fmt.Fprintf(&b, "\n## Firmas opcionales de IKE para API %d\n\n", api)
		fmt.Fprint(&b, "Firmas públicas del módulo IPsec (IKE/EAP). El JAR conserva la declaración Android-Apache-2.0 y la licencia original indicada; no incluye implementación, configuración ni servicios.\n\n")
		fuentes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-ike.fuentes", api))
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile(fmt.Sprintf("aosp/%d-ike.sha256", api))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if api == 33 && len(f) == 3 {
				fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
			} else if api < 33 && len(f) == 4 {
				fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/%s/%s\n", f[0], f[1], f[2], f[3])
			} else {
				return fmt.Errorf("ruta de origen de IKE no válida")
			}
		}
		for _, firma := range omitidosIKE {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}
	if conscrypt && api < 33 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "conscrypt", "Conscrypt",
			"Firmas públicas de android.net.ssl; no incluye implementación de TLS.", omitidosConscrypt); err != nil {
			return err
		}
	} else if conscrypt {
		fmt.Fprint(&b, "\n## Firmas opcionales de Conscrypt para API 33\n\n")
		fmt.Fprint(&b, "API pública android.net.ssl del módulo Conscrypt de AOSP. Conserva la declaración de licencia y todos los avisos de origen. No incluye una implementación de TLS.\n\n")
		fuentes, err := aospFijado.ReadFile("aosp/33-conscrypt.fuentes")
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile("aosp/33-conscrypt.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, linea := range strings.Split(strings.TrimSpace(string(fuentes)), "\n") {
			f := strings.Fields(linea)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de Conscrypt no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
		for _, firma := range omitidosConscrypt {
			fmt.Fprintf(&b, "- declaración no emitida por tipo anidado incierto: `%s`\n", firma)
		}
	}

	if platformModules && api < 33 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "platform-modules", "módulos de plataforma",
			"Solo las firmas públicas de ColorMatrix, StatsLog y RoleManager, sin implementación.", nil); err != nil {
			return err
		}
	} else if platformModules {
		fmt.Fprint(&b, "\n## Firmas públicas de módulos de plataforma API 33\n\n")
		fmt.Fprint(&b, "Graphics, StatsD, Permission, SDK Extensions, AdServices y SDK Sandbox: solo declaraciones públicas para compilar y sus avisos fijados. No incluye servicios de Android.\n\n")
		files, err := aospFijado.ReadFile("aosp/33-platform-modules.fuentes")
		if err != nil {
			return err
		}
		hashes, err := aospFijado.ReadFile("aosp/33-platform-modules.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "```\n%s```\n\n", hashes)
		for _, line := range strings.Split(strings.TrimSpace(string(files)), "\n") {
			f := strings.Fields(line)
			if len(f) != 3 {
				return fmt.Errorf("ruta de origen de módulo de plataforma no válida")
			}
			fmt.Fprintf(&b, "- `%s`: https://android.googlesource.com/platform/%s/+/refs/tags/%s/%s\n", f[0], f[1], tag, f[2])
		}
	}

	if nfcInherited {
		fmt.Fprint(&b, "\n## Proyección pública NFC API 28\n\n")
		fmt.Fprint(&b, "Firmas públicas heredadas desde `BasicTagTechnology`, sin incorporar esa clase interna ni su implementación. Aviso y licencia corresponden a frameworks/base.\n\n")
		h, err := aospFijado.ReadFile("aosp/28-nfc-inherited.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "`frameworks/base` revisión `%s`, carpeta `core/java/android/nfc/tech`.\n\n", nfcAOSP28Revision)
		fmt.Fprintf(&b, "```\n%s```\n", h)
	}

	if textInherited {
		fmt.Fprint(&b, "\n## Proyección pública de texto API 28\n\n")
		fmt.Fprint(&b, "Firmas públicas heredadas por SpannableString y SpannedString, sin incorporar la clase interna ni su implementación. Se conserva la firma genérica de Spanned.getSpans.\n\n")
		h, err := aospFijado.ReadFile("aosp/28-text-inherited.sha256")
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "`frameworks/base` revisión `%s`, carpeta `core/java/android/text`. Aviso y licencia corresponden a frameworks/base.\n\n", textAOSP28Revision)
		fmt.Fprintf(&b, "```\n%s```\n", h)
	}

	if health {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "health", "HealthFitness",
			"Solo declaraciones del módulo incluidas en el inventario público fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye el servicio de Health Connect.", nil); err != nil {
			return err
		}
	}
	if wifi35 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "wifi35", "Wi-Fi de Android 15",
			"Solo declaraciones de framework-wifi incluidas en el inventario público fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye la implementación de Wi-Fi.", nil); err != nil {
			return err
		}
	}
	if conn34 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "conn34", "Connectivity de Android 14",
			"Solo declaraciones de framework-connectivity y framework-connectivity-t incluidas en el inventario público fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye la implementación de red.", nil); err != nil {
			return err
		}
	}
	if conn35 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "conn35", "Connectivity de Android 15",
			"Solo declaraciones nuevas de framework-connectivity y framework-connectivity-t incluidas en el inventario público fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye la implementación de red.", nil); err != nil {
			return err
		}
	}
	if providerActual {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "provider", "MediaProvider",
			"Solo declaraciones nuevas de framework-mediaprovider incluidas en el inventario fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye implementación.", nil); err != nil {
			return err
		}
	}
	if location {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "location", "Location",
			"Solo declaraciones nuevas de framework-location incluidas en el inventario fijado del nivel. El oráculo filtra, no aporta declaraciones ni se incluye en el JAR. No se incluye el servicio de ubicación.", nil); err != nil {
			return err
		}
	}
	if appPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "app", "RoleManager y SDK Runtime",
			"Solo declaraciones públicas nuevas, limitadas a android.app.role y android.app.sdksandbox. El oráculo filtra, no crea declaraciones ni se incluye en el JAR. No se incluyen implementaciones ni servicios.", nil); err != nil {
			return err
		}
	}
	if adservicesPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "adservices", "AdServices",
			"Solo declaraciones públicas nuevas de android.adservices; el inventario congelado restringe las declaraciones y no se incluye en el JAR. Sin implementación, servicio ni tráfico de red.", nil); err != nil {
			return err
		}
	}
	if odpPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "odp", "OnDevicePersonalization",
			"Solo declaraciones nuevas incluidas en el inventario público fijado; sin implementación, servicio, datos ni tráfico.", nil); err != nil {
			return err
		}
	}
	if enumShapeExtra {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "enum-extra", "Forma enum automatizada", "Admisión por fuente/owner/jerarquía/constantes/constructor implícito; otros enums excluidos.", nil); err != nil {
			return err
		}
	}
	if enumShapePilot {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "enum-pilot", "Forma enum piloto", "Declaraciones compilables verificadas, cuerpos inertes; sin implementación.", nil); err != nil {
			return err
		}
	}
	if flaky27 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "flaky27", "FlakyTest API27", "Declaración pública de anotación y valor predeterminado auténticos; sin ejecución de pruebas.", nil); err != nil {
			return err
		}
	}
	if legacyWebSync {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "legacy-websync", "WebSync público histórico", "Proyección de run público heredado de WebSyncManager oculto, sin implementación ni acceso a datos.", nil); err != nil {
			return err
		}
	}
	if legacyBackup {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "legacy-backup", "Helpers públicos históricos", "Proyección de métodos públicos heredados demostrados, sin implementar acceso a datos ni backup.", nil); err != nil {
			return err
		}
	}
	if legacyKeySet {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "legacy-keyset", "KeySetView público", "Proyección de getMap auténticamente heredado de CollectionView oculto cuando el stub no lo expone; sin implementación.", nil); err != nil {
			return err
		}
	}
	if classSignature27 {
		fmt.Fprintf(&b, "\n## Firma genérica de Class API%d\n\nSe restaura el parámetro de tipo de Class a partir de su declaración pública fijada.\n", api)
	}
	if jdkAnnotations27 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "jdkannotations27", "Anotaciones Java", "Declaraciones estándar Java de fuente libcore/ojluni fijada, con avisos GPLv2 + Classpath Exception.", nil); err != nil {
			return err
		}
	}
	if interfaceCode {
		b.WriteString("\n## Interfaces declarativas\n\nSe preservan default/static de fuentes públicas; cuerpos mínimos que lanzan una excepción, no una implementación.\n")
	}
	if repairWifi34 {
		b.WriteString("\n## Corrección de descriptor anidado API34\n\nUn retorno con ruta JVM incorrecta se sustituye por el tipo anidado auténtico comprobado con las fuentes fijadas.\n")
	}
	if completeConnectivity {
		b.WriteString("\n## Miembros declarativos adicionales Connectivity y Wi-Fi\n\nSe completan descriptores de fuentes fijadas y se conservan los anteriores; sin implementación ni operaciones de red.\n")
	}
	if extraAPITypesPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "extraapitypes", "Tipos públicos adicionales",
			"Declaraciones públicas concordantes con inventario, sin implementación ni operaciones de red.", nil); err != nil {
			return err
		}
	}
	if remainingTypesPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "platformtypes", "Tipos públicos de plataforma",
			"Declaraciones de tipos públicos DeviceLock y Profiling. No implementación, operaciones ni captura de datos.", nil); err != nil {
			return err
		}
	}
	if completeMediaProvider {
		b.WriteString("\n## Miembros adicionales MediaProvider\n\nSe completan descriptores declarativos de las mismas fuentes fijadas sin reemplazar miembros anteriores; sin implementación ni acceso a medios.\n")
	}
	if completeHealthLocation {
		b.WriteString("\n## Miembros adicionales Health y Location\n\nSe completan descriptores declarativos procedentes de las mismas fuentes fijadas y se conservan los anteriores; sin implementación, sensores ni datos.\n")
	}
	if platformActualPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "platformactual", "Utilidades públicas de plataforma",
			"Solo declaraciones de ColorMatrix, SdkExtensions y StatsLog. Sin implementación ni registro de datos.", nil); err != nil {
			return err
		}
	}
	if pdfPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "pdf35", "PDF público",
			"Solo declaraciones nuevas de android.graphics.pdf concordantes con el inventario congelado. Sin implementación ni acceso a archivos.", nil); err != nil {
			return err
		}
	}
	if mediaActualPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "mediaactual", "Media público",
			"Solo declaraciones nuevas de android.media concordantes con el inventario congelado. Sin implementación ni ejecución de servicios.", nil); err != nil {
			return err
		}
	}
	if nfcActualPublic {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "nfcactual", "NFC público",
			"Solo declaraciones nuevas de android.nfc concordantes con el inventario congelado. Sin implementación, servicios, ni acceso a hardware.", nil); err != nil {
			return err
		}
	}
	if legacy27 {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "legacy27", "NFC y texto de Android 8.1",
			"Firmas públicas heredadas leídas de las fuentes framework AOSP fijadas; el inventario congelado solo filtra y no se copia. No se incluye implementación. El NOTICE original de frameworks/base ya está en el JAR base.", nil); err != nil {
			return err
		}
	}
	if annotations {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "annotations", "anotaciones de Lint",
			"Anotaciones de Lint públicas leídas de fuentes framework AOSP fijadas, con destino y retención declarados. El inventario solo verifica y no se copia. El NOTICE de frameworks/base se conserva en el JAR.", nil); err != nil {
			return err
		}
	}
	if dalvikAnnotations {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "dalvik-annotations", "anotaciones de pruebas Dalvik",
			"Dos anotaciones de pruebas Dalvik con destinos, retención y predeterminados leídos de la fuente libcore AOSP. El inventario público solo verifica. Se conserva el NOTICE original de libcore.", nil); err != nil {
			return err
		}
	}

	if stringsProfile {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "strings", "StringBuilder y StringBuffer",
			"Descriptores públicos contrastados con declaraciones fijadas de libcore/ojluni (GPLv2 con excepción Classpath). Se emiten solo stubs, no código de OpenJDK, y se conserva el NOTICE-ojluni original.", nil); err != nil {
			return err
		}
	}

	if viewdebug {
		if err := escribeProcedenciaModuloAndroid12(&b, api, "viewdebug", "anotaciones de ViewDebug",
			"Cuatro anotaciones anidadas públicas con destinos, retención y predeterminados leídos de AOSP. El inventario solo verifica. El NOTICE original de frameworks/base se conserva.", nil); err != nil {
			return err
		}
	}
	fmt.Fprintf(&b, "\nNo contiene ninguna entrada copiada del `android.jar` de la SDK.\n")
	return os.WriteFile(ruta, []byte(b.String()), 0o644)
}
