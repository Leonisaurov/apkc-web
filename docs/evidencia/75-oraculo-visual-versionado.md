## §474. Oráculo de diff visual versionado, con rutas parametrizables e insumos congelados

Fecha 2026-11-29. El orquestador copió el oráculo de
`~/.cache/apkc-web/fase-h/menu-diff/metricas.py` a `tools/metricas-visual.py`, lo
parametrizó con `argv`/entorno y añadió el bloque de F-Droid. El producto ya
estaba hecho: aquí solo se registra la versión del oráculo. Sin gate, `e2e.sh`,
publicación ni push.

**Interfaz parametrizada.** `python3 tools/metricas-visual.py [DIR_CELL
[DIR_SALIDA]]`; por defecto `DIR_CELL=$HOME/.cache/apkc-web/fase-h` y
`DIR_SALIDA=DIR_CELL/menu-diff`, y ambos se pueden fijar con `APKC_METRICAS_DIR`
y `APKC_METRICAS_SALIDA` (`tools/metricas-visual.py:4-6,11-14`). El bloque nuevo
(`tools/metricas-visual.py:80-92`) compara `fdroid-diff/fdroid-real.png` con
`fdroid-diff/fdroid-emu-960.png` en cuatro regiones —`pantalla` (0,0,960,640),
`titulo` (0,0,960,134), `lista` (0,134,960,501) e `inferior` (0,501,960,640),
declaradas en `tools/metricas-visual.py:17-18`— y escribe
`fdroid-diff/metricas-fdroid.json`.

**Procedencia y hash del oráculo.** La copia exacta del script de caché, antes
de parametrizar, tenía SHA-256
`2758e4fce02d5f7b9d61c18069cef066b64ba7d88a30ed4233332b90978c79a0`. Tras
parametrizarlo y añadir el bloque F-Droid:

```sh
sha256sum tools/metricas-visual.py
```

```
f13d8146021ddb242171f490575236e8e67d97425c53b36b3267725364db3914  tools/metricas-visual.py
```

Ese es el hash vigente del oráculo versionado.

**Ejecución versionada.** Comando literal y sus últimas cinco líneas de salida:

```sh
python3 tools/metricas-visual.py /home/leonisauro/.cache/apkc-web/fase-h /home/leonisauro/.cache/apkc-web/fase-h/menu-diff | tail -5
```

```
fdroid pantalla: SSIM=0.7952 sucio=0.1348 MAE=21.76
fdroid titulo: SSIM=0.9493 sucio=0.0205 MAE=3.25
fdroid lista: SSIM=0.7088 sucio=0.214 MAE=34.17
fdroid inferior: SSIM=0.8881 sucio=0.036 MAE=6.84
json: /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/metricas-fdroid.json
```

**Insumos congelados.** SHA-256 verificados por el orquestador y recomprobados
aquí con `sha256sum` sobre las rutas absolutas:

```sh
sha256sum /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/fdroid-real.png /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/fdroid-vivo.xml /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/metricas-fdroid.json
```

```
13de1665225427cf736f40f06189da5278545ffc5e400e91ca609365f2c960a5  /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/fdroid-real.png
d68a8056f243b2d5c9b0838e4cae9560e8274bd07478ebc5a4ee64e95c8dba4e  /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/fdroid-vivo.xml
734a614e0454ba84c0e07b2630517558b87ee975e72f10a24adb7331b697a0ac  /home/leonisauro/.cache/apkc-web/fase-h/fdroid-diff/metricas-fdroid.json
```

El tercer valor es el que tenía `metricas-fdroid.json` antes de la ejecución. El
oráculo versionado reescribió ese fichero; `sha256sum` después de la ejecución
devuelve de nuevo
`734a614e0454ba84c0e07b2630517558b87ee975e72f10a24adb7331b697a0ac`, es decir,
la reescritura resultó byte a byte idéntica. Ese es el hash vigente tras la
ejecución: no se registra un valor distinto que no se haya medido. El JSON
contiene las cuatro regiones con los valores impresos arriba.

**Origen del XML.** La procedencia declarada de `fdroid-vivo.xml` es
`adb -s 10.177.0.2:5555 shell 'uiautomator dump --compressed /sdcard/fdroid.xml'`
sobre el display 7, con 77 nodos de `org.fdroid.fdroid`.

**Aproximación declarada.** Los factores de remuestreo `3,3803`/`1,2598` (X/Y de
284×508 a 960×640, conservados en `tools/metricas-visual.py:45-47`) **no son una
medición nueva**: son aproximación heredada de §463, que a su vez la declara
heredada de §444/§459. El bloque F-Droid no introduce calibración nueva: solo
lee los dos PNG ya realineados y aplica las cuatro regiones anteriores.

Recuento vigente: 444 entradas / 445 filas con cabecera
(`grep -c '^| §' docs/evidencia.md` → 445). Sin gate, `e2e.sh`, publicación ni
push; sin inventar contenido.
