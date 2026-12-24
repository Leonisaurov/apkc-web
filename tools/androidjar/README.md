# androidjar

Genera un `android-stub.jar` desde definiciones públicas de AOSP. No abre el
`android.jar` de la SDK de Google ni copia ninguna de sus entradas.

## Entradas (Apache-2.0)

Firmas y tabla de recursos:

- `frameworks/base/core/api/current.txt`
- `libcore/api/current.txt` (java.*, javax.*, org.*)
- `packages/modules/Bluetooth/framework/api/current.txt` → `bluetooth-current.txt` (API pública del módulo)
- `packages/modules/AppSearch/framework/api/current.txt` → `appsearch-current.txt` (API pública; `Android.bp` declara Apache-2.0 y el aviso del módulo)
- `frameworks/base/core/res/res/values/public-final.xml`
- `frameworks/base/core/res/res/values/attrs.xml`
- `frameworks/base/core/res/res/values/attrs_manifest.xml`

Avisos y licencia, con la atribución conservada por separado según el repo de
origen:

- `frameworks/base/NOTICE` → `NOTICE-frameworks-base`: el que se incrusta en
  el jar como entrada `NOTICE`.
- `libcore/NOTICE` → `NOTICE-libcore`: aviso de los stubs de `java.*`,
  `javax.*` y `org.*`.
- `frameworks/base/core/res/NOTICE` → `NOTICE-core-res`: aviso de la tabla de
  recursos.
- `packages/modules/Bluetooth/NOTICE` → `NOTICE-bluetooth`: aviso del módulo Bluetooth.
- `packages/modules/AppSearch/NOTICE` → `NOTICE-appsearch`: aviso declarado por el módulo AppSearch.
- `LICENSE-2.0.txt` de apache.org → `LICENSE`: se incrusta como entrada
  `LICENSE`.

Los cinco `NOTICE-*` y `LICENSE` se incluyen en el `SHA256SUMS` de las fuentes y
se suben al artifact junto a los `PROCEDENCIA.md` que el generador escribe en
`full/` y `min/`. Dos cuestiones siguen **abiertas** y aquí no se dan por
resueltas: si el aviso de `frameworks/base` basta para los stubs de `java.*` y
`org.w3c.*` (última pregunta de `docs/plan-android-jar-propio.md`) y el
dictamen sobre la cláusula 3.5 de la licencia de la SDK.

## Niveles y alcance verificado

| API | Etiqueta AOSP | Clases generadas | Alcance |
| --- | --- | --- | --- |
| 27 | `android-8.1.0_r1` | 4.201 | Candidato local Doclava, no publicado |
| 28 | `android-9.0.0_r1` | 4.330 | Candidato local Doclava, no publicado |
| 29 | `android-10.0.0_r1` | 4.526 | Candidato local, no publicado |
| 30 | `android-11.0.0_r1` | 4.742 | Candidato local, no publicado |
| 31 | `android-12.0.0_r1` | 4.567 | Candidato local, no publicado |
| 32 | `android-12.1.0_r1` | 4.573 | Candidato local, no publicado |
| 33 | `android-13.0.0_r1` | 4.774 | Candidato local Metalava, no publicado |
| 34 | `android-14.0.0_r75` | 5.124 | Subconjunto compilable; no es paridad con el SDK |
| 35 | `android-15.0.0_r1` | 5.020 | Subconjunto experimental; no está listo para activar en Studio |

Los hashes de los ficheros originales quedan fijados en `aosp/*.sha256`.
Una API no admitida, una etiqueta de otro nivel o una fuente ausente o modificada
detiene la generación antes de crear el directorio de salida. API 36+ no se admite. Los niveles 27–33 se generan
localmente; no se activan desde el selector público. La SDK de Google solo sirve de referencia independiente en CI.

Para auditar el inventario de clases de API 34 (sin prometer igualdad de firmas):

```sh
tag=android-14.0.0_r75
curl -fsSL "https://android.googlesource.com/platform/prebuilts/sdk/+/refs/tags/$tag/34/public/api/android.txt?format=TEXT" |
  base64 -d > android-api34-oraculo.txt
sha256sum android-api34-oraculo.txt
python tools/androidjar/audita-clases.py android-api34-oraculo.txt dist/android-stub-34.jar
```

SHA-256 esperado del oráculo de texto: `51320a533d6f1b3d51d8c18c527c9c957d90a034a5178312c78d74ef69fb3da8`.
La auditoría encontró 5.008 coincidencias de 5.716 clases: faltan 708 (entre
ellas APIs públicas de Health Connect, ICU y Connectivity), y hay 116
clases solo en nuestro conjunto que todavía deben reconciliarse. Es una
comparación de nombres. Para comparar también los descriptores de los miembros
declarados públicos y protegidos con el ClassFile realmente emitido:

```sh
go -C tools/androidjar run . -audit-api "$PWD/android-api34-oraculo.txt" \
  -audit-jar "$PWD/dist/android-stub-34.jar"
```

Resultado: 69.930 miembros coinciden, 35 faltan en clases presentes y 8.251
faltan por ausencia de clase. La comparación no certifica herencia, flags,
firmas genéricas, recursos, implementación ni comportamiento del dispositivo.
El fichero de `prebuilts/sdk` es un oráculo: no se consume ni se distribuye
con el generador. Su `Android.bp` declara una licencia agregada de varios
componentes; no se presupone que todo su contenido sea Apache-2.0.

### Procedencia del módulo Wi-Fi (API 34)

Se consume solo `packages/modules/Wifi/framework/api/current.txt`, el
inventario público de Metalava, no `system-current.txt`, `module-lib-current.txt`
ni implementación. El `framework/Android.bp` original declara
`Android-Apache-2.0`; su definición original en `build/soong/licenses/Android.bp`
declara copyright del Android Open Source Project y remite a `licenses/LICENSE`.
Se comprobaron los encabezados Apache-2.0 de `WifiManager.java` y `WifiInfo.java`
como referencias del ámbito. No se encontró un NOTICE independiente en las
raíces fijadas del módulo, `framework/` o `framework/api/`; no se inventa
uno. Los dos archivos de metadatos declarativos y la licencia indicada viajan
sin cambios dentro del JAR y el artifact, con sus hashes fijados. Este avance
no incluye Connectivity o Wi-Fi en API 35.

## Preparar fuentes base por API (27 a 35)

`descarga-aosp-base.sh API DIRECTORIO_NUEVO [CACHE_DE_ESE_NIVEL]` utiliza
rutas y SHA-256 emparejados del mismo tag AOSP para cada API. Rechaza un
nivel fuera de 27–35, un manifiesto inconsistente o un directorio existente.
Una entrada de caché se reutiliza únicamente si coincide con la huella
fijada; cualquier descarga se comprueba antes de publicar su nombre final.
Se descargan únicamente fuentes públicas y atribuciones, nunca SDK de Google.
El nombre antiguo `descarga-aosp-anterior.sh` delega a este mismo script.

Esta preparación verifica la procedencia, no la cobertura semántica del JAR.
Los perfiles opcionales de cada nivel conservan sus propios manifiestos y
requisitos. No publica, instala ni habilita un SDK en Studio.

## API 27 a 33 (compilación local)

```sh
api=27
tag=android-8.1.0_r1
# Para API 28/29/30: android-9.0.0_r1 / android-10.0.0_r1 / android-11.0.0_r1
# Para API 31/32: api=31; tag=android-12.0.0_r1 o api=32; tag=android-12.1.0_r1
# Para API 33: api=33; tag=android-13.0.0_r1
bash tools/androidjar/descarga-aosp-anterior.sh "$api" "$TMP/aosp-$api"
go -C tools/androidjar run . -in "$TMP/aosp-$api" -out "$TMP/dist-$api" -api "$api" -tag "$tag"
```

