# §520 — Manifiesto de propiedad y ABI para compilación Java Go

Fecha: 2026-12-28. Rama dedicada: `perf/go-incremental-source-proof`, creada desde
`a55dbaa0dc1519b84198e61f1ffa6909bab0fbad`. Esta entrega añade la base de evidencia
para una futura compilación parcial conservadora. No activa ni autoriza omitir fuentes:
la ruta predeterminada sigue compilando el proyecto completo cuando corresponde.

## Registro de la compilación real

Cada `claseEmitida` conserva la ruta del fuente que el emisor tenía activo al crearla.
El manifiesto `build/java-incremental-manifest.json` registra versión, esquema del
manifiesto y emisor, huella del classpath, SHA-256 de cada fuente y de cada `.class`,
dueño exacto, huella de ABI, constantes y referencias extraídas del bytecode emitido.
La serialización JSON tiene orden determinista. La escritura usa archivo temporal,
`fsync` y rename; solo se intenta después de que la compilación completa y la escritura
de clases hayan terminado correctamente.

El constructor rechaza dueños ausentes/desconocidos, clases duplicadas, bytes distintos
entre emisor y disco, nombres internos inesperados y cualquier clase extra en
`build/classes`. El lector rechaza versiones/esquemas desconocidos, campos JSON nuevos,
datos posteriores al objeto JSON, rutas de clase no canónicas y huellas incompletas.
La validación falla cerrada ante cambio de classpath, estado ausente/corrupto, salida
ausente/corrupta o roster diferente. El clasificador identifica cambios de cuerpo con
ABI y constantes estables como candidatos de investigación, no como permiso de reutilizar
salidas sin compilar.

## Prueba y alcance

Se ejecutó el camino Go completo con el SDK de prueba local ya usado por las pruebas
de APKC. El fixture verifica recarga y serialización idéntica, propietario real en dos
fuentes con clase anidada y clase superior adicional, cambio de cuerpo, firma, constante,
alta/baja de clase anidada, cambio de classpath, ausencia/corrupción de estado y de clases,
clase extra, propietario inválido y JSON no estricto.

Comando:

```sh
GOCACHE=/tmp/apkc-i4/go-cache \
GOMODCACHE=/tmp/apkc-i4/gomod \
GOPATH=/tmp/apkc-i4/gopath \
GOTMPDIR=/tmp/apkc-i4/gotmp \
APKC_ANDROID_JAR=/tmp/apkc-i4/android-stub-min/android-stub-34.jar \
/tmp/go1.24.0/go/bin/go -C apkc test -count=1 \
  -run 'TestGoJavaManifest|TestEtapasDeBuildEnGo' .
```

Resultado: `ok github.com/ajinasokan/apkc 0.057s`. `TestEtapasDeBuildEnGo` comprueba
que el build completo real deja un manifiesto legible con dos fuentes, seis clases y la
huella exacta del classpath, y mantiene la comparación byte a byte del DEX de referencia.

No se midió rendimiento de compilación parcial ni se ejecutó compilación selectiva. La
siguiente etapa debe usar las dependencias registradas para probar invalidación transitiva
y resolver con evidencia la política de referencias ambiguas antes de habilitar cualquier
atajo.
