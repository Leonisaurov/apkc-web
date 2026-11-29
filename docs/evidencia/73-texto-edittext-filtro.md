## §472. Texto tecleado en el EditText del filtro conservado y repintado

Fecha 2026-11-29. Construcción del builder `ses_dd6ac3850ffeQCeJxjj778B9Ok`;
auditoría del auditor `ses_dd681a0cdffeRduFlFcS4wJid2` (APROBAR, sin hallazgos
`CONFIRMADO`). Commits: `studio 13a3c5bc7bfaa449b6317506dc86da89df9c4727` y
padre `65bd127c6d261a1dc12a0fdcd4fb5f78bf430ffc`. El `HEAD:studio` vigente al
documentar es `bb333c5803ab7f06219589673317ab1e32476485`, distinto del de este
commit porque otros frentes han avanzado desde entonces; se registra aquí el
commit de la medición, no el actual. Sin gate, `e2e.sh`, publicación ni push.

**Causa.** El intérprete ya publicaba `textoDinamico`. Comando y datos entregados:

```sh
timeout 120 apkc-actual preview --escribir 0x7f030002/hola gestor-instalado.apk
```

pasos 1440; `ejecucion.capturas` con
`{'origen':'usuario.escribir','id':'id/filter','idRef':'0x7f030002','texto':'hola'}`
y nodo con `textoDinamico:"hola"`. `TextWatcher` ya estaba modelado en
`previewinterprete.go:1982,1990-2012,3084-3096,10782`. El fallo estaba en la
pestaña: `escribirAhora()` sin `await` al cerrar o pulsar Enter y
`modeloDelEmulador()` borrando `textoDinamico`; además `modeloConEjecucion`
reaplicaba una captura `TextView.setText` anterior con cadena vacía.

**Oráculo real corregido.** Con arranque de la actividad usando
`-a android.intent.action.MAIN`, `filter-oracle-tecleado.png` muestra «hola» y la
lista vacía: el filtro se aplica al teclear; `filter-oracle-enter.png` muestra
«hola» y el menú de desbordamiento: Enter es acción de menú, NO del filtro. Se
descartó la hipótesis de `onEditorAction`.

**Diff** (`studio/previa-panel.js`): en `:4344`, `cerrarCampoTexto` pasa a `async`
con `await escribirAhora()` en `:4353`; en `:4436`, el handler `keydown` pasa a
`async` con `await` en `:4443`; en `:4791`, `clonarArbolParaTexto()`; en `:4802`,
`capturasSinTecleo()`; en `:4810-4825`, `modeloDelEmulador()` clona el árbol y
aparta solo en la copia pintada la captura obsoleta. El modelo publicado
(`modeloCrudo()`) conserva `textoDinamico` y la captura. `prueba.js:2797` exige
`delete nodo.textoDinamico` y no se tocó; verificado al documentar:

```sh
sed -n '2797p' studio/prueba.js
```

```
if (!/if \(focoTexto && escalado\)[\s\S]{0,320}?delete nodo\.textoDinamico/.test(fuentePreviaEstado) ||
```

**Falsación CDP** con wasm real (`apkc-actual.wasm` sha `271d0e19…`,
`wasm_exec.js` sha `0c949f49…`, validado por `tools/wasm-exec-hash.sh`) y el
Gestor sembrado en OPFS:

```
pagina {"listo":true,"aislado":true}
base {"pasos":1369,"error":null,"nodos":30}
tecleo {"valor":"hola","campo":{"visible":true,"idRef":"0x7f030002","valor":"hola"}}
final {"campo":{"visible":false,"idRef":""},"crudo":{"id":"id/filter","idRef":"0x7f030002","tipo":"EditText","texto":"","textoDinamico":"hola","pista":"filter text"},"escrituras":["0x7f030002/hola"],"pasos":1440,"guion":["escribir:0x7f030002/hola"],"fillTrazas":["hola","hola"],"pintado":{"texto":"","textoDinamico":"hola"}}
VEREDICTO PASS textoDinamico=hola fillText_hola=2
```

**Verificación.** `node prueba.js` en orden; ocho SSIM sin bajada frente a §471
(0.7023/0.807/0.7671 y 0.2423/0.787/0.4767/0.7731/0.8336); tres golden
`--- PASS`, `ok … 0.040s` (reverificado por el orquestador); `prueba-launcher.js`
con `raiz` idéntico (reverificado por el orquestador con los puertos limpios
8841/9411; el primer intento con otros puertos falló `listo:null`, síntoma
intermitente conocido).

**Guardias.** El pin del emulador sigue intacto; comprobado al documentar:

```sh
git -C studio rev-parse HEAD:apkc-emulador
```

```
f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768
```

**Deuda abierta.** El primer arranque del Gestor vía `abrirApkSoltada` falla de
forma intermitente con `--rom /sdk/instaladas/<id>/rom.json: No such file or
directory`; el guion reintenta y la segunda apertura arranca. No causado por
este cambio. Recuento verificado: 442 entradas / 443 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 443). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.
