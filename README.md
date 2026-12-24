# apkc-web

Este repositorio reúne **apkc**, su editor web apkc-studio y la vista previa de aplicaciones Android.
Incluye el fork de la herramienta de compilación en [`apkc/`](apkc/), el editor visual en
[`studio/`](studio/) y el intérprete que alimenta su emulador en
[`studio/apkc-emulador/`](studio/apkc-emulador/). El código de `apkc/` se versiona aquí; las fuentes
del emulador se mantienen en el submódulo de Studio y se materializan antes de compilar.

## Estado, en una línea

La cadena de compilación web está operativa: **https://apkc-studio.surge.sh/** abre en el navegador, crea un proyecto,
compila los recursos y el Java en Go, dexa, empaqueta, firma y verifica **dentro de la pestaña**, sin
servidor, sin SDK en la máquina del visitante, sin red y sin un solo proceso. Esto no significa que
el emulador Android esté terminado ni que acepte cualquier proyecto. El sitio se construye
con `sh tools/entorno.sh sitio` y se publica a mano con `cd sitio && surge . publish`. Medido sobre
el host real: 9/9 comprobaciones, apk verificada por `apksigner` y cero peticiones fuera del origen
([docs/evidencia.md](docs/evidencia.md) §155).

Lo que lo hizo posible es que **`aapt2`, `javac` y `d8` dejaron de ser procesos**: hay un enlazador
de recursos, un emisor de `.class` y un dexer escritos en Go dentro del fork [`apkc/`](apkc/), con
el subconjunto medido y lo no medido rechazado por nombre. El muro original (`js/wasm` no tiene
`fork/exec`) y la decisión de 2026-10-27 (sin conexión y sin runtimes de terceros) siguen escritos
en `docs/plan.md`. El dex del proyecto del studio son 2844 bytes y 217 objetos (§13); hoy el binario
es 12,78 MB y se baja como 3,37 MB comprimidos (§155 y §173).

El oráculo final no es el propio editor: el apk que sale de chromium se instala y arranca en un
teléfono real (§55 y §136), el gate completo pasa también en un runner Linux (§152) y en este
escritorio (§154), y `apksigner`, `zipalign`, `aapt2 dump`, `javap`, `d8` y ART verifican las salidas.

## Emulador y editor visual XML

Studio incluye un editor visual de layouts XML y una vista previa que ejecuta un modelo de la app.
`apkc preview` lee el manifiesto, los recursos y el dex, e interpreta una parte de las instrucciones
y APIs de Android. Esto permite recorrer y depurar ciertos proyectos; **no equivale a ejecutar la
app en Android Runtime (ART)**.

La compatibilidad depende de lo que cada app use. El soporte de Compose es parcial y medido por
casos; no incluye el runtime general de Kotlin/Compose. F-Droid y ApkShare tienen recorridos
concretos medidos, pero eso no garantiza compatibilidad completa de esas apps. El emulador Go ya
carga y ejecuta un subconjunto medido de JNI y `.so` ARM64. La APK Termux oficial se probó desde su
DEX y su DSO reales: `createSubprocess` abrió un `sh -l` invitado, una orden entró por la PTY y
`waitFor` recogió el código al salir (§586). `preview --sesion` acepta bytes PTY identificados por
FD/PID y devuelve una transcripción acotada que conserva la salida tras cerrar el descriptor (§587).
El ciclo normal de Termux ya supera `HiddenApiBypass`, enlaza el servicio real y lee el script de
segunda etapa desde la ROM invitada (§589). La instalación se detiene porque el parser Go todavía no
admite `2>&1`; Termux limpia el prefijo parcial y no queda instalado. Studio ya muestra PTY publicadas
y permite enviar texto por línea a una sesión activa (§590), pero no es entrada de teclado en
streaming y todavía no se ha probado con una sesión Termux real en navegador. Termux no queda
funcional. Un runner ARM64 separado ejecuta el binario real `update-alternatives --install` sobre una
VFS pequeña y verifica el archivo de estado, el log y dos enlaces simbólicos (§604); esa ruta todavía
no forma parte del ciclo normal de Termux.
Esto no equivale a Bionic/ART completos. Godot, juegos
nativos y APKs arbitrarias no se consideran compatibles como apps funcionales. Studio puede
compilar, firmar, descargar y verificar AAB con el backend Go; aún no los convierte en APK
instalables ni los ejecuta como bundles. La hoja de ruta activa está en
[el plan integral del emulador](docs/plan-emulador-integral.md). Para conocer lo medido y las
fronteras vigentes, consulta
[el plan de emulación](docs/plan-emulacion.md),
[la fase de Compose](docs/plan-fase-h-paridad-compose.md),
[la evidencia](docs/evidencia.md) y [la guía del editor](studio/EDITOR.md).

