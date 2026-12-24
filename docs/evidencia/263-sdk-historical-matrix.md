# §662 — Matriz histórica APKC API27–33 reconstruida

**Medición:** 2026-12-22 UTC. Se consultó el catálogo de Studio
`catalogo-sdk.mjs` sin modificarlo. Todos los JAR propios APKC
reconocidos para API27 a API33 se reconstruyeron desde fuentes públicas
y licencias AOSP fijadas en `tools/androidjar/aosp`; los siete
coinciden exactamente en tamaño y SHA-256 con las fichas históricas.
No se utilizaron binarios Google. Los oráculos AOSP se fijan a la
revisión de prebuilts/sdk registrada y se usan solo para auditoría.

| API | Clases inventario | Firmas inventario JAR catálogo | Estado declaración |
| --- | ---: | ---: | --- |
| 27 | 4192/4192 | 58821/58952 | parcial (131 diferencias) |
| 28 | 4330/4330 | 60792/60868 | parcial (76 diferencias) |
| 29 | 4526/4526 | 63738/63738 | completo por descriptor |
| 30 | 4742/4742 | 67084/67084 | completo por descriptor |
| 31 | 5065/5065 | 70409/70409 | completo por descriptor |
| 32 | 5071/5071 | 70489/70489 | completo por descriptor |
| 33 | 5272/5272 | 73693/73693 | completo por descriptor |

El resultado no afirma paridad semántica, genérica, atributos ni
funcionalidad runtime. Las fichas de Studio siguen marcadas como
parciales y su estado se conserva.

Reconstrucción:
- API27, 29 y 30: descarga-aosp-anterior.sh y generador sin perfiles adicionales.
- API28: anterior más NFC/texto públicos históricos opcionales
  (`-nfc-inherited-aosp`, `-text-inherited-aosp`).
- API31 y 32: base más perfiles ICU, Wi-Fi, Connectivity, Media,
  MediaProvider, IKE, Conscrypt, módulos de plataforma y AppSearch
  (`-appsearch-aosp12`).
- API33: base (incluye AppSearch público) más ICU, Wi-Fi, Connectivity,
  Media, MediaProvider, IKE, Conscrypt y módulos de plataforma.
Cada perfil usa sus manifiestos de rutas/hashes. Los mismos argumentos
reconstruyeron dos veces JAR/PROCEDENCIA idénticos para API29–33.
Los nombres de flags y recetas se detallan en tools/androidjar/README.md.

Los candidatos mejorados de §660–§661 conservan todos los descriptores
auditados del catálogo y llegan a 58925/58952 (27) y 60833/60868 (28).
No se han añadido a catálogo ni se han publicado.

## Fronteras de API

Javac y Go/WASM candidato (SHA
764fb48899198277cf8a53c51e7725dafa953b52820a31d8eca06b65e5b4b758
para 31–33; SHA 950c41e3a00ba887637a711c32010425df91a1a14f7d687a2bc92a5e8afea988
para 28–30) compilaron clases abstractas con un tipo de parámetro
que aparece en un nivel y no el anterior:

| API | Tipo |
| --- | --- |
| 28 | android.graphics.ImageDecoder |
| 29 | android.graphics.RenderNode |
| 30 | android.view.WindowInsetsController |
| 31 | android.graphics.RenderEffect |
| 32 | android.media.Spatializer |
| 33 | android.window.OnBackInvokedCallback |

Cada compilador: seis positivos, seis negativos estrictos, ninguno
negativo emitió clase. No hay invocaciones ni ejecución de Android.

```sh
python3 tools/androidjar/verifica-catalogo-historico.py \
  27="$p27/android-stub-27.jar" 28="$p28/android-stub-28.jar" \
  29="$p29/android-stub-29.jar" 30="$p30/android-stub-30.jar" \
  31="$p31/android-stub-31.jar" 32="$p32/android-stub-32.jar" \
  33="$p33/android-stub-33.jar"
```
Sin publicación, cambios de catálogo ni pines.