Para 27, `frameworks/base/api/current.txt` es la única firma, e incluye
`java.*`; no se reintroduce un `libcore-current.txt` de otro nivel. Su
`public.xml` original se guarda localmente con el alias `public-final.xml`.
Para 28 a 32, los recursos públicos proceden de `public.xml` en cada tag;
el Bluetooth público ya está en la firma del framework, no se mezcla con la
del módulo de Android 13. En 28 a 30, la firma de framework ya contiene
el inventario de Java y no se toma uno de otro nivel. El `build/core/version_defaults.mk` fijado aporta
la declaración numérica del SDK: se rechazan ausencia, duplicado y nivel
distinto. El testigo de `AudioManager.getSpatializer()` y `Spatializer`
compila con 32 y debe ser rechazado por 31.
Para 33, las firmas de `libcore`, framework, Bluetooth y AppSearch son
independientes. Solo se usa la superficie pública. El módulo AppSearch,
en la misma etiqueta `android-13.0.0_r1`, declara Apache-2.0 y su propio
`NOTICE` en los archivos `Android.bp` de raíz y framework, ambos con
hashes fijados; el JAR conserva el aviso original además de los anteriores.
Al añadir AppSearch se conservaron, byte por byte, los contenidos de todas
las entradas previas del JAR: hay 61 clases públicas nuevas y el aviso del
módulo. La prueba `pruebas/AppSearch33.java` compila con el JAR nuevo y
falla con el anterior por falta de `android.app.appsearch`. No se han
copiado firmas de sistema, de módulos internos ni de la SDK de Google.
Todos conservan `NOTICE`, `NOTICE-libcore`, `NOTICE-core-res` y la licencia
Apache-2.0. Los hashes y rutas concretas aparecen en `aosp/` y
en la procedencia emitida. No se cambia el selector de Studio ni su publicación.

Comprobaciones: dos emisiones idénticas por nivel. En Chromium local,
los candidatos de API 28 a 32 compilaron las 11 plantillas de Studio/WASM
y pasaron la verificación de firma de las APK. No se instalaron ni se
ejecutaron en un dispositivo. Como referencia de
clases y firmas se consultó `prebuilts/sdk`, etiqueta `android-14.0.0_r75`,
en `<api>/public/api/android.txt` para cada nivel;
ninguno de esos ficheros se incorpora al JAR.

| API | Clases coincidentes | Clases ausentes / adicionales | Miembros declarados coincidentes | Miembros ausentes con clase / por clase |
| --- | --- | --- | --- | --- |
| 27 | 4.192 / 4.192 | 0 / 9 | 58.821 | 131 / 0 |
| 28 | 4.330 / 4.330 | 0 / 0 | 60.735 | 133 / 0 |
| 29 | 4.526 / 4.526 | 0 / 0 | 63.738 | 0 / 0 |
| 30 | 4.742 / 4.742 | 0 / 0 | 67.084 | 0 / 0 |
| 31 | 4.567 / 5.065 | 498 / 0 | 63.649 | 0 / 6.760 |
| 32 | 4.573 / 5.071 | 498 / 0 | 63.729 | 0 / 6.760 |
| 33 | 4.774 / 5.272 | 498 / 0 | 66.614 | 0 / 7.079 |

SHA-256 de los oráculos: API 27
`567626dc67883b592a86a636a20f0701c09decae9577d591368861eb443dc6a3`,
API 28 `1abe7e8284c895c8bd4d1eb5217d30025e9541ea6ed713123265398086b82f12`,
API 29 `542d4115065177ec3872f4de3757d1d5607411c918ce433e0024713fd8009aee`,
API 30 `6d47e06890825e07701ab909a2d0d0dd9ce70e2110358b1df353379aa2c38418`,
API 31 `39969143d78efcf0dfee9fb1f024c6b060313651f3af8b9f218c6425809dfe24`,
API 32 `3c116c1901afe1df3301f8d67ebf30cbf9d23c195b0578d14078d67f09d0dccf`,
API 33 `53f60936a86966168c9f60f4661ef29e42b7ab94d8f9110781f3f6ff38111852`.
No es cobertura completa; la auditoría no certifica herencia, flags ni recursos.

### ICU público de API 33 (perfil opcional)

El AOSP fijado en `android-13.0.0_r1` declara el destino
`i18n.module.public.api` con `api_dir: "api/public"` y `api_only: true`.
Este perfil lee únicamente `external/icu/android_icu4j/api/public/current.txt`.
No consume las listas de sistema, módulo o internas, ni incluye código,
tablas Unicode, datos de idioma ni binarios de ICU.

El `Android.bp` de raíz aplica un conjunto de identificadores de licencia
(Apache-2.0, BSD, EPL, ICU, ISC, MIT y Unicode-DFS, además de la marca
histórica `legacy_unencumbered`). Esa declaración agregada no significa
que cada archivo tenga todas las licencias. El `Android.bp` de
`android_icu4j` referencia el mismo conjunto, que designa `NOTICE` como
texto aplicable. Las cabeceras de código fuente consultadas contienen
atribución Unicode y, donde corresponde, IBM. El JAR opcional conserva
el `NOTICE-icu` íntegro del mismo tag junto a los avisos previos, sin
presentarlo como código exclusivamente Apache-2.0.

Los cuatro ficheros de entrada y sus rutas exactas quedan en
`aosp/33-icu.sha256` y `aosp/33-icu.fuentes`. Al reconstruirlos en un
directorio local, se verifica el hash de cada uno antes de generar:

```sh
go -C tools/androidjar run . -api 33 -tag android-13.0.0_r1 \
  -in "$TMP/aosp-33" -icu-aosp "$TMP/icu-33" -out "$TMP/dist-33-icu"
```

Suma 202 clases y 4.361 descriptores públicos del oráculo de API 33. El
perfil opcional pasa a 4.976/5.272 clases y 70.975 descriptores declarados
coincidentes, con 296 clases y 2.718 miembros pendientes. Preserva
todos los contenidos previos del JAR, y el JAR normal es idéntico sin
la opción. La prueba `pruebas/Icu33.java` compila con la opción y falla
por clases desconocidas sin ella. No es una implementación de ICU, no
activa el selector de Studio y no publica ningún JAR.

### Wi-Fi público de API 33 (perfil opcional)

`-wifi-aosp <directorio>` se puede usar por separado o junto a
`-icu-aosp` en API 33. Lee solo `framework/api/current.txt` de
`packages/modules/Wifi`, en `android-13.0.0_r1`. El
`framework/Android.bp` declara `Android-Apache-2.0`; la definición en
`build/soong/licenses/Android.bp` apunta al `LICENSE` original de Soong.
El JAR opcional conserva esas dos declaraciones y la licencia indicada,
sin inventar un aviso adicional. Las rutas y hashes están fijados en
`aosp/33-wifi.fuentes` y `aosp/33-wifi.sha256`. Wi-Fi por sí solo no integra
implementaciones, módulos de conectividad ni firmas de extensiones.

La auditoría del oráculo oficial de API 33 mide 106 clases nuevas sin
extras, con 1.236 de sus 1.237 descriptores declarados. Queda fuera
`WifiInfo.getDetailedStateOf`: el retorno anidado de `NetworkInfo`
no pertenece a los módulos presentes salvo que actives Connectivity.
El generador no adivina el ABI.
La omisión se anota en la procedencia. Los bytes de las entradas previas
y los JAR sin Wi-Fi (normal o con ICU únicamente) se conservan.

| Perfil API 33 | Clases coincidentes / 5.272 | Descriptores coincidentes | Ausentes con clase / por clase |
| --- | --- | --- | --- |
| Wi-Fi | 4.880 | 67.850 | 1 / 5.842 |
| ICU + Wi-Fi | 5.082 | 72.211 | 1 / 1.481 |

`pruebas/WifiWitness.java` compila referencias a `WifiManager`,
`WifiInfo` y `WifiP2pManager` con el módulo; sin él falla por paquete
ausente. Eso demuestra compilación, no descubrimiento, conexión ni Wi-Fi
en ejecución. Los perfiles no modifican el selector público de Studio
ni se publican como JARs.

### Connectivity público de API 33 (perfil opcional)

`-connectivity-aosp <directorio>` añade las firmas de
`framework/api/current.txt` y `framework-t/api/current.txt` del repositorio
AOSP Connectivity en `android-13.0.0_r1`. Los dos `Android.bp` definen
respectivas bibliotecas SDK y declaran `Android-Apache-2.0`; se preservan
ambas declaraciones y el texto original de Soong, sin fabricar un
NOTICE. Obtén esos seis archivos por las rutas de
`aosp/33-connectivity.fuentes` y comprueba `aosp/33-connectivity.sha256`.
No incorpora implementación, firmas de sistema o de extensiones ni
cambia el perfil por defecto o el selector público.

