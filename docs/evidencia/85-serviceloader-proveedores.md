## §484. Validación e instanciación de proveedores DEX en ServiceLoader

Medido el 2026-12-01 sobre los cambios locales de `studio/apkc-emulador` y el fork `apkc/`.
`DexReader` conserva flags de clase e interfaces. `ServiceLoader` comprueba que el proveedor sea
público, concreto, implemente transitivamente el servicio y tenga constructor público ejecutable
sin argumentos. `Iterator.hasNext()` no lo instancia; `next()` crea y conserva una instancia por
loader, elimina declaraciones duplicadas y `reload()` limpia la caché. Las declaraciones no
instanciables conservan el nombre con una aproximación tipada.

La inicialización ejecuta primero la superclase y las interfaces que declaran métodos por defecto.
Los fallos Dalvik de `<clinit>` y del constructor se convierten en `ServiceConfigurationError`
capturable; los fallos no `Error` de `<clinit>` se envuelven en `ExceptionInInitializerError`, y
`Throwable.getCause()` devuelve la causa almacenada. Las instantáneas antiguas recuperan metadatos
de clase desde sus DEX. El hot swap rechaza cambios de jerarquía, flags o interfaces porque el delta
actual solo puede representar cambios de método. El lector limita listas DEX antes de reservar
memoria y valida que las interfaces referenciadas sean clases marcadas como interfaz.

### Go enfocado

Desde `apkc/`, con Go 1.24.0, JDK 17 y `APKC_ANDROID_JAR` configurados:

```sh
go test -count=1 -run '^(TestServiceLoader.*|TestCargaProgramaConservaInterfacesYJerarquiaDEX|TestReadDex.*|TestDex.*|TestHotSwapRechazaMetadatosDeClaseFueraDelDelta|TestElHotSwap.*|TestElClinitCorreTrasSembrarUnEstatico|TestElLimiteDePasosPublicaElMetodoYNoCuentaElIntentoExtra)$' .
```

Salida: `ok github.com/ajinasokan/apkc 2.330s`.

La suite del paquete pasó excluyendo seis pruebas que exigen artefactos ausentes:

```sh
go test -count=1 -skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto)$' ./...
```

Resultado: `ok github.com/ajinasokan/apkc 182.046s`. La suite sin filtrar continúa bloqueada por
el stub AOSP completo, la APK de F-Droid y el JSON histórico de evidencia que esas pruebas
requieren.

### WASM y Studio

La compilación WASM con Go 1.24.0 terminó correctamente. `node prueba.js` terminó con
`prueba: todo en orden`. `prueba-pestana.js` en Chromium terminó con `267 comprobaciones bien, 0
mal`, 632 solicitudes del mismo origen y cero WebSockets. `sh tools/materializar-emulador.sh`
materializó 35 ficheros `preview*.go`.

El APK real de F-Droid con SHA histórico `dac55a0d17b1edf7e7286b48cfbd70c7c52fbb32a00af062c68830a437c47959`
no está en el checkout. Por eso esta medición no afirma que la aplicación avance ni que Compose quede
cubierto en general; se requiere recuperar esa APK y repetir el preview. Tampoco se ejecutó el gate
integral, `e2e.sh`, publicación ni push.
