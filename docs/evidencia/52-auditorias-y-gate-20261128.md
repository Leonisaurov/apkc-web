## §452 — Auditorías y gate de cierre del 2026-11-28

Fecha: 2026-11-28. Fuentes vivas: los logs `~/.cache/apkc-web/gate-e2e-20261128/gate*.log` y
`~/.cache/apkc-web/verif-navegador-final.log`, más los doce informes
`~/.cache/apkc-web/aud12-*.md`. Los logs de pruebas sueltas de aquella sesión se retiraron en la
limpieza de caché: sus cifras se transcriben aquí de la sesión con el comando reproducible que las
acompaña, no como salidas verificables en disco. No se ejecutó gate ni suite para transcribir los
hallazgos de aquella sesión; el gate final que se documenta al final sí corrió sobre el árbol
integrado. Lo que no está en un log se marca `incierto`.

Cierre documental posterior, sin gate ni suite completa: los commits `135340d`, `8201478` y
`a6bcfc2` dejaron ejecutado el oráculo 34.0.0 de `values-rZZ`/`es-rAA` con tres tests focales
(`TestValuesRZZEsByteAByteComoAapt2`, `TestValuesTresConfiguracionesOracle34` y
`TestValuesEsRAAOrdenConAapt2`), documentados en la fila 5.17 de `docs/plan.md` y en
`docs/evidencia/35-fixes-recientes.md`. No cambia ningún estado de fase.

### Gate con `APK_FIXTURE` y gate previo sin ella

```sh
PREFIX=$HOME/.cache/apkc-web/gate-e2e-20261128 sh tools/correr.sh gate
```

El entorno completo de la corrida queda `incierto`: el encargo resume las variables adicionales con
un `…` y ninguna aparece en los logs; sí constan el `PREFIX` y la tarea. Salida del gate integrado
(`gate-integrado.log:32-44,53`): las diez plantillas compilan y emulan (`gate-integrado.log:3-22`),
`FALLO: la pestaña con apkc.wasm`, cinco comprobaciones `FALLA idioma app` sobre una fixture sin
bloque `es-rMX` (`:33-37`), y cierra con `228 comprobaciones bien, 41 mal` y `e2e: 1 problemas`.
La corrida previa, sin `APK_FIXTURE`, dejó (`gate.log:30,39,50`) `FALLO: pestaña omitida: falta APK_FIXTURE`, `navegador: 6 problemas` y
`e2e: 2 problemas`.

### Suite Go completa con `APK_FDROID`

```sh
APK_FDROID=/home/leonisauro/Downloads/F-Droid.apk sh tools/correr.sh test
```

Transcripción de la sesión (log retirado en la limpieza de caché; comando reproducible arriba):
`ok  	github.com/ajinasokan/apkc	222.337s`.

### Falsificación WISP y modo externo

```sh
sh tools/correr.sh wisp
```

Transcripción de la sesión (log retirado en la limpieza de caché; comando reproducible arriba):
`falsificación: los dos gates rechazan lo que tienen que rechazar`. Las comprobaciones previas
cubrían el gate por defecto, el de red y el modo externo; sin log disponible, su detalle queda
`incierto`.

```sh
sh tools/correr.sh wisp-externo   # sin APKC_WISP_EXTERNO
```

Salida: `incierto` — no hay salida literal de esa invocación en los logs anteriores. El contrato
sí está documentado en `gate-e2e-20261128/tmp/pestana-sitio/DEPS.md:301-302`: sin la variable el
wrapper sale con **rc 2** y «gate externo omitido: fija APKC_WISP_EXTERNO=1…». Es documentación, no
una ejecución registrada en esta sesión.

### Navegador suelto, tras el arreglo

El comando exacto de esta prueba queda `incierto`: `verif-navegador-final.log` solo guarda la
salida, no la invocación. Salida (`verif-navegador-final.log:8`): `navegador: todo en orden`;
las líneas `:1-7` registran la interfaz, el soltar de APK, el Toast, el intercambio de dex, el
inspector y el clic único. Es una prueba suelta: **no** convierte el gate integrado en verde.

### Los 12 frentes de auditoría

Los doce informes son `aud12-apk-vieja.md`, `aud12-art-min.md`, `aud12-compose-clausula.md`,
`aud12-compose-g.md`, `aud12-enlazador-min.md`, `aud12-estado.md`, `aud12-evidencia.md`,
`aud12-fichas.md`, `aud12-jpg-png.md`, `aud12-marcado.md`, `aud12-snackbar.md` y
`aud12-this-find.md`. Recuento reproducible sobre las filas de tabla de cada informe:

