# §305 — enum argumentado: WASM integrado, D8 y límites de casts

Candidatos privados exactos de §304. WASM preexistente de compilador
`926906a6bac68eabedbef8ccc6677a7b3bb25207`, SHA-256
`6cfe4bdc6ea776dc5cb44e2395852d7286b260aed4747dad41e201ae0deba6e7`.
Mismo hospedador Node de memoria simulada fijado en §303.
Oráculo javac externo de §304 (resumen
`ca2548ef4e8e39197a69122ea208ecd38ccd37df83d309f37646e9496f73191c`).
D8 real Android build-tools 35.0.0 d8.jar
`305622ad00535684534eb8f742cbf5e628a9abc09d8ea4d39d1babb95bf0cee5`
y dexdump
`ef273cb9e5a01ccbba046ea7c80d73203f0c908d2779b4c58e21091753c86049`.
No reconstrucción Go, no ejecución de APK, no UI real, no distribución.

## Matriz acotada 29/30

12 observaciones terminadas, 10/12 decisiones concordantes con javac;
no pase total. En los dos casos positivos (misma fixture PaintEnumGood)
el WASM actual compila los cuatro enum, values/valueOf, Enum/Comparable,
cast Object→Style, cuatro campos constante y setters Paint reales.

| Caso | API29 y 30 (cada uno) |
|---|---|
| PaintEnumGood | aceptación y descriptores/refs equivalentes |
| PaintEnumCtorBad | rechazo explícito de instanciar enum, 0 clases |
| PaintEnumBoundBad | rechazo explícito de cota Enum<Paint>, 0 clases |
| PaintEnumCompareBad | rechazo explícito de Cap incompatible con Style, 0 clases |
| PaintEnumHiddenBad | rechazo por parser de campo encadenado, 0 clases (no prueba semántica) |
| PaintEnumCrossBad | **FALLO: javac rechaza, APKC acepta y emite clase** |

### DEX positivo y comprobación independiente

Javap confirma igualdad simbólica de clases. Se convierte tanto la
clase javac como la clase WASM con el mismo APKC dex, y también se
compila la clase javac con D8 auténtico --debug --min-api 29 o 30 y
SDK34 exacto como biblioteca externa. Las 22 referencias simbólicas
(campo, llamada, cast) son iguales en las tres rutas por API. Se
incluyen los cuatro campos enum, los cuatro setters, values/valueOf de
los cuatro, compareTo(Enum) y Comparable.compareTo(Object), y
checkcast Style.

DEX APKC de ambas fuentes y APIs:
- javac→APKC: 1868 bytes SHA-256
  `812b500a49bee3d6825db5ce9bf6ba8daa44339de674f845baacf48118eb2a42`
- WASM→APKC: 1864 bytes SHA-256
  `3ce4b3af3e55d3901b8e41fb7f2da28fcf2afab03c62dd9273045a5fcd2a8cb6`

**No son byte-idénticos los DEX completos.** Los 53 renglones de
instrucciones crudas de dexdump son idénticos, incluyendo branch,
registros y operandos; el diff completo del desensamblado muestra
sólo tres posiciones de fuente adicionales de javac y los nombres
de archivos. Se preserva la desigualdad de bytes y se separa de
igualdad de instrucciones/desensamblado sin posiciones. No se
afirma ejecución ni equivalencia de runtime. D8 produce una
codificación independiente, refs iguales, no bytes idénticos:
- min-api29 `a18905c93e2afe47075cfbfda11857dd2084bfd0ac05ba1372bc5a0bdc7c049f`
- min-api30 `9e97876dfd957205f6ce4c506040a37d9921beb3d0d2be805b6011cc359b13eb`

Resumen original de 12 observaciones
`e036b17d73346bbe4010eff57bc2f4bc5afcdba07460c1391473007be9afe48d`;
resumen con los dexdump originales reprocesados incluyendo campos,
instrucciones crudas y comprobación de posiciones
`5fc22c6d07ffe02fc3d8b1ebb26f9a90dcd29eccfad7dbc0b21e54d8a9d50242`.
La ejecución original devuelve 1: preserva la discrepancia real de
cast y la desigualdad DEX completa. El harness reproducible distingue
en sus campos ambas clases de diferencias, todavía devuelve fallo
por falsa aceptación.

### Falsa aceptación de cast entre tipos finales incompatibles

La fuente javac de §304 rechaza `(Paint.Style) Paint.Cap.ROUND`
por tipos incompatibles. APKC926906a emite en ambos candidatos
exactamente la clase inválida de diagnóstico SHA-256
`d2db74a2b5d6db4ce8dec3294c95372099f0bfff62ce2db4d1d1e9a2d15693fa`.
Javap verifica instrucciones:
```
getstatic android/graphics/Paint$Cap.ROUND:Landroid/graphics/Paint$Cap;
checkcast android/graphics/Paint$Style
areturn
```
Los dos tipos finales tienen flags 0x4031 y comparten Enum, pero el
cast de referencia entre estos tipos finales nominalmente distintos
no debe permitirse. El fallo está en la validación de conversiones
del compilador, no se arregla ocultando tipos ni constructor del
SDK. No se ejecutó la clase inválida, no se publicó ni se distribuye.
Se entrega el fixture fuente al frente de compilador; probar cast
válido desde Object y las conversiones de otros tipos antes de
generalizar una corrección.

## Reproducción

```sh
cd tools/androidjar/signaturemeta
python3 verify_argumented_enum_wasm.py WASM SHIM JDK_BIN D8_JAR DEXDUMP CANDIDATE29 CANDIDATE30 GOOGLE34 JAVAC_ORACLE_DIR NEW_RESULT_DIR
```
Pines exactos embebidos; sólo rutas privadas. El script usa el
oráculo javac ya verificado, y verifica su digest y la clase positiva.
No realiza descarga, publicación ni compilación Go.

### Campo no público: control de acceso directo

El caso original encadenado falla antes de resolver el campo. Se añade
PaintEnumHiddenDirectBad con parámetro Paint.Style y acceso
`style.nativeInt`, sin cadena estática intermedia. Javac rechaza en
ambos candidatos y referencia34 por no encontrar símbolo (3/3,
cero clases). WASM en 29 y 30 rechaza por diagnóstico específico
`el campo nativeInt no esta en android/graphics/Paint$Style ni en sus padres: campo no declarado`
(2/2, cero clases). SHA del resumen privado:
`129e5af0d9e00068dadf648ad5aed26031401e4f747629c6fd68bddf6302a5dc`.
Esto verifica que el campo no público no se expone por la proyección,
independientemente de la limitación de sintaxis encadenada.

```sh
python3 verify_argumented_enum_hidden.py WASM SHIM JDK_BIN CANDIDATE29 CANDIDATE30 GOOGLE34 NEW_RESULT_DIR
```

El frente de compilador recibe los dos casts incompatibles idénticos,
las referencias de SDK exacto y el caso positivo para una corrección
general de conversiones; esta entrega sólo aporta pruebas y no
cambia compilador ni generador.