## Repositorios

- [`apkc-web`](https://github.com/Leonisaurov/apkc-web): este repo. El fork de apkc, el banco, la
  documentación medida, el gate y el sitio publicado.
- [`apkc-studio`](https://github.com/Leonisaurov/apkc-studio): el editor web, montado aquí como
  **submódulo** en [`studio/`](studio/). Sus cambios se commitean allí y el puntero se actualiza en
  este repo.
- [`apkc-emulador`](https://github.com/Leonisaurov/apkc-emulador): intérprete Go, montado como
  **submódulo anidado** en [`studio/apkc-emulador/`](studio/apkc-emulador/). Sus cambios se
  commitean allí; el puntero de Studio y luego el de este repo se actualizan en cadena.

```sh
git clone --recurse-submodules https://github.com/Leonisaurov/apkc-web.git
```

## Qué hay aquí

| Fichero | Qué es |
| --- | --- |
| [LICENSE](LICENSE) | MIT del código propio |
| [NOTICE.md](NOTICE.md) | qué es de terceros: el fork `apkc`, Go/`wasm_exec.js`, el SDK de Android y el navegador de las pruebas |
| [INFORMA-SEGURIDAD.md](INFORMA-SEGURIDAD.md) | informe de seguridad de la página y el CI, con el estado posterior de cada hallazgo |
| [AGENTS.md](AGENTS.md) | reglas del repo, entorno de Termux y el gate que hay que pasar antes de dar nada por hecho |
| [USO.md](USO.md) | uso concreto: construir, arrancar, abrir en Brave Nightly, editar, compilar, firmar y pasar el gate |
| [docs/plan.md](docs/plan.md) | el plan detallado: fases, tareas con su criterio de aceptación, y lo que abandona cada una |
| [docs/evidencia.md](docs/evidencia.md) | lo medido, con el comando que lo produce y la fecha |
| [docs/situacion.md](docs/situacion.md) | el recap de lo medido, bullet por bullet: dice qué dejó de estar abierto, pero el original es el `§` de evidencia que cada bullet cita |
| [docs/bloqueos.md](docs/bloqueos.md) | las cuatro herramientas externas, qué existe hoy y qué costaría sustituir cada una |
| [shim/navegador-sim.js](shim/navegador-sim.js) | el hospedador de forma-navegador (un `fs` en memoria con la API de Node) que hace correr `apkc.wasm` sin Node |
| [studio/](studio/) | apkc-studio: editor, diseñador XML, vista previa de layouts y emulador de alcance parcial |
| [studio/apkc-emulador/](studio/apkc-emulador/) | intérprete Go/WASM y guest ARM64 con ejecución JNI/ELF acotada; no contiene ART ni Bionic completos |

## Reglas del repo

- **Sin binarios versionados**: `*.wasm` se ignora; se construyen (`GOOS=js GOARCH=wasm go build`)
  y se apuntan con `sh -c`. Mismo criterio que en apkc.
- **Un claim, una medición.** Una afirmación sobre coste, compatibilidad o formato que no tenga el
  comando que la reprodujo no entra en `docs/evidencia.md`; va a `docs/plan.md` como hipótesis.
- **Todo lo relacionado con la web vive aquí.** La página de fricción viajó de `~/Develop/Web` a
  [`studio/`](studio/) para eso: un solo sitio donde versionar, comprobar y romper lo del navegador.
- **La prioridad sigue en apkc.** La herramienta de línea de comandos y su página ya hacen lo que
  deben, y las fases 1 y siguientes de [docs/plan.md](docs/plan.md) se empezaron: su tabla de Estado
  dice cuál está hecha, cerrada por decisión o en verificación, y ninguna se da por terminada sin su
  medición.

## Empezar por aquí

La guía concreta, con los comandos en orden, está en [USO.md](USO.md).

```sh
sh -c 'cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o "$PREFIX/tmp/apkc-wasm.wasm" .'
sh -c 'cd shim && cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" . && node navegador-sim.js "$PREFIX/tmp/apkc-wasm.wasm" create /miapp'
sh -c 'cd studio && APKC=<binario-de-apkc> sh e2e.sh'      # genera, compila de verdad, firma y conduce chromium
```

El segundo comando imprime el árbol de 17 nodos que apkc escribió **en memoria**, dentro de un
hospedador al que no le diste el `fs` de Node. Eso es la base real de todo lo demás.
