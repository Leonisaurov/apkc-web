# §504 — Watch real, APIs de runtime y regresión de coroutines

Fecha de medición: 2026-12-01 (hora de Ciudad de México). Go 1.24.0. APK
`watch-base-runtime.apk`, SHA-256
`cf6840512ff4394d4d58b59cfaad3733c4f802525308e96707bdf1dd83e7db81`.

La ejecución anterior de Watch llegaba a `ComponentActivity` con el `CopyOnWriteArraySet` sin
`Set.add`, lo que dejaba nulo el `ViewModelStore` de Fragment. El modelo ahora conserva miembros,
igualdad por identidad/valor y el snapshot del iterador; reconoce `CancellationException` como
`Throwable`, guarda la causa de `Throwable(String, Throwable)` y entrega excepciones no capturadas al
handler sintético del hilo. También conserva las instancias principales de Looper, Runtime, el
class loader y TimeUnit; modela las operaciones de colección que toca esta APK; y cubre el camino
Kotlin de `Class.newInstance`, `Build.VERSION.SDK_INT` y `Throwable.addSuppressed` por reflexión.
`String.replace(CharSequence, CharSequence)` hace sustitución literal y evita que Lifecycle busque
nombres `null_LifecycleAdapter`.

Ocho pruebas focales pasan: COW set e iterador, jerarquía de `CancellationException`, handler de
hilo y causa, Runtime/Looper, Collections, `Class.newInstance`, reflexión de
`Throwable.addSuppressed` y reemplazo literal de String. La suite amplia
`go test ./... -skip='^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$'` terminó
`ok github.com/ajinasokan/apkc 137.562s`; seis pruebas que necesitan `APKC_STUB_JAR`, `APK_FDROID`
o `preview-post.json` ausentes quedan excluidas. Build nativo, build WASM (SHA-256
`daa672eb024534c915b3ace1150fde879d01494caf61fc0e77badca46f9e03d5`) y `cd studio && node
prueba.js` terminaron con código cero (`prueba: todo en orden`).

Las regresiones con APK reales dieron:

- Compose Navigation (`fe55cf2d…`), con dos pulsaciones `0xfd000001` y `0xfd000002`: sin error,
  179.687 pasos, árbol final `Detalle 7`/`Volver`, cuatro DEX, cuatro `.so`, 26 avisos y cinco
  diagnósticos aproximados. Salida JSON SHA-256
  `0e6a493bac81de86e0a0b2e66dfe929264730d3f8a7e7d34aa2ab6efe195ad7a`.
- Google On Demand (`65de8477…`), incluida la pulsación `0x7f080045`: sin error, 5.476 pasos y
  18 nodos. La orden «Install all now» no produce transición visible; no demuestra instalación de
  dynamic features. Salida JSON SHA-256
  `fa9875089e265dbb66a26b4ca56bc88619c6557e2193ab512126f71aa2c2b4c3`.
- Watch: el error anterior de campo nulo de Fragment queda superado y la ejecución avanza de 5.946
  a 6.039 pasos. Sigue fallando dentro de `onCreate` con `d7.c: Fatal exception in coroutines
  machinery`: el job `t7.l1` ya completado normalmente intenta completarse otra vez con `t7.q`.
  Publica un nodo y no contiene layout XML. Carga tres DEX e inventaría cinco `.so`; ninguna se
  carga ni ejecuta. Salida JSON SHA-256
  `6421870aebaf18f8a2b651e0630cde0ec2317a0e214e70ecd44ad6a5cc13ee7e`.

Esto corrige APIs puntuales y conserva la regresión de Compose/On Demand; no convierte el intérprete
en ART ni completa el runtime Wear. La ejecución Watch permanece fallida y la pantalla no está
representada. No se ejecutaron Android, ART ni JNI.
