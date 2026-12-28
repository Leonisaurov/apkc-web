# Medición selectiva de manifiesto Java en Chromium/OPFS

Rama aislada: `experiment/java-selective-manifest-io`, basada en el candidato recursivo `64d7e2113d792c2119b2c869352d2db7c3cf51ea`. Studio se mantuvo en `26e26c4563a459e6b4e2d63700cfff5c027845e9`; su submódulo `apkc-emulador` en `42c99bfec9185483e413f22536c8c2c634b8a0a0`. No se modificaron los gitlinks.

## Cambio

El camino experimental sigue validando cada clase existente contra el SHA-256 guardado antes de emitir. Tras la validación, conserva el roster, hashes y metadatos ABI/constantes de las clases sin cambios, actualiza la entrada de la fuente y las salidas de esa fuente, y persiste el manifiesto actualizado sin volver a leer las clases. Escribe atómicamente solo las clases cuyas salidas cambiaron. Si el manifiesto, la clase, la fuente, el classpath, el roster o el resultado emitido no pasan la prueba, usa compilación completa. Un error al escribir la salida selectiva o el manifiesto dispara recompilación y reescritura completa antes de continuar a DEX. La habilitación sigue siendo experimental mediante `APKC_EXPERIMENTAL_JAVA_SELECTIVE=1`.

## Cualificación

Se ejecutó `go test . -run 'TestGoJavaSelective' -count=1` en `apkc/` con Go 1.24.0 y el fixture de stub Android API 34. Pasó.

Se ejecutó `tools/prueba-java-selective-opfs.mjs` en Chromium real con una fixture determinista de 100 clases generadas más 4 clases de base. Cada modo tuvo una sesión Chromium/OPFS separada, compilación semilla, tres ediciones calientes y sus builds limpios de control, y una salida DEX corrupta de control. La única diferencia de modo fue `APKC_EXPERIMENTAL_JAVA_SELECTIVE=0` frente a `=1`; ambos persistieron y verificaron el manifiesto. Los resultados completos están en `java-selective-manifest-io-off.json` y `java-selective-manifest-io-on.json`.

- Los tres pares del modo selectivo produjeron 1 de 104 salidas de clase y conservaron la igualdad byte a byte de todas las clases y entradas APK con el build limpio. El modo completo también coincidió con sus builds limpios.
- Escritura de clases por edición: 104 archivos / 30,739 bytes en modo completo; 1 archivo / 247 bytes en modo selectivo.
- Lectura de validación por edición: 104 archivos / 30,739 bytes en ambos modos. La ruta selectiva ahora lee el JSON del manifiesto una vez, no vuelve a leer 103 clases para mezclar resultados y no vuelve a recorrer 104 outputs para regenerar el manifiesto.
- La corrupción de caché DEX cayó al camino de compilación y produjo salida byte equivalente en ambos modos.
- Medianas de pared de las tres ediciones: completo 3,927 ms; selectivo 4,505 ms. Los intervalos y etapas fluctúan, y la vía selectiva no demostró una mejora de tiempo total en esta muestra. No se afirma una aceleración.

La medición señala que la verificación íntegra de los 104 outputs permanece como coste deliberado para confiar en el estado previo. Un siguiente cambio de rendimiento debe medir una prueba de integridad menos costosa que conserve invalidación fail-closed frente a salidas ausentes o alteradas; esta entrega no la omite.

Fixture Android: stub API 34 SHA-256 `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`. WASM probado SHA-256 `c3b12db3083308e1c61e2da94a9b21456525e856bf266807b0bcf5a634414b7c`.