El perfil funciona sin ICU ni Wi-Fi. Si también se selecciona Wi-Fi,
Connectivity se lee primero para resolver el tipo anidado público
`NetworkInfo.DetailedState` de `WifiInfo.getDetailedStateOf`.
Sin Connectivity, esa firma sigue omitiéndose.

| Perfil API 33 | Clases coincidentes / 5.272 | Descriptores coincidentes / 73.693 |
| --- | ---: | ---: |
| Connectivity | 4.827 | 67.214 |
| ICU + Wi-Fi + Connectivity | 5.135 | 72.812 |

Pruebas de compilación: `pruebas/ConnectivityWitness.java` referencia
una firma de cada biblioteca; `pruebas/ConnectivityWifiWitness.java`
requiere ambos módulos para el descriptor anidado exacto. En el perfil
combinado quedaron 137 clases y 881 descriptores del inventario público
sin cubrir. Estas cifras son de superficie de compilación, no de
Android en ejecución ni un aval para publicar los JARs.

### Connectivity y MediaProvider de Android 12 y 12L (perfiles opcionales)

`descarga-conectividad-media-aosp12.sh 31|32 connectivity|mediaprovider <directorio-nuevo>`
descarga las declaraciones públicas y la atribución original de la versión solicitada.
Pasa el directorio a `-connectivity-aosp` o `-mediaprovider-aosp`;
ambas opciones se pueden combinar con los otros perfiles. Connectivity usa
`framework/api/current.txt` y la declaración `Android-Apache-2.0` de Soong,
sin importar Connectivity-T de una API posterior. Su definición de
`NetworkInfo.DetailedState` permite emitir también `WifiInfo.getDetailedStateOf`
cuando está activado Wi-Fi. MediaProvider usa `apex/framework/api/current.txt`
y conserva ambos `Android.bp` y el `NOTICE` Apache-2.0 declarado por su repositorio.
Aunque la superficie de descriptores de MediaProvider coincide, sus dos archivos
de firmas originales difieren y se verifican contra hashes separados.

`pruebas/Connectivity12Witness.java` y `pruebas/MediaProviderWitness.java`
comprueban compilación, no ejecución. No se añaden constructores públicos
sintéticos a las clases importadas en estas dos versiones. El JAR sin las
opciones, el comportamiento de API 33 y el selector público no cambian.

### Media público de API 33 (perfil opcional)

`-media-aosp <directorio>` lee únicamente las firmas públicas de
`packages/modules/Media/apex/framework/api/current.txt` en
`android-13.0.0_r1`. El `Android.bp` de ese framework declara la
biblioteca SDK `framework-media` y `Android-Apache-2.0`. Se conservan
esa declaración y la licencia original de Soong con sus hashes (ver
`aosp/33-media.fuentes` y `aosp/33-media.sha256`). No incluye
MediaProvider, implementaciones, codecs ni firmas de extensiones.

La opción añade 28 clases y 178 descriptores que coinciden con el
inventario público de API 33; conserva los bytes de las entradas
anteriores. El perfil ICU + Wi-Fi + Connectivity + Media llega a 5.163
de 5.272 clases y 72.990 de 73.693 descriptores del inventario, aún
parcial. `pruebas/MediaWitness.java` compila con la opción y falla sin
ella. No hay cambios al selector ni garantía de ejecución.

### MediaProvider público de API 33 (perfil opcional)

`-mediaprovider-aosp <directorio>` usa las declaraciones públicas del
módulo independiente `framework-mediaprovider`, desde
`packages/providers/MediaProvider/apex/framework/api/current.txt` en
`android-13.0.0_r1`. Conserva el `Android.bp` que declara
`Android-Apache-2.0` y la licencia original indicada por Soong.
Las rutas y hashes exactos están en `aosp/33-mediaprovider.fuentes` y
`aosp/33-mediaprovider.sha256`. No incluye el servicio MediaProvider.

El perfil incorpora las 37 clases y 408 descriptores de
`android.provider` que faltaban en el inventario. El test de
compilación `pruebas/MediaProviderWitness.java` referencia
`MediaStore.createWriteRequest` y no depende del perfil de Media.
Sin la opción de MediaProvider se conserva el JAR existente.
No cambia el selector público ni demuestra acceso a archivos en Android.

### IKE público de API 33 (perfil opcional)

`-ike-aosp <directorio>` se limita a las firmas públicas que AOSP
publica en `packages/modules/IPsec/api/current.txt` con la etiqueta
`android-13.0.0_r1`. Conserva el `Android.bp` que declara la biblioteca SDK
`android.net.ipsec.ike` bajo `Android-Apache-2.0`, y la licencia original
indicada por Soong. Las rutas y hashes están fijados en
`aosp/33-ike.fuentes` y `aosp/33-ike.sha256`.

No incluye implementación ni configuración de red. La prueba
`pruebas/IkeTypeWitness.java` solo comprueba que `javac` puede nombrar
un tipo público. Es un perfil opcional e independiente y no modifica
el selector público.

### IKE/EAP público de Android 12 y 12L (perfil opcional)

`descarga-ike-aosp12.sh 31|32 <directorio-nuevo>` descarga solo las firmas
`packages/modules/IPsec/api/current.txt` y su atribución Apache-2.0 desde
los commits exactos de `android-12.0.0_r1` y `android-12.1.0_r1`.
Ambas versiones tienen el mismo árbol del módulo y los mismos bytes en
el conjunto fijado; cada manifiesto conserva su procedencia propia.
Usa el resultado con `-ike-aosp` y el `-api` y `-tag` correspondientes.
En estos dos niveles no se generan constructores públicos sin declaración.
Los mismos perfiles pueden combinarse con ICU y Wi-Fi sin modificar el
JAR predeterminado. `pruebas/IkeEap12Witness.java` comprueba que javac
acepta declaraciones de IKE, su excepción pública y EAP. No añade
implementación de red ni activa estos niveles en el selector.

### AppSearch público de Android 12 y 12L (perfil opcional)

En las etiquetas `android-12.0.0_r1` y `android-12.1.0_r1`,
framework-appsearch vive en `frameworks/base/apex/appsearch`.
`descarga-appsearch-aosp12.sh 31|32 <directorio-nuevo>` obtiene las firmas
públicas, los tres archivos que documentan la licencia heredada
`frameworks_base_license` y el `NOTICE` original. Los commits de
frameworks/base y hashes de cada versión están fijados por separado.
Pasa ese directorio a `-appsearch-aosp12` con la API y etiqueta
correspondientes. `pruebas/AppSearch12Witness.java` comprueba
compilación de esquemas y filtros sin agregar constructores públicos
sintéticos. No añade un servicio ni una entrada al selector público;
el JAR predeterminado y la importación de AppSearch de API 33 no cambian.

### Media y Conscrypt públicos de Android 12 y 12L (perfiles opcionales)

`descarga-media-conscrypt-aosp12.sh 31|32 media|conscrypt <directorio-nuevo>`
fija las firmas y los archivos de atribución por versión. Media proviene de
`frameworks/base/apex/media/framework/api/current.txt` en las dos versiones
de Android 12; se conservan sus tres declaraciones de licencia heredada y
el `NOTICE` original. Conscrypt se limita al archivo público
`external/conscrypt/api/public/current.txt` y conserva su `Android.bp`,
`LICENSE`, `NOTICE` y textos de licencia de Harmony y Netty.

Pasa estos directorios a `-media-aosp` y `-conscrypt-aosp` respectivamente.
`pruebas/MediaWitness.java` y `pruebas/Conscrypt12Witness.java` comprueban
compilación, no reproducción multimedia ni conexiones. No se añaden
constructores públicos sintéticos a las clases nuevas en estos niveles.
No se modifica el selector público ni se cambia la salida sin estas opciones.

### Conscrypt público de API 33 (perfil opcional)

`-conscrypt-aosp <directorio>` añade solo las dos clases públicas de
`android.net.ssl` declaradas por `conscrypt.module.public.api`. Los hashes y
rutas de las firmas y avisos del tag exacto están en
`aosp/33-conscrypt.sha256` y `aosp/33-conscrypt.fuentes`.
No incluye implementación de TLS, y no altera el perfil sin la opción.

### Cierre de firmas públicas de Android 12 y 12L (perfiles opcionales)

