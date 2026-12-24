## §470. Altura de fila del menú del Gestor a 60 dp

Fecha 2026-11-29. Construcción del builder `ses_dd6ae5febffevhoAzQzpEqPUKY`,
auditoría del auditor `ses_dd6ab4826ffeK61200ab1zUbLW` (APROBAR, sin hallazgos
`CONFIRMADO`). Commits: `studio e628a380f6335220853aa54aba0e8224e62089dc` y
padre `6b5e80d` (`chore: actualiza el gitlink de studio con la altura de fila
del menú a 60dp`). Sin gate, `e2e.sh`, publicación ni push.

**Medición previa (sesión `ses_dd6b691e2ffecIg1wCZZqde0hz`).** El `+18` de
`bajar` es correcto: la primera fila de ART está en y=134 frente a la pintada
y=135, descontando 48 px de la barra de estado. Lo que faltaba era **alto de
fila**: 48 dp en el pintor frente a 59,20 dp medidos en ART (`numpy.polyfit`
sobre cinco centros de tinta con umbral 60).

| Centro | 1 | 2 | 3 | 4 | 5 |
| --- | --- | --- | --- | --- | --- |
| ART (en modelo) | 118.5 | 178.5 | 238.5 | 295.5 | 356.0 |
| Pintado | 109.0 | 159.0 | 207.0 | 253.5 | 301.5 |

Con tapa 90 y alto 60 los centros quedan en 120/180/240/300/360 y el residuo
es −1,5/−1,5/−1,5/−4,5/−4,0 px. **Incertidumbre abierta:** falta repetir la
medición con umbral 40; no se afirma que el residuo sea el mismo.

**Diff.** `studio/vista-previa.js:1124` comentario; `:1141` `id/menu_list` →
`{y:90,alto:300}`; `:1148` cinco ítems → `{y:90+60*i,alto:60}`, conservando
x/ancho/ids y el `+18`. Los cambios van **después** del bucle `bajar`, dentro
del hook fail-closed `ajustaCabeceraGestor`. +27 líneas, ningún otro fichero de
código.

**Métricas** (`DX=70 node …/render-x.mjs` y
`python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py`):

| Magnitud | ANTES | DESPUÉS |
| --- | --- | --- |
| SSIM del menú | 0.5885 | **0.7023** |
| SSIM de la pantalla | 0.7959 | **0.807** |
| SSIM del título | 0.7668 | **0.7671** |
| `sucio` del menú | 0.316 | 0.1275 |
| MAE del menú | 24.76 | 12.73 |

Cinco apps sin bajada: lienzo 0.2423, notas 0.787, chatbt 0.4767, tareas
0.7731, cronometro 0.8336.

**Hit-test** (`oyenteEnPunto(mm,360,640,278,y,0,70)`):

| y (dp) | id | handle |
| --- | --- | --- |
| 120 | `id/menu_toggle_theme` | `0x7f03000c` |
| 180 | `id/menu_toggle_hidden` | `0x7f03000b` |
| 240 | `id/menu_sorter` | `0x7f03000a` |
| 300 | `id/menu_create_new_directory` | `0x7f030007` |
| 360 | `id/menu_quick_switch` | `0x7f030009` |

**Verificación.** `node --check vista-previa.js` y `node prueba.js` dieron
`prueba: todo en orden`; tres golden Go PASS (`ok … 0.043s`). Guardias
reverificados en el momento de documentar:

```sh
git rev-parse HEAD:studio
git -C studio rev-parse HEAD:apkc-emulador
```

```
e628a380f6335220853aa54aba0e8224e62089dc
f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768
```

`AGENTS.md:124,128,181` coherentes.

**Auditoría (sin hallazgos).** El fail-closed con `paquete=com.otro.app`
conserva las filas `y=72/120/168/216/264` con `alto=40`; con el paquete real
`com.martinmimigames.simplefileexplorer` da `y=90/150/210/270/330` con
`alto=60`. `bajar` sigue sumando `+18`. Los centros ART reales son
~167/227/287/347/407 px; menos los 48 px de la barra de estado dan
~120/180/240/300/360 dp, y el panel termina en y≈435, así que el quinto queda
dentro. Sin hallazgos `CONFIRMADO`.

Recuento verificado: 440 entradas / 441 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 441). Sin gate, `e2e.sh`, publicación
ni push; sin inventar contenido.
