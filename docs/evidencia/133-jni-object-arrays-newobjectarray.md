# §532 — JNI crea y devuelve arrays de referencias

Fecha: 2026-12-02. Se implementa `JNIEnv.NewObjectArray` (slot 172). El guest valida la longitud,
resuelve el `jclass` componente, copia el elemento inicial en todos los índices y registra el array
como referencia local. `GetArrayLength`, `GetObjectArrayElement` y `SetObjectArrayElement` operan
sobre el objeto creado. Al volver de una función JNI, `Guest.ObjectArray` toma una copia conservando
el descriptor (`[Ljava/lang/String;`, por ejemplo) y las identidades de sus elementos; el intérprete
solo acepta el descriptor declarado por el método y crea un `arregloDalvik`. Los handles de String y
Bitmap repetidos se convierten una vez para que DEX conserve `if-eq` por identidad.

`TestGuestJNINewObjectArrayPreservesTypeElementsAndLocalLifetime` comprueba `String[2]` inicializado
con la misma referencia, longitud, identidad por `IsSameObject`, actualización a `null`, longitud
negativa, rechazo de componente incompatible y liberación al cerrar el frame local. La APK
DEX/DSO integrada añade `NativeBridge.createStringArray(String)`: la DSO ARM64 obtiene la clase del
String inicial, crea el array con la ranura JNI 172 y lo devuelve. DEX observa longitud `2` y que
ambos slots conservan la misma identidad (`1`). La misma prueba también mantiene la regresión de
arrays primitivos de §531.

## Verificación

- `go test ./nativearm64 -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → pasa en Go nativo.
- El mismo test DEX/DSO en WASM/Node → pasa.
- Suite raíz `go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1` → `ok github.com/ajinasokan/apkc 147.086s`; las seis exclusiones requieren fixtures externos ausentes.
- WASM de producción: 19.919.169 bytes; SHA-256 `f0bc6854435d3a58f161781dcd3ce85884cec5b1738a7697ce250c502210d614`.
- APK fixture: 11.967 bytes; SHA-256 `489299cc4ea9e8632d761ae357f1502b9a4edb66e1266a97d9b7e44f07bd996c`. `libnative_string_array_create_fixture.so`: 4.928 bytes; SHA-256 `f4cc42185035988278df7efb5c03a0581d410430af4fb6d158472c412b03064a`.
- Chromium con SDK 34 ejecuta el fixture dentro del worker aislado: 270 comprobaciones, 0 fallos; 602 peticiones del mismo origen y 0 WebSockets. La salida DEX termina en `2, 1` (longitud y comparación de identidad); actividad `prueba.nativefixture.NativeActivity`, `error: ""`.

Este tramo cubre arrays de referencias creados por `NewObjectArray` y la ruta de retorno para el
descriptor exacto. La comprobación de asignabilidad solo acepta el componente exacto o
`java/lang/Object` para el valor inicial; jerarquías de clases/interfaces, covarianza de retornos,
`ArrayStoreException`, arrays anidados inicializados desde arrays primitivos, excepciones JNI y
semántica ART completa siguen pendientes. No demuestra compatibilidad general de cualquier APK.
