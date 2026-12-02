# §506 — Resultado de `Handler.post` y cola lógica

Fecha de medición: 2026-12-01 (hora de Ciudad de México). Go 1.24.0.

El helper que programa `Handler.post` y `postDelayed` (también `View.post` y `postDelayed`) encolaba correctamente la tarea, pero devolvía `nil`. La API devuelve `boolean`: `true` cuando acepta el `Runnable`. AndroidX `HandlerDispatcher` usa ese valor al decidir si el despacho se aceptó. El helper ahora devuelve un booleano interno de aceptación; cada stub convierte ese resultado al `Z` de Dalvik. `ExecutorService.execute` sigue devolviendo `void`, aunque también use la cola lógica.

`TestHandlerPostDevuelveTrueAlEncolarRunnable` comprueba `true`, la identidad del `Runnable` y el instante de `post` y `postDelayed`; `TestElEjecutorEncolaElRunnable` cubre que el método `void` no cambie de retorno. Las pruebas focales pasan. La suite amplia
`go test ./... -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'` terminó
`ok github.com/ajinasokan/apkc 135.465s`; esas seis pruebas requieren `APKC_STUB_JAR`, `APK_FDROID` o `preview-post.json` ausentes. El build WASM tiene SHA-256
`8493a3a433f1440ccd37bfff0d603e6f15b490a4617722d93c24bbc10b922a34`; `cd studio && node prueba.js` da `prueba: todo en orden`.

Regresión de APKs reales con el CLI construido desde el cambio:

- Compose Navigation, dos pulsaciones: 179.687 pasos, tres nodos, cuatro DEX, 26 avisos, cinco diagnósticos y `error=null`; JSON SHA-256 `0e6a493bac81de86e0a0b2e66dfe929264730d3f8a7e7d34aa2ab6efe195ad7a`.
- Google On Demand, pulsación «Install all now»: 5.476 pasos, 18 nodos, 25 avisos, 11 diagnósticos y sin error; no aparece transición de instalación. JSON SHA-256 `fa9875089e265dbb66a26b4ca56bc88619c6557e2193ab512126f71aa2c2b4c3`.
- Watch: 6.039 pasos, un nodo, tres DEX, 25 avisos, 11 diagnósticos y el mismo fatal de coroutines de §505; JSON SHA-256 `6421870aebaf18f8a2b651e0630cde0ec2317a0e214e70ecd44ad6a5cc13ee7e`. El arreglo del retorno de `post` cierra un defecto de API, pero no explica este fallo.

La ejecución bajo ART, JNI y las bibliotecas `.so` no se midió. El editor Watch sigue sin pantalla representada; F0 permanece abierto.
