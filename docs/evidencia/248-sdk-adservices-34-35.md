# §647 — Declaraciones públicas AdServices (API 34 y 35)

**Medición:** 2026-12-22 UTC, Linux x86-64, Go 1.24.0 y javac 17.0.12,
más compilador Go/WASM local. Perfil opcional siguiente a §646.
Sin cambios de pines ni catálogo.

Las fuentes auténticas se fijan en `tools/androidjar/aosp/{34,35}-adservices.{fuentes,sha256}`:
`packages/modules/AdServices/adservices/framework/api/current.txt` y
su Android.bp de los mismos commit de lanzamiento que §646, junto con
definición Soong, licencia original Android-Apache-2.0 y oráculo congelado.
Solo se emiten declaraciones nuevas de android.adservices concordantes
con ese nivel. Los nombres java.lang no cualificados de la fuente se
resuelven contra la API ya construida, no contra el oráculo. No se añade
ningún servicio, implementación, acceso a datos, tráfico ni actor Android.

| API | Añadidas clases/descriptores | Perdidas | Cobertura total |
| --- | ---: | ---: | --- |
| 34 | 51/226 | 0/0 | 5584/5716 clases; 76723/78216 descriptores |
| 35 | 88/438 | 0/0 | 5765/5972 clases; 79032/81183 descriptores |

En API 34, toda la familia android.adservices queda con cero clases y
descriptores faltantes del inventario (no equivalencia de SDK). En API35
siguen faltando 53 clases y 187 descriptores exclusivamente de
android.adservices.ondevicepersonalization, fuente de otro módulo: no se
inventa ni se completa desde el oráculo. Todas las entradas anteriores son
idénticas byte a byte; se añaden solo clases del ámbito y tres documentos
de atribución. Dos generaciones independientes de ambos JAR y sus
PROCEDENCIA.md son idénticas.

* API34 SHA-256: `b75363d475943921f1fd7ae4f6295e45da56e1622b87d3c53cd249e7cef8bf2f`.
* API35 SHA-256: `ba5e7da0edd4cde1d4a4a5f4b4efa3ac80b9d7772e98abe96d2caa9eafa716db`.

## Reproducción

Mantener el comando completo de §646 y sus entradas verificadas. Añadir:

```sh
bash tools/androidjar/descarga-adservices-aosp.sh "$api" "$p/adservices$api"
# Añadir -adservices-aosp "$p/adservices$api" y escribir "$p/con-adservices$api".
jar="$p/con-adservices$api/android-stub-$api.jar"
"$p/androidjar" -audit-api "$p/adservices$api/adservices-public-oracle.txt" \
  -audit-jar "$jar" -audit-jar-base "$base" -audit-json -audit-detalle > "$p/adservices-delta$api.json"
python3 tools/androidjar/verifica-modulo-publico.py --perfil adservices "$api" \
  "$base_json" "$p/adservices-delta$api.json" "$base" "$jar"
go -C tools/androidjar test -count=1 ./...
```

Las tres clases testigo son deliberadamente declarativas. App antigua no
contiene AdServicesException; en ambos candidatos compila un constructor
de excepción con literal de prueba. AdServicesOutcomeReceiver está en
API35, no en 34. SellerConfiguration marcado en fuente, ausente del
oráculo, sigue rechazado en ambos. Javac 17 y el compilador Go/WASM en
Node dan cada uno tres positivos y cinco negativos, sin emitir clases en
los negativos. Suite Go del generador verde, 28 pruebas. No se invoca ni
ejecuta el SDK Runtime, servicios, ART, ni operaciones publicitarias.
