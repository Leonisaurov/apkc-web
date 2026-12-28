# Reconciliación de ramas APKC Web, Studio y Emulator

Fecha: 2026-12-29. Candidato local Web: `integration/reconciled-apkc-2026-12-29`, creado desde
`perf/go-incremental-source-proof` (`374e8de296233f3d2451e8895a41c1de61603501`). Este apunte
mantiene intactas las ramas activas y los pins existentes; no afirma que el conjunto de tres
repositorios ya esté integrado ni certificado como una sola composición.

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
| Studio | `work/dots/final-20261224-studio-source` | `9a6bc513566670e226fe5729c23e89626d031685` | WIP divergente de `test/i4` (367 commits en su lado tras la base común); checks propios pasaron, pero no es equivalente ni descendiente del tip de I4. Gitlink Emulator: `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6`. |
| Studio | `work/dots/final-20261224-studio-sdk-completion` | `e9ec6c3168a5990458fd19c88dba76d163e04acf` | WIP separado y divergente; no se incorpora sin una conciliación de cientos de archivos y gates. |
| Emulator | `integracion-apkc-emulador` | `6d7b6269b1b624a46d89f383ce590436468b9619` | Base integrada usada por el override de la cualificación Web I4. CI de integración `49918882543` pasó. |
| Emulator | `work/dalvik-string-split-java` | `42c99bfec9185483e413f22536c8c2c634b8a0a0` | Descendiente de la base integrada por tres commits; gate focal de `String.split` run `52224430408` pasó. Cambio acotado, todavía no elegido para este candidato Studio/Web. |
| Emulator | `work/compose-navigation-backstack` | `c236b306b8b652d5fa03abe16895d98103488e5d` | WIP de Compose descendiente de la integración por tres commits; sin corrida push exacta observada. |
| Emulator | `work/compose-navigation-gate` | `d856a5c55d32cb0bebe81cd6a3f6b907104649d9` | Gate relacionado, no continuación de backstack; sin corrida push exacta observada. |

## Decisión del candidato

El candidato Web usa el tip `374e8de` tal cual. No necesita un merge de `a55dbaa`: la comprobación de
ancestría muestra que `a55dbaa` es ancestro y que `374e8de` añade cinco commits. Tampoco hace falta
volver a cherry-pickear SDK/API 34: `d13e087` ya es ancestro. Esto evita duplicar cambios y conserva
la evidencia histórica.

El gitlink `studio` del árbol Web candidato es `300d2e60`. No se cambia. La prueba de Chromium/OPFS
I4 documentada en `docs/evidencia/i4-opfs-browser-2026-12-28.md` materializó explícitamente los
51 `preview*.go` del Emulator integrado `6d7b6269`, mientras que el Studio fijado en `300d2e60`
declara `b3456a9`. Por tanto, esa prueba valida el override indicado, no el árbol recursivo de
gitlinks tal cual. No hay prueba observada que permita reemplazar el pin de Studio, combinar el
Studio WIP `9a6bc513` o poner `42c99bf` debajo de Studio como si ya estuvieran cualificados.

No se integran cambios de Emulator en esta rama Web: hacerlo exigiría cambiar un pin de Studio y
volver a calificar la composición recursiva. Se conservan `42c99bf` y `c236b306` como trabajo
independiente. Los dos WIP de Studio quedan fuera por divergencia amplia; no se han demostrado
patch-equivalent.

## Evidencia de alcance

- En este checkout del candidato, los tests dirigidos de manifiesto/emisión selectiva y caché DEX
  pasaron con Go 1.24.0 y el stub SDK 34 de SHA `5718408e5f2908831ef2d19acb5eb82aa28d7e32dea4456f655fd7ee187f8841`.
- Se volvió a ejecutar el gate focal `node tools/prueba-java-selective-opfs.mjs` en Chromium/OPFS,
  `APKC_I4_CLASSES=100`, WASM SHA `c4762b42cc8f2480e6d329d7780dc6b5d83bf69fc8ac1f79700177784e92512b`. Las tres ediciones
  emitieron 1/104 clases y conservaron hashes de clases/APK iguales al build limpio. Pared edit/limpio
  (ms): 6009.8/4202.9, 5368.6/4013.5, 5675.4/2941.5; mediana 5675.4/4013.5. El control de caché
  corrupta cayó al fallback y coincidió con el build limpio. Esta ejecución confirma corrección, no
  una mejora de latencia.
- Web I4/OPFS: la evidencia existente registra equivalencia entrada por entrada con build limpio,
  491/493 `code_item` reutilizados y fallback tras corromper caché; también registra que las
  medianas web incremental y end-to-end fueron peores. I4 no satisface el objetivo de latencia.
- Emisión Java experimental: el gate Chromium/OPFS registró una emisión de 1/104 clases para una
  edición literal elegible, manifiesto persistido y APK idéntica al build limpio; el modo sigue
  desactivado por defecto y la corrida no mostró mejora de tiempo web.
- SDK/API 34: el historial conserva la verificación del generador/fuente y la corrección graph6;
  no se presenta ese artefacto como un SDK runtime descargado o publicado.
- Ninguna de estas observaciones equivale a ejecutar el suite general actual del candidato o a
  certificar los gitlinks recursivos Web → Studio → Emulator sin override.

## Promoción futura

Este branch Web es un punto de revisión reversible. Antes de promover una composición de los tres
repositorios, el orden seguro es: (1) decidir si se mantiene el pin Emulator `b3456a9` de Studio
`300d2e60` o se crea un commit Studio nuevo que fije `6d7b6269`; (2) materializar y probar ese
árbol recursivo exacto en el gate de Chromium/OPFS y los gates focales correspondientes; (3) solo
entonces actualizar un gitlink en un candidato separado. No promover el WIP Studio `9a6bc513` ni
los cambios Compose sin sus propias pruebas exactas.
