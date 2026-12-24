# API33 privado: flags interface y piloto Signature

Base histórica API33 SHA256 `4ec4068e5018acc9dd56530c34054422f2da68f70bdd9f594028f0946a83c5f0`, fuente libcore-current.txt exacta `485d70679c9da7d5d25c1181fabbbbd45c699e0bdadc24d9936eb9dc20f9a18e`, etiqueta android-13.0.0_r1. Se reutilizó el generador previamente compilado SHA `5c4417f89c1673194eb563e5bc0ae104359c804adb6797ae2a6a7f1ee0d5e7ae`. No descarga ni construcción Go.

## Repetición

Con L=perfil local api33 ya fijado, P=directorio de salida vacío, G=generador fijado y X=extractor Signature previamente fijado:

```sh
"$G" -api 33 -tag android-13.0.0_r1 -in "$L/base" -icu-aosp "$L/icu" -wifi-aosp "$L/wifi" -connectivity-aosp "$L/connectivity" -media-aosp "$L/media" -mediaprovider-aosp "$L/mediaprovider" -ike-aosp "$L/ike" -conscrypt-aosp "$L/conscrypt" -platform-modules-aosp "$L/platform-modules" -preserve-interface-code -out "$P/interface"
python tools/androidjar/verifica-interface-code.py "$L/full/android-stub-33.jar" "$P/interface/android-stub-33.jar"
python tools/androidjar/signaturemeta/apply_legacy_graph.py 33 "$L/base/libcore-current.txt" "$X" "$P/interface/android-stub-33.jar" > "$P/plan.json"
python tools/androidjar/signaturemeta/apply_legacy_graph.py 33 "$L/base/libcore-current.txt" "$X" "$P/interface/android-stub-33.jar" --out "$P/sdk.jar" --verified-plan-sha "$(sha256sum "$P/plan.json" | cut -d ' ' -f1)"
"$G" -audit-api "$L/oracle.txt" -audit-jar "$P/sdk.jar" -audit-jar-base "$L/full/android-stub-33.jar" -audit-json -audit-detalle > "$P/delta.json"
```

Etapa interface: SHA256 `1520ad23d5a1f4fccf96d8823b8216b62d1553d04a6c8775d568227e979a8a96`; verificador independiente confirma 100 interfaces y 416 métodos default/static corregidos; otros miembros y entradas intactos. El cuerpo inerte se utiliza exclusivamente para compilar. Replay idéntico JAR y PROCEDENCIA.md.

Etapa Signature: plan SHA `1568b485e377b39ab4d5aaeabab1f5729df1451a55b07b0bb3a0c86b9fc4ce8b`. 257 clases (207 add,50 hierarchy-mismatch) y 1979 métodos (1962 add,9 equal,6 conflict,2 owner-prerequisite). 147 raíces rechazadas; no se relajan las restricciones. Clausura determinista AbstractMap$SimpleEntry: Comparable, Comparator, Map$Entry, Function, ToDoubleFunction, ToIntFunction, ToLongFunction; total 8 clases y 37 métodos. Reversión de cada inserción verificada por algoritmo existente. SHA JAR final `767a505cb400b95501a4d293b4f45cbfe1b7a58db354595fa963c6012be57aeb`; replay exacto JAR y reporte. Oracle completo 5272/5272 clases y 73693/73693 firmas, cero pérdidas/recuperaciones. 8 tests graph pasan. Las 2803 firmas extra ya existían en el perfil histórico; no se añaden ni eliminan por esta transacción.

## Compilación solamente

Javac17 -source 8 -target 8 -bootclasspath y WASM 2ce9b1d SHA `ced759730b2b3a416d1c1fded41234e3f385cadd4fc81ac4a2da62224d517836`. Fixtures legacy31 y legacy-interface. 18 casos: javac 10 aceptados/8 rechazados; WASM 10/8, pero dos discrepancias individuales conocidas. Los positivos DefaultDispatchGood y StaticDispatchGood generan invokeinterface e invokestatic respectivamente. DefaultFunctionProbe, FunctionGood, ComparatorGood, EntryGood, SimpleEntryGood, RawGood y NewerBoundaryBad (tipo introducido en 33) aceptados por ambos. Negativos ComparatorBad, EntryBad, FunctionBad, SimpleEntryBad, MissingAbstractBad, StaticArityBad, StaticReceiverBad rechazados sin .class por ambos. FunctionDefaultGood javac acepta/WASM rechaza; DefaultArgumentBad javac rechaza/WASM acepta y emite .class; son brechas del compilador comunicadas anteriormente. No se ejecutan clases.

Test adicional `fixtures/legacy33/Newer34BoundaryBad`: GrammaticalInflectionManager sólo como tipo; ambos rechazan en API33 sin .class y aceptan en API34 graph7. Se conservan logs privados de cada compilación. No modificación de compilador, catálogo, pin ni publicación. Perfil intermedio reconstruible y copias replay retirados tras comprobación de hashes.
