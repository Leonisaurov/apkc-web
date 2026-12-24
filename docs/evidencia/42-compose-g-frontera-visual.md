## §440 — Frontera visual medida entre F-Droid y el lienzo de Compose en la Fase G

Fecha: 2026-11-28. Sin gate, suite Go completa, publicación ni push. Esta entrada registra una
**frontera visual medida**, no un trabajo de fidelidad: no se afirma que F-Droid funcione en el
emulador ni que la Fase G esté hecha. El criterio Go de la Fase F ya estaba verde en `§434`.

### Procedencia del modelo (pin canónico)

La primera entrega generó el JSON con el pin anterior `4f5754d…`; el crítico lo falsificó con una
comparación byte a byte (`~/.cache/apkc-web/critico-compose-g.md`). La corrección materializa el
emulador desde el pin vigente del único submódulo y compila desde esa raíz:

```
git -C ~/Develop/Go/apkc-web/studio rev-parse HEAD:apkc-emulador
a8f184ad7b776c702a1a4339f59fe1c20bebeae4
```

```
for f in ~/.cache/apkc-web/compose-g-raiz-vigente/apkc/preview*.go; do
  b=$(basename "$f")
  cmp -s "$f" ~/Develop/Go/apkc-web/studio/apkc-emulador/$b || echo "DIFIERE: $b"
done
# 35 ficheros comparados, ninguna línea DIFIERE
```

```
sha256sum ~/.cache/apkc-web/compose-g-raiz-vigente/apkc-preview
4fc63dacffa3c4344d0a4d5aa5842b54767896d62cb838e0fcd9c12c8453a18b
```

```
~/.cache/apkc-web/compose-g-raiz-vigente/apkc-preview preview ~/Downloads/F-Droid.apk \
  > ~/.cache/apkc-web/compose-g/fdroid.json
sha256sum ~/.cache/apkc-web/compose-g/fdroid.json
400539ef6d52a7c75bf3a654965644cfb86f2deb1638c89bd35d082071b6798a
```

El SHA del JSON coincide con el del primer informe porque los cuatro ficheros `preview*.go` que
diferían del pin viejo no cambian la salida de esta APK. La procedencia no se afirma por el hash:
se afirma porque los 35 ficheros son `cmp`-idénticos al pin canónico y la regeneración se ejecutó
aquí. El crítico dio por falsado el requisito «el hash debe cambiar» y por cerrado el hallazgo.

### Sonda CDP sobre el pintor servido en 8791

`sonda-compose-g.mjs` (rama `compose-fase-g` del submódulo `studio`, commits `f505802` y `7b12baf`)
abre chromium con perfil propio contra `http://127.0.0.1:8791/`, recarga **sin** `ignoreCache` para
medir la versión que sirve el service worker, importa `vista-previa.js` y `previa-panel.js` desde la
página, exige que las tres funciones contratadas sean `function`, pinta el JSON con
`modeloParaEmulador` y `pintarModelo`, y comprueba con `origen-seguro.js` que ninguna petición ni
websocket sale del origen.

```
cd ~/.local/share/opencode/worktree/c6f089/compose-fase-g
node sonda-compose-g.mjs
[origen] PASS — {"limpio":true,"observadas":59,"ajenas":[]}
PNG: /home/leonisauro/.cache/apkc-web/compose-g/lienzo-compose-g.png
jobs vivos: 0
```

```
ps -eo pid,args | grep 'perfil-cdp' | grep -v grep     # sin salida
ls -d ~/.cache/apkc-web/compose-g/perfil-cdp-*          # inexistente
```

El contador `observadas` no es determinista: entre corridas se han visto 46, 47, 51 y 59
observaciones. Lo que se afirma es el invariante `limpio:true` y `ajenas:[]`, no la cifra exacta.

La primera versión de la sonda sólo apagaba el navegador en `process.on("exit")` y dejó un chromium
vivo; la corrección envuelve el cuerpo en `principal()`, cierra el WebSocket y mata el navegador en
`finally`, espera `exitCode`, borra el perfil con reintentos e imprime `jobs vivos: N` desde un
`terminar()` que llama a `process.exit()`. Hay manejadores `SIGINT`/`SIGTERM`. El hallazgo quedó
cerrado con la salida de arriba.

La sonda de layout, sin cambios, sigue en verde:

```
node sonda-layout.js --directorio=.
[origen] PASS — ninguna petición ni websocket fuera del propio origen (376 observadas)
[sonda] 7/7 casos en PASS; capturas en /home/leonisauro/.cache/apkc-web/sonda
```

Límite del oráculo: la sonda importa el pintor con `import()` directo en la página, no por el camino
worker/OPFS de producción, y registra `crossOriginIsolated` sin asertarlo. Mide la función de
pintado, no el contrato completo de la pestaña.

### Comparación visual

Se leyeron las dos PNG con la herramienta de lectura de imágenes:

- `~/.cache/apkc-web/compose-g/celda-fdroid.png` (960×640): F-Droid real con tema oscuro; cabecera
  «F-Droid» con iconos, sección «New apps» con una fila de iconos (Vynodny, YooFree, PillMate,
  Hoverboard Remote, Héméra, Hadith Searcher, StepPony) y flecha, «Recently updated» recortada y
  barra inferior Discover/Search/My apps.
- `~/.cache/apkc-web/compose-g/lienzo-compose-g.png` (360×640): fondo claro, sin cabecera, iconos
  ni barra; único contenido, cuatro textos amontonados en el origen (`DisMy appscover`, es decir
  Discover, My apps, Discover y Search sobrepuestos en 0,0); el resto en blanco.

`~/.cache/apkc-web/compose-g/resultado-cdp.json` guarda el modelo, el resumen del pintado y el
informe de origen; `pagina-compose-g.png` es la foto de la página con el lienzo añadido.

### Auditoría y alcance

`~/.cache/apkc-web/critico-compose-g-corregido.md` cierra los dos hallazgos `CONFIRMADO` del primer
informe (pin viejo y chromium huérfano) y deja únicamente la falta de esta entrada como pendiente de
documentación. No se corrió el gate, `e2e.sh`, CDP con host externo ni publicación; `origen-seguro.js`
existe tanto en el worktree como en `studio/origen-seguro.js` de la ruta de integración. El servicio
de 8791 sigue vivo y no se hizo push.
