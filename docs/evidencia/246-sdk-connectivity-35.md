# §645 — Perfil de Connectivity para API 35

**Medición:** 2026-12-22 UTC, Go 1.24.0 y javac 17.0.12, Linux x86-64. El
perfil opcional amplía el candidato de §644. Preserva el perfil anterior
de API 34 y no cambia Studio, los pines ni el catálogo.

Se usan las firmas públicas `framework/api/current.txt` y
`framework-t/api/current.txt` de `packages/modules/Connectivity`, commit
`355670c19612b43b73d496fee4b4fc7d4c13bf01` del lanzamiento de Android 15.
Los dos módulos declaran `Android-Apache-2.0`. Se conservan las
declaraciones Soong de ambos, la definición y el texto de la licencia.
Las siete entradas quedan fijadas en `aosp/35-conn35.{fuentes,sha256}`.
El inventario congelado exclusivamente filtra; nunca emite una clase,
un descriptor o un valor que no aporte la fuente del módulo.

| Superficie API 35 | Antes | Con Connectivity | Oráculo |
| --- | ---: | ---: | ---: |
| Clases públicas presentes | 5.582 | 5.667 | 5.972 |
| Descriptores presentes | 77.808 | 78.511 | 81.183 |
| Clases android.net | 25 | 71 | 71 |
| Clases android.net.http | 5 | 32 | 32 |

Se recuperan **85 clases y 703 descriptores, sin pérdidas**. Quedan
305 clases y 2.672 descriptores en la auditoría global. Aunque ya no
faltan clases de `android.net`, faltan 93 descriptores de ese paquete
exacto; `android.net.http` tiene 27 y `android.net.nsd` tiene 21 pendientes.
Se conservan byte a byte todas las entradas anteriores y solo se añaden
85 clases del ámbito y cuatro archivos de atribución.

## Reproducción

Usar el laboratorio de §644, con su candidato `con-location35`.
Repetir el comando que lo generó, añadiendo la siguiente opción:

```sh
bash tools/androidjar/descarga-connectivity-aosp35.sh 35 "$p/conn35"
# Añadir -connectivity35-aosp "$p/conn35" y escribir "$p/con-conn35".
base="$p/con-location35/android-stub-35.jar"
jar="$p/con-conn35/android-stub-35.jar"
oraculo="$p/conn35/conn35-public-oracle.txt"
"$p/androidjar" -audit-api "$oraculo" -audit-jar "$jar" -audit-jar-base "$base" \
  -audit-json -audit-detalle > "$p/conn35-delta.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil conn35 35 \
  "$p/location-delta35.json" "$p/conn35-delta.json" "$base" "$jar"
mkdir -p "$p/conn35-classes"
javac --release 8 -proc:none -cp "$jar" -d "$p/conn35-classes" \
  tools/androidjar/pruebas/Connectivity34Witness.java \
  tools/androidjar/pruebas/Connectivity35Witness.java
```

El testigo compartido compila `HttpEngine`, callback de red, resolución de
servicio y estadísticas solo con el candidato frente al perfil anterior
de API 35. El testigo nuevo, con `DiscoveryRequest.getNetwork()` y
`NetworkCapabilities.NET_CAPABILITY_LOCAL_NETWORK`, compila con el
candidato y se rechaza con el perfil actualizado de API 34. La constante
`NET_CAPABILITY_NOT_BANDWIDTH_CONSTRAINED` figura en la fuente de lanzamiento
pero no en el oráculo congelado de API 35: javac confirma que no se emite.
El parámetro de API erróneo se rechaza sin crear salida; el candidato 34
sin la opción nueva se reconstruye idéntico.

La repetición del candidato da el mismo JAR e informe de procedencia.
SHA-256 de API 35:
`0f109a710e11db249f868e1771d032d84ad82bfea9c1e25b99b507cddb0fb900`.
No se prueban tráfico, servicios Android, permisos, genéricos completos ni
paridad del SDK.
