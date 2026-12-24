# §657 — Completar miembros declarativos Connectivity y Wi-Fi

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac/javap 17.0.12,
compilador Go/WASM local anterior y candidato corregido de compilador
(SHA-256 018164e42de3bfee10ee30dea7079499d7040a1514e8b7b2bd2e6cc8e21c312b).
Fuentes y atribución ya fijadas de Connectivity API34/35 y Wi-Fi API35.
Se aplica estrategia aditiva §653 y un segundo pase Wi-Fi después de
Connectivity para resolver tipos anidados conocidos. Solo declaraciones
de fuentes concordantes con el inventario; no hay implementación, servicios,
credenciales, conexiones ni operaciones de red.

| API | Firmas añadidas | Clases ampliadas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: | ---: |
| 34 | 145 | 46 | 0 | 5714/5716 | 78181/78216 |
| 35 | 378 | 122 | 0 | 5972/5972 | 81181/81183 |

Javap -p -s -constants comprueba conservación de cabeceras, descriptores,
modificadores y constantes de miembros anteriores. Las entradas ajenas
a las clases ampliadas son byte a byte idénticas. La opción apagada
mantiene JAR y PROCEDENCIA.md anteriores, y dos generaciones habilitadas
dan JAR y PROCEDENCIA.md idénticos.

* API34 SHA-256: `89c56522536522d8063f5adfc9ad821893d1f00fd7d8e11ede69400985a656d9`
* API35 SHA-256: `b2a574becc83d98cf1e987fa6f55c83ccf94872e7064b29ff708370f27a1b390`

## Reproducción

Mantener entradas fijas de §656. Añadir `-complete-connectivity-wifi`
y escribir en un directorio nuevo.

```sh
"$p/androidjar" -audit-api "$p/provider/provider-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/conn-members$api.json"
python3 tools/androidjar/verifica-miembros-aditivos.py "$api" \
  "$base_json" "$p/conn-members$api.json" "$base" "$jar" --javap javap --perfil connectivity
go -C tools/androidjar test -count=1 ./...
```

ConnectivityMembersWitness.java solo referencia un campo de metadatos
de tipo en código no ejecutado. Javac y ambos compiladores Go/WASM
(anterior y corregido) pasan 2 positivos y 4 negativos estrictos cada
uno (base anterior y miembro inexistente por API; negativos sin clases).
36 pruebas Go aprobadas.

Límites medidos: API35 conserva únicamente dos miembros que figuran
en oráculo de subclases, no declarados allí en la fuente original.
API34 conserva una firma de tipo anidado emitida con descriptor
incorrecto en la generación anterior y otras diferencias declarativas;
la corrección de tipo se separa de esta ampliación estrictamente aditiva.
Dos anotaciones API34 siguen ausentes de las fuentes declarativas.
Sin publicación, catálogo ni pines.
