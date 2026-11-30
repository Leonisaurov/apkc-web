# Informe de seguridad de apkc-web

Auditoría del árbol de este worktree (commit `801bfb7` más los cambios de esta rama). Se revisaron
los sumideros HTML y de URL de `studio/`, la política de seguridad, el service worker, los binarios
que se publican y las dependencias del CI. Cada hallazgo lleva el comando que lo reproduce; no se
han incluido claves, contraseñas ni secretos.

## Medio

### M1. Las contraseñas de los keystores se escribían en la consola visible de la página (cerrado, §188)

`correr()` mostraba en la consola del editor la línea de comandos completa, y los comandos de firma,
generación y rotación metían la contraseña en `argv`. La consola se guarda en un buffer de 300 000
caracteres (`studio/consola.js:132`) y se pinta en el DOM (`studio/consola.js:149` y `:162`), así que
la contraseña quedaba a la vista de quien mirara la pestaña. **Cerrado**: `redactarArgv()` sustituye
los valores de `--*pass*` por `***` antes de escribir la línea (`studio/pestana.js:3008`, `:3040` y
`:3048`), medido en `docs/evidencia.md` §188.

Evidencia (ejecutado sobre el árbol integrado):

```
$ grep -n 'CONSOLA.escribir("\$ apkc\|--storepass\|--old-storepass' studio/pestana.js
3048:  CONSOLA.escribir("$ apkc " + redactarArgv(argv).join(" ") + "\n");
3123:    const argv = ["sign", "--keystore", k.ruta, "--storepass", k.pass,
3136:        "--old-storepass", passV, "--old-keyalias", aliasV, "--rotation-min-sdk", rotMin);
3372:      "--storepass", pass, "--keyalias", alias,
3441:  const r = await correr(["keystore", "--keystore", cfg.ruta, "--storepass", pass]);
3514:  const r = await correr(["rotate", "--old-keystore", RUTA_VIEJO, "--old-storepass", pass,
3787:    "--storepass", DEBUG_KEY.pass, "--keyalias", DEBUG_KEY.alias]);
3998:      "--keystore", k.ruta, "--storepass", k.pass, "--keyalias", k.alias,
```

M1 ya está cerrado: la redacción ocurre antes de `CONSOLA.escribir`, así que el buffer de consola
no guarda el valor. Está registrado como cerrado en la sección «Estado posterior» (§188).

### M2. El job WebKit de Linux era un falso verde

El job `webkit` instalaba Playwright con `npx -y playwright@latest install`, que deja el paquete en
la caché de npm, no en `node_modules`. Como `studio/prueba-webkit.js:15` hace `import("playwright")`,
la importación fallaba y el guion imprimía «sin playwright: se omite la prueba» y salía con 0: el
job podía estar verde sin haber abierto la página.

Evidencia (ejecutado). Antes del arreglo, `.github/workflows/gate.yml:176` era
`- run: npx -y playwright@latest install webkit --with-deps`; ahora dice:

```
$ grep -n 'playwright' .github/workflows/gate.yml studio/prueba-webkit.js
.github/workflows/gate.yml:176:      # `import("playwright")` de prueba-webkit.js falla y el trabajo se omite solo (falso verde).
.github/workflows/gate.yml:177:      - run: npm install --no-save --no-package-lock playwright@latest
.github/workflows/gate.yml:178:      - run: npx playwright install webkit --with-deps
.github/workflows/gate.yml:246:          npm install --no-save --no-package-lock playwright@latest
.github/workflows/gate.yml:247:          npx playwright install webkit
studio/prueba-webkit.js:15:  ({ webkit: chromium } = await import("playwright"));
studio/prueba-webkit.js:17:  console.log("sin playwright: se omite la prueba de WebKit (solo corre en CI con la dependencia instalada)");
```

Corregido en esta rama: `.github/workflows/gate.yml` instala ahora `playwright` en `node_modules`
antes de `npx playwright install`. El job nuevo `safari` hace lo mismo y además imprime la identidad
del ejecutable (`tools/safari-info.mjs`) antes de dar nada por bueno; sigue siendo informativo
(`continue-on-error`) porque Playwright ejecuta su WebKit, no la app Safari.

## Bajo

### B1. La CSP del sitio publicado solo llega por el service worker

El paquete publicado depende de que `sw.js` inyecte la cabecera `Content-Security-Policy` en cada
respuesta. `studio/_headers` fija COOP/COEP y otras cabeceras, pero no CSP; en hosts que ignoran
`_headers` (Surge) la primera navegación antes de que el SW tome el control no tiene CSP. El SW y
la página se recarga sola, así que la ventana es corta, pero existe.

