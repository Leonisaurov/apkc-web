# §503 — Enteros DEX con signo y tema AppCompat en un APK multidex

Fecha de medición: 2026-12-01. Go 1.24.0, SDK 34. Fixture `ondemand-universal.apk`,
SHA-256 `65de84771847765b9068e49ef6319d6224f8412f2564fd4694ac3dd60f58cd31`.

La ejecución real de esta APK reveló que AppCompat declara `MODE_NIGHT_UNSPECIFIED = -100` como
`VALUE_INT` DEX de un byte (`0x9c`). El lector conservaba el payload pero descartaba su ancho; al
convertirlo, `-100` se volvía `156`. `encodedField` ahora mantiene el ancho hasta la conversión y
extiende el signo para `byte`, `short`, `int` y `long`; `char` continúa siendo unsigned. `VALUE_BOOLEAN`
guarda su bit en `value_arg`, no en un payload: true se decodifica como true y se rechazan argumentos
2–7 inválidos. Los floats y doubles no cambian.

La misma APK contiene varios paquetes de recursos. El primero es `0x7c` (assets), pero el tema de la
app y sus estilos son `0x7f`. El manifiesto enlaza `AppTheme` (`0x7f0e0006`) con la cadena de padres
AppCompat. La cascada sigue padres presentes en la tabla por ID incluso cuando pertenecen a otro
paquete; los padres del framework ausentes de la tabla siguen fuera del modelo. El tema sintético
recibe el id que resolvió el manifiesto. `TypedArray.hasValue/getBoolean` consulta valores directos
del `AttributeSet` sembrado desde el AXML, su atributo `style`, el tema, un estilo explícito y los
defaults `defStyleAttr/defStyleRes` con precedencia de Android. El `AttributeSet` sintético ofrece
además `getAttributeBooleanValue`, `getAttributeIntValue`, `getAttributeResourceValue`,
`getAttributeValue` y `getStyleAttribute`. Boolean, entero, recurso y valor de texto se consultan por
namespace/nombre o por índice (`(IZ)Z`, `(II)I` y `(I)String`); una prueba AXML verifica además el
orden de atributos emitido por `aapt2`. Los getters tipados respetan el tipo compilado y el default;
`getAttributeValue` aplica `TypedValue.coerceToString` para enteros, referencias, booleanos, floats,
dimensiones, fracciones y colores si falta `raw`; el getter tipado no convierte un `TYPE_STRING` numérico
o booleano, y un índice inválido o un atributo `TYPE_NULL` sin `raw` lanza `IndexOutOfBoundsException`. Otros getters de `AttributeSet` y el ciclo de inflación completo siguen fuera. El tema elegido conserva el override del launcher
`activity-alias`; si el alias no declara tema, hereda el de la activity objetivo. El padding de
`ContentFrameLayout` mantiene un `Rect` en memoria para `Rect.set` y consultas geométricas comunes;
`Rect.set(null)` lanza NPE sin mutar el receptor. El campo ausente se siembra con un aviso de
aproximación, pues esta ruta de inflación no ejecuta el constructor Java de la vista.

