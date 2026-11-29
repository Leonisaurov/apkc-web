## §473. `getAdapter` genérico y aviso de nativos no ejecutados

Fecha 2026-11-29. Construcción del builder `ses_dd683ee91ffeMipRyNNeuXH0J4`;
auditoría del auditor `ses_dd677e3dfffe3PinEouQzYFI2S` (RECHAZAR por falta de
ejecución y, al ejecutarse todo, APROBAR). Commits: emulador
`2bb7f77d4a8157b11eebac29b93077af1dbbf3f6`, studio
`f485216457d69a799fb5c4b1c86a155275296382` y padre
`05f2c5b46ce81ecd94e6542c7a95a295d3905069`. Guardias verificadas al documentar:

```sh
git -C studio rev-parse HEAD:apkc-emulador
git rev-parse HEAD:studio
```

```
2bb7f77d4a8157b11eebac29b93077af1dbbf3f6
f485216457d69a799fb5c4b1c86a155275296382
```

`AGENTS.md:123,124,127,128,181` coherentes; tres `git status -sb` limpios,
`ahead 36` sin push. Sin gate, `e2e.sh`, publicación ni push.

**Cambio 1: `getAdapter` genérico.** En
`studio/apkc-emulador/previewinterprete.go:9898-9905`, un `case "getAdapter"` se
coloca antes de `setAdapter`: si `len(vals)==0`, el receptor es no nulo con
`obj.adaptador != nil` y el candidato es `ListView`/`AdapterView`, devuelve el
objeto real del dex. Cubierto por `previewlistas_test.go:609` (entrega, sin
adaptador, receptor `View`). ANTES: aviso `ListView.getAdapter()... se devuelve
el cero` y `onItemClick ... ListAdapter.getItem sobre un objeto nulo`, sin
diálogo. DESPUÉS: sin aviso de `getAdapter`.

**Cambio 2: aviso de nativos no ejecutados.** En
`studio/apkc-emulador/preview.go:2964-2994`, constante
`avisoNativosNoEjecutados`, helper idempotente `avisoNativosDevuelve`
(plural/singular, nunca «cargado» ni «éxito») y `publicaAvisoNativos`, que solo
escribe `Ejecucion.Avisos`. Llamadas en `preview.go:1404,1425,1480` y
`previewsesion.go:430,453,503`. Test `previewstubsframework_test.go:4518`. No
hay un `.Open()` nuevo en el inventario. Cadena exacta:

```
nativos-no-ejecutados: el apk declara 4 librerías nativas (.so) en lib/<abi>/; el emulador solo publica su nombre, ABI y tamaño del directorio central del ZIP y no ejecuta código nativo, así que no simula la pantalla de la app
```

**Falsación y verificación** (ejecutada por el orquestador con binario fresco de
`HEAD`, `~/.cache/apkc-web/fase-h/apkc-cabeza`). Seis tests dieron `--- PASS`:
`TestComposeNoCambiaModeloNoCompose`,
`TestRectosBarraFdroidNoComposeGoldenByteIgual`,
`TestFidelidadCelNoComposeGoldenByteIgual`,
`TestGetAdapterEntregaElAdaptadorDeLaLista`,
`TestInventarioNativoSinAbrirContenido` y `TestAvisoNativosNoEjecutados`, con
`ok … 0.064s`. La suite completa del builder dio `ok … 238.065s` con
`APK_FDROID`; `node prueba.js` en orden; ocho SSIM sin bajada
(0.807/0.7023/0.7671 y 0.2423/0.787/0.4767/0.7731/0.8336); y
`curl -sI :8791/` → 200.

**Regresión sin `.so`.** `notas.apk` → `nativos 0, avisoNativos 0, error None`;
F-Droid y Memory Game (4 nativos) → exactamente un aviso, con el `error` de
Memory intacto. La idempotencia queda cubierta por el test y por
`contieneNombre` con igualdad exacta (`preview.go:2202-2209`).

**Contrato página↔Go** con wasm fresco de `HEAD` y puertos limpios 8851/9421:
`launcher: modelos iguales (… raiz …); prueba del launcher: todo en orden`.

**Funcionalidad de ApkShare** con el binario de `HEAD`:

```sh
./apkc-cabeza preview --pulsar id/apps:1 menu-diff/apkshare.apk
```

```
dialogos [{}] dialogo None error None
```

Avisos solo `Dialog.requestWindowFeature(I)Z` y `ListView.setVisibility(I)V`;
capturas `id/app_name` → «System UWB Resources» y `id/app_package` →
«com.android.uwb.resources»; `getAdapter_aviso []`.

**Incertidumbres (no bloqueantes; no se afirman).** La sesión viva se ejecutó dos
veces pero no se midió; el baseline comparativo de SSIM no se pegó en la salida
(solo los valores actuales); y la comprobación CDP del texto de `id/app_name` en
pantalla no se corrió, aunque el JSON de capturas sí lo trae. Recuento verificado:
443 entradas / 444 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 444). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.
