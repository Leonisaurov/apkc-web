# §663 — Diferencias heredadas y auténticas API27/28

**Medición:** 2026-12-22 UTC. Se compararon los candidatos de §661 con
declaraciones de fuentes Android 8.1 r1 / Android 9 r1, fijadas por
commit y SHA en los perfiles legacy-keyset, legacy-backup y legacy-websync.
El oráculo se usa solo para corroborar la proyección. Se recuperan
cuatro firmas públicas heredadas que javac no resolvía porque los
supertipos ocultos se aplanaron o tenían stubs sin métodos.
No se implementan operaciones sobre datos, servicios ni ejecución.

| API | Clases inventario | Firmas antes → después | Diferencias restantes |
| --- | ---: | ---: | ---: |
| 27 | 4192/4192 | 58925 → 58929 / 58952 | 23 |
| 28 | 4330/4330 | 60833 → 60837 / 60868 | 31 |

Solo cuatro clases cambian (KeySetView, dos File/Preferences helpers
y CookieSyncManager) y un aviso upstream nuevo. Cero pérdidas de
inventario; resto de entradas byte a byte idénticas. Cada perfil
reproducible por duplicado (JAR y PROCEDENCIA). SHA finales:

* API27 `247babfb6e8347ed12a2060ea3877ccdbffe092a504e03bf12edcc8f10cd2ac3`
* API28 `fd3b959732ec4f53541230464dec075a34624c0c386723501dcd51df6bc7569e`

## Comprobaciones

Javac con bootclasspath real previo rechazaba getMap de KeySetView,
mientras sus otros nueve métodos de inventario eran accesibles por
herencia sin un método artificial en la subclase. KeySetMap positivo
con candidato y negativo de aridad se verifican en javac y WASM
candidato (SHA 764fb48899198277cf8a53c51e7725dafa953b52820a31d8eca06b65e5b4b758).
Para los tres métodos de helpers/WebSync, javac rechazaba el previo y
acepta el nuevo; WASM ya aceptaba ambos. El negativo de aridad falla
en ambos compiladores. Los testigos son código no ejecutado.
Frontera ImageDecoder API27/28 sigue pasando: ambos compiladores
rechazan API27 sin clase y aceptan API28. 38 pruebas Go anteriores
pasan.

## Inventario exacto restante y decisión

**API27 (23):**
- 9 de KeySetView: clear, containsAll, isEmpty, removeAll, retainAll,
  size, toArray(), toArray(Object[]), toString: accesibles por
  herencia en javac real, no duplicados.
- 8 de HijrahDate/JapaneseDate/MinguoDate/ThaiBuddhistDate:
  toString y until(Temporal,TemporalUnit) de cada uno:
  accesibles por herencia en javac real (ChronoInherited).
- 4 de CopticCalendar y EthiopicCalendar: handleComputeMonthStart y
  handleGetLimit de cada una, protegidos en jerarquía con subclases
  públicas final; no se inventan overrides.
- android.R.attr.windowLayoutInDisplayCutoutMode no consta en
  public.xml, attrs.xml ni firma pública de la versión 8.1 fijada.
  No se fabrica ID a partir de oráculo.
- android.test.FlakyTest.tolerance: declaración exacta 8.1 no
  localizada en las rutas probadas en §663; recuperada posteriormente
  de legacy-test/ en §664 (véase 265-sdk-flaky27.md).

**API28 (31):**
- mismos 9 KeySetView y 4 until de los cuatro tipos Chrono:
  accesibles por herencia con javac.
- 8 métodos protegidos checkNotUsed/markUsed de los builders final
  AssociationRequest, BluetoothDeviceFilter, BluetoothLeDeviceFilter,
  WifiDeviceFilter: auténtica fuente 9 r1 de OneTimeUseBuilder es
  supertipo @hide; no se duplican miembros protegidos inaccesibles
  a una app normal.
- 3 protegidos de calendarios finales: CopticCalendar
  handleComputeMonthStart/handleGetLimit y EthiopicCalendar
  handleComputeMonthStart. No hay nuevos overrides fabricados.
- CookieSyncManager.onSyncInit es protected en supertipo oculto,
  subclase final; no se proyecta.
- 6 constantes declaradas @hide en fuente exacta: Layout.Alignment
  ALIGN_LEFT/ALIGN_RIGHT, TextUtils.TruncateAt.END_SMALL,
  DateFormat.BooleanAttribute.PARSE_PARTIAL_MATCH,
  RelativeDateTimeFormatter.AbsoluteUnit.QUARTER y
  RelativeDateTimeFormatter.RelativeUnit.QUARTERS. No se incorporan.

Evidencia fuente de exclusiones API28:
frameworks/base commit 6549309f6c473b792ec62d1aebadec62bcf07827,
OneTimeUseBuilder.java SHA e1cc0ab21073de9fc5e6be67a93ea18d06c258c991da30960b233428b9749616,
Layout.java SHA 19df3f0752be440a0a450d25712850a3e66482b168e3770b169920bf234af3ff,
TextUtils.java SHA 168d0d83775b64f57e8714d728de04ce11835a05984c85a28c4894cbd1594fe3.
external/icu commit 907f4dd5c3986f9f0a2124ec53075be259f6d248,
DateFormat.java SHA bdfec1e8fc90ecffa7f83ab42361bfa00d62c9b9eb0948657c0213a127625e61,
RelativeDateTimeFormatter.java SHA 78a3568196bb9d01d5544c574e1776033e6f8b467843d2f9ee0a7bf9e5d6a511.

## Reproducción

Mantener entradas §661. Descargar tres perfiles con
`descarga-proyecciones-legadas-aosp.sh API PERFIL DIR` y añadir
`-legacy-keyset-aosp DIR`, `-legacy-backup-aosp DIR`,
`-legacy-websync-aosp DIR`. Auditar cada variante contra la previa con
`-audit-api`, `-audit-jar-base` y `-audit-json -audit-detalle`.
No se cambian pines, catálogo ni publicación.
