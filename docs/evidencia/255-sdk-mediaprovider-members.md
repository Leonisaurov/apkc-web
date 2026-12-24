# §654 — Completar miembros declarativos MediaProvider API34/35

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0, javac/javap 17.0.12
y compilador Go/WASM local. Fuente original y atribución ya fijadas:
`tools/androidjar/aosp/{34,35}-provider.{fuentes,sha256}`.
Se reutiliza la estrategia aditiva §653 normalizando tipos simples del
módulo contra el catálogo existente. No se generan miembros del oráculo
ni se implementan accesos a medios o servicios.

| API | Firmas añadidas | Clases ampliadas | Pérdidas | Clases totales | Firmas totales |
| --- | ---: | ---: | ---: | ---: | ---: |
| 34 | 302 | 35 | 0 | 5646/5716 | 77767/78216 |
| 35 | 308 | 35 | 0 | 5902/5972 | 80508/81183 |

android.provider alcanza 229/229 clases y 2589/2589 firmas en API34,
232/232 clases y 2648/2648 firmas en API35. No se afirma paridad
funcional, genérica ni de anotaciones. Las entradas anteriores fuera de
las clases ampliadas son byte a byte idénticas. Para las 35 clases de
cada API, javap -p -s -constants confirma la conservación de la cabecera,
miembros, descriptores, modificadores y constantes anteriores.
La opción apagada conserva el JAR completo y la procedencia de §653.
Dos reconstrucciones independientes con opción habilitada dan JAR y
PROCEDENCIA.md idénticos.

* API34 SHA-256: `5c2225ec69ea264e9a8cb45fd49e7b61987a0b8f7190d7e6829ad2ab5b25fc3c`
* API35 SHA-256: `7c8bafc55083c9fe597eb572a6e759af85089fba78d19531207653f87fbf311d`

## Reproducción

Mantener entradas fijas de §653. Añadir `-complete-mediaprovider` y
escribir en un nuevo directorio.

```sh
"$p/androidjar" -audit-api "$p/provider/provider-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/provider-members$api.json"
python3 tools/androidjar/verifica-miembros-aditivos.py "$api" \
  "$base_json" "$p/provider-members$api.json" "$base" "$jar" --javap javap --perfil provider
go -C tools/androidjar test -count=1 ./...
```

MediaProviderMembersWitness.java solo referencia constantes públicas
de nombres de metadatos en métodos no ejecutados. Javac y Go/WASM
pasan cada uno 2 positivos y 4 negativos (base anterior y campo
inexistente por API); ningún negativo emite clases. 34 pruebas Go pasan.

**Límites del compilador WASM anterior:** dos pruebas suplementarias
dieron diferencia con javac. El inicializador de un campo static final
mediante referencia a una constante externa no está implementado; y la
resolución del campo TITLE a través de una interfaz heredada (AudioColumns
hereda MediaColumns) falla. Los campos declarados están en el JAR, y
javac acepta ambas pruebas. No se atribuyen estos fallos a los stubs ni
se arregla el compilador en este perfil.
Sin publicación, catálogo ni pines.
