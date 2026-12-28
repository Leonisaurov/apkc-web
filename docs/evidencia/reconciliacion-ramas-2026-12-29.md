# Reconciliación de ramas APKC Web, Studio y Emulator

Fecha: 2026-12-29. Candidato Web: `integration/reconciled-apkc-2026-12-29`, base de código
`374e8de296233f3d2451e8895a41c1de61603501`; Studio:
`integration/apkc-reconciled-2026-12-29`; Emulator fijado por Studio:
`42c99bfec9185483e413f22536c8c2c634b8a0a0`. El candidato conserva intactas las ramas activas y
los pins en sus ramas originales. El árbol recursivo nuevo se probó como un candidato aislado.

## Refs vivos y relaciones verificadas

Se consultaron refs remotos con `git ls-remote --heads` y después se compararon historias, árboles
y gitlinks de los SHA exactos en clones de inventario temporales.

| Repo | Ref | SHA observado | Clasificación |
|---|---|---|---|
| Web | `integracion-apkc-web` | `f5ad8242fbd3d6aca21c083d179f314428425f8e` | Base integrada anterior; ancestro de I4 y del candidato. |
| Web | `test/i4-chromium-opfs` | `a55dbaa0dc1519b84198e61f1ffa6909bab0fbad` | Antecesor directo del candidato, no un delta pendiente. Su único último cambio de código/timer ya está en la historia del candidato. |
| Web | `fix/androidjar-verifier-emulator-source` | `d13e087b97b912c28921eebcf7fbd1942e6e6bfb` | Ancestro conservado con evidencia de API 34. |
| Web | `fix/androidjar-sdk-graph6-notice` | `38a2a46f4e0dc6440def04d935a57839564bfd25` | Rama de corrección de SDK; incorporada en la línea descendiente verificada. |
| Web | `perf/go-incremental-source-proof` | `374e8de296233f3d2451e8895a41c1de61603501` | Fuente del candidato. Incluye manifiesto, grafo de dependencias y emisión Java experimental optativa; la evidencia no reclama una mejora de tiempo web. |
| Web | `work/dots/final-20261224-compiler-sdk-source` | `171d7965a584c5c33c93a9b14fa55c09d4b1a7be` | Checkpoint WIP de una sola extensión sobre la base integrada, no sustituye la línea cualificada. |
| Web | `work/dots/final-20261224-compiler-sdk-wip` | `2cb67862aff4d4d1d37d18122dcd282c49d62f6f` | WIP divergente; se conserva separado. |
| Studio | `main` | `16fc3031c376faacc3e8be26d897d4c8c8c20afa` | Base histórica. |
| Studio | `test/i4-opfs-dexcache` | `300d2e60c72d9378474152b914ada526b4836a5b` | 135 commits sobre `main`; CI `test` run `52248761065` terminó correctamente. Gitlink declarado de Emulator: `b3456a93d93017c60fc581d5456fe18ab90e57a6`. |
| Studio | `integration/apkc-reconciled-2026-12-29` | `26e26c4563a459e6b4e2d63700cfff5c027845e9` | Un commit hijo de `300d2e60`; su único delta es el gitlink de Emulator a `42c99bf`. |
| Studio | `work/dots/final-20261224-studio-source` | `9a6bc513566670e226fe5729c23e89626d031685` | WIP divergente de `test/i4` (367 commits en su lado tras la base común); checks propios pasaron, pero no es equivalente ni descendiente del tip de I4. Gitlink Emulator: `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6`. |
| Studio | `work/dots/final-20261224-studio-sdk-completion` | `e9ec6c3168a5990458fd19c88dba76d163e04acf` | WIP separado y divergente; no se incorpora sin una conciliación de cientos de archivos y gates. |
| Emulator | `integracion-apkc-emulador` | `6d7b6269b1b624a46d89f383ce590436468b9619` | Base integrada usada por el override de la cualificación Web I4. CI de integración `49918882543` pasó. |
| Emulator | `work/dalvik-string-split-java` | `42c99bfec9185483e413f22536c8c2c634b8a0a0` | Descendiente de la base integrada por cuatro commits; gate focal D8/String.split run `52224430408` pasó. Este SHA queda fijado en el candidato Studio. |
| Emulator | `work/compose-navigation-gate` | `d856a5c55d32cb0bebe81cd6a3f6b907104649d9` | Ancestro directo de `work/compose-navigation-backstack`; no hay corrida push exacta observada. |
| Emulator | `work/compose-navigation-backstack` | `c236b306b8b652d5fa03abe16895d98103488e5d` | Un commit descendiente de `d856a5c`; WIP de Compose fuera del candidato y sin corrida push exacta observada. |

## Decisión del candidato

El branch Web candidato conserva el tip de código `374e8de`, ancestro directo de I4 `a55dbaa` y de
la verificación API 34 `d13e087`; no se repiten esos cambios. Se creó un solo commit Studio hijo de
`300d2e60` que cambia su gitlink anidado a `42c99bf`, descendiente ya cualificado de la integración
`6d7b6269`. El root Web apunta a ese Studio candidato. Así, el reemplazo tiene una razón concreta:
el checkout recursivo previo con Emulator `b3456a9` falla al compilar tests porque faltan
`Readlink`, `InvokeJNIClassLoaderMethod` y `ReadJNIAsset`; el nuevo pin contiene esas tres APIs y
la prueba DEX de String.split.