`descarga-modulos-aosp12.sh 31|32 <directorio-nuevo>` obtiene las firmas
exactas de `ColorMatrix`, `StatsLog` y `RoleManager`, junto con sus
declaraciones de licencia y avisos originales. Pasa el directorio a
`-platform-modules-aosp`. La versión 33 mantiene su kit separado.

Con todos los perfiles de Android 12 y 12L activados, se cotejan contra
el inventario público de la versión todas las clases y los miembros
públicos/protegidos por nombre y descriptor JVM. El inventario oficial se
usa solo para comparar; no entra en el generador.

| API | Clases coincidentes | Firmas coincidentes | Firmas adicionales preexistentes |
|---|---:|---:|---:|
| 31 | 5.065 / 5.065 | 70.409 / 70.409 | 2.525 |
| 32 | 5.071 / 5.071 | 70.489 / 70.489 | 2.528 |

Estos módulos no añaden extras; la diferencia global del generador
existente se conserva y se enumera por separado. Esto no significa
equivalencia binaria, cobertura de toda la metadata de Java ni
funcionamiento de servicios o APIs durante la ejecución. El selector
de Studio, el JAR predeterminado y los recursos no cambian.

Con dos informes de `-audit-json` del mismo nivel, antes y después
de activar este kit, se puede verificar el cierre y las diferencias.
`--jars` también comprueba que las entradas previas conserven sus bytes.

```sh
python3 tools/androidjar/verifica-cierre-aosp12.py 31 antes.json despues.json
```

### Módulos públicos de plataforma API 33

`-platform-modules-aosp <directorio>` incorpora seis declaraciones públicas
desde sus archivos originales de Graphics, StatsD, Permission, SDK Extensions,
AdServices y SDK Sandbox. Requiere las firmas, definiciones de compilación y
avisos exactos inventariados en `aosp/33-platform-modules.fuentes` y
`aosp/33-platform-modules.sha256`. No altera la ruta predeterminada y no
implementa ni habilita servicios del sistema.

### Recursos compilables, no recursos de ejecución

La auditoría del `resources.arsc` generado contrasta cada ID explícito,
tipo y nombre del `public.xml` de su etiqueta:

```sh
python tools/androidjar/audita-recursos.py "$TMP/aosp-29/public-final.xml" "$TMP/dist-29/android-stub-29.jar"
```

| API | IDs públicos explícitos iguales | IDs no explícitos | Atributos con formato o enum/flags | Estilos sin valor |
| --- | --- | --- | --- | --- |
| 28 | 2.506 / 2.506 | 742 | 1.380 | 738 |
| 29 | 2.563 / 2.563 | 760 | 1.414 | 741 |
| 30 | 2.594 / 2.594 | 772 | 1.430 | 741 |

En los tres casos solo hay la configuración por defecto para cada tipo,
sin variantes por idioma, densidad, orientación, modo nocturno ni versión.
No se guardan strings del framework, padres o bolsas de estilos/temas, ni
enlaces de alias como valores de referencia; los IDs de esos tipos son
marcadores. Los atributos conservan metadatos de enlace de formato y
enum/flags, no la implementación Android. No se han copiado layouts,
drawables ni otros recursos ejecutables.

### Experimento de herencia de estilos en API 29

El perfil opcional no reemplaza el JAR normal. Utiliza el `styles.xml` base
de `frameworks/base` en `android-10.0.0_r1`, cuyo encabezado declara
Apache-2.0 y atribución de AOSP, junto al inventario de IDs público ya
fijado. La atribución y licencia se conservan en el JAR; el XML original
no se empaqueta. Un XML adulterado o una API distinta se rechazan.

```sh
tag=android-10.0.0_r1
curl -fLsS "https://android.googlesource.com/platform/frameworks/base/+/refs/tags/$tag/core/res/res/values/styles.xml?format=TEXT" |
  base64 -d > "$TMP/styles-29.xml"
go -C tools/androidjar run . -api 29 -tag "$tag" -in "$TMP/aosp-29" \
  -out "$TMP/estilos-29" -estilos-aosp "$TMP/styles-29.xml"
python tools/androidjar/audita-recursos.py "$TMP/aosp-29/public-final.xml" "$TMP/estilos-29/android-stub-29.jar" --estilos
```

La proyección confirma los 2.563 IDs públicos de API 29 y proyecta 31 bolsas desde
`styles.xml`: admite booleanos, referencias públicas a recursos/atributos,
dimensiones positivas enteras `dp`/`dip`/`sp` y flags definidos para el
atributo en los XML fijados. Conserva la arista
`Widget.ActionBar.TabBar` (`0x010300f4`) → `Widget` (`0x01030012`);
la bolsa del padre registra `textAppearance` (`0x01010034`) con tipo
referencia a atributo y el mismo ID de destino, tal como lo pide el XML.
Los estilos con un ítem no soportado, atributos privados o un padre que
no se pueda proyectar se dejan como estaban. No se
añaden configuraciones alternas, valores de recursos de ejecución ni alias
escalares.

`TextAppearance.Inverse` conserva su padre `TextAppearance` y la
bolsa del padre registra `16sp` como dimensión `0x1002`, `textStyle=normal`
como flags `0` y `textColor` como referencia a `textColorPrimary`.
Se puede combinar con la fuente base `themes_material.xml` de la misma
etiqueta y licencia:

```sh
curl -fLsS "https://android.googlesource.com/platform/frameworks/base/+/refs/tags/$tag/core/res/res/values/themes_material.xml?format=TEXT" |
  base64 -d > "$TMP/temas-material-29.xml"
go -C tools/androidjar run . -api 29 -tag "$tag" -in "$TMP/aosp-29" \
  -out "$TMP/estilos-y-temas-29" -estilos-aosp "$TMP/styles-29.xml" \
  -temas-material-aosp "$TMP/temas-material-29.xml"
```

Su SHA-256 fijado es `765dba50b1c5ce317443df63590acaf32856c26ccd83a28f10b71f04f1337c05`.
Agrega la cadena pública `ThemeOverlay.Material` → `ThemeOverlay`;
son dos bolsas sin valores propios en la fuente. Con ambos XML la auditoría
encuentra 33 bolsas y 708 estilos sin valor, con los mismos 2.563 IDs
públicos y sin configuraciones alternativas. El JAR habitual no cambia.

Un APK de Studio/WASM de la plantilla Hola, con ese estilo y el
`android:theme` de Material en su `LinearLayout`, compiló y verificó su firma en Chromium. Su XML binario
retuvo ambos IDs públicos exactos con tipo referencia y conservó el estilo propio
del `TextView`. No se probó la apariencia o la ejecución en Android, ni
se afirma que el compilador use esas bolsas para renderizar.

## Uso local

```sh
go -C tools/androidjar run . \
  -in "$TMP/aosp" -out "$TMP/dist" -api 34 \
  -tag android-14.0.0_r75 \
  -notice "$TMP/aosp/NOTICE-frameworks-base" -license tools/androidjar/LICENSE
```

`-only` acepta una lista de clases separadas por comas. Con las 15 clases que
usan las plantillas del studio el jar baja a unos 105 KB; sin `-only` se
generan todas las clases públicas (varios MB).

## Diseño

- `api.go`: lee Metalava 2.0 y la sintaxis Doclava fijada, incluida la marca
  `deprecated` antes de nombres de clases y tipos de miembros. La marca no
  altera el descriptor JVM y no se promete emitir el atributo de obsolescencia.
  Resuelve clases anidadas a `Outer$Inner`
  y borra los parámetros de tipo de los métodos a su cota.
- `classfile.go`: escribe un ClassFile con pool, campos, `ConstantValue` y
  métodos sin `Code` (marcados `native`). Los constructores llevan un `Code`
  mínimo para que `apkc` resuelva el `<init>` del padre.
- `arsc.go`: escribe un `resources.arsc` con el paquete `android`, los 23
  nombres de tipo y los ids de `public-final.xml`. Añade ids sintéticos para
  los nombres de enum/flags que no son públicos, porque el enlazador los
  necesita para resolver `gravity="center"` sin escribir el id en el APK.

## Límites

- Solo API pública: no hay `@hide`, `@SystemApi`, `@TestApi` ni recursos de
  producto.
