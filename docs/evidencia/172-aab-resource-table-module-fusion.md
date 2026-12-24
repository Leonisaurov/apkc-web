# §571 — fusión Go de tablas de recursos AAB por módulo

**Medido: 2026-12-04.** El importador Go ahora convierte una tabla `resources.pb` por módulo en
paquetes `ResTable_package` dentro de un `resources.arsc` común. El pool global es compartido y
append-only; las claves y nombres de tipo permanecen locales a cada paquete. Antes de serializar se
enumeran los package IDs del AAB y las referencias de mapas complejos solo pueden apuntar al
framework, al paquete actual o a otro paquete enumerado en el mismo bundle.

El decoder conserva `attr` (formato, límites y símbolos), `style` (padre y atributos), arrays y
plurals; `styleable` se omite porque es metadata de generación de `R.styleable`, no una entrada
runtime de ARSC. Se añadieron calificadores para `wNNdp`/`hNNdp`, BCP-47 con script o región
numérica, `anydpi`, dirección RTL, round, wide color gamut y HDR. Las tablas individuales y la
tabla fusionada se vuelven a leer con `leeTabla`; el escritor rechaza package IDs que no se enumeraron.

## AAB de módulos permanentes contra bundletool y aapt2

Fixture pública `install-time-permanent-modules.aab`, SHA-256
`83d7d10b6036da2f94ad34483a5c3d5a32891b08e4fd1a658165c55258bdaff2`. Bundletool 1.18.3 produjo
`universal.apk`, SHA-256
`0933e116e21c1f8d336f71db5f26e693225d5a64dd92c76b258500e36ab39aca`. La prueba Go focal carga las
cuatro tablas (`base`, `initialInstall`, `java`, `assets`) y fusiona package IDs `0x7f`, `0x7e`,
`0x7d` y `0x7c`.

El resultado fusionado (`resources.arsc`, SHA-256
`fc501136db55586a498c4b16e603031c1cd8a2c274e3dbaf723dbcad93a0a13e`) se insertó en una copia del
APK universal y `aapt2 dump resources` terminó sin error. Comparé por ID y nombre los registros
impresos por aapt2:

- Go: 1.998 recursos; bundletool: 1.999.
- Los 1.998 IDs compartidos coinciden en nombre, configuración y valores.
- La única entrada del bundletool que falta es `0x7c010000 xml/splits0`, que bundletool sintetiza
  al crear el APK universal y que no aparece en las tablas `resources.pb` del AAB.
- No hubo IDs extra en la salida de Go.

Este cotejo cubre los mapas de `attr` y `style` además de valores simples: en la comparación inicial
faltaban 548 formatos de atributo y 503 mapas de estilo; después de conservarlos, aapt2 reportó
**cero diferencias entre los 1.998 recursos compartidos**.

## AAB Watch y límites de alcance

La misma prueba pasó con `watch-face-from-tool.aab` (SHA-256
`6a61ec7a76b8c96099667d9db7a2c340c792cbfcdfdf3b880411c7d84e53d9b6`), que incluye recursos de
base y `runtime`. aapt2 reconoció los dos paquetes y 3.869 recursos de la tabla fusionada. Esa
prueba de lectura aislada registra 759 advertencias de rutas referenciadas ausentes porque todavía
no se incorporaron los ficheros del módulo. Bundletool universal excluye `runtime` por su
`fusing=false`; por eso este resultado no se presenta como comparación de selección de dispositivo.

La fusión es una pieza interna del pipeline: `aab-apk` aún rechaza los módulos adicionales antes de
escribir el APK. No se han combinado manifests, DEX, assets ni `.so`, ni se han resuelto colisiones
de rutas de fichero entre módulos. La conversión multipaquete no está todavía conectada al preview.

## Pruebas y Go/WASM

Pruebas focales, incluidos mapas protobuf sintéticos de `attr`, `style`, array, plural, paquete vacío
y package ID duplicado:

```sh
go test -count=1 -run '^TestEscribeTablaRechaza|^TestAAB(CompoundValues|Fusiona|FusionDe)' .
```

Además, `TestAABFusionaResourceTablesDeBundleReal` pasó con ambas fixtures externas. Suite amplia:

```sh
go test -count=1 -skip 'TestSAMDelStubSinSignatureCoincideConJavac17|TestFalsificacionDelStubRestauraElBloqueo|TestInterfazConDosAbstractosSeSigueRechazando|TestLaPrimeraOrdenConservaLaPortadaDeCompose|TestLaEvidenciaDelCuartoApk|TestComposeSetContentPublicaTexto' ./...
```

Resultado: `apkc` 120.712 s; `nativearm64` 0.139 s. Se mantienen seis exclusiones porque faltan
fixtures externas (`android-stub-34-full.jar`, `APK_FDROID`, `preview-post.json`).

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' \
  -o /tmp/apkc-aab-resource-multi.wasm .
```

WASM de producción: 20.442.116 bytes, SHA-256
`55f89198cbac4add28ffc322f11b0c3ec91ce5f4cedfb3a3058ebf4ca5aa1a8a`. En el shim, `aab-plan --sdk
32` seleccionó `base,runtime` y `--sdk 35` del AAB permanente seleccionó `base,initialInstall`;
`aab-apk` rechazó Watch con la metadata `runtime`, sin descartar el módulo. La función de fusión en
sí pasó las fixtures reales en Go nativo; todavía no existe un comando de usuario que la ejecute en
WASM.