No se incorpora el Studio WIP `9a6bc513` ni ninguno de sus 439 archivos cambiados frente al branch
I4; tampoco el SDK-completion WIP divergente. `42c99bf` sí conserva los cambios de `6d7b6269` y
añade solo el caso de `String.split` más su fixture/gate. El WIP Compose `c236b306` sí desciende de
su gate `d856a5c`, pero queda fuera hasta ejecutar ese gate sobre una composición candidata.

## Evidencia de alcance

- En este checkout del candidato, los tests dirigidos de manifiesto/emisión selectiva y caché DEX
  pasaron con Go 1.24.0 y el stub SDK 34 de SHA `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`.
- **Reproducción del bloqueo anterior:** el checkout recursivo Web `7e2a95a` → Studio `300d2e60` →
  Emulator `b3456a9` materializó 50 archivos y `go test -run '^$'` falló en N5/N8/N9 por los tres
  métodos ausentes. Con el candidato Web → Studio `26e26c4` → Emulator `42c99bf`, el materializador
  Web fijado a 52 archivos pasó, y los tests Go dirigidos compilaron y pasaron; ya no se usa un
  override externo de Emulator.
- **String.split DEX:** se descargó build-tools 34 oficial y se comprobó su SHA-256 contra el valor
  fijado en el workflow del Emulator. El fixture D8 usó el stub API 34 mínimo generado localmente,
  no un `android.jar` externo; SHA DEX `9f6b163285dd5e9f5a57e332cadc387f655e27e4a63231e6673d0f1a1070aa49`. Los cuatro
  casos sintéticos y los cuatro ejecutados desde DEX pasaron en la raíz Web con el Emulator 42.
- **API 34:** `tools/androidjar test ./...` pasó. Las 16 fuentes/atribuciones AOSP fijadas pasaron
  su SHA-256. El generador volvió a producir 5.124 clases (full) y 1.042 (min), con JAR hashes
  idénticos a los registros verificados: full `747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`,
  min `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`.
- El `test` de Studio candidato ejecutó run `52385771518`. En el primer intento `node` pasó y
  `navegador` informó que no pudo bajar un `apkc.wasm` íntegro (el job corre `node
  prueba-navegador.js` sin `APKC_WASM`) y que faltó una marca de recarga normal. Se reintentó solo el
  job `navegador`, sin cambiar el código; el job reintentado `162043370501` pasó, al igual que el
  job `node`. Como el único delta respecto a `300d2e60` es el gitlink y el workflow no inicializa
  submódulos, la primera falla fue transitoria del harness/browser y no se atribuye al pin Emulator.
  La cualificación focal adicional de Chromium/OPFS de abajo inyecta y hashea un WASM construido
  desde la composición candidata.
- Se volvió a ejecutar el gate focal `node tools/prueba-java-selective-opfs.mjs` en Chromium/OPFS,
  `APKC_I4_CLASSES=100`, WASM recién compilado desde el candidato recursivo, SHA
  `0f8d41c119d2640099181e78cc7aa2f68a3930e81ec003158c298e9c6df2c90d`. Las tres ediciones emitieron
  1/104 clases y conservaron hashes de clases/APK iguales al build limpio. Pared edit/limpio (ms):
  8183.7/4159.4, 6045.8/4175.4, 6431.9/4203.3; mediana 6431.9/4175.4. La caché corrupta cayó al
  fallback y coincidió al byte. Se confirma corrección, no mejora de latencia.
- Web I4/OPFS: la evidencia existente registra equivalencia entrada por entrada con build limpio,
  491/493 `code_item` reutilizados y fallback tras corromper caché; también registra que las
  medianas web incremental y end-to-end fueron peores. I4 no satisface el objetivo de latencia.
- Emisión Java experimental: el gate Chromium/OPFS registró una emisión de 1/104 clases para una
  edición literal elegible, manifiesto persistido y APK idéntica al build limpio; el modo sigue
  desactivado por defecto y la corrida no mostró mejora de tiempo web.
- SDK/API 34: el historial conserva la verificación del generador/fuente y la corrección graph6;
  no se presenta ese artefacto como un SDK runtime descargado o publicado.
- El suite general de 257 checks no se volvió a ejecutar; la cualificación del candidato cubre los
  gates focales anteriores sobre el checkout recursivo exacto, no todos los subsistemas de Studio.

## Promoción futura

Los dos branches de candidato están listos para revisión técnica, con sus gates focales y el
workflow de Studio pasando tras reintentar solo su job `navegador`; no se creó PR ni se movieron
refs activos/default. Tras promoción aprobada por el owner, podrían retirarse por ancestría/equivalencia
los Web `test/i4-chromium-opfs` y los arreglos SDK/API 34 ya contenidos, Studio
`test/i4-opfs-dexcache` (padre directo del candidato) y Emulator `integracion-apkc-emulador` y
`work/dalvik-string-split-java` (el último es el SHA exacto fijado). No borrar ahora. El Studio WIP
`9a6bc513`, el SDK-completion WIP, `work/compose-navigation-gate` y `work/compose-navigation-backstack`
quedan fuera y requieren gates propios antes de cualquier promoción.
