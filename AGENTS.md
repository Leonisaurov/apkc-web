# AGENTS.md — apkc-web

Este repo guarda **la ambición de compilar una app Android desde el navegador, del lado del
cliente**, separada de la herramienta que funciona hoy. Es documentación + un experimento + una
página. Nada de aquí cambia `../apkc` salvo lo que la Fase 0 autorice expresamente.

## Mapa

| Ruta | Qué es | Cómo se comprueba |
| --- | --- | --- |
| `docs/evidencia.md` | índice de los registros numerados; el texto íntegro está en `docs/evidencia/` | entrar por el índice al `§` |
| `docs/situacion.md` | el recap de lo medido, bullet por bullet (movido desde este fichero el 2026-11-03); el original es el `§` que cada bullet cita | leerlo y comprobar que su `§` existe |
| `docs/bloqueos.md` | qué existe y qué costaría sustituir `aapt2`, `javac`, `d8` | leerlo |
| `docs/plan.md` | el plan detallado, con fases y criterios de abandono | leerlo |
| `docs/plan-mejoras.md` | mejoras posteriores a la publicación, en el orden acordado P3 → P2 → P1 | leerlo antes de seguir con esa cola |
| `docs/plan-emulador-integral.md` | hoja de ruta activa para APK/AAB, Kotlin/Compose, APIs, JNI, diagnósticos y separación arquitectónica | seguir su orden y criterios; no presentar el emulador como terminado |
| `docs/matriz-compatibilidad-emulador.md` | línea base parcial de F0 para Java/XML, Kotlin, Compose, AAB, `.so` y las apps objetivo; los estados remiten a mediciones y comandos | actualizar en cada cambio de cobertura; distinguir build, preview y ejecución real; no cerrar F0 sin fixtures/hashes o límites explícitos |
| `docs/plan-incremental-web.md` y `docs/plan-android-jar-propio.md` | lo **decidido y aún abierto**: un incremental propio para el modo web (I1-I5; mide por qué el `--inc` no sirve en la pestaña) y un `android.jar` redistribuible desde fuentes de AOSP (`tools/androidjar/`: J2-J4 hechas con run real; J5 hecha en local, pendiente en el sitio publicado; el jar **no** se usa aún en la página para compilar) | leerlos antes de tocar tiempos de compilación o el empaquetado del jar |
| `apps.md` | informe de ejecutar apps Android desde Termux/chroot: qué falla, por qué y el `am` con `BOOTCLASSPATH` | leerlo y reproducir sus comandos |
| `tools/entorno.sh` | el entorno del repo y del corredor en un solo sitio (`HOME`, `PREFIX`, `ANDROID_HOME`, `PATH`, envoltorio de `tcr` con guardia de 300 MiB y `LD_LIBRARY_PATH` de chromium); `harness` instala desde un archivo codeload fijado y verificado; tareas `test`, `wasm`, `wisp`, `wisp-externo`, `gate`, `banco`, `jar`, `harness`, `sitio`, `publicar`, `doctor`, `corredor` y `tareas` | `sh tools/correr.sh corredor` y `sh tools/correr.sh tareas` |
| `tools/correr.sh` | único punto de entrada para elegir tarea: `sh tools/correr.sh <tarea>` o `sh tools/correr.sh -- <mando>`; el gate **solo se corre si el usuario lo pide** | `sh tools/correr.sh tareas` (sin correr nada) |
| `tools/gate-local.sh` | alias de compatibilidad con mandos guardados; equivale a `sh tools/correr.sh gate` | `sh tools/gate-local.sh` (cuando se pida el gate) |
| `tools/sdk34.sh` | SDK espejo con solo `build-tools/34.0.0` y `android-34`: `apkc` elige la build-tools más alta y sin esto un escritorio con 36.0.0 pediría android-36 | `sh tools/sdk34.sh "$TMP/apkc-sdk34"` |
| `tools/progreso.py` | genera el JSON del panel de progreso (ítems, estados y el trabajo en curso) desde el inventario y las fronteras de `docs/plan.md` y, si existe, desde la tabla de estado del plan de producto; lo consume el panel de `virtual_screen` | `python3 tools/progreso.py "$PREFIX/tmp/tareas.json"` |
| `tools/sitio.sh` | empaqueta en `sitio/` el sitio publicado (`studio/` versionado + `apkc.wasm` + `wasm_exec.js`), versiona el SW, conserva `CNAME` y comprueba COOP/COEP; no mete jar, keystores ni OPFS | `tools/entorno.sh sitio` |
| `tools/preview-automatica.sh` | vigilante que mantiene `apkc.wasm` sirviendo siempre el `HEAD` de la vista previa | `sh tools/preview-automatica.sh &` (estado en `$HOME/.cache/apkc-web/preview-automatica/`) |
| preview local | **único puerto fijo: 8791**. Sirve `studio/` con `servidor.js` y `APKC_WASM=~/.cache/apkc-web/preview/apkc.wasm`; el `8787` de `studio/servidor.js:30` es solo el valor por defecto del código, no el puerto del preview vivo | `curl -sI http://127.0.0.1:8791/` → 200; no uses otro puerto salvo prueba puntual propia |
| `tools/progreso.html` | la página del panel: pendientes primero, hechos plegados y una caja «Ahora mismo» con el trabajo en curso, remarcada | `virtual_screen page show --html tools/progreso.html` (el `tareas.json` va en `~/.cache/pantalla-secundaria/www/`) |
| `shim/navegador-sim.js` | hospedador con forma de navegador (un `fs` en memoria con la API de Node; monta ficheros reales con `--montar` y devuelve resultados con `--exportar`) | `node shim/navegador-sim.js "$PREFIX/tmp/apkc-wasm.wasm" create /miapp` |
| `shim/prueba-salida.js`, `shim/prueba-relink.js` y `shim/prueba-modo.js` | falsaciones del hospedador: código de salida, árbol tras `unlink` y modo de creación | `node shim/prueba-<nombre>.js` (necesitan `go` y `shim/wasm_exec.js` del GOROOT) |
| `apkc/` | **el fork de la herramienta** (subtree desde `../apkc`, MIT, pin `a909214`): donde se escribe el dexer, el compilador y los recursos en Go. Sus `preview*.go` son copias generadas desde el submódulo `studio/apkc-emulador` por `tools/materializar-emulador.sh` y están ignoradas: editarlas no tiene efecto | `cd apkc && go test ./...` y el wasm: `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o "$PREFIX/tmp/apkc-web-wasm.wasm" .` |
| `studio/` | apkc-studio: genera proyectos apkc, los edita y **hace correr `apkc.wasm` en la pestaña** (OPFS + worker); `_headers` es para Netlify/Cloudflare y **`sw.js` pone COOP/COEP en hosts que no los fijan**, con una recarga única | `cd studio && APKC=<binario> sh e2e.sh`; `APKC_WASM=… node studio/prueba-pestana.js`; sobre el host real, `SITIO_URL=… node studio/prueba-sitio.js` |
| `sitio/` | el paquete estático que se sube a **`https://apkc-studio.surge.sh/`**; se construye, no se versiona, y lleva `CNAME` | `tools/entorno.sh sitio && cd sitio && surge . publish` |
| `studio/EDITOR.md` | el editor de la pestaña: estructura, ids, atajos, pruebas y límites | leerlo |
| `studio/AGENTS.md` | lo que un agente necesita al tocar `studio/`: comandos, contratos y trampas de OPFS/wasm | leerlo antes de cambiar la página |
| `banco/` | **el banco de ejecución**: varios proyectos de prueba (apps de ejemplo, validación de apk, dependencias, ART, `aab-multidex` e incremental) y trece guiones `.sh` que corren el mismo programa por los cinco caminos (JVM, `d8` sobre javac, `d8` sobre lo que emitimos, **nuestro dex en `app_process`** y, desde el §66, **nuestro dex con nuestro `main`**, sin javac ni d8) — sin instalar nada, sin pantalla. Los `.jar` de dependencias se generan en las carpetas `jar/` y no se versionan | `sh banco/banco.sh` (necesita `APKC` compilado, `ANDROID_JAR`, `build-tools` y `rish` o `/usr/sbin/sudo`) |
| [INFORMA-SEGURIDAD.md](INFORMA-SEGURIDAD.md) | informe de seguridad de la página y el CI: sumideros HTML y de URL, CSP, service worker, suministro y estado de los hallazgos | leerlo y cotejar cada `§` citado |
| `docs/ESTADO-SESION.md` | traspaso operativo para una sesión limpia: repos, SHAs, fases y frentes abiertos; no es una medición nueva | leerlo y comprobar que su `§` existe |
| `tools/wispd/` | relay WISP v1.2 propio en Go, en módulo aparte para que `gorilla/websocket` no entre en el wasm de `apkc/`; su licencia BSD-2 está en `LICENSE-gorilla.txt` | `cd tools/wispd && go test ./...` y leer su `README.md` |
| `tools/metricas-visual.py` | oráculo de diff: compara la cell 960x640 con el canvas del emulador realineado y da SSIM y contadores | `python3 tools/metricas-visual.py` (necesita numpy y Pillow) |
| `.github/workflows/android-jar.yml` | genera en CI el `android.jar` redistribuible desde fuentes de AOSP | leerlo; el job se dispara con `git push` (regla 16) |
| `.github/workflows/deps-maven.yml` | resuelve y fija las dependencias Maven en CI | leerlo |
| `.impeccable/` | estado local de la skill Impeccable para revisiones de interfaz; sus dos `.gitignore` ignoran todo, así que no se versiona | solo existe en local, no editar |

## Reglas del repo

1. **Un claim, una medición.** Una afirmación sobre coste, compatibilidad o formato que no traiga
   el comando que la reproduce no entra en `docs/evidencia.md`: va a `docs/plan.md` como hipótesis,
   marcada como tal. Es la razón de existir de este repo.
2. **Sin binarios versionados.** `*.wasm` está ignorado: se construye desde el fork `apkc/` con
   `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o "$PREFIX/tmp/apkc-wasm.wasm" .`. Tampoco se
   versionan `shim/wasm_exec.js` ni `studio/wasm_exec.js` (son del GOROOT de cada quien); al
   publicar `studio/`, se copia junto a `index.html`.
3. **El código de la herramienta vive aquí, en `apkc/`.** Es un fork (MIT, `ajinasokan/apkc`) metido con
   `git subtree add --prefix=apkc ../apkc master --squash` sobre el commit `a909214`, en la rama `web`:
   el dexer, el compilador y los recursos se escriben **aquí**, no allende el muro. Un `git subtree pull`
   desde `../apkc` sigue siendo posible porque hay historial compartido; si algún día se hace un merge
   hacia arriba, se hace desde esta rama. Cada pieza entra con su commit, su test y su gate.
4. **Sin conexión y sin runtimes de terceros** (decisión del usuario, 2026-10-27). Todo lo que
   compila, empaqueta y firma viaja en el propio origen de la página: ni CDN de una JVM wasm, ni
   telemetría, ni fuentes. Se comprueba conduciendo chromium y registrando cada petición
   (`studio/prueba-pestana.js`); **una petición fuera del origen rompe la prueba.** Si aun así se
   evaluara un runtime ajeno, su licencia se lee **antes** de integrarla: si no permite el uso, la
   fase muere y se escribe por qué.
5. **Idioma.** Prosa y comentarios en español con la ortografía completa (tildes, ñ) y **cero
   caracteres de otros alfabetos**; pasar el chequeo antes de commitear. En `../apkc` los comentarios
   son en inglés (estilo del upstream): no arrastrar esa convención aquí, pero tampoco acentuar
   nunca texto que sea literal de una herramienta o contenido de un fichero generado.
6. **Commits** `<type>(<scope>): <summary>` (fix|feat|docs|refactor|chore|ci|test), mensaje auditado.
   Todo cambio ya confirmado —código, documentación o configuración— se cierra con su commit: no se
   deja trabajo confirmado sin commitear.
7. **El registro tiene tres sitios y no son intercambiables.** Una medición nueva es un `§` en
   `docs/evidencia/NN-*.md` —con la excepción de nombres descriptivos ya indexados, como
   `cdp-boton-406.md`—, con el comando que la reproduce; `docs/evidencia.md` solo enruta y su tabla
   se actualiza con ese `§`. Si cambia lo que el subconjunto acepta o rechaza, actualiza **la fila** del
   inventario de la Fase 5 en `docs/plan.md` (y la tabla Estado del plan si cambia el estado de una fase).
   Este fichero **no admite bullets de hallazgos**: reglas, mapa, entorno, gate y la tabla de áreas — y no
   pasa de ~130 líneas: se lee entero en cada sesión; lo ya escrito está en `docs/situacion.md`, el recap.
8. **Verificación por capas: la punta primero, el gate al integrar.** `tools/entorno.sh` separa
   `test` (suite Go), `wasm` (hospedador de Node), `banco` (los cinco caminos) y `gate` (todo,
   con chromium). Al iterar, ejecuta primero el comando puntual del cambio —p. ej.
   `go test -run TestNombre -v .` en `apkc/`, o `node prueba.js`/`prueba-pestana.js` en `studio/`—
   y después la capa correspondiente (`test`, `wasm`); `gate` se reserva para la integración y para
   cerrar una fase. Pasar el gate completo en cada intento es caro y no añade evidencia: el gate es
   el oráculo final, no el de depuración. Si el cambio toca varias capas, sube de la punta al gate
   por orden, sin repetir las capas ya verdes salvo que el código cambie.
9. **`studio/` es un submódulo de `apkc-studio`.** El editor web tiene su propio repositorio
   (`github.com/Leonisaurov/apkc-studio`): sus cambios se commitean y se empujan **allí** primero, y
   después se actualiza el puntero del submódulo aquí (`git add studio`) en el mismo commit que los
   cambios de este repo que lo necesiten. No edites `studio/` y lo empujes solo en un sitio: el
   checkout de CI usa `submodules: recursive` y el gate se quedaría con el puntero viejo.
