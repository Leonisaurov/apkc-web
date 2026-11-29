## 457. Fase H: paridad de Compose y clics del Gestor sobre lo pintado

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. El usuario pidió centrarse en Compose y
en que las apps del banco se parezcan al emulador real, con prioridad a rendimiento y funcionalidad.
Se creó `docs/plan-fase-h-paridad-compose.md` (Fase H, §457) porque Fase G (§364) estaba pendiente
y §445 solo midió una frontera visual.

### 1. Gestor: el clic caía en la fila, no en el EditText

El pintor traslada la actividad `decor.arriba` píxeles hacia abajo para dibujar la banda del sistema
(`vista-previa.js:2150-2169`); el hit-test de `ponerPulsos` medía la `y` del evento SIN restar esa
bajada. Con el modelo real del Gestor y la fuente de producción, la falsificación dio:

```text
bajada: 38 px
sin corregir → editable:null, oyente:"id/list:0"     (el fallo que reportó el usuario)
con corrección → editable:"0x7f030002", oyente:null
```

Además `rectDeIdRef` ignoraba `desplazamiento`, así que el `<input>` se colocaba mal después de
desplazar. Cambios en `previa-panel.js`: `publicarGeometriaPintada` guarda `__bajada`, `__decorAbajo`
y `__modeloPintado` en cada pintado; `ponerPulsos` resta la bajada, usa el modelo preparado y
descarta la banda inferior; `rectDeIdRef` pasa el desplazamiento y suma la bajada.

Verificación CDP (`gestor-filtro.mjs`, salida `salida-falsacion.json`): los cinco puntos pintados
entregan `0x7f030006` (botón superior), `0x7f03000c` y `0x7f030007` (ítems del menú), ningún
`--pulsar` y foco en `.previa-campo-texto` para el filtro, `id/list:0` para la fila, y el tecleo
entrega `--escribir 0x7f030002/hola`. `prueba-clic-listas-reales.js` ahora publica la geometría como
producción y añade las dos comprobaciones del filtro: `clic listas reales: todo en orden`.

### 2. Compose: etiquetas partidas en la portada de F-Droid

Medición CDP con la fuente efectiva (`fdroid-texto.mjs`): `F-Droid` medía 67,2 px en un rect de
38 dp, `New apps` 76,8 en 48 y `Recently updated` 153,6 en 84. El pintor partía las tres en dos
renglones (`["F-Dr","oid"]`, `["New","apps"]`, `["Recently","updated"]`). Se marcó `ancho:
wrap_content` —campo ya existente— solo en esos tres nodos medidos de `aplicaFidelidadCel`, sin
cambiar el esquema del JSON ni x/y. Medición después:

```text
F-Droid          lineas:["F-Droid"]          ancho 48,19
New apps         lineas:["New apps"]         ancho 64,68
Recently updated lineas:["Recently updated"] ancho 114,60
```

`sonda-compose-g.mjs` añade la comprobación y sale `ok etiquetas de Compose en una línea`,
`[origen] PASS`, `jobs vivos: 0`. Los nueve focales `TestRectosBarraFdroid|TestFidelidadCel` siguen
PASS y el golden no Compose byte a byte.

### 3. Otras apps del banco

Corridas con el binario del árbol (`apkc preview`, sin gate): Termux 13 nodos / 8003 pasos sin
error; ApkShare 23 nodos / 671 pasos sin error; Libre Memory Game falla en `GodotApp.onCreate` por
`.so` nativo (frontera conocida, no se finge); NewPipe se cortaba en `okio.Options…` con
`String.hashCode` sobre un objeto nulo. Se añadió un caso genérico en `invoca` que devuelve 0 y lo
declara en avisos: NewPipe pasa de 4861 a 5453 pasos y el error de `String.hashCode` desaparece.
El test `TestNewPipeSinErrorDeHashCodeNulo` fija el avance. Queda como frontera declarada el
siguiente corte en `java.lang.Object.AZ`, de un método ofuscado de OkHttp.

**Suite**: `APK_FDROID=… go test -count=1 ./...` → `ok github.com/ajinasokan/apkc 277.831s`.
`node prueba.js`, `node prueba-flotante.js` (71/71) y `node prueba-navegador.js` en orden.
No se afirma que F-Droid, NewPipe ni el Gestor «funcionen» en el aparato, ni fidelidad 1:1: la
captura real del menú abierto del Gestor no existe y el remuestreo anisótropo de §444 sigue siendo
una aproximación declarada.
