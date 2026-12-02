# §505 — Atomic field updaters de Kotlin coroutines

Fecha de medición: 2026-12-01 (hora de Ciudad de México). Go 1.24.0. La APK Watch mantiene SHA-256
`cf6840512ff4394d4d58b59cfaad3733c4f802525308e96707bdf1dd83e7db81`.

La lectura de `AtomicReferenceFieldUpdater.newUpdater(Class, Class, String)` confundía la clase
dueña con el tipo declarado del campo. El actualizador ahora conserva por separado ambos
descriptores y el nombre del campo. También modela `AtomicIntegerFieldUpdater` y completa los
operadores de incremento/decremento y suma de `AtomicIntegerFieldUpdater`/`AtomicLongFieldUpdater`,
incluidos el valor inicial cero y el ancho del resultado. `TestAtomicFieldUpdatersUsanTipoRealDelCampo`
verifica un CAS sobre un campo de una superclase y los caminos int/long; `TestAtomicUpdaterSinGuard`
conserva null para una referencia atómica aún no escrita.

Diez pruebas focales pasan, incluidas las rutas añadidas para Watch en §504. La suite amplia
`go test ./... -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'` terminó
`ok github.com/ajinasokan/apkc 133.895s`; seis pruebas que requieren `APKC_STUB_JAR`, `APK_FDROID`
o `preview-post.json` ausentes quedan excluidas. El build WASM tiene SHA-256
`019de506b67036cd03f66171fb4725a34d2ef57b1b380d527003bbaaa26d7798`; `cd studio && node
prueba.js` termina con `prueba: todo en orden`.

Regresión de APKs reales con el binario de este cambio:

- Compose Navigation, dos pulsaciones: `error=null`, 179.687 pasos, `Detalle 7`/`Volver`, cuatro
  DEX, 26 avisos; salida JSON SHA-256
  `0e6a493bac81de86e0a0b2e66dfe929264730d3f8a7e7d34aa2ab6efe195ad7a`.
- On Demand, con pulsación «Install all now»: `error=null`, 5.476 pasos y 18 nodos, sin transición
  de instalación observable; salida JSON SHA-256
  `fa9875089e265dbb66a26b4ca56bc88619c6557e2193ab512126f71aa2c2b4c3`.
- Watch conserva 6.039 pasos y un nodo, y falla en el mismo punto con doble finalización de `Job`
  (`t7.l1` completado normalmente y luego con `t7.q`). La corrección de updaters no explica esa
  falla. Salida JSON SHA-256
  `6421870aebaf18f8a2b651e0630cde0ec2317a0e214e70ecd44ad6a5cc13ee7e`.

Este cambio arregla semántica del JDK concurrencial usada por coroutines y pasa las regresiones
disponibles. No soluciona el runtime Wear; la ejecución Android/ART/JNI y la pantalla Watch siguen
fuera de lo demostrado.
