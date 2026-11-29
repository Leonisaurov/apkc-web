## §469. Diálogos publicados por el intérprete pintados en la vista previa

Fecha 2026-11-29. Construcción del builder `ses_dd6b38e47ffecZqrZBL0wYkSpd`, auditoría del auditor
`ses_dd6ae8ca9ffecKF3WKwhlFdfBB` (APROBAR, sin hallazgos `CONFIRMADO`). Commits: `studio
ad072f98768f8784ec9f9ad8fcbe032b147b669b` y padre `9f06969371c7072dc81be608093f565c56f882eb`.
Sin gate, `e2e.sh`, publicación ni push.

**Causa.** El intérprete ya publicaba `ejecucion.dialogos`: `show()` está modelado en
`previewinterprete.go:11186-11216` con `m.apilaDialogo`, `create` en `:11162` y `setView` en
`:11103`. Pero `studio/vista-previa.js` no leía ese campo: con CDP, con y sin diálogo daba
`pixelesIguales:true`, `longA=longB=17326` y `textoTieneCreateFolder:false`. El clic sí llegaba:

```sh
apkc-actual preview --pulsar 0x7f030007 gestor-instalado.apk
```

dio `dialogos:[{titulo:"Create new folder"}]`, donde `0x7f030007` es
`id/menu_create_new_directory`.

**Diff.** `vista-previa.js:1188` `dialogoDeModelo()` copia solo `titulo`, `mensaje` y
`botones[{tipo,texto}]` del último diálogo; `:1226` y `:1282` `modeloConEjecucion()` publica
`dialogoVista` sin mutar el modelo (identidad conservada sin capturas ni diálogo,
`prueba.js:1023`); `:2167` `pintarDialogo()` oscurece el marco, centra un rect redondeado con
`tema.fondo`/`TEMA_APARATO` y pinta título, mensaje y botones del modelo con
`TEMA_APARATO.boton` (sin botones, solo rect y título; los textos son `fillText` literales);
`:2681` y `:2693` añaden la capa final tras las bandas del sistema y el resumen
`dialogo:{titulo,botones}` (invisible sin diálogo).

**Falsación CDP.** En `~/.cache/apkc-web/fase-h/menu-diff/cdp-dialogo-verificacion.mjs`, pestaña
en `http://127.0.0.1:8791/` y CDP 9546:

```json
{"ejecucionDialogos":[{"titulo":"Create new folder"}],"capaPreparada":{"titulo":"Create new folder"},"resumenDialogo":{"titulo":"Create new folder","botones":0},"resumenSin":null,"pixelesIguales":false,"longA":21410,"longB":17326,"totalPixeles":230400,"pixelesCambiados":140949,"bytesCambiados":563796,"textoConDialogo":true,"textoSinDialogo":false,"textosDibujados":["/storage/emulated/0","filter text","Create new folder"]}
```

**Verificación.** `cd studio && node --check vista-previa.js && node prueba.js` dio
`prueba: todo en orden` (24 reglas, 9/9 contra salidas reales).
`python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py` dio ocho cifras sin bajada:
0.7959 / 0.5885 / 0.7668 / 0.2423 / 0.787 / 0.4767 / 0.7731 / 0.8336. Dos golden Go
confirmados con `--- PASS` y `ok … 0.042s`: `TestRectosBarraFdroidNoComposeGoldenByteIgual` y
`TestFidelidadCelNoComposeGoldenByteIgual`. El builder informó además un tercer `--- PASS` con
un patrón `-run` más amplio; el auditor no encontró un tercer test con sufijo `GoldenByteIgual`
en `apkc/*_test.go` ni en `studio/apkc-emulador/*_test.go`, así que ese tercero queda como
**informado por el builder**, sin afirmar que exista.

**Guardias.** `git rev-parse HEAD:studio`=`ad072f98768f8784ec9f9ad8fcbe032b147b669b`, pin del
emulador `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768` y `AGENTS.md:124,128,181` coherentes en el
momento de la auditoría; `git status -sb` limpio (`ahead 28`) en ese momento; sin push.

**Frontera NO resuelta.** ApkShare sigue sin diálogo porque `ListView.getAdapter()` no está
modelado y `onItemClick` muere con `ListAdapter.getItem` nulo antes de
`openAppDetailsDialog`. Otro frente lo investiga.

Recuento verificado: 439 entradas / 440 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 440). Sin gate, `e2e.sh`, publicación ni push; sin inventar
contenido.