10. **Si el usuario pidió abrir el panel de progreso, se actualiza al cerrar cada tarea.** Marcar la fila
   en la tabla del plan (o el `actual.txt` de `$PREFIX/tmp/apkc-progreso/`) y regenerar
   `tareas.json` **no basta**: hay que copiarlo a `~/.cache/pantalla-secundaria/www/` y comprobar que el
   panel lo pinta. La página no se recarga: si el JSON no se copia, sigue enseñando lo anterior durante
   horas y el usuario trabaja con datos falsos.
11. **El estado es evidencia propia, y solo propia.** Antes de cambiar una fila del plan, responder
    estas cuatro preguntas:
    (1) ¿qué comando prueba **esa** fase? (2) ¿lo he ejecutado **después** del último cambio que la
    afecta? (3) ¿la evidencia es suya o de otra fase? (4) ¿el panel dice lo mismo que el plan?
    Si falta una, la fila se queda **pendiente** o **en verificación**; nunca «hecha» por analogía,
    por «debería funcionar» ni porque el cambio sea pequeño. Corolarios que ya fallaron:
    - **CI escrito no es CI verde**, y un workflow en el repo no verifica nada hasta que el job pasa.
    - **Empaquetar no es publicar**: si el sitio no está accesible en un host, la fase sigue pendiente.
    - **El alcance es el cambio**: relanzar el gate por un módulo no revalida ni invalida las demás
      fases; cada una conserva su estado y su prueba.
    - **No se anuncia «0 pendientes» ni «terminado»** hasta que la última fila tenga su prueba en
      verde sobre el árbol final.
 12. **Nada de temporales en tmpfs en escritorio.** `/tmp` es una tmpfs con cuota de usuario: `df`
     puede mostrar gigabytes libres y aun así fallar un `cat` de un kilobyte con `Disk quota exceeded`
     (medido el 2026-11-22, con 2,0 G acumulados en `/tmp/opencode`). Usa siempre
     `$HOME/.cache/apkc-web/…` para binarios, `PREFIX`, `TMP`, `GOTMPDIR`, perfiles de chromium y
     sondas, y fíjalos en disco antes de `tcr … tools/entorno.sh gate`. Un `starship init fish` que
     no define `enable_transience` es síntoma de esa cuota, no un fallo de fish. Si ya hay artefactos
     viejos en `/tmp/opencode`, muévelos a disco en lugar de borrarlos; no los dejes ahí. Al cerrar
     cada frente, y conforme se desocupa cada gate, limpia también los temporales en disco que ya no
     sirven (`PREFIX`, directorios de gate, perfiles de chromium, copias viejas): no los acumules
     hasta el final de la sesión. **Todo lo que esté bajo este directorio
     (`~/Develop/Go/apkc-web/`) o bajo su prefijo de temporales (`$HOME/.cache/apkc-web/…`) puedes
     borrarlo sin pedir confirmación cada vez**; conserva solo la evidencia ya registrada en `docs/`
     y lo que tenga un proceso vivo o sirva a la sesión actual.
 13. **El orquestador administra, no ejecuta.** El diagnóstico y la implementación se delegan: un plan
     del `planificador` pasa por `critico` **antes** de delegarse; cada `builder` que escribe se abre en
     worktree propio con su sesión movida allí, y el auditor no lleva worktree. En el encargo se dice
     «tú eres el subagente, yo soy el orquestador; no delegues, ejecuta y verifica en tu ruta». Los
     gates solo se corren con autorización expresa del usuario; para iterar, pruebas focales. Tras
     integrar y verificar un worktree —su contenido ya está commiteado— el orquestador puede borrarlo
     con `force: true` sin volver a pedir confirmación. El usuario autoriza **hasta 8 subagentes en
     paralelo**: mantén la cola llena con trabajo independiente; el límite lo marca esa autorización,
     no la prudencia de tokens.
