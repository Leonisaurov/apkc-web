## §449 — La flecha del Gestor vuelve al directorio padre

Fecha: 2026-11-28. Sin gate, publicación ni push. Este frente corrige una conclusión anterior
errónea: `0x7f030000` sí es `id/back_button` (verificado en `resources.txt:28` con
`aapt2 dump resources`) y en el cell, con el mismo APK (sha256 `fc6c9134…`), volver funciona.

### Causa

`dexdump.txt:4033-4035` muestra `MainActivity$a.d = getParentFile()`; `:4672-4687`, `m()` retorna
falso si `d` es nulo y no llama a `k(File)` (`:4595-4620`, la navegación). El intérprete no modelaba
`java.io.File.getParentFile()`: `previewinterprete.go:6583-6587` resolvía la llamada como fallida,
emitía `File.getParentFile()… se devuelve el cero` y devolvía `null`. La maquinaria asíncrona
(`FutureTask`/`ExecutorService`) sí existe en el intérprete y **no** era la causa. Informe
`~/.cache/apkc-web/diag-flecha-gestor/informe.md` y diagnóstico corregido en
`~/.cache/apkc-web/plan-gestor-atras-menu/back-dex.md`.

### Fase 0 (condición de delegación)

Con un stub temporal en copia aislada y canje atómico del wasm servido (PID 44241), la sonda
reforzada —que publica `consolaCruda` íntegra y `avisos` completos— dio `okFase0=true` con los seis
criterios: `entrarFila`, `filasHijas`, `filasRaiz`, `errorVacio`, `interaccionesDos`,
`pasosCrecientes` y `sinAvisoSinRecortar`. `pasos 2040→2925→3853`, `error:""`,
`pulsaciones ["id/list:3","0x7f030000"]`, y tras el clic las `capturas` vuelven a
`Download, Documents, Music, test_files, Android`. El hash del wasm servido por fichero y por HTTP
coincidía con el de ensayo (`382c2c7e…`) antes de la sonda; la restauración devolvió `75250111…`
con HEAD y pin estables. Se demostraron tres caminos del driver (éxito, `okFase0` falso y excepción
CDP), la inyección del aviso (que hace fallar el aserto) y siete subcasos de HEAD/vigilante/hash,
incluido «vigilante ya reconstruyó» (no toca `$SERV`). Salidas en
`~/.cache/apkc-web/plan-getparentfile/fase0/`.

### Reparación y verificación

Commit `eba8880` (integrado en el emulador como `e65f98c`): caso `getParentFile` en
`previewinterprete.go:11665` con `objetoDeRuta(ruta[:i])` —`/a→/`, `/→nil`, relativa→nil— sin
literales de la Gestor; `getParent`/`getAbsolutePath` intactos; `:8181` lo incluye entre los stubs
apagados para la falsación. El test usa la ruta neutra `directorio/nombre`.

```
go test -count=1 -run TestGetParentFile -v .
  --- PASS: TestGetParentFileFalsacionSinStub
  --- PASS: TestGetParentFileDevuelveElPadreSembrado
APKC_FALSAR_GETPARENTFILE=1 … -run TestGetParentFileFalsacionSinStub -v .
  --- FAIL: devolvió <nil>, aviso de stub ausente
APK_FDROID=… JDK17 … go test -count=1 ./...
  ok github.com/ajinasokan/apkc 252.918s   (0 FAIL)
```

Golden no Compose byte a byte. CDP final sobre el árbol definitivo: `okFase0=true` en los seis
criterios, `RC sonda=0`, restauración por la regla única. Tras la integración, el vigilante
reconstruyó el wasm para `HEAD 20b3c8cd` (`2d2e2274…` por fichero y por HTTP) y la sonda de
verificación (`~/.cache/apkc-web/verificacion-449/informe.md`) repitió los seis criterios en verde:
`pasos 2040→2925→3853`, `capturas.trasBack` de vuelta a las filas raíz, sin aviso de
`getParentFile` en 260443 bytes de consola íntegra, sin 403 ni errores de carga.
Crítico `~/.cache/apkc-web/critico-getparent-diff.md`: `APROBAR` sin defectos funcionales; el único
hallazgo (literal `test_files` en el test) se corrigió en el mismo commit.

### Alcance

Queda fuera del frente el aviso `File.isHidden()Z`, que aparece en el recorrido pero no impide que
las `capturas` vuelvan a la raíz. No se afirma que la Gestor funcione en su totalidad ni «0
pendientes» (regla 11). El emulador pasó al pin `e65f98c…`.
