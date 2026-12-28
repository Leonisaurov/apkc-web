# Evidencia I4 en Chromium y OPFS

## §643. Reutilización DEX por clase en la pestaña; medida de tiempo web pendiente

Medido el 2026-12-28 desde la raíz `d13e087b97b912c28921eebcf7fbd1942e6e6bfb`. El gitlink
declarado `studio` es `7333393a6403f2f892d7e98b2c530a37aef1ddbe`; su pin declarado de
`apkc-emulador` es `b3456a93d93017c60fc581d5456fe18ab90e57a6`. No compila el paquete: los tests
materializados `n5_virtualfs_test.go`, `n8_classloader_test.go` y `n9_assets_test.go` piden
`Readlink`, `InvokeJNIClassLoaderMethod` y `ReadJNIAsset`, ausentes de ese pin.

La cualificación que sigue usa una **composición aparte**, sin mover esos gitlinks: commit integrado
`6d7b6269b1b624a46d89f383ce590436468b9619`, extraído en un worktree detached y copiado byte a byte
con `cmp`, 51 ficheros `preview*.go`. El jar de prueba se generó localmente desde las fuentes
públicas AOSP `android-14.0.0_r75`, con el generador versionado `tools/androidjar`, y conserva
`NOTICE-frameworks-base` y la licencia Apache-2.0. SHA-256 de `android-stub-34.jar`:
`5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`.

Reproducción de la selección y materialización del override:

```sh
git -C studio/apkc-emulador fetch --no-tags origin 6d7b6269b1b624a46d89f383ce590436468b9619
git -C studio/apkc-emulador worktree add --detach /tmp/apkc-i4/emulador-6d7b \
  6d7b6269b1b624a46d89f383ce590436468b9619
set -- /tmp/apkc-i4/emulador-6d7b/preview*.go
test "$#" -eq 51
for f do cp "$f" "apkc/${f##*/}"; cmp "$f" "apkc/${f##*/}"; done
```

El jar se genera con los pasos de fuente fijada y el comando `go run` del trabajo `generar` en
`.github/workflows/android-jar.yml` (`AOSP_TAG=android-14.0.0_r75`, `-api 34`, `-tag` igual al
tag y `-only` de ese job); se guardan y se hashean todos los NOTICE y la licencia.

**Pruebas focales nativas y WASM.** Con Go 1.24.0 y
`APKC_ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar`:

```sh
go -C apkc test -count=1 \
  -run 'TestDexadoPorClaseReutilizaYNoCambiaUnByte|TestCacheDexCorruptaCaeAlDexadoCompleto' -v .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go -C apkc test -c -o /tmp/apkc-i4/i4.wasm .
```

Las dos pruebas pasan en nativo: con 3 clases, 6/9 `code_item` se reutilizan en la edición y el
cuerpo crecido; las tablas nuevas invalidan la caché (0/11); cada DEX coincide con el dexado limpio.
Los cinco casos de caché corrupta caen al dexado completo y también coinciden. El test WASM compiló
(SHA-256 `c13eceb20ac26c81e71c37dad3e7a025d32cefbc2948929b19b39bcbc5fe09a0`) y pasó los mismos
casos bajo Node con `shim/navegador-sim.js`; eso no es Chromium ni OPFS.

**Chromium/OPFS real.** Se añadió una aserción I4 a `studio/prueba-pestana.js` en el branch local
`test/i4-opfs-dexcache`. Con la fixture de Studio creada por `apkc create`, APK firmada por `apkc`
y jar local anterior, el gate real de Chromium reportó:

```sh
APKC_GOROOT=/tmp/go1.24.0/go GOROOT=/tmp/go1.24.0/go PREFIX=/tmp/apkc-i4/browser \
CHROME_BIN=/usr/bin/chromium STUDIO_SERVIDOR_PORT=18794 STUDIO_PORT=19348 \
APKC_WASM=/tmp/apkc-i4/apkc.wasm APK_EJEMPLO=/tmp/apkc-i4/project/build/app.apk \
KS_EJEMPLO=/tmp/apkc-i4/debug.keystore \
ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar \
node studio/prueba-pestana.js
```

- Edición de un método de `MainActivity`, sin añadir símbolos: **5/8 `code_item` reutilizados**.
- El hash de `resources.arsc` no cambió y las entradas completas de la APK editada coinciden con
  las de un build limpio del mismo árbol: 0 diferencias.
- Una clase nueva cambia las tablas: **0/10 reutilizados**.
- Tras corromper un byte de `build/dexcache.bin` en OPFS, el build muestra el aviso de fallback,
  acaba con código 0 y sus entradas coinciden con el build limpio: 0 diferencias.
