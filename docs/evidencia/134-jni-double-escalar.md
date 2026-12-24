# §533 — JNI transporta argumentos y retornos `double`

Fecha: 2026-12-02. El guest acepta argumentos escalares `float` y `double` mezclados en los
registros V0–V7 de AAPCS64, escribiendo 32 o 64 bits según el descriptor. `CallWithFP` devuelve X0 y
los 64 bits inferiores de V0; el puente usa D0 para retornos `double`, y `validaRetornoJNI` reconoce
el descriptor `D`.

`TestAArch64CallWithMixedFloatAndDoubleArgumentsReturnsDouble` ejecuta instrucciones ARM64 que
convierten S0 a double, suman el siguiente argumento D1 y devuelven D0: `1.5f + 2.5 = 4.0`. La APK
DEX/DSO integrada añade `NativeBridge.mixDouble(float, double)`: con `1.5f` y `2.625`, la DSO
devuelve `4.125` en D0 y DEX lo observa. La misma fixture se ejecuta con Go nativo y WASM/Node.

## Verificación

- `go test ./nativearm64 -count=1` → pasa en Go nativo.
- `GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./nativearm64 -count=1` → pasa en WASM/Node.
- `go test . -run '^TestDexNativoStringConsultaLongitudUTF8PorTablaJNI$' -count=1` → pasa en Go nativo.
- El mismo test DEX/DSO en WASM/Node → pasa; la salida DEX termina en `4.125`.
- Suite raíz `go test ./... -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' -count=1` → `ok github.com/ajinasokan/apkc 139.111s`; las seis exclusiones requieren fixtures externas ausentes.
- WASM de producción: 19.922.115 bytes; SHA-256 `49cd45588e6e4a301f98fed1c5e0b8c0a9a6555e16ed91cc00aca7d74461a86e`.
- APK fixture: 12.505 bytes; SHA-256 `380665f9bf9cf41c8cca143162975dc5bc0c55bb3a36484d2745e2ce64c6d99c`. `libnative_scalar_double_fixture.so`: 4.928 bytes; SHA-256 `a801e2b8c379f6ebfe7dbb032e2fdda2a5e726f5d9f624b41e69c2bf24f48c45`.
- Chromium con SDK 34: `prueba-pestana.js` pasa 270/0; 597 solicitudes del mismo origen, 0 WebSockets. El worker carga la DSO ARM64, la actividad es `prueba.nativefixture.NativeActivity`, `error: ""` y DEX recibe `4.125`.

Esto cierra el transporte de argumentos y retornos escalares primitivos medidos, incluyendo
argumentos `float`/`double` mezclados. No cubre las demás semánticas JNI, excepciones/callbacks,
fidelidad general de ART/Bionic ni compatibilidad con todas las aplicaciones.
