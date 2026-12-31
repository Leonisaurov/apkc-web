# Recuperación de integración: SDK y EditText (2026-12-31)

## Evidencia local, no publicada

Base Web `b9151057149138b9c6b18daee22fef84c79575f3`, Studio
`9ae9c2104f9181a33be821543c377990b8470d9e`, Emulator
`552b0d2ae69a0320bee257bf8266935579262968`. Go 1.24.0 Linux amd64,
compilado sin modificar el emisor. Se conservaron todos los refs remotos.

La vista publicada de desarrollo apuntaba al artefacto 52224055219,
JAR SHA-256 `747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`.
Aunque los cambios e1f98531 y 5ed70036 son ancestros del candidato,
ese JAR no contiene la firma de clase de List, ArrayList, ArrayAdapter
o Consumer; tampoco la firma de List.get, ArrayList.get, ArrayAdapter.getItem
o Consumer.accept. El artefacto nativo 18195007317 de la ejecución
52639926821 contiene el candidato ya cualificado 34 SHA-256
`520e51f40735aef6864404382b28b2a0e718e1b6dde1a14ee18e9819fd0c6ae1`.
La comparación de firmas se realizó con audit.parse_class sobre ambos
ficheros, comprobando su huella. No se cambia la semántica del compilador
para aceptar conversiones arbitrarias de Object.

Con cinco blobs Java/R exactos del proyecto privado, al compilar con
el JAR publicado se reprodujo el mensaje del adaptador (rc=1, retorno
Ljava/lang/Object; no asignable). Con el candidato reparado: 5 fuentes,
11 clases, rc=0. Con los 18 blobs del árbol de la aplicación restaurados
por identidad Git, incluyendo recursos, manifiesto y dependencia JAR,
`apkc build --linker go --compiler go --sdk-version 34 --codename 14
--android-jar <candidato> --keystore <clave local de prueba>` produjo
21 clases, 16504 bytes en classes.dex, 2.168649764 s, rc=0.
`apkc verify build/app.apk`: v1, v2, v3 y v4 OK. No se publica la APK
privada ni los fuentes, las claves o la test fixture de ese proyecto.

La prueba pública sintética `TestPagesSDKConservaRetornoLista` rechaza
una lista cruda y una lista de tipo incorrecto, exige el mismo retorno
genérico con el SDK recuperado y reproduce el error de Object con el
artefacto anterior cuando se lo pasa explícitamente. Comando:

```sh
cd apkc
APKC_STUB_JAR=<candidato> APKC_PAGES_LEGACY_STUB=<publicado> \
  go test -run '^(TestPagesSDKConservaRetornoLista|TestFirmasAPI34AusentesEnElStub)$' -count=1 -v .
```

Resultado: ambas pruebas PASS, 0.094 s. Los casos anteriores de
TestRetornoGenericoAsignacionSinSDK también pasaron. El nuevo flujo Pages
selecciona bytes exactos y comprueba metadatos antes de empaquetarlos,
conserva el manifiesto de integridad y el aviso legal de la misma versión
AOSP, añadiendo la procedencia del JAR candidato. La compilación local
WASM SHA-256 9bae19162462175d4b8d0365ed602d71ce824db2b58b291b2cca981caeaebe34
(27709372 bytes) y su gzip coincidieron con el manifiesto del sitio local
recuperado. No se lanzó CI ni se desplegó.

## Revisión de los refs retenidos

Se consultaron 50 refs de Web, 303 de Studio y 136 de Emulator, incluyendo
las ramas de evolución y el historial de separación. En los tips de Web
hay 15 gitlinks distintos hacia Studio, todos resolubles; en los tips de
Studio hay 10 gitlinks distintos hacia Emulator, todos resolubles.
Una referencia histórica 0f6d802d5c2b16230e8b8152cff638e3b4356acd del
commit 2d910330 no aparece en el fetch de ramas; el commit siguiente
15caabf8 corrigió el gitlink a e30d3ad329f60694c83a21a0b0c8edeb0939815e
(submódulo, ancestro del actual). No implica pérdida de un tip vigente.

Los cambios previos de compilación completa de la app, paridad y la
corrección getAdapter (2bb7f77 del emulador) son ancestros. El antiguo fallo
de compilación era una selección incorrecta de SDK, no una ausencia del
emisor. Se localizaron trabajos independientes no ancestros:
17c60dd (caret no destructivo Studio), 2ba62c6 (padding vertical),
be9e8c7 (host, icono y pista), bde8bff/a82c953 (caret y geometría del
host Emulator), 89b8cc2/ab8b059 (color de pista separado). No se han
fusionado ramas completas.

Se recuperó el caret de 17c60dd y la geometría de 2ba62c6 adaptados al
contrato del panel actual, evitando selección automática del texto y
respetando los paddings recortados, tamaño/fuente, fondo y pista del rect
pintado. Se corrigió el caso donde un texto dinámico explícitamente vacío
revivía el texto inicial. Studio local 4d0d966921da7178b3360a8df56714059574b978,
`node --check` en los módulos modificados y `node prueba.js`: todo en
orden (13 pruebas declaradas no aplicables). El comportamiento visual en
Firefox y Chromium, la transferencia real desde el chooser y el host
canónico completo requieren verificación adicional. No se afirma que la
auditoría semántica de todas las ramas haya concluido; el objetivo es
conservar y probar cada funcionalidad única, no eliminar refs.