- WASM de producción: SHA-256 `7421f95ec44d2bc8afc2b8d1a522d84c5958e3dd53288852f2a7e174a4161f6b`.
  APK fixture local: `368139952fd3b386b8b28e02422e73148132e0b4a2687e02801ac619f39ab3f8`.

El runner completo volvió a correr después del cambio del contador, en `/tmp/apkc-i4/chromium-i4-final2.log`.
Terminó **257 comprobaciones bien y 15 mal** (611 peticiones vistas, todas locales; cero WebSocket
externos). Las dos aserciones I4 pasaron: 5/8 reutilizados, recursos y entradas de APK iguales,
0/10 tras cambiar la tabla, y fallback por caché corrupta igual al build limpio. También pasaron
las pruebas nativas y WASM descritas arriba.

La aserción de ordenes permanece estricta, pero la expectativa temporal 9/5 no pasó. El detalle que
imprime el runner corta el arreglo de órdenes antes de mostrar los totales; por ello la salida no
permite certificar los conteos reales. El resto de fallos visibles en esta corrida son los gates de
jar/índice, estado e interacciones del emulador y cinco checks de locale; no los atribuyo a I4.
Hace falta instrumentar el resultado de conteo directamente y volver a verificarlo antes de
declarar el gate completo verde.

La corrida existente de 12c midió `apkc` frío 1413 ms y caliente 346 ms; el build completo fue
1204 ms (el caliente quedó un 71% por debajo del completo).
Esos tiempos son del incremental general y **no** son el tiempo de la edición por clase I4. El
tiempo comparable de esa edición y del build limpio no se imprimió ni se conserva; por eso I4 queda
pendiente de esa medición web y no se marca cerrada. El 100 → 45 ms sigue siendo la medición nativa
histórica sobre 244 clases, no un resultado del navegador.

El log literal de esta corrida está en `/tmp/apkc-i4/chromium-i4-final2.log` en este entorno.

**Gate focal reproducible de rendimiento I4.** `APKC_I4_PERF=1` ejecuta únicamente Chromium/OPFS
desde `studio/prueba-pestana.js`, sin recorrer la suite general. Genera 100 clases deterministas
alcanzables desde `MainActivity`; usa el WASM `7421f95ec44d2bc8afc2b8d1a522d84c5958e3dd53288852f2a7e174a4161f6b`
y el stub AOSP con el hash anterior. El comando usado fue:

```sh
APKC_I4_PERF=1 APKC_GOROOT=/tmp/go1.24.0/go GOROOT=/tmp/go1.24.0/go \
PREFIX=/tmp/apkc-i4/browser-perf2 CHROME_BIN=/usr/bin/chromium \
STUDIO_SERVIDOR_PORT=18797 STUDIO_PORT=19351 APKC_WASM=/tmp/apkc-i4/apkc.wasm \
APK_EJEMPLO=/tmp/apkc-i4/project/build/app.apk KS_EJEMPLO=/tmp/apkc-i4/debug.keystore \
ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar node studio/prueba-pestana.js
```

Cada repetición restablece el mismo método editado/no editado, genera caché incremental, mide
`performance.now()` y extrae exclusivamente la línea `[timing] dex go`; luego compara todos los
hashes de entradas del APK incremental con el build limpio del mismo árbol. Resultado del log
`/tmp/apkc-i4/chromium-i4-perf2.log`:

| Repetición | Reuso `code_item` | Dex incremental | Dex limpio | Total incremental | Total limpio | Entradas APK iguales |
|---|---:|---:|---:|---:|---:|---|
| 1 | 203/205 | 720 ms | 741 ms | 5383.3 ms | 4000.2 ms | sí |
| 2 | 203/205 | 1036 ms | 760 ms | 5851.9 ms | 3748.1 ms | sí |
| 3 | 203/205 | 1021 ms | 874 ms | 5572.4 ms | 3614.1 ms | sí |
| Mediana | — | **1021 ms** | **760 ms** | **5572.4 ms** | **3748.1 ms** | — |

La prueba negativa altera un byte de `build/dexcache.bin`: informa caché inconsistente, reutiliza
0/205 y el APK coincide entrada por entrada con el build limpio. El gate focal terminó con código
0. La reutilización y equivalencia quedan reproducidas, pero la compilación incremental fue más
lenta en mediana tanto en `dex go` como de extremo a extremo. I4 no cumple el objetivo de mejora
de tiempo para esta fixture/navegador. El runner normal conserva una aserción estricta de órdenes
que ahora informa conteos reales y lista completa; no se volvió a ejecutar la suite completa solo
para recopilar esa salida.

