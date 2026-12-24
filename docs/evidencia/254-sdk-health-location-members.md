# §653 — Completar miembros declarativos Health y Location API 34/35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac/javap 17.0.12
y compilador Go/WASM local. No hay nueva fuente ni atribución:
se reutilizan las fuentes AOSP e inventarios ya fijados para Health y
Location. La causa era la comparación de descriptores de tipos simples
del módulo (p. ej. nombres java.lang) antes de resolverlos contra el
catálogo base completo; se omitían aunque estuvieran en fuente y oráculo.
La nueva opción conserva el camino anterior, copia y normaliza las fuentes
sin modificar los miembros existentes, y añade solo coincidencias del
oráculo. Exige identidad de la clase y rechaza nombre de campo o lista de
parámetros que entre en conflicto, así como valores divergentes.
No hay servicios, sensores, acceso a datos ni implementación.

| API | Firmas añadidas Health/Location | Clases ampliadas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: | ---: |
| 34 | 122/113 | 53 | 0 | 5646/5716 | 77465/78216 |
| 35 | 140/113 | 59 | 0 | 5902/5972 | 80200/81183 |

Ambas familias tienen cero clases y descriptores faltantes en los
inventarios; no se afirma paridad en anotaciones/genéricos o runtime.
Todas las entradas fuera de las clases que amplían miembros son idénticas.
La comparación adicional de javap -p -s -constants de las clases ampliadas
demuestra la conservación de cabeceras y declaraciones previas con sus
descriptores, modificadores y constantes. El test unitario prueba
idempotencia, preservación y exclusión de conflictos o firmas que solo
estén en una de las dos fuentes. La opción deshabilitada genera los mismos
JAR y PROCEDENCIA.md que §652. Dos generaciones habilitadas independientes
dan también JAR y PROCEDENCIA.md idénticos.

SHA-256 de JAR con opción:
* API34 `2ab653de5722b048de410e15caa81d6532b33a2a8a62d1cb41aca9c7455324fa`
* API35 `93fbb571e09823389b3eeb62e100dba785aedd05128fe86b6a92b1f7508dd83e`

## Reproducción

Mantener entradas fijas de §652. Añadir `-complete-health-location`
y escribir el resultado en un nuevo directorio.

```sh
"$p/androidjar" -audit-api "$p/location/location-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/member-delta$api.json"
python3 tools/androidjar/verifica-miembros-aditivos.py "$api" \
  "$base_json" "$p/member-delta$api.json" "$base" "$jar" --javap javap
go -C tools/androidjar test -count=1 ./...
```

HealthLocationMembersWitness.java solo referencia campos de metadatos
de tipo; no ejecuta el código ni accede a ninguna fuente de datos.
Ambos compiladores aceptan el candidato y rechazan el base sin opción
y el testigo de miembro inexistente para ambas APIs. 2 positivos y
4 negativos estrictos por compilador, sin clases para los negativos.
34 pruebas Go aprobadas.
Sin publicación, catálogo ni pines.
