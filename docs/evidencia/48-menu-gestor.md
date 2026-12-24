## §446 — El menú interno del Gestor entregaba la fila equivocada

Fecha: 2026-11-28. Sin gate, publicación ni push. Este frente toca solo `studio/previa-panel.js`;
la navegación de la flecha (`getParentFile`) y la consola son frentes distintos con su propia prueba.

### Causa

En el mismo punto del clic, las cuatro variantes de `oyenteEnPunto` (`previa-panel.js:844-853`)
devolvían `id/list:1`: los candidatos eran la fila sintética `id/list:1` («Documents», profundidad
3) y el ítem `0x7f030007` («New folder», profundidad 2), y gana el criterio
`r.profundidad >= elegido.profundidad`. Los idRefs sintéticos de las filas salen de
`vista-previa.js:1319-1346`; la causa no era la escala de `modeloParaFramebuffer` ni una
desincronización del desplegable del panel (esa apk no tiene `onCreateOptionsMenu`,
`previewinterprete.go:3896-3899`). Medición: `~/.cache/apkc-web/plan-gestor-atras-menu/
salida-variantes.txt:27-153`.

### Reparación

Commit `c7b4624` (integrado en `studio/` como `3b2a864`): `oyenteEnPunto` da prioridad declarada a
los nodos `id/menu_*` visibles que contienen el punto frente a las filas sintéticas `id/list:N`.
El reconocimiento es genérico —prefijo `id/menu_` (`esItemDeMenu`) y formato `^id/list:\d+$`
(`esFilaSintetica`)—, sin textos ni idRefs literales de la Gestor. `ponerPulsos` sigue entregando
`nodo.idRef`, ahora el real. No se tocó `vista-previa.js` ni el intérprete.

Sonda CDP con intercepción de `/previa-panel.js` (`marcador:false` en la base, `true` en la variante
cambiada), salidas `base4.txt` y `cambio3.txt`:

| opción pintada | sin el cambio | con el cambio |
| --- | --- | --- |
| Theme: System | `--pulsar id/list:0` | `--pulsar 0x7f03000c`, `pasos 2040→2128` |
| New folder | `--pulsar id/list:1` | `--pulsar 0x7f030007`, `pasos 2159`, sin navegación de fila |

### Verificación

```
node --check previa-panel.js                → rc 0
node prueba.js                              → "prueba: todo en orden"
node sonda-layout.js                        → "[sonda] 7/7 casos en PASS", "[origen] … 384 observadas"
go test -count=1 -run 'TestLaSesion…|TestLaSesionArranca…|TestElCamino…' -v .
                                            → 3 × "--- PASS", ok … 0.131s
go test -count=1 ./...  (APK_FDROID=…/F-Droid.apk)
                                            → ok github.com/ajinasokan/apkc 225.501s, 0 FAIL
```

El crítico (`~/.cache/apkc-web/critico-menu-diff.md`) falsificó el diff: sin literales de la Gestor,
una fila `id/list:N` sin menú sigue ganando igual, el marcador prueba que se sirvió el fichero
correcto y los argv/pasos están en las salidas. `APROBAR` sin `CONFIRMADO`.

### Alcance

Queda declarado como incierto que, tras pulsar «Theme: System» con el idRef correcto, la etiqueta
siga «Theme: System» y no aparezcan avisos de tema (`avisosTema: []`): el conmutador llama a
`MainActivity.b` y `onCreate` repone la etiqueta desde el estado inicial. La medición que lo cerraría
es ejecutar el mismo idRef en la apk nativa del aparato o comprobar si el intérprete conserva el
estado estático entre reconstrucciones. La flecha superior izquierda no pertenece a este frente: su
causa es `java.io.File.getParentFile()` no modelado y se trata en otro plan. No se afirma que la
Gestor funcione ni «0 pendientes» (regla 11).
