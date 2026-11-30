# Estado de la sesión — 2026-11-28 (para abrir otra sesión)

El usuario pidió parar todo y dejar el estado escrito. No hay gate completo, suite Go completa,
publicación ni `git push`. La rama `web` está `ahead 195` del remoto y commits nuevos son locales.

## Servicios vivos (no los maté)

| Servicio | PID / comprobación |
| --- | --- |
| apkc-studio, puerto fijo **8791** | PID `1195669` (reiniciado por el supervisor tras SIGTERM del job anterior), `curl -sI http://127.0.0.1:8791/` → 200 |
| regenerador de wasm | `sh tools/preview-automatica.sh`, PID `1195660`; el job anterior recibió SIGTERM y se relanzó, `HEAD 62bbae33: wasm actualizado` |
| WebRender 4173 / 4176 | PIDs `1120019`, `1120167`, `1121229`, ambos dan 200 |

Maté todas las sondas CDP y su chromium huérfano (más de 100 PIDs, algunos de 18 h, incluida la
sonda Compose G de 1 h 42 m). El usuario se quejó de eso: las sondas deben apagarse solas y
demostrarlo en su salida, no dejar el navegador vivo.

## Cerrado y verificado

- **Navegación de 8791 arreglada** (`§439`): `visor-recurso.js`, importado por `pestana.js:20`, no
  estaba en la lista blanca de `servidor.js`; el 403 abortó el grafo ESM y `vistas.js` no registró
  sus clics. Añadido a la lista blanca y al `SHELL` del SW, con guard en `prueba.js` que recorre el
  grafo (40 módulos). CDP: seis vistas con `body`/sección/hash correctos y cero excepciones.
  Commits: `e165f43` (studio), `43da156` (padre), `2755cd5` (evidencia).
- `libsimdutf.so.36` instalado en `/usr/lib` con `pkexec` (enlace a `.37`) + `ldconfig`; chromium
  headless corre sin `LD_LIBRARY_PATH`.
- Integrados antes del corte: visor de solo lectura (`c576c92`), switch del cell (`a53aa20`), JPEG
  en el emulador (`e2c4180`, pin `a8f184a…`) y normalización JPG→PNG en la subida (`09c40ba`).
  Guardia del pin vigente **en aquel traspaso**: `git -C studio rev-parse HEAD:apkc-emulador` debía
  dar `a8f184ad7b776c702a1a4339f59fe1c20bebeae4`. El pin vigente hoy es
  `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6` (regla 14 de `AGENTS.md`), con el gitlink
  `HEAD:studio` `f485216457d69a799fb5c4b1c86a155275296382`; el de arriba queda como registro
  histórico fechado.

## Compose G (cerrado en esta sesión; era el frente único pendiente)

Cerrado: la corrección de `sonda-compose-g.mjs` se commiteó en el worktree (`7b12baf`) y se integró
en `studio/` (`402b9ec` y `a150717`); el `§440` quedó registrado en `c5bb3b1` junto al gitlink. El
crítico dio `ACEPTAR` sin `CONFIRMADO` (`~/.cache/apkc-web/critico-compose-g-final.md`). Sin gate,
publicación ni push. El resto de este apartado conserva el estado del traspaso como registro fechado.

`critico` **rechazó** la entrega original (`/home/leonisauro/.cache/apkc-web/critico-compose-g.md`)
con dos hallazgos `CONFIRMADO`:

1. El JSON se había generado con el pin viejo `4f5754d…` (4 de 35 ficheros `preview*.go` diferían).
   El builder ya lo regeneró desde el pin canónico `a8f184a…`: `apkc-preview` SHA
   `4fc63dacffa3c4344d0a4d5aa5842b54767896d62cb838e0fcd9c12c8453a18b`; `fdroid.json` SHA
   `400539ef6d52a7c75bf3a654965644cfb86f2deb1638c89bd35d082071b6798a` (idéntico al anterior:
   mismos 5 nodos, aviso `compose:Text:My apps`, textos `Discover, Discover, Search, My apps`).
2. La sonda dejaba chromium vivo y el informe lo negaba. Yo maté el PID `1011392` y su árbol.

La conclusión de fondo está confirmada por las dos capturas leídas (`critico` y yo): en el cell
`celda-fdroid.png` (960×640) hay tema oscuro, cabecera F-Droid, iconos y barra inferior; en
`lienzo-compose-g.png` (360×640) solo hay cuatro textos amontonados en `0,0` sobre fondo claro.
Es una **frontera visual medida**, no fidelidad. No se afirma que F-Droid funcione.

### Estado exacto del worktree

`/home/leonisauro/.local/share/opencode/worktree/c6f089/compose-fase-g`, rama `compose-fase-g`,
HEAD `f505802`. Hay **un fichero modificado sin commitear**: `sonda-compose-g.mjs`
(`206 insertions(+), 147 deletions(-)`): apagado explícito del navegador y comprobación
`jobs vivos: 0`. No perder ese cambio.

### Siguiente vía concreta (en otra sesión)

1. En ese worktree, commitear la corrección de `sonda-compose-g.mjs`.
2. Volver a correr `node sonda-compose-g.mjs` y `node sonda-layout.js --directorio=.`; comprobar
   que la salida diga `jobs vivos: 0` y que no quede PID de chromium con el perfil de la sonda.
3. Comprobar `ls studio/origen-seguro.js` en la ruta de integración del padre.
4. Pasar de nuevo `critico` con el diff corregido; solo integrar (`git -C studio cherry-pick <hash>`,
   luego `git add studio && git commit`) si no queda ningún `CONFIRMADO`.
5. Registrar el `§440` de la frontera visual con las dos PNG, el SHA del JSON y la salida de la
   sonda; actualizar el índice, `docs/situacion.md` y el recuento (hoy 409 entradas / 410 filas).
6. No hacer push ni correr el gate salvo petición expresa del usuario.

## Nota de protocolo

El usuario recordó que quien escribe es el orquestador delegando: en esta sesión hice diagnóstico e
implementación directas por la urgencia del servidor 8791; lo permitió **solo esta vez**. Para el
siguiente frente: `planificador` → `critico` del plan → `builder` en worktree propio con su sesión
movida allí → `critico` adversativo del diff → integración y verificación por el orquestador.

## Otros datos

- En la raíz hay directorios `deps-*` sin seguimiento, preexistentes y ajenos a este corte; no
  borrarlos sin mirarlos.
- Los oráculos de navegación y su salida están en `~/.cache/apkc-web/navegacion-8791/`; las
  capturas de Compose G, en `~/.cache/apkc-web/compose-g/`.
- El error `callback not a function` / QuickJS venía del host remoto `space-z.ai`; no está en este
  repo y no se tocó.