**Investigación de coste y orden.** El detalle `timeItDetail` separa lectura/parsing de `.class`,
carga/serialización de caché y ensamblado. Con el WASM instrumentado
`d8a32d881bc364d8f164cd4641601a4514efcbff1813b3bc37c1fc1875245e24`, en la fixture de 100 clases
la lectura/parsing dominó `dex go` (448–765 ms incremental y 550–669 ms limpio); carga y guardado
de caché quedaron entre 7 y 63 ms y ensamblar con reuse tomó 41–68 ms. Alternar el orden de pareja
(edit-first / clean-first / edit-first) dejó igual cada APK: los tres edits reutilizaron 203/205.
Medianas de esa tanda: `dex go` 676 ms incremental y 752 ms limpio; end-to-end 5029.3 ms y 4119.9
ms. El trabajo del dex mejora modestamente, pero no compensa el resto del build en esta fixture.

Se amplió luego el mismo gate a 244 clases alcanzables, aún dentro del límite del generador. Las
tres parejas con orden alternado conservaron igualdad entrada por entrada y reuse de 491/493.
Medianas: `dex go` 2770 ms incremental y 2811 ms limpio; end-to-end 14796.5 ms y 9602.6 ms.
La única pareja clean-first también quedó más lenta incremental (`dex go` 3511 vs 3229 ms).
La clase leída/parsing siguió dominando, 2453–3296 ms incremental y 1884–2930 ms limpio; la
carga/serialización de caché midió 19–45 ms y 27–71 ms en el edit. El overhead de integridad de
caché no es el coste dominante. No se halló un umbral de mejora end-to-end hasta 244 clases y no
se aplicó una optimización especulativa que saltara lectura o validación.

Logs literales: `/tmp/apkc-i4/chromium-i4-profile-detail.log` (100 clases) y
`/tmp/apkc-i4/chromium-i4-244b.log` (244 clases). Las pruebas nativas
`TestDexadoPorClaseReutilizaYNoCambiaUnByte` y `TestCacheDexCorruptaCaeAlDexadoCompleto` pasaron
con Go 1.24.0, API stub con SHA indicado arriba y la materialización exacta de los 51 `preview*.go`
del emulador integrado `6d7b6269b1b624a46d89f383ce590436468b9619`. El build WASM perfilado usó la
misma composición. El primer intento nativo con el gitlink declarado falló antes de testear por
los tres grupos de métodos ausentes descritos al principio; no se tocó ese pin.

**Separación de enumeración, lectura y decode/hash; captura final.** La última tanda instrumentada
se conserva en `/tmp/apkc-i4/chromium-i4-final-stage.log`, con WASM SHA-256
`b2ef4f91ef26ea18c50fc45ca2ce01028051668cfe33a49cf5377725099022aa`. La fixture tiene 248 `.class`
(244 sintéticas más la actividad y clases auxiliares), 73,192 bytes. En tres parejas alternadas,
reuse fue 491/493 y todas las entradas de cada APK incremental coincidieron con el build limpio.
Los tiempos por edit/clean fueron: pared 9164/7584 ms, 10654/6539 ms y 9508/7798 ms; `compile go`
6065/4256 ms, 7355/3914 ms y 6507/4096 ms; `dex go` 1728/2006 ms, 1836/1418 ms y 1580/2088 ms.
La caché corrupta advirtió el resumen inválido, cayó a 0/493 reuse y coincidió con el build limpio.

Dentro del dexado, `filepath.Walk` enumera/obtiene metadatos una vez por entrada; cada classfile
tiene una llamada `os.ReadFile`, sin una lectura extra explícita. La lectura y copia al buffer Go
por el FS síncrono del WASM tomó 1352–1574 ms; el decode más la huella SHA-1 tomó 10–19 ms; la
enumeración, 40–51 ms. La caché cargó en 17–32 ms y serializó/guardó en 33–49 ms. `fs-fragmento.js`
mantiene una copia en memoria de cada archivo ya espejado en OPFS, así que esos `read()` no vuelven
a abrir el handle OPFS por cada `os.ReadFile`: cruzan el syscall Go/WASM y copian de la memoria
espejada. No se observó parse duplicado ni lectura doble del classfile. Batching seguro requeriría
una API multiarchivo en el adaptador WASM y una ruta nativa equivalente; este slice no justifica
esa complejidad frente a 10–19 ms de decode/hash.

La demora grande fuera de I4 aparece en `compile go`: un cambio de un fuente invalida el atajo
`clasesAlDia` y el emisor vuelve a compilar el conjunto completo porque resuelve nombres entre
archivos. El full build no paga esa comparación y tiene menor compile-go. Evitar ese coste exige
un grafo de dependencias y recompilación Java incremental real; no se cambió la semántica de
compilación ni se atribuyó esa diferencia a I4. El código modificado aquí solo separa los timers
de enumerate/read/decode y conserva el orden y los mismos bytes parseados; no se presenta como
optimización de rendimiento.