```sh
for f in /home/leonisauro/.cache/apkc-web/aud12-*.md; do printf '%s\t%s\t%s\n' "$(basename "$f")" "$(grep '^|' "$f" | grep -ic CONFIRMADO)" "$(grep '^|' "$f" | grep -ic incierto)"; done
```

| Frente | Celdas `CONFIRMADO` | Celdas `incierto` |
| --- | --- | --- |
| apk-vieja | 5 | 0 |
| art-min | 4 | 1 |
| compose-clausula | 5 | 0 |
| compose-g | 4 | 2 |
| enlazador-min | 3 | 3 |
| estado | 7 | 3 |
| evidencia | 6 | 0 |
| fichas | 5 | 1 |
| jpg-png | 5 | 0 |
| marcado | 4 | 1 |
| snackbar | 1 | 4 |
| this-find | 4 | 1 |
| **Total** | **53** | **16** |

Las columnas cuentan celdas de tabla, no hallazgos excluyentes: una celda puede contener ambos
veredictos, como `aud12-compose-g.md:24` («CONFIRMADO para la metodología de §407; incierto para
un enunciado específico de Fase G»). Solo los hallazgos `CONFIRMADO` entran en la cola de
reparación; los `incierto` quedan como preguntas abiertas y no se aplican.

### Frontera

Este `§` no cierra filas del plan. El gate con `APK_FIXTURE` sigue rojo (`228` bien, `41` mal), así
que `--locale` queda **en verificación** aunque la punta Go (§290) y la punta CDP puntual (§326)
estén medidas; tampoco revalida ni invalida lo ya medido en §11, §44 ni §45 (regla 11: el alcance
es el cambio). Tras la integración de los frentes de esta sesión, la punta CDP del gate ya está en
verde sobre el árbol final (párrafo final de este `§`); la publicación sigue pendiente: no se ha
hecho `surge` ni push. Ninguna fila del plan cambia de estado sin su comando en verde.

### Gate final sobre el árbol integrado (`1fad569`)

```sh
PREFIX=$HOME/.cache/apkc-web/gate-e2e-20261128 \
APKC_HARNESS=$HOME/.cache/apkc-web/apkc-harness \
STUDIO_SERVIDOR_PORT=8793 STUDIO_CREAR_PORT=8794 STUDIO_PORT=9346 \
sh tools/correr.sh gate
```

Salida literal (`$HOME/.cache/apkc-web/gate-e2e-20261128/gate-final5.log`):

```
  crear: todo en orden (36 comprobaciones)
  pestaña: 269 comprobaciones, apk firmada dentro de chromium de 10262 bytes y verificada
e2e: todo en orden
```

Este gate sustituye sobre el árbol final los estados rojos anteriores (`228 comprobaciones bien,
41 mal` con `APK_FIXTURE` y `268 comprobaciones bien, 1 mal` en la corrida posterior) y deja la
punta CDP en verde. No cubre la fixture traducida de `--locale`.

### Publicación y verificación sobre el árbol final (2026-11-28)

Con posterioridad al gate de arriba se empujó, se publicó y se verificó el árbol final, así que
la publicación **ya no está pendiente**. Los cuatro comandos y sus salidas, transcriptos de la
sesión:

```sh
git push origin web
```

Salida: `52051e1..73d0ec1  web -> web`. En el mismo empuje se publicaron `apkc-emulador`
(`HEAD:refs/heads/integrar-interprete`, commit `4c2b197`) y `apkc-studio`
(`HEAD:refs/heads/main`, commit `8292f64`).

```sh
PREFIX=$HOME/.cache/apkc-web/publicar-20261128 \
ANDROID_STUB_JAR=/home/leonisauro/.cache/apkc-web/androidjar/android-stub-34-full.jar \
sh tools/correr.sh sitio
```

Salida: `sitio: … (76 ficheros, version 243ba75925fe)` y `zip: …/sitio.zip (11670060 bytes)`,
con el `apkc.wasm` del HEAD.

```sh
surge . publish
```

Ejecutado desde `sitio/`. Salida: `Success! - Published to apkc-studio.surge.sh`, versión
`243ba75925fe`, 76 ficheros.

```sh
PREFIX=$HOME/.cache/apkc-web/verif-sitio-20261128 \
SITIO_URL=https://apkc-studio.surge.sh/ ANDROID_JAR=… APKSIGNER=… \
CHROME_BIN=/usr/bin/chromium SITIO_SERVIDOR_PORT=8795 SITIO_PORT=9347 \
node studio/prueba-sitio.js
```

Salida: **`16 comprobaciones bien, 0 mal`**, `103 peticiones, 0 fuera`, y un apk de 9187 bytes
verificada por `apksigner` v1/v2/v3. Con esto la fila 6 de `docs/plan.md` pasa a hecha sobre el
árbol final: el host sirve la versión `243ba75925fe` y la publicación ya no está pendiente.