- Las firmas genéricas de clase no se conservan; los descriptores se borran a
  su cota, que es lo que necesita `apkc compile`.
- El `resources.arsc` es mínimo: una configuración por tipo, sin el pool global
  de valores.


## Informe reproducible de cobertura (solo lectura)

`informe-cobertura.py` (Python 3.11+) cruza un JAR propio, un inventario
Metalava público y el XML de IDs públicos de la API. Requiere los tres
SHA-256 esperados y la procedencia que genera `androidjar`; no descarga
ni instala nada. Comprueba que la API, la etiqueta de origen y el hash
del XML figuren en esa procedencia. La etiqueta del oráculo es metadato
explícito: un archivo de firmas no permite deducir por sí solo la versión.
El informe JSON registra los hashes, no copia sus entradas, e incluye
conteos de clases y descriptores declarados por paquete, coincidencia de
ID/tipo/nombre por tipo de recurso y límites de la tabla emitida.

```sh
python tools/androidjar/informe-cobertura.py \
  --api 33 --perfil normal \
  --tag-fuentes android-13.0.0_r1 --tag-oraculo android-14.0.0_r75 \
  --procedencia "$DIST/PROCEDENCIA.md" \
  --oraculo "$FIRMA_PUBLICA" --oraculo-sha256 "$SHA_FIRMA_PUBLICA" \
  --public-xml "$PUBLIC_XML" --public-xml-sha256 "$SHA_PUBLIC_XML" \
  --jar "$DIST/android-stub-33.jar" --jar-sha256 "$SHA_JAR"
```

Si solo hacen falta firmas, `go -C tools/androidjar run . -audit-json
-audit-api … -audit-jar …` entrega los mismos totales y desglose sin
examinar recursos. Los descriptores exclusivos del JAR se cuentan como
tales; la cifra no identifica APIs privadas ni justifica soporte. El
informe tampoco valida herencia, modificadores exactos, tipos genéricos,
valores efectivos de recursos o ejecución Android.

## Respaldo de código fuente

El ref `respaldo/androidjar-propio-fuentes-2026-12-16` solo corre pruebas
unitarias sin dependencias de red del módulo. No descarga ni guarda
inventarios AOSP, no genera JARs de plataforma y no publica artifacts, SDKs
ni releases. Los manifiestos versionados contienen rutas y hashes, no las
firmas originales. No se activa nada en Studio o Pages.

### Proyección optativa de métodos NFC para API 28

Para compilar llamadas directas a los diez tipos NFC concretos de Android 9,
usa el perfil `-nfc-inherited-aosp /ruta/a/nfc`. El directorio contiene exactamente
las fuentes fijadas en `aosp/28-nfc-inherited.sha256`. Se obtienen de
`frameworks/base`, revisión `6549309f6c473b792ec62d1aebadec62bcf07827`,
carpeta `core/java/android/nfc/tech`. El script `descarga-nfc-aosp28.sh` prepara ese
directorio con huellas verificadas. El generador deja
constancia de la revisión y los hashes en `PROCEDENCIA.md`.

Restablece cuatro declaraciones públicas heredadas por cada clase concreta:
`getTag`, `isConnected`, `connect` y `close`. Las últimas dos conservan
`throws IOException` en esas clases, no en otros tipos. No se incorpora la
clase interna ni una implementación de NFC. La salida predeterminada no cambia.
`pruebas/NFC28.java` es un testigo de compilación con JDK 17 y `--release 8`.

### Proyección optativa de texto para API 28

Prepara las fuentes Apache fijadas con `descarga-text-aosp28.sh /ruta/nueva`
y activa `-text-inherited-aosp /ruta/nueva`. El perfil conserva las firmas
públicas heredadas de `SpannableString` y `SpannedString`, y el tipo genérico
de `getSpans` tanto en ambas clases como en `Spanned`. No emite la clase base
interna ni su implementación. Puede combinarse con el perfil NFC.

Incluye `SpannedString.toString()` porque está en la clase base de AOSP,
aunque el inventario de comparación lo trate como heredado. El testigo
`pruebas/Spans28.java` verifica llamadas directas y asignación a `String[]`.

### ICU opcional para API 32

`descarga-icu-aosp32.sh /ruta/icu32` obtiene las declaraciones públicas y los
avisos originales de AOSP Android 12L. Activa `-icu-aosp /ruta/icu32` con
`-api 32 -tag android-12.1.0_r1`. El perfil conserva el NOTICE original de ICU;
no incorpora su implementación, datos Unicode o un SDK de Google.
`pruebas/ICU32.java` comprueba resolución de DateFormat, NumberFormatter y ULocale.

### API 32: firmas públicas de Wi-Fi (perfil opcional)

Con las entradas versionadas de Android 12L ya preparadas en `$BASE`:

```sh
bash tools/androidjar/descarga-wifi-aosp32.sh "$TMP/wifi-32"
go -C tools/androidjar run . -api 32 -tag android-12.1.0_r1 \
  -in "$BASE" -wifi-aosp "$TMP/wifi-32" -out "$TMP/jar-wifi-32"
```

Se puede combinar con `-icu-aosp`. El perfil conserva los archivos de
atribución fijados por hash; no incluye SDK ni código operativo de Wi-Fi.
La API pública de Wi-Fi agrega 96 clases y 1048 declaraciones al resultado.
`WifiInfo.getDetailedStateOf` queda explícitamente omitido mientras no se
resuelva `NetworkInfo.DetailedState` con la fuente pública de Connectivity de
la misma versión. Con ICU, la auditoría de nombres y descriptores verifica
4866 de 5071 clases y 69052 de 70489 miembros públicos. El SDK 32 sigue parcial.

### API 31: perfiles de ICU y Wi-Fi de Android 12

Para combinar ambos, usa las entradas de API 31 preparadas con
`descarga-aosp-anterior.sh 31` (no las de API 32), junto con lo que descargan
`descarga-icu-aosp31.sh` y `descarga-wifi-aosp31.sh`. Pasa las salidas de estos
dos scripts a `-icu-aosp` y `-wifi-aosp`. Las declaraciones y los avisos de los
dos módulos coinciden byte por byte con los de Android 12L, pero se fijan y
atribuyen a sus respectivos commits de Android 12. Se conserva la omisión
explícita del retorno anidado de Connectivity. Este perfil es para
compilación, no incluye una implementación de ICU ni de Wi-Fi.

### API 34 y 35: ICU público opcional

Descarga el perfil con `bash tools/androidjar/descarga-icu-aosp-actual.sh API DIR`
y pasa `DIR` a `-icu-aosp`. En 34 se usa el módulo de lanzamiento de Android 14
con su NOTICE completo aunque la base sea 14 r75: la revisión tardía del módulo
declara clases posteriores fuera del SDK 34 congelado. En 35, el aviso original
de ICU es LICENSE y se conserva completo, incluido Unicode License V3.

Los perfiles reconstruidos contienen las 205 clases y 4,432 declaraciones públicas
de ICU de API 34, y las 214 clases y 4,527 declaraciones públicas de API 35,
medidas por nombres y descriptores. No incluyen ni distribuyen bibliotecas
originales. La auditoría completa del JAR sigue mostrando brechas fuera de ICU.

### API 34 y 35: HealthFitness público opcional

`descarga-health-aosp-actual.sh API DIR` descarga únicamente la API pública
del módulo de lanzamiento de HealthFitness, la declaración Soong de la
licencia Android-Apache-2.0 y su texto originales, y el inventario de API
pública AOSP congelado para ese nivel. Las revisiones y los SHA-256 están
fijados en `aosp/{34,35}-health.{fuentes,sha256}`. El inventario congelado solo
limita las declaraciones que se aceptan: no aporta clases ni miembros al
generador y no se incluye en el JAR. Tampoco se incluyen JAR de Google,
servicios de Health Connect ni datos de usuarios.

```sh
bash tools/androidjar/descarga-health-aosp-actual.sh 34 "$TMP/health34"
go -C tools/androidjar run . -api 34 -tag android-14.0.0_r75 \
  -in "$TMP/aosp34" -icu-aosp "$TMP/icu34" -health-aosp "$TMP/health34" \
  -out "$TMP/con-health34"
```

