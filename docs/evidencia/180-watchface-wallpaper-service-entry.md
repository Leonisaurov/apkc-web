# §579 — entrada `WallpaperService` y frame del Watch real

Medido: 2026-12-04. AAB de prueba `watch-face-from-tool.aab`, SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`.

La inspección del manifest y los DEX corrigió el supuesto del siguiente paso: el Watch no inicia
`WatchFaceStudioRuntime` mediante `bindService` desde `EditorActivity`. El servicio declara la acción
`android.service.wallpaper.WallpaperService`. El runtime DEX construye su `WallpaperService.Engine`,
registra un `SurfaceHolder.Callback` y programa el ciclo de dibujo con `Choreographer`.

El recorrido reproducible convierte el AAB al APK de SDK 32, crea el servicio real
`com.samsung.android.wearable.watchfacestudio.WatchFaceStudioRuntime`, ejecuta su
`onCreateEngine()` y recibe la instancia DEX `Lg1/q0$c;`. Ejecuta `Engine.onCreate(SurfaceHolder)`,
comprueba que el callback guardado sea `Lg1/q0$c$r;` y corre sus callbacks `surfaceCreated` y
`surfaceChanged` con el holder. Luego invoca el método DEX `Engine.e()` para pedir el primer frame;
`Choreographer.doFrame(J)` ejecuta el callback DEX. Esta llamada explícita evita atribuir al modelo un
administrador Android de servicios, ventanas o superficies que no existe en la vista previa.
El callback `doFrame` retorna sin error; esta prueba no verifica pixels ni una carátula renderizada.

El error anterior, `t7.z0: t7.c has completed normally`, venía de `instance-of` que solo recorría
superclases. El `Empty` activo de Kotlin coroutines (`Lt7/n0;`) implementa transitivamente la interfaz
DEX `Lt7/v0;`, pero no la heredaba como superclase. `esCadenaDe` ahora sigue interfaces y
superclases transitivas; la regresión `TestCargaProgramaConservaInterfacesYJerarquiaDEX` verifica que
un proveedor que extiende una clase base implemente la interfaz reconocida por `instance-of`. La
prueba del AAB ya no termina en la excepción de cancelación y ejecuta un frame.

El perfil modela `WallpaperService.Engine.isVisible()` con un valor de visibilidad explícito, y
modela `KeyguardManager` desbloqueado y un `PowerManager.WakeLock` lógico. No hay bloqueo real,
hardware de energía, Android ServiceManager, ventana, Surface ni scheduler concurrente. La prueba
registra `callbacks=1`, `frames=1` e `intentos JNI=[]`: el servicio real todavía no carga Glide ni
alcanza una llamada a `libglide-webp.so`. La DSO continúa comprobada por separado en la Activity de
integración descrita en §578.

Comprobación focal, desde `apkc/`:

```sh
APKC_AAB_RUNTIME_NATIVE=/tmp/apkc-onboarding/bundletool-src/src/test/resources/com/android/tools/build/bundletool/testdata/bundle/watch-face-from-tool.aab \
  go test -run '^(TestAABConversionRuntimeConBibliotecasNativasReales|TestCargaProgramaConservaInterfacesYJerarquiaDEX|TestVisibilidadDelWallpaperServiceVieneDelPerfil|TestKeyguardDelPerfilDesbloqueado|TestPowerManagerWakeLockDelEngineWallpaper)$' -count=1 -v .
```

Resultado focal nativo: las cinco pruebas pasan; el recorrido AAB/Engine toma 0,345 s.

La suite amplia también terminó verde: `apkc` 132,476 s y `nativearm64` 0,077 s. Se usó
`-skip '^(TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo)$'`
porque ambas requieren el JAR personalizado `android-stub-34-full.jar`, ausente. Las pruebas que
dependen de `APK_FDROID` y `preview-post.json` mantienen sus skips por falta de esos artefactos.
Las cinco pruebas focales pasaron además bajo `GOOS=js GOARCH=wasm` con `go_js_wasm_exec`/Node
(4,594 s), incluido el recorrido del AAB real.

Se compiló el WASM de esta revisión: 21.014.629 bytes, SHA-256
`60f457535c4d69513e8eea2f8f9be1ba125d329598e9b884adfdca41023aa46c`. Chromium completó
**270 comprobaciones, 0 fallos**, con OPFS activo, sin solicitudes externas y la fixture de §578
decodificando la DSO Glide ARM64 real dentro del worker. El gzip servido mide 5.182.150 bytes,
SHA-256 `8484e6513206257b88b535b4254e1a5df9f7c1608fb3c20dd26ef5035235c8ed`. Esta prueba Chromium
verifica que el build actualizado no rompe el worker/browser gate; la ejecución JNI del servicio
Watch sigue sin ocurrir (`intentos JNI=[]`).
