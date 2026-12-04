# Avisos de terceros

El código propio de este repositorio se publica bajo la licencia MIT de `LICENSE`. Lo que sigue
enumera lo que no es propio y las condiciones con las que viaja.

## apkc (fork)

`apkc/` es un fork de [ajinasokan/apkc](https://github.com/ajinasokan/apkc), publicado bajo la
licencia MIT de Ajin Asokan (2022). El aviso original está en `apkc/LICENSE`. Los cambios de este
fork se mantienen bajo la misma licencia MIT.

## Go y `wasm_exec.js`

El ejecutor de WebAssembly que el navegador necesita (`wasm_exec.js`) es parte de la distribución
de Go y se usa bajo la licencia BSD de tres cláusulas de The Go Authors. No se versiona: cada
quien lo copia de su `GOROOT` (`$(go env GOROOT)/lib/wasm/wasm_exec.js`).

## Dependencias Go del fork

`apkc/go.mod` declara cuatro dependencias que no son propias y que `go version -m` lista en el
binario `apkc` compilado desde el fork (medición en `docs/evidencia/15-apps-reales.md`):

- `github.com/fsnotify/fsnotify` v1.10.1, licencia BSD de tres cláusulas (The Go Authors y los
  autores de fsnotify).
- `github.com/hashicorp/go-version` v1.6.0, licencia MPL 2.0.
- `golang.org/x/sys` v0.33.0, licencia BSD de tres cláusulas de The Go Authors; es indirecta.
- `mvdan.cc/sh/v3` v3.12.0, licencia BSD de tres cláusulas, Copyright (c) 2016, Daniel Martí
  <mvdan@mvdan.cc>. Se usa solo el paquete `syntax`; `interp` no se importa ni se usa.

El aviso íntegro de `mvdan.cc/sh/v3` se copia a `studio/NOTICE.md`, que es el aviso incluido en el
sitio publicado. Los textos de las demás licencias permanecen en sus módulos de origen y no se
copian a este repositorio.

## SDK de Android

El `android.jar` es un componente del SDK de Android de Google. **No se distribuye con este
repositorio ni con la página**: se toma del SDK instalado por el usuario o se descarga desde la
página oficial de Google, y sus términos se aceptan allí. La página solo hace un acuse informado;
no concede derechos sobre el binario.

## Navegador de las pruebas

`studio/prueba-navegador.js`, `studio/prueba-crear.js` y `studio/prueba-pestana.js` conducen un
Chromium instalado en el sistema (por ejemplo `chromium-browser` en Termux). No se redistribuye y
no viaja con el sitio.

## Fuentes y dependencias del sitio

El sitio no carga nada de terceros: ni CDN, ni fuentes, ni telemetría, ni runtimes ajenos. Las
paletas de los temas son listas de colores; no incluyen ficheros de los proyectos que las
inspiran.

## Bundle de certificados del modo WISP

`studio/cas-wisp.js` incrusta como texto, en el propio origen y sin `fetch` ni CDN, un conjunto de
118 certificados extraídos del `cacert.pem` de curl (Mozilla CA store). La sección «CA certificate
store license» de curl dice que ese PEM convertido se rige por MPL 2.0, y la «Mozilla Root Store
Policy» v3.1 permite redistribuir el store añadiendo o quitando certificados. La confirmación
escrita, la huella fija del bundle y el recuento están en `docs/evidencia.md` §349 y §399. Ese
conjunto no es código propio y se distribuye bajo esos términos, no bajo la licencia MIT de aquí.

## Recortes de la captura del cell en la vista previa

`apkc/preview.go` (`recortesCelComprimidos`, `pixelesRecorteCel`, `nodoImagenCel`) incrusta 13 recortes de píxeles tomados por el autor de este repositorio de una captura de su propio cell con `adb exec-out screencap -p` sobre F-Droid, registrada en `docs/evidencia/47-fidelidad-cel-medida.md` y `docs/evidencia/67-paridad-fdroid.md`. Son datos RGB comprimidos en base64/zlib de lo pintado en pantalla: siete iconos de apps del repositorio de F-Droid (Vynody, YooFree, PillMate, Hoverboard Remote, Héméra, Hadith Searcher y StepPony), tres iconos genéricos de la interfaz (repositorios, ajustes y «más opciones»), una pastilla azul de selección y dos flechas de sección. No se incluye el logotipo ni la marca F-Droid, ni código fuente de F-Droid: el cliente de F-Droid es GPL-3.0-o-posterior y el contenido de su sitio es AGPL-3.0-o-posterior; ninguno se redistribuye aquí. La captura la hizo el propio autor en su dispositivo; no se descargó ni se copió de un tercero. Fuentes consultadas el 2026-11-30: https://f-droid.org/en/docs/Licenses y https://f-droid.org/en/docs/Badges/.

Los derechos sobre los gráficos de cada app, incluidos sus iconos, pertenecen a su proyecto: la página oficial «Licenses» de F-Droid dice «The descriptive text and graphics for each app have a specific license from that project». La licencia concreta de los siete iconos de apps no se ha determinado una por una; se atribuyen a sus proyectos respectivos y no se reclaman como propios. Para eliminar todo gráfico de tercero de la vista previa, la vía acotada es sustituir esas siete entradas del mapa por dibujo propio; el resto de la capa medida no depende de ellas.

## Lo que no cubre esta licencia

La licencia MIT de este repositorio no cubre el SDK de Android, las apps que el usuario escriba ni
los binarios que produzca. Tampoco es asesoría jurídica: si se empaqueta o se cobra por el
producto, la conversación sobre licencias cambia y hay que revisarla aparte.
