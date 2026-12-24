# §671 — Reparación estructural inicial de enums del generador

§670 mostró 53 jerarquías de enum incorrectas. Esta reparación no las
fuerza a todas: piloto de dos declaraciones verificadas, Month ordinaria
y Collector.Characteristics anidada. Las fuentes de libcore se fijaron
en los commits de las etiquetas API34 1427ca186dbe7baf8b75cff1d40a19491b69ecc3
y API35 a996d969fdd17c6707b84544e5d1c35e0c25b5cb. Ambas versiones
tienen fuentes Java idénticas por SHA, constan en .fuentes y .sha256:
Month.java 286081a8807e7902b98ad2265cc8d9a436f4641486fb07719ebd4d831a12d465;
Collector.java 2c40775adef5c2a04bd0b8c319cd25579743a9bf0aea4cbb964225978edd362c.
Oráculos de 34/35 fijados como perfiles existentes. Se usan declaraciones
no implementación y se conserva NOTICE-libcore.

La regla del generador opera sobre identidad, paquete, owner, lista
ordenada de interfaces, constantes simples y ausencia de constructor
explícito/cuerpos de constantes corroborados en fuente Java y oráculo.
Rechaza constructores explícitos o constantes con argumentos/cuerpo;
no adivina sus parámetros privados. Padre java/lang/Enum, ACC_PUBLIC,
ACC_FINAL, ACC_SUPER, ACC_ENUM y Signature tomada del extractor exacto.
Genera los métodos implícitos de enum values() y valueOf(String),
públicos estáticos, y constructor privado (String,int)V con Signature
fuente ()V. Code todos los nuevos métodos aconst_null/athrow: solo
compilación, nunca implementación runtime. Prerrequisitos Enum<E>
y Comparable<T> usan metadata fuente auténtica de clase y compareTo;
otros métodos genéricos de Enum y Class permanecen sin reparar.
No se modifica el artificial Enum() del padre en esta fase.

## Reproducción y alcance

`descarga-enum-pilot-aosp.sh API DIR`. Generador con -api API,
-tag correspondiente, -in base AOSP verificada,
-preserve-interface-code y -enum-shape-aosp DIR. Sin último flag
sale el mismo baseline anterior. Dos generaciones con perfil y
comprobación posterior idénticas, incluido PROCEDENCIA. Baseline:
34 f7bb48cf6fa31d3df0e1b75d039066211fec22d5d3c533fa1562313ed05b2789;
35 9b996343b1c0b43a634420438a274790fe8f88cfd7bef05fa088b9896849c8c2.
Generado:
34 96258918c29138096216656e452d1f23797bc3d2f538cd5a4a25277b1ae68865;
35 cc5c38fe388e6559570e19bf2270de20a685dba2a1ebbcfb9424c2a4f16ddff4.

Cinco clases cambian en ambos baseline, solo las dos enum, Enum,
Comparable y Collector outer. ZIP inventory idéntico.
`signaturemeta/project_enum_pilot.py API BEFORE AFTER GRAPH4 OUT`
exige los tres hashes fijados. Las tres clases reemplazadas deben
tener bytes previos idénticos a graph4. Comparable ya tiene metadata
idéntica por piloto anterior, se conserva byte por byte. En Collector
outer solo cambia flag InnerClasses del enum anidado (se revierte y
compara bytes tanto en el generador como sobre graph4, conservando
todas sus Signature). Cuatro entradas graph4 cambian, ninguna más.

Proyección final dos ejecuciones idénticas:
* API34 f1f68ba608790e17e8208883789a5b20b98a2fa7e35cca60527b6c8ae9d30e56
* API35 0a9ba61fc34362a1a775e3def2e146c3916a949a0f097d3ccb2429979785c889

Oracle sin pérdidas ni recuperaciones de descriptores públicos
(4 métodos implícitos públicos, dos constructores privados nuevos
sustituyen dos constructores públicos ficticios; el inventario
de miembros públicos del auditor aumenta neto 2, todas estas altas
y bajas fuera del oráculo). API34 5714/5716 y 78182/78216; API35
5972/5972 y 81181/81183 conservados.
Prueba Go de constructor/cuerpo de constante no demostrados,
suite androidjar/signaturemeta verde.

`verify_enum_pilot.py OFFICIAL34 CANDIDATE34 CANDIDATE35` contrasta
metadatos de ambas enums con la referencia Google API34 SHA
6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad.
Coinciden padre, orden de interfaces, flags 0x4031, class Signature,
descriptor y flags 0x0002 del constructor, Signature ()V,
descriptor/flags 0x0009 de valores y valueOf, inner access 0x4019.
Las dos clases enum son byte-idénticas en nuestros API34 y API35.
API35 usa fuente/oráculo exactos; no hay referencia binaria oficial
35 en esta prueba. Los code bytes no son copiados del SDK Google.

## Compilación de testigos (no se ejecutan)

Javac 17 bootclasspath, WASM 6930fe6 SHA
3e578ae495529f3f5814624650a3b5c2968c5165c3c935bd7dabb61b89b56529.
API34 y 35 resultados idénticos, fixtures/enum:

| Caso | javac previo | WASM previo | javac enum | WASM enum |
|---|---|---|---|---|
| MonthGood valores/valueOf/ordinal | rechazo | rechazo | acepta | acepta |
| MonthBad tipo argumento | rechazo | rechazo | rechazo | rechazo |
| EnumGood genérico ordinario/anidado | rechazo | rechazo | acepta | acepta |
| EnumBad tipo genérico | rechazo | rechazo | rechazo | rechazo |
| NestedGood estático cualificado | rechazo | rechazo | acepta | rechazo |
| NestedBad constructor cualificado | rechazo | acepta | rechazo | acepta |
| NestedImportGood import anidado | no probado | no probado | acepta | rechazo |
| NestedImportBad constructor importado | no probado | no probado | rechazo | rechazo |

NestedGood falla WASM por "Characteristics es un tipo, no un valor";
NestedImportGood falla resolución de import anidado; NestedBad
emite .class pese a constructor privado y descriptor incorrecto.
Estos problemas de compilador se comunicaron de forma independiente;
el rechazo NestedImportBad por resolución no demuestra control de
acceso. Javac acepta 4 positivos y rechaza 4 negativos. No se
afirma compatibilidad completa de enums, ni resolución de los 158
owners del grafo. Otros enums con constructor explícito o constantes
especiales requieren evidencia y mecanismo de generación adaptado.
Sin publicación, catálogo, pines ni modificación de compilador.