El perfil puede usarse sin ICU. Este cuadro compara contra la base con
ICU; no mide ejecución, recursos, genéricos completos ni paridad con el
SDK. `verifica-health-aosp.py` exige también que cada entrada anterior
del ZIP conserve su contenido y que no aparezca ninguna entrada de oráculo.

| API | Clases coincidentes | Descriptores coincidentes | Clases/descriptores que faltan | Clases/descriptores extra, todos de la base |
| --- | ---: | ---: | ---: | ---: |
| 34 | 5.366 / 5.716 (+153) | 75.164 / 78.216 (+802) | 350 / 3.052 | 116 / 5.223 |
| 35 | 5.391 / 5.972 (+182) | 75.974 / 81.183 (+925) | 581 / 5.209 | 25 / 3.227 |

`pruebas/HealthPublicWitness.java` comprueba compilación de pasos e
inserción de registros en ambos niveles; el receptor se usa sin
parametrización porque el stub base de `OutcomeReceiver` no conserva
esa firma genérica. `pruebas/HealthPublic35Witness.java` compila en 35
y no en 34. Esto no cambia la configuración ni la publicación de Studio.

### API 35: Wi-Fi público opcional

`descarga-wifi-aosp35.sh 35 DIR` fija por revisión y SHA-256 el
`framework/api/current.txt` público de `packages/modules/Wifi` de Android 15,
su declaración de licencia Android-Apache-2.0, la definición Soong y su
texto originales. El inventario público congelado de API 35 solo actúa
como filtro: el generador nunca toma declaraciones de él ni lo empaqueta.
El perfil no incluye código ni servicios de Wi-Fi.

```sh
bash tools/androidjar/descarga-wifi-aosp35.sh 35 "$TMP/wifi35"
go -C tools/androidjar run . -api 35 -tag android-15.0.0_r1 \
  -in "$TMP/aosp35" -wifi35-aosp "$TMP/wifi35" -out "$TMP/con-wifi35"
```

Emite las 114 clases públicas de Wi-Fi del inventario congelado y 1.238
de sus 1.465 descriptores declarados públicos/protegidos; los otros 227
no se inventan. Sumado a ICU y HealthFitness, el total sube a 5.505/5.972
clases y 77.212/81.183 descriptores coincidentes. Quedan 467 clases y 3.971
descriptores ausentes en el conjunto y lo mismo fuera del inventario que
ya existía (25 clases y 3.227 miembros). No es una garantía de genéricos,
flags, recursos o ejecución.

`verifica-modulo-publico.py --perfil wifi35 35 BASE.json PERFIL.json BASE.jar
PERFIL.jar` comprueba esas adiciones sin modificar ninguna entrada del
JAR de base. `pruebas/Wifi35Witness.java` usa Wi-Fi 7, roaming, Wi-Fi Aware
y Wi-Fi Direct; compila con el nuevo perfil, pero no con el JAR previo
de 35 ni, por la constante de cancelación de WifiP2pManager, con el JAR
propio de 34. El perfil no cambia el Wi-Fi anterior de API 31–34, las
salidas predeterminadas ni la configuración de Studio.

### API 34: Connectivity público opcional

`descarga-connectivity-aosp34.sh 34 DIR` fija las firmas públicas de
`framework` y `framework-t` del módulo Connectivity AOSP en
`android-14.0.0_r75`. Conserva las dos declaraciones
`Android-Apache-2.0`, la definición Soong y su texto original. El
inventario público AOSP congelado para 34 solo filtra los nombres y
firmas; no genera clases ni se incluye en el resultado. No se incluyen
la implementación de red, librerías nativas ni servicios.

```sh
bash tools/androidjar/descarga-connectivity-aosp34.sh 34 "$TMP/conn34"
go -C tools/androidjar run . -api 34 -tag android-14.0.0_r75 \
  -in "$TMP/aosp34" -connectivity34-aosp "$TMP/conn34" -out "$TMP/con-conn34"
```

Incluye 81 clases nuevas y 673 descriptores: 44/419 en `android.net`,
27/177 en `android.net.http`, 6/43 en `android.net.nsd` y 4/34 en
`android.app.usage`. Las clases nuevas aún tienen 145 descriptores del
inventario sin emitir; no se completan a partir del oráculo. Sumado a
ICU y HealthFitness, API 34 queda en 5.447/5.716 clases y 75.837/78.216
descriptores coincidentes: faltan 269 clases y 2.379 descriptores. Las
116 clases y 5.223 descriptores fuera del inventario ya existían; ninguna
entrada previa se modifica.

`verifica-modulo-publico.py --perfil conn34 34 BASE.json PERFIL.json
BASE.jar PERFIL.jar` verifica el resultado como ampliación. La prueba
`pruebas/Connectivity34Witness.java` compila llamadas a
ConnectivityManager, HttpEngine, NSD y NetworkStatsManager, y falla en
el JAR anterior del mismo nivel. No certifica ejecución, genéricos,
recursos ni equivalencia con el SDK; tampoco cambia Studio.

### API 27: proyección opcional de NFC y texto

`descarga-nfc-text-aosp27.sh 27 DIR` obtiene solo los ficheros Java
Apache-2.0 del `frameworks/base` de Android 8.1 fijado y el inventario
AOSP de API pública 27. Las rutas y hashes se registran en
`aosp/27-legacy27.{fuentes,sha256}`. Las firmas se leen de las
declaraciones públicas de las clases base de NFC y texto; el inventario
congelado únicamente autoriza los miembros a proyectar en cada subclase.
No se incorpora código de esas clases ni se empaqueta el inventario;
se conserva el NOTICE original de frameworks/base del JAR.

```sh
bash tools/androidjar/descarga-nfc-text-aosp27.sh 27 "$TMP/nfc-text27"
go -C tools/androidjar run . -api 27 -tag android-8.1.0_r1 \
  -in "$TMP/aosp27" -nfc-text-aosp27 "$TMP/nfc-text27" -out "$TMP/con-nfc-text27"
```

Añade 40 declaraciones públicas NFC y 17 de texto. El atributo genérico
de `Spanned.getSpans` y el de las clases concretas conservan
`Class<T>` y `T[]`; las excepciones comprobadas de NFC proceden del mismo
código fuente fijado. El recuento es 4.192/4.192 nombres públicos y
58.878/58.952 descriptores (74 ausentes); sin sumar extras a los nueve
nombres y 2.619 descriptores auxiliares del JAR anterior.
`verifica-nfc-text-aosp27.py BASE.json PERFIL.json BASE.jar PERFIL.jar`
verifica que solo cambian las diez clases NFC y tres de texto, y
`pruebas/NFC28.java` y `pruebas/Spans28.java` también verifican este
perfil de 27 con javac. No certifica ejecución ni cambia la salida
predeterminada o el perfil API 28 ni cuál JAR admite Studio.

### API 27 y 28: anotaciones de Lint opcionales

`descarga-annotations-aosp.sh API DIR` fija las fuentes Apache-2.0 de
`android.annotation.SuppressLint` y `TargetApi` por revisión de
`frameworks/base` y SHA-256, además del inventario público AOSP del mismo
nivel. La opción `-annotations-aosp DIR` solo se admite para 27 y 28,
y puede combinarse con los perfiles históricos NFC y texto. Por ejemplo:

```sh
bash tools/androidjar/descarga-annotations-aosp.sh 28 "$TMP/annotations28"
go -C tools/androidjar run . -api 28 -tag android-9.0.0_r1 \
  -in "$TMP/aosp28" -annotations-aosp "$TMP/annotations28" \
  -out "$TMP/con-annotations28"
```

El perfil devuelve a ambas su tipo anotación, su elemento requerido
`value`, sus destinos y su retención `CLASS`. No tenían valores
predeterminados ni firmas genéricas en la fuente. No se emite el
constructor sintético que antes tenían los dos marcadores de Doclava.
Ninguna otra entrada ZIP se modifica, incluido el NOTICE original de
frameworks/base. No hay datos de un SDK de Google en el proceso.

En conjunto con NFC/texto, API 27 pasa a 58.880/58.952 descriptores
(72 ausentes), y API 28 a 60.794/60.868 (74 ausentes). No cambia el JAR
predeterminado ni los JAR aceptados por Studio. No representa soporte
para todas las anotaciones, paridad de metadatos Java ni ejecución.

