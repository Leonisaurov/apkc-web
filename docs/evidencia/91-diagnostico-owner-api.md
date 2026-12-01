# §490. El diagnóstico de una API conserva el owner simbólico del DEX

Fecha: 2026-12-01. El `Origen` de un aviso API debe nombrar la clase declarada en el `method_id`.
Antes, al invocar una API heredada desde una actividad, el intérprete añadía primero la jerarquía del
receptor para encontrar stubs; el diagnóstico tomaba esa primera clase y atribuía
`LifecycleOwner.getLifecycle()` a `MainActivity`.

## Reproducción y corrección

`TestInvocaPublicaElOwnerDeLaAPIEnElDiagnostico` usa un DEX sintético mínimo: el método pertenece a
`androidx.lifecycle.LifecycleOwner` y el objeto receptor es `org.schabi.newpipe.MainActivity`. Antes
del cambio, la prueba falló con:

```text
el diagnóstico atribuye el stub a "org.schabi.newpipe.MainActivity.getLifecycle()Landroidx/lifecycle/Lifecycle;";
el method_id declara "androidx.lifecycle.LifecycleOwner.getLifecycle()Landroidx/lifecycle/Lifecycle;"
```

`invoca` guarda el owner de la referencia mientras despacha el método y lo restaura al salir,
incluidas las llamadas anidadas. El registro de proveedores de `ServiceLoader`, cuyo origen es el
constructor que intentó cargar, conserva su descriptor explícito.

## Verificación

```sh
sh tools/materializar-emulador.sh
cd apkc
go test -count=1 -run '^(TestInvocaPublicaElOwnerDeLaAPIEnElDiagnostico|TestGetLifecycle.*|TestGetSavedStateRegistry.*|TestFragmentSavedState.*|TestServiceLoader.*)$' .
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /tmp/apkc-api-origin-fix.wasm .
```

Resultado: el test focal y los escenarios cercanos de Lifecycle, SavedState y ServiceLoader pasan
(`ok github.com/ajinasokan/apkc 0.012s`); el build WASM termina correctamente. La falsación previa
falló con el owner incorrecto, como se esperaba.

Alcance: la reproducción usa un DEX sintético; no se repitió una APK real de F-Droid, no hubo captura
ART y no se ejecutaron Chromium, la suite completa, el gate ni `e2e.sh`.