Evidencia (ejecutado):

```
$ grep -n 'Content-Security-Policy\|trusted-types' studio/_headers studio/sw.js tools/sitio.sh sitio/sw.js
studio/sw.js:18:  "Content-Security-Policy": "__APKC_CSP__",
tools/sitio.sh:91:       "; require-trusted-types-for 'script'; " +
sitio/sw.js:18:  "Content-Security-Policy": "default-src 'self'; script-src 'self' 'wasm-unsafe-eval' 'sha256-ZZPnjUVqVUbfHRJ2rVXwjkO53THGGr0fmaOCBvjPID4=' 'sha256-pismi5g99sypim4Zqr93slUCOaxUVKbhmry9Ger3Xo4='; require-trusted-types-for 'script'; worker-src 'self'; connect-src 'self'; img-src 'self' data:; style-src 'self'; font-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
```

Mitigación pendiente: añadir la CSP también a `studio/_headers` para los hosts que sí la respetan,
y aceptar que en Surge no hay cabeceras de servidor.

### B2. La directiva `trusted-types` no fija el nombre de la política

La CSP generada lleva `require-trusted-types-for 'script'` pero no `trusted-types apkc-studio`. El
nombre de política no queda restringido: cualquier script que se ejecutara en la página podría crear
la suya. Hoy `script-src` solo permite `'self'` y tres hashes, así que no hay una vía de entrada,
pero fijar el nombre cuesta una directiva y cierra la puerta.

Evidencia: la misma salida de B1 (`sitio/sw.js:18`) no contiene `trusted-types apkc-studio`. La
política se crea con ese nombre en `studio/tt.js:5-10`.

### B3. Suministro: `wasm_exec.js` se copia del GOROOT de quien compila

El sitio publicado incluye un fichero JavaScript que no está versionado ni fijado por hash en el
artefacto que se publica: se copia del GOROOT de la máquina que empaqueta. **Salvedad verificada
(2026-11-29)**: en el CI `gate.yml` sí hay un paso «verificar la suma de wasm_exec.js» (`:85`) que
invoca `tools/wasm-exec-hash.sh` antes de copiar el fichero (`gate.yml:97` y
`tools/sitio.sh:108-110`); además `apkc-harness` se fija por SHA y su `zipcheck.py` lleva la suma
comprobada (`gate.yml:109-117`) y `bundletool` verifica su SHA-256 (`gate.yml:126`). Lo anterior
describía el estado cuando se escribió el informe; la etiqueta de B3 y la deuda de §194 se mantienen.

Evidencia (ejecutado):

```
$ grep -n 'wasm_exec.js\|apkc-harness\|bundletool' tools/sitio.sh .github/workflows/gate.yml
tools/sitio.sh:3:# apkc.wasm y wasm_exec.js. No mete keystores ni OPFS: eso vive en el navegador. El android.jar
tools/sitio.sh:60:# solo lo versionado del submódulo: nada de wasm_exec.js local, apkc.wasm ni perfiles de prueba
tools/sitio.sh:108:# La versión de Go y la suma de wasm_exec.js se fijan en un solo sitio; el cp lee de ahí.
tools/sitio.sh:110:cp "$WASM_EXEC_ORIGEN" "$DESTINO/wasm_exec.js"
tools/sitio.sh:252:[ -f "$DESTINO/wasm_exec.js" ] || { printf 'falta wasm_exec.js\n' >&2; exit 1; }
.github/workflows/gate.yml:85:      - name: verificar la suma de wasm_exec.js
.github/workflows/gate.yml:97:          cp "$WASM_EXEC_ORIGEN" studio/wasm_exec.js
.github/workflows/gate.yml:105:      - name: oráculo zipcheck (apkc-harness)
.github/workflows/gate.yml:113:          git clone --depth 1 https://github.com/Leonisaurov/apkc-harness.git "$RUNNER_TEMP/apkc-harness"
.github/workflows/gate.yml:114:          git -C "$RUNNER_TEMP/apkc-harness" fetch --depth 1 origin "$HARNESS_SHA"
.github/workflows/gate.yml:115:          git -C "$RUNNER_TEMP/apkc-harness" checkout --detach "$HARNESS_SHA"
.github/workflows/gate.yml:116:          echo "$ZIPCHECK_SHA256  $RUNNER_TEMP/apkc-harness/zipcheck.py" | sha256sum -c -
.github/workflows/gate.yml:117:          echo "APKC_HARNESS=$RUNNER_TEMP/apkc-harness" >> "$GITHUB_ENV"
.github/workflows/gate.yml:118:      - name: oráculo bundletool
.github/workflows/gate.yml:120:          mkdir -p "$RUNNER_TEMP/bundletool"
.github/workflows/gate.yml:121:          JAR="$RUNNER_TEMP/bundletool/bundletool-all-1.18.3.jar"
.github/workflows/gate.yml:123:            https://github.com/google/bundletool/releases/download/1.18.3/bundletool-all-1.18.3.jar
```