`pruebas/LintAnnotationsWitness.java` verifica el uso de ambas en javac;
también se contrasta el consumidor con la compilación directa de las
fuentes AOSP, incluido `RuntimeInvisibleAnnotations` para retención
`CLASS`. La verificación rechaza un uso de `TargetApi` en un parámetro
o una anotación sin su elemento requerido.

### API 27 y 28: anotaciones opcionales de ViewDebug

`descarga-viewdebug-aosp.sh API DIR` prepara la fuente Apache-2.0
`frameworks/base/core/java/android/view/ViewDebug.java`, fijada al nivel,
y el inventario público AOSP congelado del mismo nivel. Pasa
`-viewdebug-aosp DIR` al generador. El inventario comprueba la fuente;
no se copia ni aporta implementaciones. Se conservan los avisos originales.

El perfil restaura las cuatro anotaciones públicas anidadas:
`ExportedProperty`, `CapturedViewProperty`, `IntToString` y
`FlagToString`. Lee 16 elementos de la fuente y conserva destinos,
retención `RUNTIME`, elementos requeridos y predeterminados booleanos,
de texto vacío y de lista vacía. Elimina cuatro constructores ficticios.
Solo cambian esas cuatro clases y los indicadores en la tabla
`InnerClasses` de `ViewDebug`; no se construyen los métodos privados.

Con las proyecciones anteriores de NFC/texto y Lint, quedan 56
descriptores pendientes en API 27 y 58 en API 28. Esto no cambia las
salidas predeterminadas ni las admitidas por Studio. El testigo
`pruebas/ViewDebugAnnotationsWitness.java` verifica la compilación y
la reflexión JVM; la compilación directa de las declaraciones AOSP
produce el mismo consumidor. No se prueba el funcionamiento del
servicio de depuración de vistas de Android.

### Control de cobertura explícito para CI

Partiendo de un inventario público Metalava **del mismo nivel** y un JAR
generado localmente, el auditor puede dejar un registro reproducible de
lo que falta y terminar con código distinto de cero:

```sh
androidjar -audit-api android-public.txt -audit-jar android-stub.jar \
  -audit-json -audit-detalle -audit-exigir > cobertura.json
```

El JSON conserva los totales por paquete e incluye, bajo `detalle`, las
clases ausentes y los miembros faltantes de clases presentes, ambos
ordenados. No repite los miembros de una clase ausente en la segunda
lista. La salida JSON se escribe antes de señalar que no se alcanzó la
cobertura exigida. Sin estas opciones no cambia la salida previa.

La exigencia es de **presencia de nombres y descriptores declarados**, no
de igualdad binaria o de compilación ni de ejecución. No verifica
constantes, herencia, genéricos, valores por defecto ni recursos. Las
entradas adicionales siguen contándose y no hacen fallar este control.

Para ampliar un perfil todavía incompleto sin perder firmas ya cubiertas,
compara con el JAR anterior usando el **mismo inventario fijado y del mismo nivel**:

```sh
androidjar -audit-api android-public.txt -audit-jar candidato.jar \
  -audit-jar-base anterior.jar -audit-json > diferencia.json
```

La comparación devuelve las clases y los descriptores concretos perdidos y
recuperados, en orden estable. Si desaparece una clase, también se enumeran
sus descriptores antes presentes; no se imputan los que ya faltaban. Una
ganancia en otra clase no compensa una pérdida aunque el total quede igual.
En caso de regresión se emite el JSON y después se sale con error. El control
ignora las entradas fuera del oráculo. No impone cobertura completa por sí
solo: `-audit-exigir` sigue siendo el control para esa condición.

### API 35: Connectivity público opcional

`descarga-connectivity-aosp35.sh 35 DIR` fija las firmas públicas de
framework-connectivity y framework-connectivity-t y su atribución.
Usa `-connectivity35-aosp DIR`. Añade 85 clases y 703 descriptores al
candidato de API 35 sin modificar entradas anteriores; no altera
`-connectivity34-aosp` ni pretende ejecutar servicios de red.
Ver [reproducción y controles](../../docs/evidencia/246-sdk-connectivity-35.md).

### API 34 y 35: MediaProvider público opcional

`descarga-mediaprovider-aosp-actual.sh API DIR` prepara las declaraciones
públicas y las atribuciones fijadas de MediaProvider. Pasa el directorio
a `-mediaprovider-actual-aosp DIR`. Recupera 37 clases y 112/114
descriptores en 34/35, sin modificar entradas del JAR anterior. No equivale
a un proveedor multimedia operativo, ni modifica el perfil de 31–33.
Ver [reproducción y controles](../../docs/evidencia/244-sdk-mediaprovider-34-35.md).

### API 34 y 35: framework-location público opcional

`descarga-location-aosp.sh API DIR` fija la superficie pública de ubicación
y la atribución original de frameworks/base; úsalo con `-location-aosp DIR`.
Recupera 40 clases y 479/482 descriptores en 34/35 sin alterar entradas
previas; 113 descriptores de la familia todavía faltan en ambos niveles.
Ver [reproducción y controles](../../docs/evidencia/245-sdk-location-34-35.md).

### API 27 y 28: TestTarget y TestTargetClass

`bash descarga-dalvik-annotations-aosp.sh API DIR` prepara las dos fuentes
de `libcore` Apache-2.0 y el inventario público de ese nivel. Añade
`-dalvik-annotations-aosp DIR` a los argumentos normales del generador.
El perfil restaura cuatro elementos públicos de `TestTarget` y
`TestTargetClass`, incluidos los valores predeterminados, `Class<?>`,
retención en ejecución, destinos y deprecación. Conserva `NOTICE-libcore`
y no incorpora código del SDK ni implementaciones de Android. Por diseño
no cambia el JAR si no se activa.

Con los demás perfiles iguales, verifica las dos únicas entradas
modificadas, el inventario de firmas, la compilación positiva/negativa y
los atributos del archivo de clase:

```sh
python3 verifica-dalvik-annotations-aosp.py ./androidjar \
  baseline/android-stub-27.jar candidate/android-stub-27.jar \
  DIR/dalvik-public-oracle.txt
```

La mejora medida con los perfiles anteriores de las mismas API es
58 896 → 58 900 de 58 952 descriptores (API 27) y
60 810 → 60 814 de 60 868 (API 28). No es una afirmación de paridad del SDK.

### API 27 y 28: firmas de StringBuilder y StringBuffer

`bash descarga-strings-aosp.sh API DIR` obtiene las fuentes fijadas de
`libcore/ojluni`, su `NOTICE` original y el inventario público del nivel.
Añade `-strings-aosp DIR` a los argumentos normales. El perfil opcional
proyecta únicamente las declaraciones faltantes que coinciden exactamente
entre el inventario y la fuente, incluida la superclase oculta
`AbstractStringBuilder` cuando corresponda. No se copia la implementación
OpenJDK ni se exponen miembros internos. Se conserva `NOTICE-libcore` y
se adjunta el `NOTICE-ojluni` upstream, con GPLv2 y excepción Classpath.

```sh
python3 verifica-strings-aosp.py 27 ./androidjar baseline.jar candidate.jar DIR
```

El verificador usa javac con **bootclasspath del JAR generado**, no las
clases que trae el JDK anfitrión. Comprueba un fallo previo real y su
corrección, el rechazo de un miembro interno y que las demás entradas
del JAR no cambien. Con los perfiles anteriores se cierran 21 firmas del
nivel 27 (58 921 / 58 952; quedan 31) y 15 del nivel 28
(60 829 / 60 868; quedan 39). Esta prueba no ejecuta código Android ni
garantiza compatibilidad de todo el SDK.

### RoleManager y SDK Runtime, API 34 y 35 (opcional)

`descarga-app-aosp.sh API DIR` recupera firmas públicas y licencias
AOSP fijadas de Permission y AdServices. Añadir `-app-aosp DIR`
al comando exacto del perfil anterior. Solo añade clases y descriptores
verificados; el oráculo solo limita los elementos, no genera contenido.

## Prueba del perfil nuevo

`verifica-modulo-publico.py --perfil app API BASE.json NUEVO.json BASE.jar NUEVO.jar`
verifica la cobertura y que no se modifique ninguna entrada previa.
Véanse testigos AppPublicWitness.java, App35Witness.java y
pruebas/negativas/AppFlagNegative.java, y §646 para las restricciones.

### AdServices, API 34 y 35 (opcional)

