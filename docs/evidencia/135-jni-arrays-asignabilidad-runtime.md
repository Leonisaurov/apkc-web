# §534 — JNI valida la asignabilidad dinámica de arrays de referencias

Fecha: 2026-12-02. El guest conserva la clase de runtime de cada elemento de los arrays que crea y
usa descriptores JVM para validar `NewObjectArray` y `SetObjectArrayElement`. El host conecta esa
validación con `class_def` del DEX: se siguen superclases e interfaces implementadas. El guest
resuelve además la covarianza de arrays, incluidos arrays anidados, y los padres de arrays
`Object`, `Cloneable` y `Serializable`. Si falta metadata para decidir, se rechaza la operación en
vez de aceptar una escritura no demostrable. Una escritura rechazada no altera el elemento previo.

El test directo confirma `Child` en `Base[]` y `Marker[]`, rechaza una clase no relacionada sin
mutar `Base[]`, conserva la clase dinámica al leerlo y permite que `String[][]` entre en `Object[][]`.
La APK DEX/DSO integrada llama a `SetObjectArrayElement` desde ARM64 y DEX observa las escrituras de
`Child` en `Base[]` y `Marker[]`. Una segunda llamada intenta poner un `Object` en `String[]`; el
puente falla de forma cerrada y el test verifica que el slot sigue en `null`.

## Verificación

- `go test ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray)' -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -run 'TestGuestJNI(ObjectArray|NewObjectArray)' -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → la APK DEX/DSO pasa en Go nativo.
- El mismo test DEX/DSO pasa bajo WASM/Node.
- Suite raíz con las seis exclusiones por fixtures ausentes → `ok github.com/ajinasokan/apkc 143.542s`; `nativearm64` pasa en 0.043 s.
- WASM de producción: 19.931.999 bytes; SHA-256 `7fc0fbbaa0b3fa1beb3101e0756db81bc2aa70d08450e0104a584caf34c9f7f0`.
- APK fixture: 13.245 bytes; SHA-256 `e2a65818c74bda31c199cde9eb2704c418f0b7e95935b8faa7dc4f07ab873d22`. `libnative_object_array_store_fixture.so`: 4.928 bytes; SHA-256 `db8fce49da2eb38e72439ec03d6fbfb0a229bb64e504bb177afc06085db0d6e2`.
- Chromium con SDK 34: `prueba-pestana.js` termina **270/0**, 602 solicitudes del mismo origen y cero WebSockets. El worker ejecuta la APK ARM64, DEX confirma ambas escrituras, la actividad termina sin error y se verifica también el retorno `4.125` de §533.

Los intentos con clases presentes en el DEX respetan superclases e interfaces. Cuando una relación de
una clase externa no se puede determinar, la llamada JNI aborta con un error explícito y conserva el
array intacto. Aún no se instala una `ArrayStoreException` pendiente que el código nativo pueda
consultar con `ExceptionCheck` y propagar para que DEX la capture; tampoco se cubren todos los
contratos de arrays del runtime ART. Esto no certifica compatibilidad de todas las apps.
