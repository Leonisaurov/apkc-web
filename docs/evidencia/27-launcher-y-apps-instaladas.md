## 398. Launcher de aplicaciones instaladas en la pestaña (2026-11-26)

La Fase II del launcher está integrada y auditada (`cb6f916`, `studio` `d490551`), con
`prueba-launcher.js` en verde y la condición de no determinismo cerrada. El orquestador decidirá
el número definitivo: el plan de CAs también reservó `§398`.

### Oráculo

```sh
env CHROME_BIN=/usr/bin/chromium LD_LIBRARY_PATH=<shimlib> node studio/prueba-launcher.js
# launcher: modelos iguales (paquete, actividad, layout, pantalla, aproximado, nodos, raiz, ejecucion)
# prueba del launcher: todo en orden
```

Cero peticiones fuera del origen.

### Contrato

- ids `#apps`, `#apps-sesion`, `#apps-estado`, `#apps-vacias`, `#apps-lista`, `#apps-abrir-N` con
  `data-indice/paquete/sha`;
- registro en OPFS `/sdk/instaladas/<sesion>/` desde Fase I (`82c93c2`);
- apertura con re-verificación SHA-256 y `registrarFicha:false`.

### Fronteras

- `VENTANA`/sessionStorage (no persiste entre pestañas; decisión abierta);
- `getInstalledPackages` sigue vacío (`previewinterprete.go:5854-5860`), launcher cosmético desde la app;
- no se afirma que las apps funcionen; sin gate/publicación.

### No determinismo

`resultadoEjecucion` (`previewinterprete.go:216-259`) sin campos de reloj de pared/sesión; dos JSON
reales dieron `ejecucion` idéntico.

### Fila propuesta para `docs/evidencia.md` (no escrita en el índice)

| §398 | Launcher de aplicaciones instaladas en la pestaña: Fase II integrada y auditada en `cb6f916` (`studio` `d490551`); `env CHROME_BIN=/usr/bin/chromium LD_LIBRARY_PATH=<shimlib> node studio/prueba-launcher.js` en verde (salida literal en el Oráculo) y cero peticiones fuera del origen; ids `#apps`, `#apps-sesion`, `#apps-estado`, `#apps-vacias`, `#apps-lista` y `#apps-abrir-N` con `data-indice/paquete/sha`, registro en OPFS `/sdk/instaladas/<sesion>/` desde Fase I (`82c93c2`), apertura con re-verificación SHA-256 y `registrarFicha:false`; `VENTANA`/sessionStorage no persiste entre pestañas (decisión abierta), `getInstalledPackages` sigue vacío (`previewinterprete.go:5854-5860`) y el launcher es cosmético desde la app; `resultadoEjecucion` (`previewinterprete.go:216-259`) sin campos de reloj de pared ni sesión y dos JSON reales con `ejecucion` idéntico; sin afirmar que las apps funcionen, sin gate ni publicación | [27-launcher-y-apps-instaladas.md](evidencia/27-launcher-y-apps-instaladas.md) |

El fichero `27-launcher-y-apps-instaladas.md` se crearía al integrar; hoy no existe.

### Recuento esperado al integrar

`grep -c '^| §' docs/evidencia.md` → 369; numéricas (`grep -c '^| §[0-9]' docs/evidencia.md`) → 368;
`AGENTS.md:11` → 368. Hoy el índice da 368 y 367, y `grep -rn '§398' docs/ AGENTS.md` no da salida.