14. **El único emulador es el submódulo `studio/apkc-emulador` (§357).** El padre ya no guarda pin
    espejo. Los SHAs iniciales `7230530011a2a595eaf44e2fe7124464fbfc16d1` y
    `10c37cb97454b611fa14aa107af6cbc63fb3467a` son históricos; las guardias vigentes están en la
    última actualización de esta regla. Al cerrar cada fase, comprueba que
    `git -C studio rev-parse HEAD:apkc-emulador` coincide con el pin vigente documentado al final de
    esta regla y que `git -C . rev-parse HEAD:studio` coincide con `git -C studio rev-parse HEAD`.
    Cualquier diferencia es un fallo, no un aviso.
    Actualización (getParentFile, fecha 2026-11-28): el pin pasó a
    `e65f98c7607390a7e1c1f0f89c6111d471023fa0`, hoy registro histórico fechado;
    `037948bb243577630003e1cefbaa90251f4d3e23` queda como registro histórico fechado.
    Actualización (fidelidad visual de F-Droid, fecha 2026-11-28): el pin pasó a
    `037948bb243577630003e1cefbaa90251f4d3e23`, hoy registro histórico fechado;
    `e887126c4da1eea86ffad4d8bfbe9ae16b72a9b1` queda como registro histórico fechado.
    Actualización (centros medidos de la barra, fecha 2026-11-28): el pin pasó a
    `e887126c4da1eea86ffad4d8bfbe9ae16b72a9b1`, hoy registro histórico fechado;
    `b4a5abcf91ca7c59c2791a383dabdf34184e1954` queda como registro histórico fechado.
    Actualización (frontera inerte, fecha 2026-11-28): el pin pasó a
    `b4a5abcf91ca7c59c2791a383dabdf34184e1954`, hoy registro histórico fechado;
    `23fd2085f1c445fe18a7f0d2ac09a1f73996790c` queda como registro histórico fechado.
    Actualización (geometría de Compose, fecha 2026-11-28): el pin pasó a
    `23fd2085f1c445fe18a7f0d2ac09a1f73996790c`, hoy registro histórico fechado;
    `b6d89f5ef6348547572f1c1693e12f3177bb1e80` queda como registro histórico fechado.
    Actualización (clic de fila en sesión viva, fecha 2026-11-28): el pin pasó a
    `b6d89f5ef6348547572f1c1693e12f3177bb1e80`, hoy registro histórico fechado;
    `a8f184ad7b776c702a1a4339f59fe1c20bebeae4` queda como registro histórico fechado.
    Nota (§358): el emulador subió y actualizó su gitlink en el mismo commit, así que el pin pasó de
    `563e991` a `4117a8f`; en su día fue la guardia, hoy ambos son registro histórico fechado.
    Nota (§368, registro histórico fechado): al integrar C → B → D → E, el pin pasó a
    `a2a6c29111783ee09f6e74729c4b303b0dd8242d` en el mismo commit del emulador; en su día fue la
    guardia vigente y la nota de §358 queda como registro histórico fechado.
    Actualización (familia de red, commit `3dbf574`): el pin pasó a `c448442…`; la nota de §368
    queda como registro histórico fechado.
    Actualización (lote integrado, commit `1e1bb03`): el pin pasó a `6a207cd…`; las notas de
    `563e991`, `4117a8f`, `a2a6c29`, `c448442`, `6a207cd` y `ec842d4` quedan como registros
    históricos fechados. Actualización (integración final, commit `688a7ad`): el pin pasó a
    `a83ebcd…`, hoy registro histórico fechado. Actualización (esquema de colores de Termux, commit
    `84a7b90`): el pin pasó a `bf7477e…`, hoy registro histórico fechado. Actualización (lote
    Boolean/gestor, commit `c179a0b`): el pin pasó a `2a42a846a87df44d66178ca9000aabdc764d9a04`,
    hoy registro histórico fechado. Actualización (filas del gestor, commit `69e798c`): el pin pasó
    a `0c01986d356c6eeb20a20809e5b96c74468d34ae`, hoy registro histórico fechado; `2a42a84…`
    queda como registro histórico fechado.
    Actualización (LayoutParams de Termux, commit `acc7d44`): el pin pasó a
    `c54e55114568b05947170a879f989e550b6766ee`, hoy registro histórico fechado; `0c01986…` queda
    como registro histórico fechado.
    Actualización (getLifecycle, fecha 2026-11-26): el pin pasó a `83560681816604d0445ae365c506e453196fff41`, hoy registro histórico fechado; `c54e55114568b05947170a879f989e550b6766ee` queda como registro histórico fechado.
    Actualización (saved state, fecha 2026-11-26): el pin pasó a `996ca07ea35735234713faaa4fc9ee8388720d02`, hoy registro histórico fechado; `83560681816604d0445ae365c506e453196fff41` queda como registro histórico fechado.
    Actualización (mLifecycleRegistry, fecha 2026-11-26): el pin pasó a `9a6ec572fc72dcb374e692d094b627b1960c8efc`, hoy registro histórico fechado; `996ca07ea35735234713faaa4fc9ee8388720d02` queda como registro histórico fechado. Actualización (FragmentActivity/getSavedStateRegistry, fecha 2026-11-26): el pin pasó a `c0e60ca39ee746abb5350fe4d6533de683d7467f`, hoy registro histórico fechado; `9a6ec572fc72dcb374e692d094b627b1960c8efc` queda como registro histórico fechado. Actualización (desreferencia de recursos, fecha 2026-11-26): el pin pasó a `26cf94ae33a85da82b05d7fc60e30a0307643ea6`, hoy registro histórico fechado; `c0e60ca39ee746abb5350fe4d6533de683d7467f` queda como registro histórico fechado. Actualización (split de dos argumentos, fecha 2026-11-26): el pin pasó a `3627870852d551d954c59039de25c6c4b89048c0`, hoy registro histórico fechado; `26cf94ae33a85da82b05d7fc60e30a0307643ea6` queda como registro histórico fechado.
    Actualización (integración final de -trimpath, Services y SplashScreen, fecha 2026-11-26): el pin pasó a `bc4946ad599be3a986b4364b6d45a7c23ed7acd2`, hoy registro histórico fechado; `3627870852d551d954c59039de25c6c4b89048c0` queda como registro histórico fechado.
    Actualización (servicios sin `os`, fecha 2026-11-26): el pin pasó a `8156934eb63d6e709d8a7f233be78634b981d015`, hoy registro histórico fechado; `bc4946ad599be3a986b4364b6d45a7c23ed7acd2` queda como registro histórico fechado.
    Actualización (seis familias ausentes, fecha 2026-11-26): el pin pasó a `b7854d6ad010518676e42f0090914c53eba89fda`, hoy registro histórico fechado; `8156934eb63d6e709d8a7f233be78634b981d015` queda como registro histórico fechado.
    Actualización (altura de la lista y texto de ApkShare, fecha 2026-11-26): el pin pasó a `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac`, hoy registro histórico fechado; `b7854d6ad010518676e42f0090914c53eba89fda` queda como registro histórico fechado.
    Actualización (Stream.filter desde el dex, fecha 2026-11-26): el pin pasó a `c57446f33bfdb90b32b507929f19e7d6635b9582`, hoy registro histórico fechado; `6e85f44ec9115fe8ca31d69a6f59b6dc106665ac` queda como registro histórico fechado.
    Actualización (intención de red WISP, fecha 2026-11-27): el pin pasó a `be84e07518e2e7abb49a2285a7520dc17e311559`, hoy registro histórico fechado; `c57446f33bfdb90b32b507929f19e7d6635b9582` queda como registro histórico fechado.
    Actualización (layouts e iconos reales, fecha 2026-11-26): el pin pasó a `629bb82e5ce204cf57199f5b149df50b6eb26ef5`, hoy registro histórico fechado; `be84e075…` queda como registro histórico fechado.
    Actualización (modelo del gestor de la cell: título desde `EXTERNAL_STORAGE` y posteo de `runOnUiThread`, fecha 2026-11-27): el pin pasó a `95c8929a912d7aa2befb9ef2aed4c2deb773ec7f`, hoy registro histórico fechado; `629bb82…` queda como registro histórico fechado.
    Actualización (reinicio de los permisos concedidos al arrancar la sesión y botón y diálogo de permisos en `studio`, fecha 2026-11-27): el pin pasó a `56ff007a2a7fd3b424f5c326ee44ee00e3e4ee69`, hoy registro histórico fechado; `95c8929a912d7aa2befb9ef2aed4c2deb773ec7f` queda como registro histórico fechado, junto a `629bb82…` y `be84e075…`.
    Actualización (drawables muestreados y `findViewById` recursivo, fecha 2026-11-27): el pin pasó a `701546677a4980fda88e4a90dcc434049bce816d`, hoy registro histórico fechado; `56ff007…`, `95c8929…`, `629bb82…` y `be84e075…` quedan como registros históricos fechados.
    Actualización (fusión de Compose con el gestor de permisos y tema oscuro, fecha 2026-11-27): el pin pasó a `32a3d511e9ec2b4ed64f2057ece7ec59c59d7a09`, hoy registro histórico fechado; conserva el Compose de `24c4b56…` y la visibilidad en contenedores, la medida `AT_MOST` y los colores del manifiesto de `95bb4eb…`. `7015466…`, `24c4b56…` y `95bb4eb…` quedan como registros históricos fechados. Actualización (entrega de permisos por callback y radio Bluetooth, fecha 2026-11-27): el pin pasó a `7c73d6d4a1b7ffe7d1ca9897a821783be8253793`, hoy registro histórico fechado; `32a3d511…` queda como registro histórico fechado. Actualización (concesión simulada de permisos, apps sembradas y filas alineadas, fecha 2026-11-27): el pin pasó a `74d3ef036d7e0f713c77637b8272af3934cad477`, hoy registro histórico fechado; `7c73d6d…` y `076a723…` quedan como registros históricos fechados. Actualización (fila correcta en la prueba de iconos del gestor, fecha 2026-11-27): el pin pasó a `aedcefda15d3b752ebde7e4770f4874177b96b20`, hoy registro histórico fechado; `74d3ef0…` queda como registro histórico fechado. Actualización (campo `solicitudesPermisos` en la ejecución, fecha 2026-11-27): el pin pasó a `806f2ea8b0a214b82dcc5394cb0c5374e38d9b75`, hoy registro histórico fechado; `aedcefd…` queda como registro histórico fechado. Actualización (`test_files` en la ROM canónica, fecha 2026-11-27): el pin pasó a `4bb5742c1db7942eaedc08a2f5e405c849b5b59e`, hoy registro histórico fechado; `806f2ea…` queda como registro histórico fechado. Actualización (filas del adaptador medidas por contenido, fecha 2026-11-27): el pin pasó a `852b500fb40839424482d49dcaff35cc07743d99`, hoy registro histórico fechado; `4bb5742…` queda como registro histórico fechado. Actualización (solo peticiones de permisos entregadas, fecha 2026-11-27): el pin pasó a `71956cac29680799c0a8c3aa067598ca8be5e7e4`, hoy registro histórico fechado; `852b500…` queda como registro histórico fechado. Actualización (apps reales en la ROM y helper de permisos del estudio, fecha 2026-11-27): el pin pasó a `aea4de6250936be69709b839ec6764aef97ef87c`, hoy registro histórico fechado; `71956ca…` queda como registro histórico fechado. Actualización (volcado de ROM con apps declaradas, fecha 2026-11-27): el pin pasó a `af40344cc4a35ce04aebaaf261d01378bc215ba4`, hoy registro histórico fechado; `aea4de6…` queda como registro histórico fechado. Actualización (fusión de la ROM parcial de Apps instaladas, fecha 2026-11-27): el pin pasó a `0db6d9631604f3bcd4ac621885e4eb90c06e2b4a`, hoy registro histórico fechado; `af40344…` queda como registro histórico fechado. Actualización (piso de minWidth/minHeight medido en ART, fecha 2026-11-28): el pin pasó a `4f5754d3c62ad52deffb3071a955e013b6c119a7`, hoy registro histórico fechado; `fed5e46…` queda como registro histórico fechado. Actualización (Snackbar desde resources.arsc, fecha 2026-11-28): el pin pasó a `13f8c4cc5d5177d5674863a625d4898ff4bffac1`, hoy registro histórico fechado; `4f5754d…` queda como registro histórico fechado. Actualización (decodificación JPEG en el emulador, fecha 2026-11-28): el pin pasó a `a8f184ad7b776c702a1a4339f59fe1c20bebeae4`, hoy registro histórico fechado; `13f8c4c…` queda como registro histórico fechado. Actualización (paquete real del helper de permisos, fecha 2026-11-28): el pin pasó a `fed5e4602b34d1776bdbee5b1391ebaf20300cdd`, hoy registro histórico fechado; `0db6d96…` queda como registro histórico fechado.
    Actualización (portada Compose en la sesión viva, fecha 2026-11-28): el pin pasó a `be462d5141f3106e72b3e76a5cd8e0335324161c`, hoy registro histórico fechado; `e65f98c7607390a7e1c1f0f89c6111d471023fa0`, `7c73d6d4a1b7ffe7d1ca9897a821783be8253793` y `fed5e4602b34d1776bdbee5b1391ebaf20300cdd` quedan como registros históricos fechados.
    Actualización (fail-closed de `APK_FDROID` en la portada de Compose, fecha 2026-11-28): el pin pasó a `4c2b1976b213219e7229ea4b32d56594ef3b44a2`, hoy registro histórico fechado; `be462d5141f3106e72b3e76a5cd8e0335324161c` queda como registro histórico fechado. Actualización (iteración del intérprete y cierre de NewPipe, fecha 2026-11-29): el pin pasó a `07cd10934d874f125df2fae90a9379069cca94c6`, hoy registro histórico fechado. Actualización (franja medida de las cinco apps de ejemplo, §458, fecha 2026-11-29): el pin pasó a `da4023f946869f5fc1fe8517adbd110fedc0367d`, hoy registro histórico fechado; `4c2b1976b213219e7229ea4b32d56594ef3b44a2` y `07cd10934d874f125df2fae90a9379069cca94c6` quedan como registros históricos fechados. Actualización (aridad del corte de reentrancia en `parchesInvocacion`, fecha 2026-11-29): el pin pasó a `ea9874904a652067b52c1d17dc5d8691c58a21ae`, hoy registro histórico fechado; `da4023f946869f5fc1fe8517adbd110fedc0367d` queda como registro histórico fechado. Actualización (cinco optimizaciones del intérprete con benchmark antes/después, fecha 2026-11-29): el pin pasó a `cb95f3135c2605e952f96f78eaf3418ed280bc69`, hoy registro histórico fechado; `ea9874904a652067b52c1d17dc5d8691c58a21ae` queda como registro histórico fechado. Actualización (benchmark de hash nativo de un `.so`, fecha 2026-11-29): el pin pasó a `e3fbb541e9e9da78ed38a7e30f9938255ee0ca38`, hoy registro histórico fechado; `cb95f3135c2605e952f96f78eaf3418ed280bc69` queda como registro histórico fechado. Actualización (inventario de librerías nativas del ZIP sin abrir su contenido, fecha 2026-11-29): el pin pasó a `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768`, hoy registro histórico fechado; `e3fbb541e9e9da78ed38a7e30f9938255ee0ca38` queda como registro histórico fechado. Actualización (palanca horizontal del menú del Gestor, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `18d6dc0bc1389735dfbd3619de97615b990d1007`; `0e43d2a57d54ac992b03cb6b121524c345d450ba` y `baf31b466d3d1904a30f30532d4fc1bdb516d3fe` quedan como registros históricos fechados y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (cabecera del Gestor con textSize medido, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `72ffa4996d539ccb6845c874b8de80e96269aade`; `18d6dc0bc1389735dfbd3619de97615b990d1007` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (tinta de los botones sin color declarado, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `6fe485d42c610fb8bb837054ef60104dbfe1f1a7`; `72ffa4996d539ccb6845c874b8de80e96269aade` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (diálogos publicados por el intérprete pintados en la vista previa, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `ad072f98768f8784ec9f9ad8fcbe032b147b669b`; `6fe485d42c610fb8bb837054ef60104dbfe1f1a7` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (altura de fila del menú del Gestor a 60dp, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `e628a380f6335220853aa54aba0e8224e62089dc`; `ad072f98768f8784ec9f9ad8fcbe032b147b669b` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (texto tecleado en el EditText conservado y repintado, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `13a3c5bc7bfaa449b6317506dc86da89df9c4727`; `e628a380f6335220853aa54aba0e8224e62089dc` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (piso de altura de los botones anclado en la pintura, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `bb333c5803ab7f06219589673317ab1e32476485`; `13a3c5bc7bfaa449b6317506dc86da89df9c4727` queda como registro histórico fechado y el pin del emulador sigue vigente en `f8a44768…`, sin cambios. Actualización (getAdapter genérico para ApkShare y aviso de nativos no ejecutados, fecha 2026-11-29): el pin del emulador pasó a `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6` y el gitlink `HEAD:studio` del padre a `f485216457d69a799fb5c4b1c86a155275296382`, que fueron los que exigió la guardia hasta la auditoría R-3; `f8a44768c1b1bb6b53dabf7af55d6dfb30e8e768` y `bb333c5803ab7f06219589673317ab1e32476485` quedan como registros históricos fechados. Actualización (correcciones de OPFS, del gate de la pestaña y de la fuga de esquema del relay, fecha 2026-11-29, auditorías R-1/R-2): el gitlink `HEAD:studio` del padre pasó a `3c98d4c9ff0417c789b1063d5bcee2c72b449721` (integrado en el padre como `547927f`); `f485216457d69a799fb5c4b1c86a155275296382` queda como registro histórico fechado. Actualización (rename restaura el origen antes de retirar el destino, fecha 2026-11-29, ciclo 2 de la crítica de R-3): el gitlink `HEAD:studio` del padre pasó a `ad423ba14f5d41d1bde555c707b1b9cb5b69ccb2` (integrado en el padre como `9dfac69`); `3c98d4c9ff0417c789b1063d5bcee2c72b449721` queda como registro histórico fechado. Actualización (gate real de R-3: tarea `cwd` asíncrona, `kotlin-stdlib` en el SDK real y promesa con subconjunto, fecha 2026-11-29): el gitlink `HEAD:studio` del padre pasó a `1b87b99e311ceb371390c36a887c5538e572c9ec` (integrado en el padre como `b2a631d`); `ad423ba14f5d41d1bde555c707b1b9cb5b69ccb2` queda como registro histórico fechado. Actualización (medición de los EditText sobre el modelo repintado, fecha 2026-11-30, gate de R-3): el gitlink `HEAD:studio` del padre pasó a `d72fdf7659bb815b87a4ab009107d5929196b5fe` (integrado en el padre como `85d9841`); `1b87b99e311ceb371390c36a887c5538e572c9ec` queda como registro histórico fechado. Actualización (limpieza del perfil de chromium en CI, fecha 2026-11-30): el gitlink `HEAD:studio` del padre pasó a `9da9780085c17eb45febb4a0c7b921721158569d`; `d72fdf7659bb815b87a4ab009107d5929196b5fe` queda como registro histórico fechado. Actualización (muestra del relleno del botón lejos del glifo, fecha 2026-11-30, CI de R-3): el gitlink `HEAD:studio` del padre pasó a `6c306ea7e3b9ea50fa27926d4498543a2010284a`; `9da9780085c17eb45febb4a0c7b921721158569d` queda como registro histórico fechado. Actualización (aviso de licencia de los recortes y auditoría de relays, fecha 2026-11-30, cierre de R-3): el gitlink `HEAD:studio` del padre pasó a `4c9af2f40f3c16021a21d421c3e68e317fde1e66`; `6c306ea7e3b9ea50fa27926d4498543a2010284a` queda como registro histórico fechado. Actualización (falsificación del gate externo con lista incompleta, fecha 2026-11-30): el gitlink `HEAD:studio` del padre pasó a `16fc3031c376faacc3e8be26d897d4c8c8c20afa` y el pin del emulador estaba en `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6` en ese momento. `4c9af2f40f3c16021a21d421c3e68e317fde1e66` queda como registro histórico fechado.
    Actualización (DEX cargados visibles en Registro, fecha 2026-12-01): el pin pasó a
    `6c1e1acd6a9f98297da5a6dcb6b1b79ee117a0bc` y el gitlink `HEAD:studio` del padre a
    `1f8b7910a0d3c3e600f32bf7707bf6296e6690cc`.
    Actualización (causas estructuradas de corte, fecha 2026-12-01): el pin pasó a
    `ffb1638b6c802fae9d363ffb536ff238aa9bfd1f` y el gitlink `HEAD:studio` del padre a
    `41917a7d933e7c540258af8b4f2ee91b32001ee0`; ambos quedan como registros históricos.
    Actualización (diagnósticos tipados de API sin stub, fecha 2026-12-01): el pin vigente pasó a
    `a28d627b0d7ce47ce888bd55a7ef0fa2411eefc7` y el gitlink `HEAD:studio` del padre a
    `bce502242c6d5ccf490c5d34ee0ef1ecc129c849`; ambos quedan como registros históricos.
    Actualización (intentos `System.load*` vinculados con el inventario `.so`, fecha 2026-12-01): el
    pin vigente pasó a `f2d366f3e851ddd208de1e9921add2e2439fcfd1` y el gitlink `HEAD:studio` del
    padre a `94dfab7f19c09057111bbf45e8b577fd56824e6a`.
    Actualización (§487, `layout_alignParentBottom`, fecha 2026-12-01): el pin pasó a
    `529d4f2916c80b5f25763af326ee162492993cf6` y el gitlink `HEAD:studio` a
    `4a0ae1d2373410a5254e60ff8a5940c3254dd330`; ambos quedan como registros históricos.
    Actualización (§488, selector XML con shape por defecto, fecha 2026-12-01): el pin vigente pasó a
    `dfcc4ef757b34c0dd2d920d66d53bda7698603e5` y el gitlink `HEAD:studio` a
    `35e63091a198dc7c1df8846d0eddadc7b685ad02`. Los pins anteriores quedan como registros históricos.
    Actualización (§489, configuración del contrato preview v2, fecha 2026-12-01): el pin vigente pasó a
    `30b177b086f064997c16fea2cea31e5261ff7e99` y el gitlink `HEAD:studio` a
    `07de15553b21216c0bb6e5dbf930114ec45f8785`; los pins anteriores quedan como registros históricos.
    Actualización (§490, owner simbólico en diagnósticos API, fecha 2026-12-01): el pin vigente pasó a
    `5ac7cb16432d0f0cd4368e9711a6a683fe07dee9` y el gitlink `HEAD:studio` a `eda345635abc76dde59d36a483017c264f8d7648`; los pins anteriores quedan como registros históricos.
    Actualización (§491, índice de diagnósticos por aviso, fecha 2026-12-01): el pin del emulador sigue en
    `5ac7cb16432d0f0cd4368e9711a6a683fe07dee9` y el gitlink `HEAD:studio` pasó a `b2593aa975b2d799f891a8379105e57c93e050e5`; los pins anteriores quedan como registros históricos.
    Actualización (§492, cabecera ELF comparada con ABI, fecha 2026-12-01): el pin del emulador pasó a
    `8202ce261b4da3d5f6219962ddae11ab72f7232f` y el gitlink `HEAD:studio` a
    `11d5920a4d25d4c0a6e625574d75989b9303b2c4`; ambos quedan como registros históricos.
    Actualización (§493, dependencias y símbolos ELF acotados, fecha 2026-12-01): el pin del emulador pasó a
    `35cbd831267ae78637428b4438c9000d88969d8b` y el gitlink `HEAD:studio` a
    `6fdeebb4fdfa2d382ece5c8cb2e5195ee303e774`; ambos quedan como registros históricos.
    Actualización (§495, benchmark del parser ELF nativo/WASM, fecha 2026-12-01): el pin del emulador pasó a
    `a7220d3f545726db9c9199c897bd82cf2180802f` y el gitlink `HEAD:studio` a
    `25183109dffc2cefb14018f01f3fe3ef1cfe0766`; ambos quedan como registros históricos.
    Actualización (§499, Compose real y cobertura DEX/runtime, fecha 2026-12-01): el pin vigente del
    emulador es `74b563587679748917eb785d4169c98d7c83498c` y el gitlink `HEAD:studio` es
    `7f2113cdbabbe360d73501f33c620ac99171451e`; `a7220d3f545726db9c9199c897bd82cf2180802f`
    y `25183109dffc2cefb14018f01f3fe3ef1cfe0766` quedan como registros históricos.
    Actualización (§499, navegación Compose con APK real, fecha 2026-12-01): el pin vigente del
    emulador es `cc8283d01d0e81f193bae77ad4ff84954b17c0c2` y el gitlink `HEAD:studio` es
    `058872e029f646db281bd71e788b1484807241fc`; los pines previos de §499 quedan como registros
    históricos.
    Actualización (§500, callsite de LazyColumn y defaults de anotación Java, fecha 2026-12-01):
    el pin vigente del emulador es `e2514943123fd9de635d6b4891e58987511b9bee` y el gitlink
    `HEAD:studio` es `d8d605bf0dfd1c237087748bbe7c2929b3e2b904`; `cc8283d01d0e81f193bae77ad4ff84954b17c0c2`
    y `058872e029f646db281bd71e788b1484807241fc` quedan como registros históricos.
    Actualización (§501-§502, jerarquía de reflexión, mapas, Lifecycle y aritmética de coma flotante,
    fecha 2026-12-01): el pin vigente del emulador es `fcd55d866b921ae74a2933b7c165641cd0fadb23` y
    el gitlink `HEAD:studio` es `4d1201c2e3e32e2b059b6b20e3904f031f4ac3a6`; los pines de §500
    quedan como registros históricos. APK Compose real: dos pulsaciones y árbol esperado, cero API
    sin soporte, 26 avisos restantes y `aproximado=true`; la suite Go pasó con seis fixtures externos
    omitidos y el build WASM terminó bien. Evidencia `docs/evidencia/103-compose-runtime-apis.md`.
    Subir el emulador exige actualizar ese gitlink en el **mismo commit**. La fuente canónica la
    resuelve `tools/materializar-emulador.sh` (argumento, `APKC_EMULADOR_DIR`,
    `studio/apkc-emulador`) sin cambiar el contrato de 44 ficheros ni su `cmp` byte a byte.
    Actualización (§503, valores DEX/AppCompat y AttributeSet AXML, fecha 2026-12-01): el pin vigente
    del emulador es `ea57ccc5538e68b9e1e2e1b68777677cf5adc15b` y el gitlink `HEAD:studio` es
    `2f3b3fad7f0cc6776b29a3954e6d4b501854f7f8`; `fcd55d866b921ae74a2933b7c165641cd0fadb23` y
    `4d1201c2e3e32e2b059b6b20e3904f031f4ac3a6` quedan como registros históricos. La suite amplia Go
    pasó con seis pruebas de fixtures externos omitidas; el CLI y WASM compilaron. Evidencia:
    `docs/evidencia/104-dex-signed-values-appcompat.md`.
    Actualización (§514, carga de dependencias JNI ARM64, fecha 2026-12-02): el pin del emulador es
    `3cfddb450e8e1d327df189796841b449e125cd92` y el gitlink `HEAD:studio` es
    `b8f58891ce1d2b21fb36afb80e222a68611b99c3`; los de §503 quedan como registros históricos. La
    suite amplia Go, el build WASM y Chromium pasan; seis pruebas externas se excluyeron. Evidencia:
    `docs/evidencia/115-jni-needed-transitive.md`.
    Actualización (§515, JNI_OnLoad de Glide WebP real, fecha 2026-12-02): el pin del emulador es
    `940ca328292100c2c9e0e5a71975ecade8cfcaf0` y el gitlink `HEAD:studio` es
    `40a468762f9a2b8d6abf24e70032687de849ee55`; los de §514 quedan como registros históricos. La
    suite amplia, el build WASM y Chromium pasan; seis pruebas externas se excluyeron. Evidencia:
    `docs/evidencia/116-glide-webp-jni-real.md`.
    Actualización (§516, decode WebP real por JNI y Bitmap RGBA en Go/WASM, fecha 2026-12-02): el pin
    del emulador es `7709fd03fa15bfe78153b9083c126e7e650dc0dc` y el gitlink `HEAD:studio` es
    `c8716d37083d24fba2a7798558e117f0277b7d27`; los de §515 quedan como registros históricos. La
    suite Go amplia pasó en 122.490 s con seis fixtures externos omitidos, build WASM y Chromium
    pasan; en el fixture real decodifica un WebP 2×2 y verifica los píxeles por JNI y desde Dalvik.
    Evidencia: `docs/evidencia/117-glide-webp-real-decode.md`.
    Actualización (§517, Bitmap Glide en ImageView, renderer raíz y muestreo acotado, fecha 2026-12-02):
    el pin del emulador es `2043c5c687987a0af6e7d92190e720e00ffcd90e` y el gitlink `HEAD:studio` es
    `b56084fff0599f76e69d25de1c34c9a4fb8ca70d`; los de §516 quedan como registros históricos. La
    suite Go amplia pasó en 128.094 s con seis pruebas externas omitidas; Go/WASM/Node y Chromium
    verifican el WebP 2×2 hasta el canvas (128.880 píxeles opacos), con 270 comprobaciones y cero
    fallos; los setters vacíos eliminan el `src` XML anterior. Evidencia:
    `docs/evidencia/118-glide-bitmap-imageview-preview.md`.
    Actualización (§518, strings JNI en Go/WASM/Chromium, fecha 2026-12-02): el pin del emulador es
    `ee62ab6d5d5b4b30a2676f876deb4311eb734cb4` y el gitlink `HEAD:studio` es
    `8e13fbb86e6b9e526a28002afe0048b70042da80`; los de §517 quedan como registros históricos. La
    suite Go amplia pasó en 127.315 s con seis pruebas externas omitidas; la APK fixture de 1.895 bytes
    llama `GetStringUTFLength` desde una DSO ARM64 y Chromium entrega `7`/`0`, con 270 comprobaciones
    y cero fallos. Evidencia: `docs/evidencia/119-jni-string-apis-go-wasm.md`.
    Actualización (§519, JNI critical y regiones de strings, fecha 2026-12-02): el pin del emulador
    sigue en `ee62ab6d5d5b4b30a2676f876deb4311eb734cb4` y el gitlink `HEAD:studio` en
    `8e13fbb86e6b9e526a28002afe0048b70042da80`. `GetStringCritical`/`ReleaseStringCritical` y las
    regiones UTF-16/modified-UTF-8 pasan en Go nativo y WASM/Node; suite Go amplia 138.154 s y Chromium
    270 comprobaciones/0 fallos. Evidencia: `docs/evidencia/120-jni-critical-y-regiones.md`.
    Actualización (§520, campos JNI de instancia `int`/`long`, fecha 2026-12-02): emulador
    `8df6ac58efad0a4ec5f271cd50e70738d4bad89a`, gitlink de Studio
    `b28e8841a2b9a967df4536c55ee8ac9531cc7ec3`; la APK de tres DSO entrega `7, 0, 1, 2, 1, 2`
    en Chromium/WASM (270 comprobaciones, 0 fallos). Suite Go amplia 139.427 s, con seis pruebas
    externas excluidas; la corrida sin excluir fixtures falta `APK_FDROID` y `preview-post.json`.
    Evidencia: `docs/evidencia/121-jni-campos-instancia-int-long.md`.
    Actualización (§521, campos JNI de referencia, fecha 2026-12-02): `Get/SetObjectField` usa los
    IDs cacheados y mantiene identidad Dalvik; una APK con cuatro DSO imprime `7, 0, 1, 2, 1, 2, 1, 1`.
    Go nativo y WASM/Node pasan; Chromium termina 270/0, 595 solicitudes locales y cero WebSockets.
    Suite Go amplia 138.013 s con seis pruebas de fixtures ausentes excluidas. Evidencia:
    `docs/evidencia/122-jni-campos-referencia-instancia.md`.
    Actualización (§522, campos estáticos JNI, fecha 2026-12-02): `GetStaticFieldID` y
    `Get/SetStatic*Field` conectan `int`, `long` y objeto con los estáticos DEX. La APK con seis DSO
    produce catorce líneas en Chromium/WASM (270/0, 600 solicitudes locales, 0 WebSockets); la
    suite Go amplia pasa en 144.239 s con seis pruebas externas omitidas. Evidencia:
    `docs/evidencia/123-jni-campos-estaticos.md`.
    Actualización (§523, campos JNI con arrays de referencias, fecha 2026-12-03): los campos de
    instancia/estáticos aceptan descriptores de array; `GetArrayLength` y slots 173/174 leen y
    escriben `Object[]`. La APK con DSO ARM64 confirma identidad al escribir el elemento y devuelve
    16 líneas en Chromium/WASM (270/0, 602 solicitudes locales, 0 WebSockets). WASM de producción:
    19.907.976 bytes (`f8fe6d6c…`); suite Go amplia 138.053 s con seis fixtures externas excluidas.
    Evidencia: `docs/evidencia/124-jni-campos-arrays.md`.
    Actualización (§524, inicialización de clase por JNI, fecha 2026-12-03): `GetStaticFieldID` y
    los accesos static llaman al inicializador de clase DEX. La APK con DSO ARM64 confirma
    `39, 39, 39, 1`: dos lecturas nativas y una ejecución de `<clinit>`. Chromium termina 270/0,
    602 solicitudes locales y cero WebSockets; suite Go amplia 146.922 s con seis fixtures externas
    excluidas. WASM: 19.915.024 bytes (`f3212a6e…`). Evidencia:
    `docs/evidencia/125-jni-inicializacion-clase.md`.
    Actualización (§525, campos JNI primitivos, fecha 2026-12-03): los slots de instancia y estáticos
    leen/escriben `boolean`, `byte`, `char`, `short`, `float` y `double`; el test directo cubre los seis
    pares. Una APK con DSO ARM64 confirma que `byte` envuelve de 127 a -128 en DEX y Chromium/WASM.
    Chromium termina 270/0 con 632 solicitudes locales y cero WebSockets. WASM: 19.939.644 bytes
    (`93b3fcf1…`). Evidencia: `docs/evidencia/126-jni-campos-primitivos.md`.
    Actualización (§526, JNI `int[]`, fecha 2026-12-03): el guest añade `NewIntArray`, elementos,
    regiones y acceso crítico; el puente comparte el arreglo entre DEX y JNI. Una DSO ARM64 suma 7
    al índice 1 de `{4,10,2}` y DEX observa `17` como retorno y en el arreglo. Go nativo, WASM/Node
    y Chromium pasan; Chromium termina 270/0, 575 solicitudes locales y cero WebSockets. WASM:
    19.981.038 bytes (`9baf95aa…`). Evidencia: `docs/evidencia/127-jni-int-arrays.md`.
    Actualización (§527, JNI `long[]`, fecha 2026-12-03): `NewLongArray`, elementos, regiones y
    acceso crítico preservan enteros con signo de 64 bits; la APK/DSO suma 7 a `1099511627786` y
    DEX vuelve a observar `1099511627793`. Go nativo, WASM/Node y Chromium pasan; Chromium termina
    270/0, 588 solicitudes locales y cero WebSockets. WASM: 20.026.189 bytes (`998a3b87…`).
    Evidencia: `docs/evidencia/128-jni-long-arrays.md`.
    Actualización (§528, JNI `boolean[]`, fecha 2026-12-03): creación, elementos, regiones y acceso
    crítico preservan el descriptor `[Z`, distinto de `[B`, y normalizan valores no cero a `JNI_TRUE`. Una
    APK/DSO copia un booleano existente a otro índice y el DEX confirma retorno y mutación. La suite
    `nativearm64` pasa en Go y WASM/Node; Chromium termina 270/0, con 602 solicitudes locales y
    cero WebSockets, y ejecuta la APK mediante el worker WASM. Evidencia:
    `docs/evidencia/129-jni-boolean-arrays.md`.
    Actualización (§529, JNI `char[]`/`short[]`, fecha 2026-12-03): almacenamiento de 16 bits con
    descriptor separado, `char` sin signo y `short` con signo; la APK DEX/DSO prueba los resultados
    `65537, 1, -32750, -32750` en Go, WASM/Node y Chromium. `nativearm64` pasa completa en ambos
    targets; Chromium termina 270/0, 632 solicitudes locales y cero WebSockets. WASM de producción:
    19.833.632 bytes (`bac11c68…`). La suite de raíz requiere seis pruebas excluidas por recursos
    externos; la corrida completa WASM también tropieza con pruebas host-only que usan `os/exec`.
    Evidencia: `docs/evidencia/130-jni-char-short-arrays.md`.

    Actualización (§530, JNI `double[]`, fecha 2026-12-03): creación, elementos, regiones, acceso
    crítico y referencias locales/globales preservan bits IEEE-754; la APK DEX/DSO cambia `4.0` a
    `2.0` y Dalvik comprueba retorno y mutación en Go, WASM/Node y Chromium. `nativearm64` y la suite
    raíz (con las seis exclusiones de fixtures externas) pasan. Chromium termina 270/0, con 648
    solicitudes locales y cero WebSockets. Evidencia: `docs/evidencia/131-jni-double-arrays.md`.
    Actualización (§531, arrays primitivos creados/devueltos desde JNI, fecha 2026-12-03): los ocho
    slots `New*Array` conservan descriptor, signo y ancho al regresar a DEX; el frame local libera
    el handle tras copiar el contenido. La APK/DSO crea y devuelve `[D`; `nativearm64`, WASM/Node,
    la suite raíz con seis exclusiones por fixtures ausentes y Chromium pasan. Chromium termina
    270/0, con 632 solicitudes locales y cero WebSockets. WASM de producción: 19.898.926 bytes
    (`4625a0cd…`). En ese corte seguían pendientes `NewObjectArray` y arrays de referencias. Evidencia:
    `docs/evidencia/132-jni-primitivas-creadas-retornadas.md`.
    Actualización (§532, arrays de referencias creados por JNI, fecha 2026-12-02): `NewObjectArray`
    usa el slot 172; conserva tipo, elemento inicial e identidad al volver a DEX. Una APK/DSO devuelve
    `String[]`; Go, WASM/Node y Chromium pasan. Chromium termina 270/0, con 602 solicitudes locales y
    cero WebSockets; la suite raíz pasa en 147.086 s con seis exclusiones por fixtures ausentes. El
    WASM mide 19.919.169 bytes (`f0bc6854…`). Sigue pendiente asignabilidad general de clases,
    covarianza, `ArrayStoreException` y arrays anidados. Evidencia:
    `docs/evidencia/133-jni-object-arrays-newobjectarray.md`.
    Actualización (§533, escalares JNI `float`/`double`, fecha 2026-12-02): argumentos mezclados
    viajan en V0–V7 de AAPCS64 y `double` retorna por D0. Una APK/DSO calcula `1.5f + 2.625 =
    4.125` en Go, WASM/Node y Chromium; Chromium termina 270/0 con 597 solicitudes locales.
    WASM de producción: 19.922.115 bytes (`49cd4558…`). Evidencia:
    `docs/evidencia/134-jni-double-escalar.md`.
    Actualización (§534, asignabilidad JNI de arrays de referencias, fecha 2026-12-02): el guest
    conserva clases dinámicas, consulta superclases/interfaces DEX y aplica covarianza anidada.
    APK/DSO escribe `Child` en `Base[]` y `Marker[]`; una escritura de `Object` en `String[]` se
    rechaza sin mutar el slot. Suite raíz: 143.542 s con seis exclusiones externas; Chromium 270/0,
    602 solicitudes y cero WebSockets. Evidencia: `docs/evidencia/135-jni-arrays-asignabilidad-runtime.md`.
    Actualización (§535, excepciones JNI pendientes, fecha 2026-12-02): `ExceptionCheck`,
    `ExceptionOccurred` y `ExceptionClear` observan y limpian `ArrayStoreException`; el puente la
    entrega al DEX y el handler `catch` la captura. `Throw`/`ThrowNew` tienen cobertura focal. La APK
    ARM64 pasa Go, WASM/Node y Chromium 270/0 (597 solicitudes, cero WebSockets), con marcador
    explícito de captura DEX; la suite raíz pasa en 137.487 s con seis exclusiones externas. No equivale a toda la política de excepciones JNI/ART.
    Evidencia: `docs/evidencia/136-jni-excepciones-pendientes-arraystore.md`.
    Actualización (§536, callbacks DEX desde JNI, fecha 2026-12-02): la DSO ARM64 invoca
    `recordNative(int)` por `CallVoidMethodA` y consulta el campo con `CallIntMethodA`; la APK imprime
    `37, 37` en Go, WASM/Node y Chromium. Chromium 270/0, 571 solicitudes y cero WebSockets. Suite
    raíz: 138.477 s con seis exclusiones externas. Solo están cubiertos estos dos slots A y métodos DEX presentes; otras familias
    `Call*Method` siguen pendientes. Evidencia: `docs/evidencia/137-jni-callbacks-java-desde-dso.md`.
    Actualización (§537, retorno de objeto desde callback DEX, fecha 2026-12-03):
    `CallObjectMethodA` devuelve desde una DSO el objeto de `readPayload()` con la misma identidad;
    DEX imprime `1`. Go nativo, WASM/Node, suite raíz (136.678 s con seis exclusiones) y Chromium
    pasan; Chromium termina 270/0, 595 solicitudes locales y cero WebSockets. Solo se añade este
    slot A; las demás familias/variantes JNI y callbacks a APIs externas siguen pendientes. Evidencia:
    `docs/evidencia/138-jni-object-callbacks.md`.
    Actualización (§538, retorno booleano por callback DEX, fecha 2026-12-03): `CallBooleanMethodA`
    pasa `isPositive(int)` a DEX y normaliza ambos resultados `1, 0`; Go nativo, WASM/Node, suite raíz
    (141.420 s con seis exclusiones) y Chromium pasan. Chromium termina 270/0, 603 solicitudes
    locales y cero WebSockets. Las demás familias/variantes JNI y APIs externas siguen pendientes.
    Evidencia: `docs/evidencia/139-jni-boolean-callbacks.md`.
    Actualización (§539, callback DEX `long`, fecha 2026-12-03): `CallLongMethodA` entrega a DEX
    `jvalue.j=1099511627786`, suma 7 y retorna `1099511627793` completo. Go nativo, WASM/Node, suite
    raíz (142.059 s con seis exclusiones) y Chromium pasan; Chromium termina 270/0, 588 solicitudes
    locales y cero WebSockets. Las demás firmas/familias JNI y APIs externas siguen pendientes.
    Evidencia: `docs/evidencia/140-jni-long-callbacks.md`.
    Actualización (§540, callback DEX `double`, fecha 2026-12-03): `CallDoubleMethodA` usa el slot
    60, convierte el patrón IEEE-754 del `return-wide` DEX y entrega `3.125` en D0. Go nativo,
    WASM/Node, suite raíz (150.317 s con seis exclusiones) y Chromium pasan; Chromium termina 270/0,
    583 solicitudes locales y cero WebSockets. Evidencia:
    `docs/evidencia/141-jni-double-callbacks.md`.
    Actualización (§541, callback DEX `float`, fecha 2026-12-03): `CallFloatMethodA` usa el slot 57,
    interpreta los bits IEEE-754 del `return` DEX y entrega `1.625` en S0. Go nativo, WASM/Node,
    suite raíz (155.725 s con seis exclusiones) y Chromium pasan; Chromium termina 270/0, 610
    solicitudes locales y cero WebSockets. Evidencia: `docs/evidencia/142-jni-float-callbacks.md`.
    Actualización (§542, callbacks DEX `byte`/`char`/`short`, fecha 2026-12-03): `CallByteMethodA`,
    `CallCharMethodA` y `CallShortMethodA` validan B/C/S y aplican extensión con signo/sin signo;
    la APK devuelve `-128`, `65535` y `-32768`. Go nativo, WASM/Node, suite raíz (155.133 s con seis
    exclusiones) y Chromium pasan; Chromium termina 270/0, 602 solicitudes locales y cero WebSockets.
    Evidencia: `docs/evidencia/143-jni-byte-char-short-callbacks.md`.
    Actualización (§543, callback estático DEX `int`, fecha 2026-12-03): una DSO usa
    `GetStaticMethodID`/`CallStaticIntMethodA`, pasa `11,31` en `jvalue[]` y recibe `42` de
    `sumStatic(II)I`. Go nativo, WASM/Node, suite raíz (167.264 s con seis exclusiones) y Chromium
    pasan; Chromium termina 270/0, 602 solicitudes locales y cero WebSockets. Evidencia:
    `docs/evidencia/144-jni-static-int-callback.md`.
    Actualización (§544, callbacks estáticos DEX primitivos, fecha 2026-12-03): se implementan
    `CallStaticBoolean/Byte/Char/Short/Int/Long/Float/Double/VoidMethodA` con descriptor exacto,
    normalización de enteros estrechos y retornos ARM64 en X0/S0/D0. Tres DSOs verifican boolean,
    double y void; las pruebas directas cubren las nueve variantes y un rechazo de descriptor. Go
    nativo, WASM/Node y Chromium pasan; Chromium termina 270/0 con 602 solicitudes locales y cero
    WebSockets. Suite raíz con las seis exclusiones externas: `ok github.com/ajinasokan/apkc
    142.058s`; `nativearm64` termina en 0.111 s. WASM 20.298.253 bytes (`bb581451…`), APK
    22.610 bytes (`3d1dcfbd…`), tres DSOs de 4.928 bytes cada una. Evidencia:
    `docs/evidencia/145-jni-static-primitive-callbacks.md`.
    Actualización (§545, callback de objeto estático DEX, fecha 2026-12-03): `CallStaticObjectMethodA`
    conserva `Bitmap.createBitmap` y ahora invoca métodos estáticos DEX de retorno de referencia.
    Una APK devuelve a Java el mismo objeto que el método DEX obtiene del campo estático; DEX confirma
    la identidad. Pruebas directas validan `jvalue.l`, null y el Bitmap 3×2. Go nativo, WASM/Node,
    Chromium y suite raíz pasan; Chromium termina 270/0 con 602 solicitudes locales y cero
    WebSockets. Suite con seis exclusiones: 145.813 s (`nativearm64` 0.092 s). WASM 20.305.592 bytes
    (`b98ba5f4…`), APK 23.303 bytes (`ebf726ae…`), DSO 4.928 bytes (`8c77056d…`). Evidencia:
    `docs/evidencia/146-jni-static-object-callbacks.md`.
    Actualización (§550, creación de objetos DEX desde JNI, fecha 2026-12-03): el slot 30
    `NewObjectA` decodifica `jvalue[]`, valida clase/ID/constructor y recibe una instancia DEX
    después de ejecutar `<init>`. Una APK fixture llama desde una DSO ARM64 y DEX observa el campo
    `73`; los tests también cubren referencias locales, errores de clase/ID y excepción pendiente.
    Evidencia: `docs/evidencia/151-jni-new-object-a.md`.
    Actualización (§551, constructores JNI variádicos, fecha 2026-12-03): slots 28 y 29 agregan
    `NewObject` y `NewObjectV` al mismo puente DEX; registros ARM64 y `va_list` ya crean la misma
    instancia que `NewObjectA`. Tres DSOs independientes prueban las tres convenciones con
    `NativePayload(int)` y verifican `73` desde DEX. Evidencia: `docs/evidencia/152-jni-new-object-variadic.md`.
    Actualización (§552, llamadas JNI con excepción pendiente, fecha 2026-12-03): el guest permite
    solo las operaciones de recuperación que implementa (consulta/limpieza de excepción, borrado
    de referencias y liberaciones JNI); otra llamada `JNIEnv` falla sin reemplazar la excepción.
    Una DSO de APK recorre `ExceptionCheck`/`ExceptionClear`; Go/WASM/Node y Chromium pasan. Evidencia:
    `docs/evidencia/153-jni-pending-exception-policy.md`.
    Actualización (§553, retornos de objetos JNI, fecha 2026-12-03): el guest contrasta la clase real
    devuelta con el descriptor del método mediante la jerarquía DEX; subtipos pasan, incompatibles y
    jerarquías desconocidas fallan sin filtrar referencias locales. DEX/DSO valida callbacks de
    instancia y estáticos en Go, WASM/Node y Chromium. Evidencia:
    `docs/evidencia/154-jni-object-return-assignability.md`.
    Actualización (§554, cadena de errores de `<clinit>` por JNI, fecha 2026-12-03): el pin del
    emulador fue `fdce39180acc13fa2a21c458aa2199a778a7bc88`, con gitlink de Studio
    `71b5d2fc0dd05075e8d767edb5c7417791385858`. Actualización (§555, callback JNI a
    `String.length()`, fecha 2026-12-03): pin vigente del emulador
    `c2ae849225a1fc1a382a42bda4c01a9e47975a3f`, gitlink vigente de Studio
    `a38a1d3ce861946a0a742d835d7595397f5ea8c7`; las dos guardias de arriba deben coincidir. La APK
    fixture prueba `GetObjectClass` → `GetMethodID` → `CallIntMethodA` y devuelve longitudes UTF-16
    `6`/`3` desde `String.length()`. Suite Go amplia 132.734 s con seis exclusiones externas;
    Chromium 270/0, 570 solicitudes locales, cero WebSockets. Evidencia:
    `docs/evidencia/156-jni-string-method-callback.md`.
    Actualización (§556, callback JNI a `String.charAt`, fecha 2026-12-03): pin vigente del emulador
    `bc4c054f29d3562c3932aabab67318562c837c19`, gitlink vigente de Studio
    `53cb78f9877e14fa1f52e607b4df5d9556c2242c`; las guardias deben coincidir. La APK comprueba
    `CallCharMethodA` sobre `charAt(I)C` con la unidad `ñ` y los dos sustitutos del emoji. Suite Go
    amplia 122.545 s con seis exclusiones; Chromium 270/0, 586 solicitudes locales, cero WebSockets.
    Evidencia: `docs/evidencia/157-jni-string-charat-callback.md`.
    Actualización (§557, callback JNI a `String.equals(Object)`, fecha 2026-12-03): la DSO ARM64 usa
    `CallBooleanMethodA`; DEX valida igualdad, diferencia, un par con emoji y `null` (`1,0,1,0`).
    La suite Go amplia termina en 131.787 s con seis exclusiones; Chromium 270/0, 593 solicitudes
    locales y cero WebSockets. APK `fd1b7c16…`, DSO `0ab143b7…`, WASM `74635783…`. Evidencia:
    `docs/evidencia/158-jni-string-equals-callback.md`.
    Actualización (§558, callback JNI a `String.startsWith(String)`, fecha 2026-12-03): pin vigente
    del emulador `ea9e43c02f84865d2289b44ed79048db3939b7a6`, gitlink vigente de Studio
    `39683c6a2dff897455e23da193869e115f49aaa7`; las guardias deben coincidir. El stub compara
    unidades UTF-16; DEX/DSO comprueba `1,0,1,0`, y el test directo cubre prefijo vacío y NPE de null.
    Focales nativa 0.036 s y WASM/Node 1.600 s; suite amplia 117.628 s con seis exclusiones;
    Chromium 270/0, 587 solicitudes locales y cero WebSockets. APK `d0f37789…`, DSO `51aff8fd…`,
    WASM `2cd0b73b…`. Evidencia: `docs/evidencia/159-jni-string-startswith-callback.md`.
    Actualización (§559, callback JNI a `String.indexOf(String)`, fecha 2026-12-03): pin vigente
    del emulador `07f41d785f66432b628f740cf8e59525e1c012c9`, gitlink vigente de Studio
    `228e948d8c66189a0583b1017b2c9c4fc0598376`; las guardias deben coincidir. El stub devuelve
    índices UTF-16 y conserva `(String,int)`, incluido cadena vacía y NPE de null. Focales Go
    0.040 s y WASM/Node 1.731 s; suite amplia 130.722 s con seis exclusiones; Chromium 270/0,
    580 solicitudes locales y cero WebSockets. APK `e124d447…`, DSO `8fe388c1…`, WASM `771aaec7…`.
    Evidencia: `docs/evidencia/160-jni-string-indexof-callback.md`.
    Actualización (§560, retorno String por callback JNI, fecha 2026-12-03): pin vigente del emulador
    `25b45688ddca38dcfa3c96e1ebb8441e3bafce33`, gitlink vigente de Studio
    `84a40756981ec44126eb4d72446aed4b1a9d3086`; las guardias deben coincidir. Una DSO usa
    `CallObjectMethodA` para `String.substring(I)String`; el objeto GuestString vuelve a DEX y sus
    contenidos se comprueban con `equals`, incluidos emoji y cadena vacía. Focal WASM/Node 1.595 s;
    suite amplia 131.828 s con seis exclusiones; Chromium 270/0, 602 solicitudes locales y cero
    WebSockets. APK `68efdff4…`, DSO `9aedf7ae…`, WASM `77bd2d20…`. Evidencia:
    `docs/evidencia/161-jni-string-substring-object-callback.md`.
    Actualización (§561, callback JNI a `String.concat(String)`, fecha 2026-12-03): pin vigente del
    emulador `fbaaaf8b277c7291eb8a7ed76d93c8883272a3b1`, gitlink vigente de Studio
    `d205476da18a7fb8a43e5163962547641ba01fc9`; las guardias deben coincidir. Se valida un
    argumento `jstring` y un retorno String como referencia DEX (`1,1,1`); el test directo comprueba
    Unicode, cadena vacía y NPE de null. Focal nativa 0.029 s y WASM/Node 2.088 s; suite amplia
    129.664 s con seis exclusiones; Chromium 270/0, 596 solicitudes locales y cero WebSockets.
    APK `8931f46a…`, DSO `983439e1…`, WASM `7ae72f49…`. Evidencia:
    `docs/evidencia/162-jni-string-concat-callback.md`.
    Actualización (§562, callback JNI a `String.compareTo(String)`, fecha 2026-12-04): pin vigente del
    emulador `90de0cde46d3f89046798d9d149acd75c520f138`, gitlink vigente de Studio
    `fb219dc276c80829c2f9c3c974e557a703b71617`; las guardias deben coincidir. La DSO obtiene
    `compareTo(Ljava/lang/String;)I` por `GetMethodID` y lo ejecuta con `CallIntMethodA`; DEX
    comprueba ambos órdenes, igualdad y orden de unidades sustitutas UTF-16 (`1,1,1,1`). Go nativo,
    WASM/Node, suite amplia, build WASM, `node prueba.js` y Chromium pasan. La suite amplia tarda
    131.149 s con seis exclusiones por insumos ausentes; Chromium termina 270/0, 601 solicitudes
    locales y cero WebSockets. APK `7fca005a…`, DSO `194315b4…`, WASM `73cdc9de…`. Evidencia:
    `docs/evidencia/163-jni-string-compareto-callback.md`.
    Actualización (§563, callback JNI a `String.contains(CharSequence)`, fecha 2026-12-04): pin del
    emulador `63432a125aa523d8b5bbb570e3bd82a9dd45ac44`, gitlink vigente de Studio
    `b00640c37e4e98b5ddde959c85862847b75a2b03`; las guardias deben coincidir. Se valida el
    descriptor de interfaz `CharSequence` con un argumento `jstring`, `CallBooleanMethodA`, orden
    UTF-16, secuencia vacía, emoji y NPE de null; el caso previo de null falló antes de corregir el
    fallback. Una prueba directa incluye `StringBuilder`. Go nativo, WASM/Node, suite amplia, build,
    `node prueba.js` y Chromium pasan. Suite: 133.520 s y seis exclusiones externas; Chromium 270/0,
    603 solicitudes locales y cero WebSockets. APK `1144b368…`, DSO `0d5f9e40…`, WASM `0fbc1746…`.
    Evidencia: `docs/evidencia/164-jni-string-contains-callback.md`.
    Actualización (§564, callback JNI a `String.lastIndexOf(String)`, fecha 2026-12-04): pin vigente
    del emulador `b9dc3e1495573d06762f22f9519c9075155baaf5`, gitlink vigente de Studio
    `931134808a752e7815de039b6cabd4b70be3645b`; las guardias deben coincidir. La DSO llama `lastIndexOf(String)`
    por `CallIntMethodA`; DEX valida el punto de una extensión, búsqueda por emoji UTF-16, -1 y
    aguja vacía. La prueba directa cubre también `fromIndex`, null y `lastIndexOf(int)`. Go nativo,
    WASM/Node, suite amplia, build, `node prueba.js` y Chromium pasan. Suite: 132.281 s con seis
    exclusiones externas; Chromium 270/0, 574 solicitudes locales y cero WebSockets. APK
    `3c364ca3…`, DSO `3417f9bf…`, WASM `d5204cb1…`. Evidencia:
    `docs/evidencia/165-jni-string-lastindexof-callback.md`.
    Actualización (§565, callback JNI a `String.endsWith(String)`, fecha 2026-12-04): pin vigente del
    emulador `67b3375848ddf4a09e9137ad69496a9b6fb72901`, gitlink vigente de Studio
    `610430ca7c2452d8944294af0988013987a4a9a0`; las guardias deben coincidir. La DSO ejecuta
    `endsWith(Ljava/lang/String;)Z` por `CallBooleanMethodA`; DEX comprueba el sufijo emoji, uno
    distinto, la cadena completa y un prefijo que no es sufijo. El test directo cubre NPE, sufijo
    vacío y largo. Suite Go amplia 132.892 s con seis exclusiones; Chromium 270/0, 600 solicitudes
    locales y cero WebSockets. APK `a3899606…`, DSO `7b48e9c3…`, WASM `f197a2f2…`. Evidencia:
    `docs/evidencia/166-jni-string-endswith-callback.md`.
    Actualización (§566, callback JNI a `String.equalsIgnoreCase(String)`, fecha 2026-12-04): la DSO
    ARM64 ejecuta `GetMethodID`/`CallBooleanMethodA`; DEX confirma `1,1,1,1,0`, incluyendo sigma,
    `I`/`ı` y Kelvin. El test directo encontró y corrigió la diferencia de `strings.EqualFold` frente
    a Java 17; revisa mapeos simples y null. Suite amplia 137.841 s con seis exclusiones; WASM/Node,
    build reproducible, `node prueba.js` y Chromium 270/0 pasan. Chromium registra 632 peticiones
    locales y cero WebSockets. Pin del emulador `b691bdf06f1f6ac22c58c172441b931b19dc3e9c`,
    gitlink de Studio `9c61576d16240aadc77740ba84c54edb8e7c7a27`. APK `9a61e376…`, DSO
    `f60ae50c…`, WASM `3afd4a57…`. Evidencia:
    `docs/evidencia/167-jni-string-equalsignorecase-callback.md`.
    Actualización (§567, callback JNI a `String.regionMatches`, fecha 2026-12-04): ambos overloads
    comparan slices UTF-16; el overload `ignoreCase` trata pares suplementarios y aplica el mapeo
    simple de casing. La DSO llama `(ZILjava/lang/String;II)Z` por `CallBooleanMethodA`; DEX
    devuelve `1,1,0`. Tests nativos, WASM/Node, build WASM, suite amplia, `node prueba.js` y
    Chromium 270/0 pasan; seis pruebas de fixtures externos quedan excluidas. Chromium registra 604
    peticiones locales y cero WebSockets. Pin del emulador `5a7622ba57fad2de3c9ab722055b90fc9473a5b0`,
    gitlink de Studio `1af9e113b43dc26ab4defd3ffa8605c6a88138ed`. APK `9fa3441b…`, DSO
    `a3e547b4…`, WASM `04ff474c…`.
    Evidencia: `docs/evidencia/168-jni-string-regionmatches-callback.md`.
    Actualización (§587, transporte de terminal PTY de Termux por la sesión persistente, fecha
    2026-12-04): `preview --sesion` acepta bytes por FD/PID, publica salida UTF-8 o Base64, conserva
    hasta 1 MiB por terminal y 16 instantáneas, y rechaza entradas a descriptores obsoletos. La
    prueba con el DEX y DSO reales, la suite Go amplia y el build WASM pasan con tres exclusiones
    por `android-stub-34-full.jar` ausente. Pin del emulador
    `a8e4ea822d19a8a295a1fc48680d087679cf38fe`, gitlink de Studio
    `24e7c99612db0a5f6f2a31a5fc279b5c33b8ad35`. WASM
    `8f2b01853463e058912d2cbd87c94dafeae1f44a59ac2836257154e7a9470af5`. Evidencia:
    `docs/evidencia/188-termux-preview-session-pty-transport.md`.
    Actualización (§589-§590, bootstrap Termux y controles PTY de Studio, fecha 2026-12-04): la
    APK real supera HiddenApiBypass, inicia y enlaza el servicio, ejecuta la DSO bootstrap `getZip`
    y lee el script de segunda etapa desde la ROM Go; Termux se detiene en `2>&1` y limpia el
    prefijo. Studio muestra sesiones PTY y envía texto por FD/PID en sus dos superficies, pero falta
    la prueba end-to-end desde la APK Termux real en navegador. Focales nativas, WASM/Node,
    `node prueba.js` y Chromium pasan; suite nativa restante pasa excluyendo 111 casos por falta de
    JDK 17 y `android-stub-34-full.jar`. Pin del emulador
    `d033bd24a87658f45647a51898a4e7c8b3195c67`, gitlink de Studio
    `c2ba17b7b7ddb74bd28666c09cc1f682c04967b7`. WASM de producción
    `98f1249322faf584b17b2e96a958266d50f879f03bd2137808e613c7ff41c98e`. Evidencia:
    `docs/evidencia/190-termux-bootstrap-shell-runtime.md` y
    `docs/evidencia/191-studio-terminal-pty.md`.
    Actualización (§591, PATH ROM y frontera ELF, fecha 2026-12-04): el AST Go alcanza el
    `nano.postinst` real; PATH se resuelve solo en la ROM y `update-alternatives` termina con 126
    explícito, sin ejecución de ELF/host y con cleanup confirmado. Pin del emulador
    `2565faa02ff731ef9e22ffd72a84d2630e7a71f2`, gitlink de Studio
    `caa95c1874f0f2428dbb898ddd5556fe404f2424`, commit raíz `e6be8bf`. WASM optimizado
    22.336.117 bytes, SHA-256 `4216d0306dea6152efec57bdb46e355ce49b40d718678f7e97e2d0dfbd462c22`;
    gzip `-9` 5.462.742 bytes, SHA-256
    `3a104a5c21f5a5b034efdc4bcaa6d262947e12e40e994b1d16f916f06989efa2`. Evidencia:
    `docs/evidencia/192-termux-rom-path-elf-frontier.md`.
    Actualización (§592-§593, RELR y segunda etapa Termux, fecha 2026-12-05): el loader Go aplica
    RELR directo/bitmap en un `ET_DYN` sintético sin secciones; la APK Termux real completa su
    segunda etapa mediante applets ROM acotados y copia el preload sin cargarlo. Pasan las suites
    `nativearm64` nativa y WASM/Node con DSO AndroidX/Termux reales, los tests focales de la APK y
    la vista previa Go/WASM `--sin-ejecutar` del APK montado. El emulador sigue sin ejecutar el ELF
    `update-alternatives` ni el DSO preload. El pin vigente del emulador es
    `6e551c77170e5e97fe52cf8e1bc7a9f562442a70`, el gitlink vigente de Studio es
    `2732e311e467b572d66770857963e69a40312357` y el commit raíz de implementación es
    `b9b0ff2e6798879d538bcf89d3914490a9598f6a`. El WASM de producción mide 22.820.052 bytes,
    SHA-256 `5db7db1f39fc2f16102692d3bc28885702d6a7eaa9038a8ed57c2948b4fbe236`, gzip `-n -9`
    5.570.856 bytes. Evidencia: `docs/evidencia/193-elf-relr-go.md` y
    `docs/evidencia/194-termux-second-stage-go-applets.md`.

    Actualización (§594, inspección del ELF Termux real, fecha 2026-12-05): el test DEX/JNI/ARM64
    exporta bajo demanda `bin/update-alternatives` del ZIP oficial para `readelf`. El PIE AArch64
    `ET_DYN` (42.480 bytes, `48f05e7d…04d43ce`) entra en `0x5b50`, requiere
    `/system/bin/linker64` y `libc.so`, lleva 84 relocaciones RELA y usa `fork`/`waitpid`/`execvp`;
    no se intentó ejecutarlo. El test focal pasa y la ruta quedó anotada como siguiente frontera.
    Pin vigente del emulador `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink vigente de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de evidencia
    `34e866a1e18742383c9b30fb93fddaedacb799b6`. Evidencia:
    `docs/evidencia/195-termux-update-alternatives-elf.md`.


    Actualización (§595, primer proceso PIE AArch64 en Go, fecha 2026-12-05): `RunStaticPIE` carga
    un `ET_DYN` autocontenido, arma `argv/envp/auxv` y ejecuta `write`/`exit` por un dispatcher Go
    acotado. El fixture de ocho instrucciones devuelve `guest\n` y código 7; las suites
    `nativearm64` nativa y WASM/Node pasan con las DSO AndroidX/Termux y el `update-alternatives`
    real como metadata ELF. El PIE real que pide `/system/bin/linker64` se rechaza y no se ejecuta.
    WASM: 22.822.014 bytes, SHA-256
    `f7539333cbef7b473a7ca1f6043c7f8a8ffa55cd912785896d39f7adce26deb1`, gzip `-n -9` 5.571.290.
    Pin vigente del emulador `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink vigente de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz `cfccd55c6d0ff894b7301a960989cf0d6f69ee86`.
    Evidencia: `docs/evidencia/196-elf-static-pie-process-go.md`.

    Actualización (§596, relocaciones del PIE Termux real, fecha 2026-12-05):
    `LoadAt` mapea el `update-alternatives` ARM64 oficial y resuelve sus 84 RELA con 64 imports
    ligados a direcciones guest inertes: 20 `RELATIVE`, cuatro `GLOB_DAT` y 60 `JUMP_SLOT`.
    Pasan la suite `nativearm64` nativa y WASM/Node usando AndroidX, `libtermux.so` y el ELF real.
    No se ejecuta el entry ni se cargan linker64/libc con semántica Bionic. El pin del emulador es
    `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de evidencia
    `d61af7c7fa8d298836d6890a4376162d68bb7eb7`. Evidencia:
    `docs/evidencia/197-termux-pie-real-relocations-go.md`.

    Actualización (§597, importación ELF versionada, fecha 2026-12-05): el loader Go lee
    `DT_VERSYM`/`DT_VERNEED`/`DT_VERDEF` sin section headers y carga el PIE Termux real con 64
    imports `LIBC` de `libc.so`, tipo/binding/visibilidad contrastados, y direcciones guest inertes;
    expone también las definiciones externas por versión para el linker siguiente. Suites
    `nativearm64` nativa y WASM/Node pasan con AndroidX, Termux y `update-alternatives`; WASM de
    producción 22.887.017 bytes, SHA-256
    `057b1a1eb73214cc1aea6af3078f2678a428eacae753cc92f6587ecc058f9031`, gzip `-n -9` 5.579.797.
    Sigue sin cargar linker64/libc ni ejecutar el entry. Pin del emulador
    `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de implementación
    `1b009dc108f752d46388998362ff9e6e246fe41c`. Evidencia:
    `docs/evidencia/198-termux-symbol-version-go.md`.

    Actualización (§598, ejecución de Bionic real en el CPU Go, fecha 2026-12-05): con la `libc.so`
    AArch64/API 26 del SDK, el loader mapea 1.848 relocaciones y conserva 1.313 exports; los cinco
    imports versionados de `libdl.so` quedan como direcciones inertes. El CPU Go ejecuta el `strlen`,
    `strcmp` y `strcpy` reales (9 bytes/20 instrucciones, comparación 0/-16 y copia de 10 bytes).
    Se corrigen `BICS` y se añaden `REV`/`CLZ`. Suites `nativearm64` nativa y WASM/Node pasan con
    AndroidX, Termux, el PIE real y la libc del SDK; WASM de producción 22.890.601 bytes, SHA-256
    `26193b4cdd793be201849fc5735426a82df192e92366665d68b233c51eea60b8`, gzip `-n -9` 5.583.344.
    No se ejecuta el proceso Termux ni se carga `libdl` real. Pin del emulador
    `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz
    `f2a9651b818e01d6787f1f68f91108e8240c6048`. Evidencia:
    `docs/evidencia/199-termux-bionic-string-functions-go.md`.

    Actualización (§599, imports Termux enlazados a exports Bionic, fecha 2026-12-05): el loader
    conserva SONAME/NEEDED/RUNPATH sin section headers y resuelve los 64 imports `LIBC` del PIE
    real `update-alternatives` contra exports de la libc Android 26. Pasa `nativearm64` nativo y
    WASM/Node con AndroidX y tres fixtures reales de Termux/SDK. WASM de producción 22.900.854
    bytes, SHA-256 `f4f8a4b6cdb36bee9d3a21561ab4aedbb5555e84534a8258dd27022f52d76620`, gzip
    `-n -9` 5.586.224 bytes. El entry del PIE aún no se ejecuta. Pin del emulador
    `cd3fe173a2a258d8308f53ce3caefa6e9054816a`, gitlink de Studio
    `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de implementación
    `b95784015e3053922fa19999e9f62c64b4bc729e`. Evidencia:
    `docs/evidencia/200-termux-bionic-export-linker-go.md`.

    Actualización (§600, primitivas de memoria Bionic en CPU Go, fecha 2026-12-05): el CPU ejecuta
    `memcpy`, `memmove`, `memset` y `memcmp` de la libc ARM64/API 26 real sobre buffers guest; se
    corrige el tratamiento de `PRFM` como hint sin efecto. Suites `nativearm64` nativa y WASM/Node
    pasan con las cuatro fixtures reales. WASM de producción 22.901.072 bytes, SHA-256
    `c78ac081423bae11393936d20e70acfa58d34c93d82c9cb237d0d0ccc6f84d25`, gzip `-n -9` 5.586.611.
    Sigue sin ejecutar el PIE Termux. Pin del emulador `cd3fe173a2a258d8308f53ce3caefa6e9054816a`,
    gitlink de Studio `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de implementación
    `1c7945979e4413c6feb015f3657e8d7f5c10d9d6`. Evidencia:
    `docs/evidencia/201-termux-bionic-memory-functions-go.md`.

    Actualización (§601, entry dinámico real de Termux, fecha 2026-12-05): el linker Go carga el PIE
    `update-alternatives`, libc Bionic ARM64/API 26 y TLS mínimo, y ejecuta `--help` en 39.628
    instrucciones con salida 0 y 2.429 bytes. Se añaden `UMULH`/`SMULH`, SIMD `SHL`/`ADD`/lógica,
    `UMOV` y `RBIT`; `mmap` ahora descuenta rangos liberados o reemplazados. Suites `nativearm64`
    nativa y WASM/Node pasan con cuatro fixtures reales. WASM de producción 22.922.675 bytes,
    SHA-256 `69ae204631a1e2c483eef075ff80b67bea578dc484e25ce56dae3e6dadf47e59`, gzip `-n -9`
    5.590.097 bytes. El paquete raíz general tiene tres pruebas bloqueadas por
    `android-stub-34-full.jar` ausente y `TestElBinarioDexa` por VCS stamping; esa focal pasa con
    `GOFLAGS=-buildvcs=false`. Quedan VFS, instalación, `libdl` real, constructores, procesos hijos
    y conexión a `Runtime.exec`/PTY. Pin del emulador `cd3fe173a2a258d8308f53ce3caefa6e9054816a`,
    gitlink de Studio `6bbdce81e13ee49ee6c5908d8546914f211a83e1`, commit raíz de implementación
    `546e6f53a0f50f6cac74ee968d94ab370b059655`. Evidencia:
    `docs/evidencia/202-termux-process-entry-go.md`.

    Actualización (§602, lectura de VFS desde procesos dinámicos, fecha 2026-12-05):
    `openat`/`read`/`lseek`/`close`/`fstat`/`newfstatat` usan la VFS guest con límites explícitos;
    un PIE sintético la lee y el PIE Termux real conserva el pase `--help`. Suites `nativearm64`
    nativa y WASM/Node pasan; la suite amplia deja tres fallos por el `android-stub-34-full.jar`
    ausente. Pin vigente del emulador `d88265693f9b62f11bfaa7f43739c32e7a8622f3`, gitlink de Studio
    `7fc62b419a5df941c22d9387be568cf24a28e010`, commit raíz de implementación
    `760cce664f1bed9530314f1be0a50e7e46d74ca7`. Evidencia:
    `docs/evidencia/203-termux-process-vfs-go.md`.

    Actualización (§603, escritura de archivos desde PIE guest, fecha 2026-12-05): `openat` y
    `write` admiten mutaciones acotadas con capability opcional; la ROM privada conserva los bytes,
    permisos y límites. PIE sintético de escritura, `nativearm64` nativa y WASM/Node pasan; el intento
    con ELF Termux real recibe los seis argumentos de `--install`, pero retorna `Usage` sin mutar la
    VFS de prueba. Build WASM 24.859.320 bytes, SHA-256
    `bfeadc5f32e1e23b8870887c53f8a887116fd523201d932b60b084b49bcd7f44`, gzip 6.132.942 bytes.
    Pin vigente del emulador `7e71aa5578d355de17d171c346e5194f02f8efe9`, gitlink de Studio
    `e1a4e774f10749bf05aa46399424ccbd87d702cd`, commit raíz de implementación
    `60b7ee4b53e500e42fc04bea480d8ac1fb3ebbe7`. Evidencia:
    `docs/evidencia/204-termux-process-vfs-write-go.md`.

    Actualización (§611, espera PTY y prompt Termux, fecha 2026-12-05): el pin del emulador pasó a
    `0cece3dc145ffcb834f81661a498c0312061f7aa` y el gitlink `HEAD:studio` a
    `69ea45859628be3b0486676a8b17e67356711d26`. Ambos commits se empujaron a
    `codex/emulador-audit`; el cambio Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§612, input PTY y fallo del allocator Bionic, fecha 2026-12-05): el test del
    emulador quedó en `68e5b8debfe3e258f59b6e322176399d498963a1`; Studio fija ese submódulo en
    `07b84c99f8592c9ecb1694b4968d3525055037a3`. Ambos commits están empujados a
    `codex/emulador-audit`. Go registra que Bash acepta stdin y termina 134 por `free` inválido en
    `je_free`; no se da por ejecutada la orden. El siguiente trabajo es reproducir y corregir el
    estado de heap con libc Bionic y Bash antes de conectar el DOM. Implementación y evidencia en
    la rama web `codex/termux-final`.

    Actualización (§633, `dlopen` desde JNI y APK fixture, fecha 2026-12-07): el pin del emulador
    pasó a `11d21cd910d6a7483be6136e990173f43e607bfc` y el gitlink `HEAD:studio` a
    `bedea1524f5ff1a4df88158b837cb4cc7043d9e7`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§634, libc Bionic desde JNI, fecha 2026-12-07): el pin del emulador pasó a
    `d30a8d5638f4f4752481a93eebc0d721ab114775` y el gitlink `HEAD:studio` a
    `56b42e4bc06a2dd2d8f6281d7dad4be061ecbc6f`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§635, dlopen/dlsym de libc desde JNI, fecha 2026-12-07): el pin del emulador
    pasó a `3bf3e69c992704a064276d79ee4644c49e80d844` y el gitlink `HEAD:studio` a
    `acf213d8b589e236717cb2fb014cb4bbfe0870b9`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§636, Termux JNI con perfil Bionic, fecha 2026-12-07): el pin del emulador
    pasó a `865a2aef92df48b0d5024ebef01c9151c1c8c8ff` y el gitlink `HEAD:studio` a
    `3247e348775b7ac8f4373b18e82817d2ae70326e`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§637, libm Bionic desde DEX/JNI, fecha 2026-12-07): el pin del emulador
    pasó a `a63faeb10dcff2c8d24ffae26a1d909ad1073329` y el gitlink `HEAD:studio` a
    `9c20a627f1c0ab9773ad9b346bfeaab61b9cad05`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§638, wrapper `dlopen` real de Bionic desde DEX/JNI, fecha 2026-12-07): el pin
    del emulador pasó a `796d2c55c8a45450b8c4dd3460d2fc1aeeb9f85a` y el gitlink `HEAD:studio` a
    `4b44128ce129a10be003497cb0dd0c2f48d85d66`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§639, wrapper `dlsym` real de Bionic desde DEX/JNI, fecha 2026-12-07): el pin
    del emulador pasó a `6bf4b9b9e45ea48ade4b88dbd5074081303be809` y el gitlink `HEAD:studio` a
    `10b0c9e1052fdc23a34c3be32171b4db08ac2a4f`. Ambos commits están empujados a
    `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§640, wrappers `dlerror`/`dlclose` reales de Bionic desde DEX/JNI, fecha
    2026-12-07): el pin del emulador pasó a `b5736785dc60ebd38d3718ecbd5914ed97c053ec` y el
    gitlink `HEAD:studio` a `8b89ee971ba15d83de20bdf20103025246451234`. Ambos commits están
    empujados a `codex/emulador-audit`; el runtime Go/WASM y la evidencia quedan en la rama web
    `codex/termux-final`.

    Actualización (§641, descarga DSO al último dlclose, fecha 2026-12-07): el pin del emulador
    pasó a b3456a93d93017c60fc581d5456fe18ab90e57a6 y el gitlink HEAD:studio a
    7333393a6403f2f892d7e98b2c530a37aef1ddbe. Ambos commits están empujados a
    codex/emulador-audit; el runtime Go/WASM y la evidencia quedan en la rama web
    codex/termux-final.

15. **Cola llena mientras haya trabajo pendiente.** El orquestador mantiene ocupados los 8
    subagentes autorizados siempre que exista trabajo independiente pendiente: auditorías,
    verificaciones, documentación y diagnóstico cuentan. No se dejan huecos por prudencia de
    tokens ni se reporta «cola baja» si queda algo por hacer. Antes de afirmar un número, se
    cuentan los hijos activos; si una tarea es secuencial se ejecuta directamente y el hueco
    se ocupa con otro frente. Ninguna instrucción de este fichero autoriza trabajo idéntico en
    dos frentes: cada frente lleva objetivo, ruta y criterio distinto.

16. **Sin push salvo petición expresa.** El orquestador no publica ni pregunta por el `git push`
    en cada cierre: los commits quedan locales y solo se empujan cuando el usuario lo pida
    explícitamente en esa sesión. El único fin operativo conocido del push es generar el
    `android.jar` en GitHub Actions; publicar la página, sincronizar evidencia o «tener el remoto
    al día» no justifican insistir. Si algo depende del remoto (CI), se dice una vez con su motivo
    y se sigue trabajando en local; al cierre se reporta el estado de la rama sin volver a pedirlo.

17. **Delegar antes que narrar.** El orquestador no reporta el número de subagentes ni el
    contador de la cola: eso no es trabajo. Antes de cada respuesta, revisa el plan, los worktrees
    y los frentes abiertos, busca trabajo pendiente y lo delega con objetivo, rutas y criterio
    distinto. Si no hay nada nuevo, cierra lo que haya terminado; nunca se queda solo informando
    de que hay menos agentes activos.

18. **La métrica guía, no manda.** Ningún cambio se hace solo para que suba un número: SSIM,
    `contadores`, `PASS` o `paridad=true` son instrumentos de guía, nunca el objetivo. Antes de
    tocar código se entiende el sistema, se planifica la causa y se conserva lo que ya funcionaba;
    todo aquí está relacionado y una "mejora" que rompe una pantalla, recorta un texto o desplaza
    un botón es una regresión, aunque la métrica suba. En fidelidad visual se mira la foto con
    `read`, se describe lo que difiere y se corrige la causa real; el oráculo se usa como control,
    no como árbitro. Si la métrica mejora pero el resultado visible empeora, se revierte y se
    rediseña. Todo cambio pasa por `critico` adversativo antes de integrarse; QA ejecuta y mide,
    el crítico falsifica la conclusión. No se anuncia "ya está" hasta que la evidencia visible y
    la auditoría adversativa coincidan.

## Entorno (Termux/Android aarch64)

- Rutas: `$PREFIX=/data/data/com.termux/files/usr`, `HOME=/data/data/com.termux/files/home`. Nunca
  `/tmp`, `/usr/bin`, `/etc`. Shebangs absolutos. El shell interactivo del usuario es fish: envolver
  asignaciones de entorno en `sh -c '...'`.
- Comando pesado por `tcr` (`tcr -j 1 -q -- <cmd>`), jamás `-j$(nproc)`. Antes de algo caro:
  `free -m` y `df -h "$PREFIX"`.
- **Go candidato fijado en 1.27.5** (migración aislada de §312): `tools/entorno.sh` antepone `$HOME_REAL/sdk/go1.27.5/bin`
  al PATH y `tools/wasm-exec-hash.sh` valida versión y SHA de `wasm_exec.js` antes de copiarlo. No
  usar el Go del sistema (`go1.27.4-X:nodwarf5`) para compilar este repo; no borrar el toolchain fijado.
- **Dependencias de las pruebas de paridad en este escritorio**: `JAVAC17=/home/leonisauro/opt/jdk17/bin/javac`
  (existe; también está `/home/leonisauro/opt/jdk21/bin/javac`) y el jar de stubs sin borrado
  `/home/leonisauro/.cache/apkc-web/androidjar/android-stub-34-full.jar`, seleccionable con
  `APKC_ANDROID_JAR_STUB` (`apkc/javaemisor_vuelta_generica_test.go:59-74`). **No** están en
  `~/.local/share/opencode/.cache/apkc-web/...`: buscarlos ahí produce un falso «incierto por entorno».
- **El shell puede arrancar con `HOME=/home/leonisauro`**, que no tiene `Develop/` ni `Android/`; el repo
  y el SDK viven bajo `/data/data/com.termux/files/home`. Los guiones que usan `$HOME/Develop` o `../apkc`
  fallan con ENOENT. `tools/entorno.sh` fija `HOME`, `PREFIX`, `ANDROID_HOME` y `PATH`, y evita repetir
  asignaciones en cada comando.
- El SDK está en `~/Android` (`platforms/android-34/android.jar`) y el JDK en
  `$PREFIX/lib/jvm/java-21-openjdk`. Las build-tools accesibles son `~/Android/build-tools/34.9.0/`, unos
  enlaces **nuevos** a los binarios del paquete (`$PREFIX/bin/{aapt,aapt2,apksigner,d8,zipalign}`): los
  enlaces viejos de `34.0.0` quedaron con el contexto SELinux del usuario anterior tras un reset de fábrica
  y son inaccesibles (ni `readlink` ni `unlink`). **El número de la carpeta no puede superar al de la
  platform**, porque apkc deriva de ahí la platform (`35.0.0` pedía `android-35`, que no existe).
  `studio/e2e.sh` y `banco/banco.sh` eligen la carpeta más alta con `sort -V`. Tras ese reset `rish`
  desapareció del PATH; el banco usa entonces **`/usr/sbin/sudo`** (el del sistema; el `sudo` de Termux no
  encuentra un `su` que soporte `-c`) y copia el `BOOTCLASSPATH` de `zygote64`, porque sin él
  `app_process64` aborta con `BOOTCLASSPATH and DEX2OATBOOTCLASSPATH must not be empty`.
- **Dos trampas de wasm ya conocidas**: (a) `go test -exec=$GOROOT/lib/wasm/go_js_wasm_exec` falla
  con `total length of command line and environment variables exceeds limit` si no se le da
  `env -i`; (b) sin `GOOS=js GOARCH=wasm` el lanzador recibe un ELF y se queja de
  `expected magic word 00 61 73 6d`.
- Oráculos que no comparten código con apkc: `apksigner verify --verbose`, `jarsigner -verify`,
  `zipalign -c -p`, `~/Develop/Go/apkc-harness/zipcheck.py`, `javap`, `java -Xverify:all` (la JVM del
  Termux ejecuta **nuestros** `.class`: destapó el `StackMapTable` que faltaba en el §61 y lo cierra en
  el §65) y
  `dexdump`/`app_process64` **del aparato por `rish` o `sudo`** (no hay `adb`): `/apex/com.android.art/bin/dexdump`
  verifica y desarma, y `app_process64` con `CLASSPATH` ejecuta un `.dex` suelto **sin instalar nada**
  (`sh banco/banco.sh` lo hace por los cinco caminos y compara el código de salida, §61).
- **Trampas de OPFS/cromium ya conocidas** (detalle completo con síntoma en `docs/evidencia.md` §12):
  `navigator.storage` no existe dentro del worker (la raíz baja desde la página por `postMessage`);
  `crypto`/`performance` son de solo lectura en un worker de módulo; `entries()` rinde
  `[nombre, mango]` y el tipo es `mango.kind`; `createSyncAccessHandle()` es **asíncrona** aunque sus
  métodos sean sincrónicos; y sin COOP/COEP no hay `crossOriginIsolated` ni handle sincrónico.

## Gate antes de dar nada por hecho

```sh
# binario wasm y la suite en hospedador de navegador (todo desde el fork apkc/)
sh -c 'cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c -o "$PREFIX/tmp/apkc-test.wasm" .'
sh -c 'cd shim && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" . && node navegador-sim.js "$PREFIX/tmp/apkc-test.wasm"'

# la firma, del lado del cliente: un apk real entra y sale verificado por los oráculos
sh -c 'cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o "$PREFIX/tmp/apkc-wasm.wasm" .'
sh -c 'cd shim && node navegador-sim.js \
  --montar "$PREFIX/tmp/sign-probe/app/build/app.apk:/in.apk" \
  --montar "$HOME/.android/debug.keystore:/ks.p12" \
  --exportar "/out.apk:$PREFIX/tmp/sign-probe/wasm-signed.apk" \
  "$PREFIX/tmp/apkc-wasm.wasm" sign --keystore /ks.p12 --out /out.apk /in.apk'

# la página, de punta a punta (genera, compila de verdad, firma, verifica, y la conduce chromium)
sh -c 'cd apkc && go build -o "$PREFIX/tmp/apkc-gate" .'
sh -c 'cd studio && APKC="$PREFIX/tmp/apkc-gate" APKC_WASM="$PREFIX/tmp/apkc-wasm.wasm" sh e2e.sh'
```

`studio/e2e.sh` es innegociable antes de decir "la página funciona": su test de node solo veía
verdes seis fallos que solo aparecían al descomprimir y compilar lo generado.
Los bloques de arriba se lanzan con el entorno ya puesto por `tools/entorno.sh test|wasm|gate|banco`;
sin el wrapper, `HOME` y `PREFIX` tienen que apuntar a `/data/data/com.termux/files/home` y
`/data/data/com.termux/files/usr`.

En GitHub (`.github/workflows/gate.yml`) el job rápido no descarga el SDK y el pesado lo instala y
lo cachea (`android-sdk-34.0.0-v1`). El pesado fija **JDK 17**: el `d8` de build-tools 34.0.0 de
Google rechaza los `.class` de javac 21 con `Unsupported class file major version 65`; el `d8` de
34.9.0 del teléfono sí los lee. El job `publicar` tiene `needs: pesado`, así que un gate rojo no
publica. §152.

En un escritorio sin Termux los guiones usan `#!/bin/sh` y `$XDG_CACHE_HOME/apkc-web` como
temporales; `tools/entorno.sh gate` levanta el SDK espejo de `tools/sdk34.sh` y usa JDK 17. §154.
`/tmp` es tmpfs con cuota de usuario y está prohibida para temporales (regla 12), incluidas las
sondas y los perfiles de chromium: un `disk quota exceeded` en `/tmp/go-build*` se arregla con
`GOTMPDIR=$HOME/.cache/apkc-web/gotmp` y `PREFIX`/`TMP` en disco, no reintentando.
La publicación es **manual**: `tools/entorno.sh sitio` y `cd sitio && surge . publish`, sobre
`apkc-studio.surge.sh`. Surge no respeta `_headers`: el SW de `studio/` pone COOP/COEP y la página
se recarga una vez (§153); verificar siempre con `SITIO_URL=… node studio/prueba-sitio.js` (§155).

## Lo que ya está medido, para no reabrirlo

Cuatro áreas cerradas. Cada `§` es un párrafo de `docs/evidencia.md` con el comando que lo reproduce; el
recap de lo que dice, en `docs/situacion.md`; y lo que el subconjunto de Java acepta o rechaza hoy, con
el `file:line` que rechaza, en el inventario de la Fase 5 de `docs/plan.md`. **Antes de medir algo, mirar
los dos: si ya está, no se reabre ni se escribe aquí.**

| Área | Lo que está cerrado | Dónde está la medición |
| --- | --- | --- |
| el dex (`apkc dex`) | lector y escritor, `debug_info_item`, bloque de anotaciones, el layout que exige ART (cuatro defectos que `d8` no ve), el internado de `type_list`, el marco por encima de v15 con las formas `/from16`, la anotación `Signature` genérica troceada como `d8`, y las lambdas, referencias de método, SAM genéricos, `altMetafactory` y la concatenación dinámica desugrados (`invokedynamic` → `new`/`invoke-direct`, ejecutados en ART); el fichero del binario `GOOS=js` es idéntico byte a byte al nativo y `d8` lo re-dexa con `rc 0` | §20-§23, §55-§60, §86, §101 y §110-§116 |
| el subconjunto Java, del fuente al dex | control de flujo (`if`, bucles, `switch` con la caída al siguiente brazo, `try`/`catch`/`finally` con el valor pendiente, el multi-catch, el `continue` que sale y el `finally` anidado), arreglos —también los de `long`/`float`/`double`—, los anchos `long`/`float`/`double` con la cuenta 23x, el `char` con sus escapes, `private` y sus `access$`, `instanceof` (también `T[]` y la forma negada), concatenación y plegado de constantes (también la promoción del literal), el literal `X.class` y `==` entre referencias, las llamadas de más de cinco palabras con `invoke-*/range`, los constructores propios con `super`/`this`, `throws`/interfaces/abstractos e `invokeinterface`, la anónima en `static` y la captura de locales (`val$x`), `StackMapTable` | §40-§54, §61-§92, §99, §100 y §129-§139 + inventario de la Fase 5 |
| los recursos sin `aapt2` | `resources.arsc`, los tres AXML byte a byte, `R.java`, los ids del framework sacados del `android.jar`, el enlazado desde los ficheros de texto, `build --linker go`, PNG en `drawable`/`mipmap`, `values-xx`, `string-array`/`integer-array`, `plurals`, `fraction`, `attr`/`styleable` (también `format="enum"`/`"flags"` con hijos), `menu`/`xml`, `raw`, `layout-land`/`port`, las densidades `ldpi`-`xxxhdpi`, el `<permission>` con todos sus atributos y `values-es-rMX` | §28-§38, §93-§107, §135, §137 y §138 |
| la pestaña y el aparato | `create`, `sign` y `verify` dentro de wasm; `build --linker go --compiler go` **sin levantar ningún proceso** en chromium y sin una sola petición fuera del origen; el keystore de release de la pestaña (contraseña, alias y certificado, sin `jarsigner`), la firma JAR de un `.aab`, el `.aab` ensamblado en Go sin `bundletool`, la v4 (`.idsig`, árbol de verity), la rotación v3.1 con linaje y v4 de dos firmantes, las claves EC P-256/P-384 y la v1 SHA-1 de `minSdk < 18`; el apk de cierre instalado y arrancado en la pantalla secundaria; un `.dex` suelto ejecutado con `app_process` (`banco/`) | §7-§8, §11, §15, §44-§47, §55, §61-§66 y §117-§136 |


