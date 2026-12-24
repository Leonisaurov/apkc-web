# §655 — Tipos públicos restantes de plataforma API 34/35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac 17.0.12
y compilador Go/WASM local. Las fuentes de DeviceLock (API34/35) y
Profiling (API35) son sus firmas framework/api/current.txt de los tags
Android 14 r75 y Android 15 r1, con Android.bp que remite a
Android-Apache-2.0. Los commits y hashes exactos se fijan en
`tools/androidjar/aosp/{34,35}-platformtypes.{fuentes,sha256}`.
Solo declaraciones públicas concordantes con el inventario; no hay
operaciones sobre dispositivos, captura de datos, servicios ni runtime.

| API | Clases/firmas nuevas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: |
| 34 | 2/10 | 0/0 | 5648/5716 | 77777/78216 |
| 35 | 4/33 | 0/0 | 5906/5972 | 80541/81183 |

Se recuperan todos los tipos y firmas auditados de los dos módulos
(Profiling solo en API35). No implica ejecución ni identidad de atributos
genéricos/anotaciones. Todas las entradas previas se mantienen byte a byte;
dos generaciones independientes dan JAR y PROCEDENCIA.md idénticos.

* API34 SHA-256: `dad253782a2e79e689dd164899255c07b929bf0a3ad673a5f32401f8caed8db6`
* API35 SHA-256: `bb43e63e37902ba1bf2a3aa0bdd6f9538155bd4d7b0b25b6a3a0d8002c34181c`

## Reproducción

Mantener entradas fijas de §654. Descargar y añadir perfil opcional.

```sh
bash tools/androidjar/descarga-platform-types-aosp.sh "$api" "$p/types$api"
# Añadir -platform-types-aosp "$p/types$api" y escribir "$p/con-types$api".
jar="$p/con-types$api/android-stub-$api.jar"
"$p/androidjar" -audit-api "$p/types$api/platformtypes-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/types-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil platformtypes "$api" \
  "$base_json" "$p/types-delta$api.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

DeviceLockTypesWitness.java y Profiling35TypesWitness.java solo declaran
firmas de métodos abstractos sin operaciones. Javac y Go/WASM cada uno
pasan 3 positivos y 5 negativos: rechazo de bases previos y de tipo solo
API35 en API34; ningún negativo emite clases. 35 pruebas Go pasan.

Límite: en API34 restan dos anotaciones sin miembros de MediaDrm,
no declaradas en las firmas públicas originales localizadas (no se
infieren del oráculo). API35 no tiene clases faltantes fuera de dominios
android.net.*. Quedan firmas existentes por recuperar.
Sin publicación, catálogo ni pines.
