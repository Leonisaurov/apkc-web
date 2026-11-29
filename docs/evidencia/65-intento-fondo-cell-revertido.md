## §464. Intento fallido y revertido de igualar el fondo del cell vía `TEMA_APARATO.fondo`

Fecha 2026-11-29. Sin gate, `e2e.sh`, publicación ni push. Se registra un intento de mejora de
fidelidad visual que se revirtió: el cambio propuesto no movió ninguna de las ocho métricas y rompió
dieciséis comprobaciones de `prueba.js`. No quedó código cambiado: el árbol se dejó limpio y sin
commit. Todo lo que sigue son las salidas informadas por el builder `ses_dd6c0a4acffeN04HGSJVRE7Ryh`;
no se ha vuelto a ejecutar ninguno de estos comandos ni se ha abierto el código para ampliarlos.

### 1. Hipótesis

Cambiar `studio/vista-previa.js:28`, `TEMA_APARATO.fondo`, de `#ffffff` a `#ededf6` para igualar el
fondo por defecto del cell, medido como `(237,237,246)` en seis apps.

### 2. Métricas: ANTES y DESPUÉS

Comando, idéntico en las dos pasadas:

```sh
python3 ~/.cache/apkc-web/fase-h/menu-diff/metricas.py
```

Resultado informado por el builder: las ocho cifras idénticas en ANTES y en DESPUÉS.

```text
lienzo       0.2423
notas        0.787
chatbt       0.4767
tareas       0.7731
cronometro   0.8336
menú pantalla 0.7348
menú         0.5765
título       0.3903
```

Ninguna subió, así que la regla 18 del `AGENTS.md` («la métrica guía, no manda») descarta el cambio:
una mejora que no mueve la cifra no se aplica.

### 3. `prueba.js` con el cambio aplicado

```sh
cd studio && node prueba.js
```

Salida informada por el builder: `PRUEBA FALLA: 16 problemas`, código de salida 1. Los fallos
notificados, en los términos literales recibidos:

```text
PRUEBA FALLA: 16 problemas
FALLO: notas/contador: temaEfectivo cambió al añadir la regla de lista: {"fondo":"#ededf6",…}
FALLO: <tema>: temaEfectivo no separa la pantalla del tema del editor
FALLO: notas/contador: temaEfectivo no usa el tema del aparato sin color declarado
FALLO: la pantalla de Contador no se pinta con el blanco del aparato: {"fondoPintado":"#ededf6","marcos":2}
FALLO: claro heredado: el alfa heredado rompe el contraste derivado
temaDelModelo sin segundo argumento cambió
FALLO: el EditText sin fondo no pinta el blanco del tema
```

El fallo `FALLO: <tema>: temaEfectivo no separa la pantalla del tema del editor` se repitió siete
veces, para catppuccin, rose-pine, tokyo-night, gruvbox, taller, terminal y azul-refinado.

Causa informada: `temaEfectivo` (`vista-previa.js:700`), `colorCampoDe` (`:714,719`) y `temaDelModelo`
leen `TEMA_APARATO.fondo`, y `prueba.js:1906-1907,1944,1992` exigen `#ffffff`.

### 4. Reversión y estado del árbol

Tras revertir el cambio, la salida informada fue:

```text
prueba: todo en orden
```

Tres golden Go pasaron antes, durante y después del intento:

```text
ok … 0.042-0.043s
```

Decisión: **revertido, sin commit**. Estado informado por el builder: `git status -sb` limpio
(`## web...origin/web [ahead 20]`), `git -C studio status -sb` limpio, gitlink
`HEAD:studio=18d6dc0…` y pin del emulador `f8a44768…` intactos.

### 5. Vía siguiente concreta

La métrica no reaccionó porque el fondo del cell no pasa por `TEMA_APARATO.fondo` en la ruta que
comparan las capturas; hace falta localizar el pintor/valor que alimenta `metricas.py` antes de
repetir la medición. No se reintenta el mismo cambio.

**Nota sobre los literales.** Los fragmentos con `…` se transcriben tal como los informó el builder
(y aparecen truncados en su informe); no se afirma sobre ellos más de lo que aquí consta.
