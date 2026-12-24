# §672 — Ampliación automática conservadora del generador enum

Después de §671 se obtuvieron fuentes Java públicas exactas de los
cuatro orígenes de propagación relevantes aún pendientes:
FileVisitResult.java, ResolverStyle.java, LinkOption.java, TimeUnit.java.
Commits libcore 34 1427ca186dbe7baf8b75cff1d40a19491b69ecc3 y 35
a996d969fdd17c6707b84544e5d1c35e0c25b5cb; archivos idénticos en ambos
niveles por SHA. Manifiestos enum-extra fijan también oráculo público
de cada nivel, licencias/NOTICE existentes. No se usan cuerpos de
implementación ni binarios de Google para generar clases.

Nuevo opt-in `-enum-shape-extra-aosp DIR` requiere el perfil enum
piloto anterior. Recorre solo archivos .java del manifiesto, deriva
package y owner top-level desde la declaración pública y nombre del
archivo, busca clase y Signature exactas del extractor. Reutiliza
prueba de supertipo, orden de interfaces en Java/Metalava/oráculo,
constantes, no constructor explícito ni cuerpo propio de constantes.
No altera ningún caso excluido. Resultado determinista ambos API:

* FileVisitResult.java SHA
  0fc6d9f080fedfe4557db05fdac0111d7a74fa1380ddcfe768453e320cfa196c:
  admitido java.nio.file.FileVisitResult.
* ResolverStyle.java SHA
  b593654c4697172391c8df3001413465826edea60751a20a36dbc8c98796ce4b:
  admitido java.time.format.ResolverStyle.
* LinkOption.java SHA
  8c02489da4aaff024121ab08f025ef750e66c3b1aca3b438964669548ff50182:
  excluido, fuente implementa OpenOption/CopyOption en orden inverso
  al inventario Metalava. No se impone orden.
* TimeUnit.java SHA
  045808c4c1111a261f461d9b7997074ec22c08e53ec83546564121fc8926b604:
  excluido por constructor explícito, requiere prueba de argumentos y
  cuerpo de constantes. No se inventan descriptores privados.

## Reproducción

`descarga-enum-pilot-aosp.sh API DIR enum-extra` adquiere las fuentes
y oráculo del manifiesto exacto. Generar igual §671, añadir
`-enum-shape-extra-aosp DIR`. Dos generaciones por nivel idénticas
en JAR, procedencia y registro de admisiones/exclusiones.
JAR generador 34
e3e338c96257fb3f0b2901dd151707284c4f41de0651dec05dcd94674098c35e;
35 ae144ca3dd0793541abf06400228d87f8e6d4b6a13e34b6af49113b3dd0b2faf.

`signaturemeta/project_enum_extra.py API BEFORE AFTER CANDIDATE OUT
--official34 LOCAL_REFERENCE` usa los hashes exactos; calcula
automáticamente las entradas alteradas por generador y exige que
sean enums top-level y sus bytes previos coincidan con el candidato.
Verifica sin alteración de otros métodos/flags, constructor privado
(String,int)V con Signature ()V, values/valueOf púb. estáticos,
padre Enum, clase ACC_FINAL, firma self-type e interfaces ordenadas.
No se modifican otras clases ni recursos. Comparación de shape
de los dos enums coincide con SDK oficial API34 local fijado SHA
6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad;
35 proviene de fuentes/oráculo exactos, no referencia binaria35.
No se copiaron clases del SDK de referencia.
Proyección reproducida dos veces, solo dos .class modificadas:
* API34 8137a103c03dde6ad687947abe679780828c0880674693cb46e60cc04e0aa79a
* API35 9128eecb17bb86f1b9774928afe0404f12a9ce02a053ecf721f90ddcad0d1376

Inventario público oracle sin pérdidas ni altas recuperadas:
34 5714/5716 clases, 78182/78216 firmas; 35 5972/5972 clases,
81181/81183 firmas. +2 neto miembros públicos fuera oracle
(cuatro implícitos y dos noargs ficticios retirados). JAR preserva
todas las entradas no admitidas. Suite Go androidjar y signaturemeta
con javac verde, test de owner no demostrable; replays propios
eliminados tras cmp.

## Compilación (no ejecución)

Mismas pruebas para 34 y 35 con javac17 bootclasspath y WASM 2ce9b1d,
SHA ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836.
Testigos fixtures/enum-extra:
* VisitGood, ResolverGood, EnumExtraGood: antes ambos compiladores
  rechazaban; ahora ambos aceptan.
* VisitBad, ResolverBad, EnumExtraBad, DirectConstructorBad: antes
  rechazaban, ahora rechazan todos sin emitir .class.
* Retroprueba §671 NestedGood, NestedImportGood: ambos aceptan ahora
  con 2ce9b1d; NestedBad, NestedImportBad se rechazan en ambos sin
  .class. Los tres problemas de compilador anteriores no se
  reproducen con este nuevo binario para esos testigos.

## Desbloqueos grafo, solo simulación

Se recomputó el mismo grafo de §670 sin aplicar firmas nuevas:
| Estado | Owners directos excluidos | Propagación | Raíces elegibles |
|---|---:|---:|---:|
| graph4 previo | 53 | 105 | 0 |
| enum piloto §671 | 51 | 29 | 78 |
| enum extra §672 | 49 | 26 | 83 |

Tras esta tanda quedan 25 owners propagados por TimeUnit y 1 por
LinkOption. Inventario de candidatos 138 class equal, 84 add,
49 hierarchy-mismatch; 498 method equal, 1764 add, 9 existing-conflict,
2 owner-prerequisite. No se aplican esas 83 raíces en este trabajo:
requieren siguiente transacción bounded con plan reproducible y
pruebas. No se reclama cobertura total ni se resuelven enums de
ctor explícito u orden divergente con conjeturas.

Sin publicación, catálogo, pines, runtime ni cambio de compilador.
