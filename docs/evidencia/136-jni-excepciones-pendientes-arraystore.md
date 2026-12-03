# §535 — JNI deja pendiente `ArrayStoreException` y la entrega al DEX

Fecha: 2026-12-02. Una escritura de referencia incompatible en `NewObjectArray` o
`SetObjectArrayElement` ya no termina como error duro del CPU ARM64. El guest registra una excepción
JNI pendiente con clase y mensaje. `ExceptionCheck`, `ExceptionOccurred` y `ExceptionClear` consultan,
exponen y limpian ese estado; `Throw` y `ThrowNew` también quedan disponibles para la ruta probada.
La referencia de `ExceptionOccurred` conserva la clase `java/lang/ArrayStoreException` dentro del
frame local. El puente DEX consume la excepción al volver de la llamada nativa y la despacha por los
handlers `try/catch`; `ArrayStoreException` se conecta a `RuntimeException` en la jerarquía del
intérprete.

La APK DEX/DSO ARM64 realiza tres comprobaciones: el código nativo consulta y limpia la excepción con
`ExceptionCheck`/`ExceptionClear`, confirma que el slot incompatible sigue en `null`, y otra llamada
deja la excepción pendiente para que el `catch (ArrayStoreException)` de DEX la capture. El handler
imprime `ArrayStoreException caught by DEX`, marcador exigido como última línea por el runner de
Chromium. Un test directo del puente verifica también el tipo de excepción devuelto si no hay
handler. Los tests del guest comprueban `ExceptionOccurred`, `Throw`, `ThrowNew` y limpieza del
estado.

## Verificación

- `go test ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray|ExceptionPending)' -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray|ExceptionPending)' -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → la APK DEX/DSO pasa en Go nativo.
- El mismo test de APK DEX/DSO pasa bajo WASM/Node.
- Suite raíz con seis exclusiones por fixtures externas ausentes: `ok github.com/ajinasokan/apkc 137.487s`; `nativearm64` pasa en 0.064 s.
- WASM de producción materializado: 20.253.945 bytes; SHA-256 `3ace9414abddf713a8decd5771b2801d267f59743fa5535e222bdcd95c6d26df`.
- Recurso gzip del service worker: 5.005.931 bytes; SHA-256 `3e156938b39a97c133e321ea122bb30b1619c028c1d3d301e9a021ed6155f375`.
- APK fixture: 14.032 bytes; SHA-256 `7eece40404b441c93de00e9cd01c0b0066fb35601a142163e618d94629152526`.
- `libnative_object_array_store_fixture.so`: 4.928 bytes; SHA-256 `db8fce49da2eb38e72439ec03d6fbfb0a229bb64e504bb177afc06085db0d6e2`.
- `libnative_object_array_store_clear_fixture.so`: 4.928 bytes; SHA-256 `60497870f23359a3f0d3365dce776dc84be2ea909fa59b90cf9886c057b85a2e`.
- `studio/prueba-pestana.js` con Chromium y SDK 34 termina **270 comprobaciones bien, 0 mal**; la prueba ve 597 solicitudes del mismo origen y cero WebSockets. El worker Go/WASM carga la APK fixture con la DSO, verifica `4.125` y que la última línea es `ArrayStoreException caught by DEX`; la actividad termina sin error.

El APK se materializa desde la prueba de integración con `APKC_NATIVE_STRING_APK_OUT`; su hash se
verifica después de escribirlo. El WASM se construye desde los fuentes materializados de Studio.
Comandos usados en el módulo `apkc/`:

```sh
APKC_NATIVE_STRING_APK_OUT=/tmp/apkc-jni-pending-arraystore.apk \
  go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  go build -o /tmp/apkc-jni-pending-arraystore.wasm .
go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1
```

La corrida Chromium usa `studio/prueba-pestana.js`,
`APK_FIXTURE_NATIVE=/tmp/apkc-jni-pending-arraystore.apk`,
`APK_FIXTURE_NATIVE_EXPECTED='{"actividad":"prueba.nativefixture.NativeActivity","salida":["4.125","ArrayStoreException caught by DEX"],"biblioteca":"libnative_object_array_store_fixture.so"}'`,
`APKC_WASM=/tmp/apkc-jni-pending-arraystore.wasm`, SDK 34 y Chromium local. El runner comparte
`HOME=/workspace/.userhome`, `XDG_CACHE_HOME=/tmp/apkc-onboarding/tmp/cache` y
`PREFIX=/tmp/apkc-onboarding` con la sesión que generó este registro.

La cobertura corresponde a las excepciones pendientes de estas operaciones JNI y a `Throw`/`ThrowNew`
en sus tests focales. No implementa ni certifica toda la política JNI cuando ya existe una excepción
pendiente, constructores/stack traces/causas de Throwable, todas las excepciones de ART ni los errores
de cualquier función JNI. La resolución de jerarquías externas incompletas permanece de cierre
seguro y puede rechazar relaciones que ART resolvería.
