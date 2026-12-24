# §311 — Perfiles públicos ampliados de Android 12L y Android 13

Se reconstruyeron todas las entradas fijadas de los nueve perfiles 32 y ocho perfiles 33. Cuando los SHA-256 eran idénticos al nivel anterior se reutilizaron únicamente esos bytes; los diferentes se obtuvieron de repositorios AOSP y se comprobaron contra el manifiesto exacto del nivel, sin copiar metadatos no demostrados de otro nivel.

Mismo generador privado que §310, SHA fb83fd8fec7fdc69bebf91aa17ca9a54f1bbff45be6baeb3d682a68025da638d. Se repitió también API31 con los nueve perfiles: salida byte por byte idéntica a §310, SHA 7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722.

## API32 y 33

| API y perfil | clases emitidas | recursos | atributos | SHA-256 del JAR privado |
|---|---:|---:|---:|---|
| 32, nueve perfiles | 5071 | 3526 | 1755 | 1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934 |
| 33, ocho perfiles (AppSearch base) | 5272 | 3603 | 1794 | 4ec4068e5018acc9dd56530c34054422f2da68f70bdd9f594028f0946a83c5f0 |

El perfil 32 usa la misma familia de opciones que §310. El perfil 33 usa ICU, Wi-Fi, Connectivity, MediaProvider, platform modules, IKE, media y Conscrypt; AppSearch y Bluetooth ya están en las fuentes base 33 del mismo tag.

Oráculos públicos externos de `prebuilts/sdk`, tag android-14.0.0_r75, `{api}/public/api/android.txt`, exclusivamente para auditar, no entrada de generación:

- API32 SHA 3c116c1901afe1df3301f8d67ebf30cbf9d23c195b0578d14078d67f09d0dccf.
- API33 SHA 53f60936a86966168c9f60f4661ef29e42b7ab94d8f9110781f3f6ff38111852.

`-audit-api ORACULO -audit-jar CANDIDATO -audit-json -audit-detalle`:

| API | nombres de clase coincidentes | miembros reconocidos por parser Go coincidentes | clases ausentes/extras | miembros reconocidos por parser Go ausentes | miembros extra |
|---|---:|---:|---|---:|---:|
| 32 | 5071/5071 | 70489/70489 | 0/0 | 0 | 2528 |
| 33 | 5272/5272 | 73693/73693 | 0/0 | 0 | 2803 |

No se certifican firmas genéricas, flags, accesibilidad real de miembros adicionales, ni implementación Android. Otros resultados de niveles previos ya muestran brechas de enum y colecciones; deben probarse por nivel. Este lote no ejecuta aplicaciones ni activa catálogo. No se publican los JARs privados.

**Corrección independiente (§312):** API32 tiene 70518 declaraciones textuales, 29 faltantes; API33 73724 declaraciones, 31 faltantes. El inventario original del generador omitía estas declaraciones.
