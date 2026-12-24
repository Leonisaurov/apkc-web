## §471. Piso de altura anclado de los botones de Termux

Fecha 2026-11-29. Construcción del builder `ses_dd691fbfcffeb5J0nAd8PCNUlD`;
auditoría del auditor `ses_dd6841902ffew5ehkGw07h2T51` (RECHAZO por evidencia y,
después de cerrarla, APROBAR). Commits: `studio bb333c5803ab7f06219589673317ab1e32476485`
y padre `93e4ccdcbf3eebeb9ab587cf5a65900f23e3d796`. Sin gate, `e2e.sh`,
publicación ni push.

**Causa real.** Los avisos de consola eran ruido: 37 avisos, y eliminar 14 no movió
un solo rect. Lo que impedía ver los botones era `alto=0`/`alto=1`: el nodo
«New session» crudo `{x:123,y:0,ancho:120,alto:0}` escalaba a
`{x:328,y:0,ancho:320,alto:1}`. `modeloConMinimos` ya aplicaba un piso de 40 dp,
pero centrado (`y=-20`), con lo que sacaba media caja por encima del marco.

**Diff.** `studio/vista-previa.js:1520-1539` añade `anclarPisoBoton(r, apariencia)`,
fail-closed solo para botones: aplica 40 dp anclando `y` cuando el rect crudo tiene
`alto<=1`, y restituye `y=0` solo en la firma exacta `alto=40` con `y=-20/-19.5`.
Se invoca en `:1628-1634`, dentro de `rectsEscalados`, antes de escalar, de modo
que pintura e hit-test comparten la misma capa. `modeloConMinimos`, `prueba.js`, el
modelo publicado y el contrato página↔Go quedan intactos.

**Corrección de la evidencia.** `vista-previa.mine.js` NO era pristine: contenía
`anclarPisoBoton` ×3. La pristine real se extrajo de `bb333c58^`; su SHA-256 se
reverificó al documentar:

```sh
git -C studio show 'bb333c5803ab7f06219589673317ab1e32476485^:vista-previa.js' | sha256sum
```

```
666d1778820c4acf6942047dc567876fac5237b2f043187eb705f431d34ec53d  -
```

**Salida literal de la sonda** (rect crudo frente a `modeloConMinimos`). La
invocación exacta del guion no se incluyó en el relevo, así que no se reconstruye
aquí; se reproducen las líneas tal como se entregaron:

```
=== crudo ===   nodos=12 crudosAlto0=9 botones=3
  toggle_keyboard: y=0, alto=1   new_session: y=0, alto=1
  arriba: 34.33333333333333 / 35.83333333333333
=== minimos === nodos=12 crudosAlto0=9 botones=3
  toggle_keyboard: y=-20, alto=40  new_session: y=-20, alto=40
  arriba: 14.333333333333329 / 15.833333333333329
```

| Estado | `toggle_keyboard` | `new_session` | `arriba` |
| --- | --- | --- | --- |
| crudo | `y=0, alto=1` | `y=0, alto=1` | 34.33333333333333 / 35.83333333333333 |
| `modeloConMinimos` | `y=-20, alto=40` | `y=-20, alto=40` | 14.333333333333329 / 15.833333333333329 |
| `HEAD` con el ancla | `y=0, alto=40` | `y=0, alto=40` | 34.33 / 35.83 |

Frente a `HEAD`: `y=0,alto=40` en ambas ramas y `arriba=34.33/35.83`. El JSON tiene
13 nodos, pero `rectsEscalados` emite 12 (uno oculto). El fail-closed con el clon
`com.otra.app` confirma que los botones de Termux siguen anclados por firma, no por
aplicación: `boton_normal` con `alto=48` conserva `y=24`/`y=28`, y
`id/fuera_de_firma` con `y=-4,alto=40,declarado` no se mueve.

**Verificación.** `node prueba.js` en orden; `prueba-launcher.js`, con el Gestor y
los puertos limpios, dio `raiz` idéntico; tres golden `--- PASS`,
`ok … 0.043-0.045s`; ocho SSIM sin bajada frente a §470
(0.7023/0.807/0.7671 y 0.2423/0.787/0.4767/0.7731/0.8336). **Salvedad honesta:**
`metricas.py` compara PNG almacenados, no regenera el pintor, así que esas cifras
no prueban por sí solas el pintado nuevo.

**Guardias.** Comandos ejecutados al documentar:

```sh
git rev-parse HEAD:studio
git -C studio rev-parse HEAD:apkc-emulador
```

```
bb333c5803ab7f06219589673317ab1e32476485
f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768
```

El pin del emulador sigue intacto. La rama quedó `ahead 33`, sin push. Recuento
verificado: 441 entradas / 442 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 442). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.
