## §439 — La navegación de 8791 callaba por un 403 en el grafo ESM

Fecha: 2026-11-28. Sin gate, suite completa, publicación ni push. El error que el usuario pegó
(`callback not a function` en `preview-chat-…space-z.ai/target/app.js:248`, con `QuickJSContext.unwrapResult`)
pertenece a otro host; aquí no hay QuickJS. El fallo reproducible en el servidor de este repo es
distinto y no mostraba excepción: la página cargaba pero los clics de navegación no hacían nada.

### Síntoma y causa

La sonda `~/.cache/apkc-web/navegacion-8791/sonda.mjs` abre chromium con perfil limpio, habilita
`Runtime`/`Page` **antes** de navegar a `http://127.0.0.1:8791/`, y pulsa cada `[data-vista]`. Antes
del arreglo:

```
carga: complete
botones: crear,crear,pestana,vista,apps,deps,crear,pestana,vista,apps,deps
clic pestana: encontrado=true {"body":"crear","activas":["crear"],"estado":"Inicio"} hash= nuevos=0
clic vista:   encontrado=true {"body":"crear","activas":["crear"],"estado":"Inicio"} hash= nuevos=0
EVENTOS: []
```

La segunda sonda (`sonda2.mjs`) instrumentó `history.replaceState` y puso un listener propio:

```
titulo: apkc studio — crear una app Android sin Gradle      <- el del HTML, no el de reflejar()
descripcion: ""                                             <- mostrarDescripcion() no corrió
eventos tras carga: ["LOG error: Failed to load resource: the server responded with a status of 403 (Forbidden)"]
llamadas: ["propio"]                                        <- el listener del módulo NO corrió
body: crear hash:
```

Causa: `studio/pestana.js:20` importa `./visor-recurso.js` (módulo nuevo del visor de solo lectura,
`c576c92`) y `servidor.js:108-120` no lo incluía en `FICHEROS_SERVIBLES`. El 403 abortó el grafo ESM:
`vistas.js` se descargó (`vistas.js:17045` en `performance`) pero su IIFE (`vistas.js:107-338`) no se
ejecutó, así que no se registraron los `click` de `:120-125` ni `reflejar()` de `:183-200`. Como el
HTML ya trae `data-vista="crear"` y «Inicio», el estado parecía correcto y no había excepción que
levantara la consola: la navegación simplemente estaba muerta.

### Arreglo

- `studio/servidor.js:117`: `visor-recurso.js` entra en la lista blanca.
- `studio/sw.js:67`: entra en `SHELL`, para que la publicación funcione también sin red.
- `studio/prueba.js` (bloque antes del veredicto): recorre en seco el grafo ESM desde `main.js` y
  falla si algún módulo importado falta en la lista blanca del servidor. Falsa esta regresión sin
  chromium ni servidor.

Commits: `e165f43` en el submódulo `studio`, `43da156` en el padre.

### Verificación

```
curl -sI http://127.0.0.1:8791/visor-recurso.js | head -1
HTTP/1.1 200 OK
```

```
env -u LD_LIBRARY_PATH node ~/.cache/apkc-web/navegacion-8791/sonda.mjs
carga: complete
clic crear:  {"body":"crear","activas":["crear"],"estado":"Inicio"} hash=#crear
clic pestana:{"body":"pestana","activas":["pestana"],"estado":"Editor"} hash=#pestana
clic vista:  {"body":"vista","activas":["vista"],"estado":"Pantalla"} hash=#vista
clic apps:   {"body":"apps","activas":["apps"],"estado":"Aplicaciones"} hash=#apps
clic deps:   {"body":"deps","activas":["deps"],"estado":"Dependencias"} hash=#deps
clic crear:  {"body":"crear","activas":["crear"],"estado":"Inicio"} hash=#crear
EVENTOS: []
```

`tcr -c 4 -m 4G -t 5m -- node prueba.js` → `grafo ESM servible: 40 módulos` y `prueba: todo en
orden`. Captura `~/.cache/apkc-web/navegacion-8791/capturas/navegacion.png` leída: la página pinta
la vista Inicio con el explorador y el panel de Inicio intactos.

### Librería de chromium global

`/usr/lib/chromium` es de root y el binario no tiene RPATH; el usuario pidió `pkexec` en vez de
`sudo`. La caché tenía `libsimdutf.so.36 -> /usr/lib/libsimdutf.so.37` y chromium 156 pide la ABI 36:

```
pkexec ln -sfn libsimdutf.so.37 /usr/lib/libsimdutf.so.36
pkexec ldconfig
env -u LD_LIBRARY_PATH chromium --version
Chromium 156.0.8078.79 Arch Linux
env -u LD_LIBRARY_PATH chromium --headless=new --no-sandbox --disable-gpu --dump-dom about:blank
<html><head></head><body></body></html>
```

La sonda de navegación se volvió a correr **sin** `LD_LIBRARY_PATH` y dio las seis vistas en verde
con cero excepciones. Queda como dato: `ldconfig -p` no lista el alias `.36`, pero `ld.so` lo
resuelve por el enlace de `/usr/lib`.

### Procesos

Se mataron los Vite de WebRender (4173/4176), la sonda colgada de 14 minutos
(`sh_22392613e001SH7iE7kYP5x3pB`, PID 1134543) y el regenerador; se relanzaron todos y el servidor
de 8791 se reinició con el mismo `APKC_WASM` para que leyera la lista blanca nueva. 4173, 4176 y
8791 responden 200. No se tocó el host remoto.
