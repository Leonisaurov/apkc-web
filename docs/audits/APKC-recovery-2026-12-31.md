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

## Recuperación adicional comprobada localmente

En el WASM anterior, el adaptador real del APK reconstruido entregaba
una fila sin raster y seleccionar la fila devolvía un diálogo vacío.
Se recuperaron las rutas de imágenes por instancia de fila (d8f7064) y
diálogos XML (699835c, 88a1094), adaptadas al nuevo mapa de imágenes,
conservando la captura modal para no pulsar la actividad oculta. Los
checks Go comprobaron el árbol y callback de diálogo y dos ImageViews
con el mismo id pero distinto raster. El antiguo test del icono no
medía el adaptador real.

La app del propietario en WASM ahora muestra el icono AOSP
`android:mipmap/sym_def_app_icon`, una fila real, diálogo con paquete,
icono y `drawable/share` con oyente. El click reveló dos defectos:
Context.getExternalFilesDir elegía el paquete de una dependencia en
vez del manifiesto y FileInputStream rechazaba el sourceDir propio.
Se cambió al paquete acreditado; sólo se admite lectura del APK propio
registrado con hash exacto, sin enlaces ni alias. Se corrigió también
el constructor String de FileInputStream. Las comprobaciones de
FileProvider, consentimiento, rutas ajenas, adulteración, MIME y límites
siguen vigentes.

El filtro sin coincidencias reproducía la fila histórica `Cargando
paquetes. . .` tras avanzar incluso 5000 ms. Se recuperó a8888ff: cero
filas del adaptador no se rellenan con capturas históricas. La APK
original del propietario, con el WASM combinado, presentó rc=0 para
Compartir y una exportación preparada de 277638 bytes, SHA-256 igual
al APK de entrada; el filtro sin coincidencias rc=0 con cero filas.
La APK reconstruida también ofreció sus 297600 bytes exactos con el
WASM del cambio previo. El simulador Node se usó con --liftoff-only
porque el optimizador local agotaba su zona tras publicar JSON. No
equivale al navegador real ni prueba el consentimiento/descarga del host.
No se compartió el APK externamente. El aviso requestWindowFeature
permanece; la acción y el contenido reales sí se ejecutaron.

`go test -run '^(TestLaListaVaciaNoReviveCapturasNiPierdeElDialogoActivo|TestLeeSourceDirPropioVerificadoSinPermisoGlobal|TestExternalFilesDirRespetaPaqueteDelManifiesto|TestImagenExternaConservadaPorInstanciaDeFila|TestDialogoCustomPublicaArbolYConservaCallback|TestPuenteCompartirFronteras)$' -count=1 -v .`
: seis gates focales PASS y subcasos, 0.131 s. `node prueba.js` PASS
sobre Studio con el modal, 13 comprobaciones declaradas no aplicables.

Pins locales: Emulator f41658d265994dc686dce69959b5db66e7be6c94,
Studio 3aa6c7459d3f645a3f878454da16bab6db9bbfce. WASM 27729506 B
SHA-256 0a30d84c8ac84626853d53e5dfb22aeab2d46c993938266d946f05934c7e6ff7;
gzip 6800894 B SHA-256 36509e9b247c42d7f864a11f23e9847730c319f0b079ca22dc81fd2aa876cdc8.
Paquete local 95 ficheros, versión 27db51335c3c, ZIP SHA-256
db8827228d67949f7558a289708ef99e39b748e78bf292db61e5ff455235c506.

## Trabajo preservado que aún debe reconciliarse

Studio integration/studio-evolution (d2ca17b34123b441d37ff9c295d560f6377de4f3)
tiene 366 commits únicos frente a 172 del candidato inicial. Existen allí
archivos ausentes en el candidato: documentos-proyecto.mjs y su snapshot,
catálogo SDK y selección por proyecto, build-copia-opfs, android-session,
android-superficie, biblioteca-apks-registro y actualización APK de copia.
No equivale a demostrar la ausencia total de cada comportamiento; hay
que comparar el contrato y probar casos antes de portar o fusionar.
Emulator github-pages-preview 8d697f46c0206b9cafa30b46dc7da16f65096328
conserva 90 commits frente a 18 del candidato inicial, incluidos 8b16a06
(cierre externo seguro por generación, acciones y tema), f93dea8 (padding
icono), 7938515 (exportaciones hasta 16 MiB bajo consentimiento)
y b619efd (barra estable y ancho del buscador). Todos se conservan; no se
aumentó el límite de transferencia de 4 MiB ni se redujeron validaciones
de seguridad. La auditoría es preliminar, no el cierre semántico de todas
las ramas.