`descarga-adservices-aosp.sh API DIR` y `-adservices-aosp DIR` añaden
solo declaraciones públicas concordantes con el nivel fijado.
`verifica-modulo-publico.py --perfil adservices` audita su delta sin pérdida
ni cambios de entradas anteriores. En API35 OnDevicePersonalization
queda pendiente porque es otro módulo. [Evidencia §647](../../docs/evidencia/248-sdk-adservices-34-35.md).

### OnDevicePersonalization (API 35, opcional)

`descarga-odp-aosp35.sh 35 DIR`, añadir `-odp-aosp DIR` al candidato de
AdServices. Solo declaraciones concordantes y atribución AOSP; cero
implementación o servicios. `verifica-modulo-publico.py --perfil odp`
y [§648](../../docs/evidencia/249-sdk-odp-35.md) reproducen la cobertura;
no equivale a paridad del SDK.

### NFC público API 34 y 35 (opcional)

`descarga-nfc-actual-aosp.sh API DIR`, añadir `-nfc-actual-aosp DIR` al
candidato. Solo declaraciones de frameworks/base y atribución fijadas, sin
servicios ni hardware. Verificación `--perfil nfcactual` y [§649](../../docs/evidencia/250-sdk-nfc-34-35.md).

### Media público API 34 y 35 (opcional)

`descarga-media-actual-aosp.sh API DIRECTORIO` fija las declaraciones AOSP
de Media, licencias y oráculo de las APIs 34/35. Añadir
`-media-actual-aosp DIRECTORIO` a los perfiles anteriores. Solo se añaden
clases de android.media concordantes con el inventario público; no hay
implementación ni servicios ejecutables.

### PDF público API 35 (opcional)

`descarga-pdf35-aosp.sh 35 DIRECTORIO` fija las declaraciones de los
dos módulos PDF de MediaProvider y sus licencias. Añadir
`-pdf35-aosp DIRECTORIO` al candidato API35. No incluye motor PDF.

### Utilidades de plataforma API 34/35 (opcional)

`descarga-platform-actual-aosp.sh API DIRECTORIO` fija las declaraciones
de ColorMatrix, SdkExtensions y StatsLog y sus avisos. Añadir
`-platform-actual-aosp DIRECTORIO`. Solo stubs; no motor gráfico,
consultas a servicios ni registro de datos.

### Completar miembros declarativos Health y Location (API 34/35, opcional)

Sobre ambos perfiles fijados anteriores, añadir `-complete-health-location`.
Se conservan los miembros previamente emitidos y se añaden únicamente
declaraciones concordantes de las mismas fuentes AOSP después de resolver
tipos simples. No se implementan servicios, sensores ni acceso a datos.
El comportamiento sin la opción no cambia.

### Completar miembros declarativos MediaProvider (API 34/35, opcional)

Sobre el perfil MediaProvider fijado, añadir `-complete-mediaprovider`.
Añade coincidencias declarativas de la misma fuente pública normalizada
y no sustituye miembros anteriores. No se implementa ningún acceso a medios.

### Tipos públicos de plataforma (API 34/35, opcional)

`descarga-platform-types-aosp.sh API DIRECTORIO` obtiene las declaraciones
públicas fijadas de DeviceLock y, en API35, Profiling. Añadir
`-platform-types-aosp DIRECTORIO`. El perfil es declarativo, no implementa
operaciones ni servicios.

### Tipos declarativos adicionales API 34/35 (opcional)

`descarga-extra-api-types-aosp.sh API DIRECTORIO` fija firmas públicas
y avisos de IPsec y Conscrypt. Añadir `-extra-api-types-aosp DIRECTORIO`.
El resultado es un SDK de compilación, sin implementación de red.

### Completar miembros declarativos Connectivity y Wi-Fi (API 34/35, opcional)

Sobre los perfiles correspondientes fijados, añadir
`-complete-connectivity-wifi`. Se conservan miembros previos y se
añaden coincidencias de fuente pública tras resolver tipos. La opción
no implementa ni ejecuta servicios o redes.

### Corrección optativa de descriptor anidado API34

Con `-complete-connectivity-wifi` añadir `-repair-wifi34-nested`.
Corrige un descriptor JVM de retorno de tipo anidado demostrado tanto
por la fuente pública fijada como por el tipo real dentro del SDK.
Es una corrección explícita de una firma errónea, no una adición pura.

### Representación optativa de interfaces default/static

`-preserve-interface-code` conserva la semántica de compilación JVM
de los métodos default/static que constan en las declaraciones fuente.
Sus cuerpos mínimos fallan inmediatamente (no implementan la API).
Sin opción, se mantiene el JAR previo. Verificar la ampliación con
`verifica-interface-code.py BASE.jar CANDIDATO.jar`.

### Anotaciones Java estándar API27 (opcional)

`descarga-jdk-annotations27-aosp.sh 27 DIR` fija seis declaraciones
de libcore/ojluni y el aviso upstream. Añadir `-jdk-annotations27-aosp DIR`.
Recupera cuatro elementos de anotación y los metadatos fuente de las
seis clases, eliminando constructores artificiales. Sigue siendo un
SDK de compilación; no contiene implementación OpenJDK.

### Parámetro genérico de Class<T> API27 (opcional)

Con `-jdk-annotations27-aosp` añadir `-restore-class-typevar27`.
Restaura exclusivamente la firma de clase genérica de Class, respaldada
por la cabecera pública idéntica de fuente e inventario. Se mantiene
el resto de las declaraciones y no implica soporte genérico general.

Los perfiles `-jdk-annotations27-aosp` y `-restore-class-typevar27`
también admiten API28 con entradas propias de ese nivel. Se conservan
los nombres CLI anteriores. Usar `descarga-jdk-annotations27-aosp.sh 28 DIR`
para las fuentes Android 9.

### Proyecciones heredadas históricas API27/28

`descarga-proyecciones-legadas-aosp.sh API PERFIL DIR` fija las fuentes
de los perfiles `legacy-keyset`, `legacy-backup` y `legacy-websync`.
Sus opciones `-legacy-keyset-aosp DIR`, `-legacy-backup-aosp DIR` y
`-legacy-websync-aosp DIR` proyectan exclusivamente cuatro firmas
públicas heredadas y verificadas que no eran accesibles en javac
con el JAR previo. No se duplican firmas ya accesibles por herencia.
Los perfiles no contienen implementaciones ni acceso a datos.

Perfil opcional API27 `-flaky27-aosp DIR` recupera la anotación pública
FlakyTest desde legacy-test/ fijado (incluye destino, retención y valor
predeterminado). Reproducir fuentes con
`descarga-proyecciones-legadas-aosp.sh 27 flaky27 DIR`.
No ejecuta ni implementa pruebas.

### Piloto de forma enum (API34/35, opcional)

`descarga-enum-pilot-aosp.sh API DIR` reúne declaraciones Java y
oráculo públicos fijados. `-enum-shape-aosp DIR` corrige solo enums
del piloto cuyo código fuente demuestra constructor implícito y
constantes sin argumentos ni cuerpo propio. La forma incluye padre
Enum, flags, Signature extraída, valores/valueOf definidos por contrato
Java y constructor privado con parámetros implícitos y cuerpo inerte.
No modifica el modo normal ni se considera implementación de Java.
§671 documenta límites y pruebas; enum shape no se activa en catálogo.

`signaturemeta/project_enum_pilot.py` proyecta únicamente clases
regeneradas de bytes previos exactos sobre candidatos graph4 y conserva
metadata anterior de Collector y Comparable. `verify_enum_pilot.py`
contrasta metadatos con la referencia local SDK34 fijada, sin copiar
sus clases.

Extensión automática del piloto: `descarga-enum-pilot-aosp.sh API DIR enum-extra`
y `-enum-shape-extra-aosp DIR` junto a `-enum-shape-aosp DIR_PILOTO`.
El perfil enum-extra recorre los archivos Java del manifiesto fijo,
deriva package/owner público top-level desde fuente y aplica la misma
prueba sin constructor explícito/cuerpo de constantes. Los casos
divergentes se excluyen con motivo en registro, sin tocar otros enums.
`signaturemeta/project_enum_extra.py` proyecta únicamente las entradas
regeneradas verificadas sobre el candidato privado §671. Véase §672.