Mitigaciones fijadas el 2026-11-29: el commit de `apkc-harness` y la suma SHA-256 de `bundletool`
(`gate.yml:105-126`, verificado en local). Sigue pendiente registrar la versión de Go que produjo
`wasm_exec.js` en cada artefacto publicado; el CI la valida contra el GOROOT fijado, pero no la
escribe en el artefacto.

### B4. El zip elegido por el usuario se descomprime sin cota de tamaño

`extraerJarDeZip()` toma el tamaño declarado del directorio central, descomprime la entrada con
`DecompressionStream` y solo después compara longitudes. Un fichero elegido a mano con una entrada
`android.jar` muy comprimida puede hacer que el navegador intente materializar mucho más de lo que
ocupó en disco. Es un problema local del usuario que eligió el fichero, no una entrada de red.

Evidencia (ejecutado):

```
$ grep -n 'DecompressionStream("deflate-raw")' studio/pestana.js
2367:        const flujo = new Blob([comprimido]).stream().pipeThrough(new DecompressionStream("deflate-raw"));
```

## Informativo (revisado, sin hallazgo)

- **Sumideros HTML.** Solo dos escrituras con `innerHTML`: `studio/consola.js:108` y
  `studio/pestana.js:222`. Ambas pasan por `htmlConfiable()` (`studio/tt.js:32-34`), que aplica la
  política de Trusted Types, y el contenido se escapa antes con `textoHtml()` (`studio/consola.js:5-7`,
  `studio/editor.js:32`). La política rechaza `<script` y atributos de evento (`studio/tt.js:13`).
  No aparece `eval`, `new Function`, `document.write` ni `insertAdjacentHTML` en `studio/*.js`.
  Comando: `grep -rn 'innerHTML\|outerHTML\|insertAdjacentHTML\|document\.write\|eval(\|new Function' studio --include='*.js'`.
- **URL y mensajes.** `fetch()` apunta a rutas literales del mismo origen (`/apkc.wasm.gz`,
  `/apkc.wasm`, `/android-jar`, `/android-jar-info`) o a la petición interceptada por el SW
  (`studio/sw.js:78,97`). Los enlaces de descarga son `blob:` creados por la propia página y pasan
  por `enlaceConfiable()`. El canal entre pestañas es `BroadcastChannel`, que es del mismo origen
  (`studio/pestana.js:563-564`). No hay `window.open`, `location.assign` ni `importScripts`.
  Comando: `grep -rn 'window\.open\|location\.assign\|importScripts\|fetch(\|createObjectURL' studio --include='*.js'`.
- **Service worker.** Solo intercepta `GET` del mismo origen (`studio/sw.js:67-70`), deja pasar sin
  caché las rutas de jar/keystore (`studio/sw.js:43-46`) y sirve `index.html` como respaldo de la
  navegación (`studio/sw.js:87-89`). No reescribe respuestas de terceros. Comando: `sed -n '43,70p' studio/sw.js`.
- **Dependencias de la página.** `studio/package.json` no declara ninguna dependencia de ejecución;
  no hay CDN, telemetría ni fuentes externas en `sitio/index.html` salvo dos enlaces `<a>` que el
  usuario tendría que pulsar (`sitio/index.html:518,521`). Comando: `grep -n 'https\?://' sitio/index.html`.

## Límites de esta auditoría

No se ha ejecutado un escáner de dependencias ni una prueba de intrusión sobre el host publicado:
el análisis es de código y de las peticiones que la propia prueba de sitio registra. La corrección de
M2 ya está aplicada en `.github/workflows/gate.yml`.

## Estado posterior (2026-11-22)

Este informe se escribió con un alcance que no permitía tocar `studio/` ni `tools/`. Después se
cerraron, con su medición en `docs/evidencia.md`: **M1** (redacción de contraseñas, §188), **B1** (CSP
en la primera navegación vía `<meta>` y TrustedScriptURL para registrar el SW, §188 y §195) y **B4**
(cota de descompresión del ZIP, §188). **B2** (nombre de la política de Trusted Types sin fijar por
prueba) y **B3** (`wasm_exec.js` sin hash) siguen abiertos y están en la deuda de §194. La verificación
del binario publicado se cerró en §196 con `tools/verificar-publicacion.sh`.