```sh
. /workspace/.cache/apkc-env/env.sh
cd /workspace/apkc-web/apkc
go test -count=1 -run '^(TestValorEnteroEstaticoConservaAnchoCodificado|TestValorBooleanoEstaticoLeeValueArg|TestEncodedSignedStaticValuesSignExtendFromPayloadWidth|TestTypedArrayHasValueLeeAtributosDelEstiloReal|TestTypedArrayGetBooleanResuelveTemaYConservaElValorPorDefecto|TestTypedArrayPriorizaEstiloExplicitoYEstilosPorDefecto|TestTypedArrayUsaAtributosDirectosYStyleDelLayoutAXML|TestThemeSyntheticUsesManifestStyleFromResourceTable|TestContentFrameLayoutObtieneRectDePaddingYRectConservaSusLimites|TestValoresDeEstiloSiguePadresEnPaqueteDeModuloAAB|TestTemaDelManifiestoRespetaActivityAlias|TestAppCompatLayoutInflaterFactoryReflectionIsInMemory|TestComposeNavigationFixtureReal)$' .
go build -o /workspace/.cache/apkc-env/bin/apkc .
/workspace/.cache/apkc-env/bin/apkc preview /workspace/.cache/apkc-env/fixtures/ondemand-universal.apk > /workspace/.cache/apkc-env/evidence/ondemand-preview-503-final.json
/workspace/.cache/apkc-env/bin/apkc preview --pulsar 0x7f080045 /workspace/.cache/apkc-env/fixtures/ondemand-universal.apk > /workspace/.cache/apkc-env/evidence/ondemand-install-action-503-final.json
/workspace/.cache/apkc-env/bin/apkc preview --pulsar 0xfd000001 --pulsar 0xfd000002 /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk > /workspace/.cache/apkc-env/evidence/compose-navigation-preview-503-final.json
/workspace/.cache/apkc-env/bin/apkc preview /workspace/.cache/apkc-env/fixtures/watch-base-runtime.apk > /workspace/.cache/apkc-env/evidence/watch-base-runtime-preview-503-final.json
GOOS=js GOARCH=wasm go build -o /tmp/apkc-wasm-503-final.wasm .
```

Las pruebas focales pasan. El preview de On Demand termina `onCreate` sin `error`, carga 3 DEX,
publica 18 nodos y 12 listeners tras 5.476 pasos; no tiene bibliotecas nativas. Su JSON tiene SHA-256
`8308d0635ee07eac6a1fd66ccdf154ebd5ecbfa1038ad5df9204f7b24fd93510`. La pantalla muestra las
acciones Kotlin, Java, assets y native del sample. Quedan `aproximado=true`, 25 avisos y 18
diagnósticos, 13 de ellos de API sin soporte. También se pulsó «Install all now» (`0x7f080045`): el
listener fue entregado sin error, pero el modelo conservó los mismos 18 nodos y no mostró transición;
eso no demuestra que se instalara un dynamic feature. La salida de esa orden tiene SHA-256
`cd0be1581c359414d675b35927d53d4be11ec0f53170d308343761bce23361c2`.

Regresiones con los mismos comandos: la APK Compose de navegación sigue la ruta de dos pulsaciones,
termina en `Detalle 7`/`Volver` y conserva SHA-256
`8c69d7d591cb726986b2c2e8fc6d8c069e4ed1a9b007a389d3915f52fd9106bf` (179.856 pasos); mantiene 4 DEX,
4 `.so` inventariadas y no ejecutadas. La APK watch con 5 `.so` también conserva su resultado anterior:
3 DEX, 3.093 pasos, 1 nodo y corte en `androidx.fragment.app.s.onCreate` por campo nulo. Ese corte
sigue abierto, no es una prueba aprobada.

La suite focal AXML confirma ambas variantes de getters, el orden de atributos, los defaults, `TYPE_STRING`, la conversión textual de valores tipados y el error `TYPE_NULL`. La suite amplia `go test ./... -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'` terminó `ok github.com/ajinasokan/apkc 136.186s`; las seis pruebas excluidas requieren `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` ausentes. El build WASM terminó con SHA-256 `974980869143f4bcc85e601852aa4cc8dca0a147e829b0da6b6bfd8ce6b54e20`. La APK Compose conserva el SHA de salida `8c69d7d591cb726986b2c2e8fc6d8c069e4ed1a9b007a389d3915f52fd9106bf`; la watch conserva `ba6a4fb5ea0549fa2e283c319f47f010946a889994ddb5ba23bb34d35471ae14`, con el corte conocido de Fragment nulo. No se corrió ART, Android ni JNI; el inventario de `.so` no implica carga nativa. El AAB fuente de On Demand no está en este entorno, así que este fixture tampoco demuestra conversión directa de AAB.
