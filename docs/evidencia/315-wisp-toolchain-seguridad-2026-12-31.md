# §515 — Calificación de toolchain y suministro (en curso)

SHA candidato de carga/privacidad: `62f280089b3def05e7f35d08be67f67be69cfe6a`.
CI 53057382298 estaba en curso. Go 1.24.0 canónico de APKC se conserva sin cambiar.
Fecha consulta: 2026-12-31 23:45 UTC; govulncheck v1.11.0, base pública Go vulnerability database.
Gorilla websocket v1.5.3 coincide con la última versión del módulo en el proxy oficial en esa consulta.

## Resultados de la auditoría de dependencias

- Relay y wispcheck, Go 1.24.0: govulncheck exit 3, 37 hallazgos en stdlib en símbolos alcanzados, algunos en cliente de verificación; no todos equivalen a vulnerabilidades explotables en la configuración real.
- APKC Go/WASM, Go 1.24.0: exit 3, 24 hallazgos en stdlib en símbolos alcanzados; 10 trazas incluyen ficheros WISP, p. ej. GO-2026-6607, GO-2026-6090, GO-2026-4870, GO-2026-4340, GO-2026-4337 llegan a tls.Conn.Handshake desde AbrirTLSWISP; URL y PEM también aparecen. Son hallazgos del escáner, no CVEs reproducidos dinámicamente por este trabajo.
- Go 1.27.5 (tarball oficial verificado): relay y wispcheck govulncheck exit 0, "No vulnerabilities found"; módulo wispd y github.com/gorilla/websocket@v1.5.3. Suite relay `go test -race -count=1 ./...` PASS en 4.874 s. Cliente APKC GOOS=js GOARCH=wasm govulncheck exit 0, "No vulnerabilities found".
- No se garantiza ausencia de vulnerabilidades desconocidas, código no alcanzado o configuración/entorno vulnerable. No publicar un relay de producción compilado con 1.24.0 a pesar de CI funcional verde. Recomendar toolchain actualizado para servidor y una cualificación separada del pin del WASM completo. No cambiar globalmente el pin hasta demostrar los otros gates APKC/Studio y permiso del propietario.

Comandos: toolchain Go 1.27.5 para construir govulncheck v1.11.0 en binario externo al repo; usar PATH de cada toolchain, GOTOOLCHAIN=local.
```
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
(cd tools/wispd && govulncheck ./...)
(cd apkc && GOOS=js GOARCH=wasm CGO_ENABLED=0 govulncheck .)
```

Salida completa en logs locales govulncheck-relay.log, govulncheck-relay-pinned.log, govulncheck-client-pinned.log, govulncheck-client-current.log. Compilación WASM con Go 1.27.5 completada. Primera ejecución Node con
GOMAXPROCS=2 heredado: fatal newosproc: not implemented (WASM js de un hilo).
Mismo binario con GOMAXPROCS=1: pruebas focales WISP/Puente PASS; no se
cambió código ni se deshabilitaron pruebas. Chromium real, dos corridas
`TestNavegadorWISPReal` PASS (3,343s), cuerpo CL/chunked 99.017 B SHA-256
`e4afa8edc6d9fe3fddf02049e40a94c1c85e6bdff63593b1ee226ee3e31b6aa9`,
JAR Maven autenticado de la fixture 1.708.006 B SHA-256
`35aeffbe2db5aa446072cee50fcee48b7fa9e2fc51ca37c0cc7d7d0bc39d952e`,
rechazos de truncamiento y TLS.
Compilación del binario experimental APKC:
SHA-256 `e6174b383fbf8d6e61414a61add9bf13b587019e64f43d19fddb70917f34e020`.
El wasm_exec.js original de Go 1.27.5 medido tiene el mismo SHA-256 que el
canónico del repositorio: `0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14`.
Sonda Studio de reposo con el binario experimental: 9/9, 45 peticiones,
cero fuera del origen y cero WebSocket. No es el gate completo de APKC.

Se añade job CI separado toolchain-mantenido: escaneo en Go 1.27.5, carreras
relay, Maven directo, WASM focal, tres motores navegador y sonda Studio. No
cambia el pin canónico, ningún archivo de toolchain general ni despliegue.
El job escrito **no** es evidencia de ejecución hasta verse su resultado.
Para una migración global de APKC se necesitan los gates completos con esa
versión y autorización del propietario.

## CPU y RSS, medición auxiliar

Dos binarios de test del benchmark corregido (§514), GOMAXPROCS=2, 2s por subbenchmark, Python resource.getrusage(RUSAGE_CHILDREN) en proceso distinto por variante: base user 2.440s system 3.681s elapsed 5.814s maxRSS 15.888 KiB; candidato user 2.309s system 3.518s elapsed 5.928s maxRSS 15.704 KiB. Número de operaciones varió y las latencias de esta tanda difieren de la mediana; medir es indicativo solamente del test de eco en host compartido, no prueba de RSS/CPU del VPS ni regresión estable. Logs cpu-rss-base.log y cpu-rss-post.log.

### CI mantenido ejecutado (no solo configurado)

Run [53058682427](https://github.com/Leonisaurov/apkc-web/actions/runs/53058682427),
SHA `fbd31f06921e0436f27ca324d852e75f1124716f`, job 164298041314:
**SUCCESS**. Go 1.27.5 confirmado, govulncheck relay y APKC/WASM: "No
vulnerabilities found" en ambos; carrera relay y WASM focal PASS. Maven
externo por el relay candidato (no un servidor de producción): HTTP 200,
1.708.006 B, SHA fijado, 149 DATA, CLOSE=02, TLS_verified=true.
Chromium/Firefox/WebKit 2/2 cada motor con la misma fixture auténtica,
rechazos TLS y truncamiento correctos. Studio reposo 9/9, 16 peticiones
locales, dos sesiones page/worker, cero externas y cero WebSocket.
Artefacto `wisp-toolchain-mantenido-fbd31f06921e0436f27ca324d852e75f1124716f`
ID 18367942979, digest ZIP
`353d78b4efbf26d99a9cb49a36837c5ec2161f8a54492073a8d9591493ffec48`.
Este resultado cualifica la ruta WISP con toolchain mantenido, no todo
APKC ni un despliegue. El incremento posterior de drenaje dinámico necesita
su propia corrida exacta.

## Migración global aislada, autorizada por el propietario

Base WISP calificada `0d03c57409bd791f588a26d7acbef19bfdc1fca0`
(run 53059373228, ambos jobs verdes). Rama nueva
`feat/go-toolchain-maintained-qualification`; Studio
`dd9744208ec3589903b8e9d1311fb3cd072e2672`, emulador
`552b0d2ae69a0320bee257bf8266935579262968`. No se fusiona, despliega,
ni toca una rama de otro trabajo.

El 2027-01-01 UTC se recuperó el checkout remoto en un entorno limpio.
Los dos tarballs Linux amd64 se descargaron de go.dev y se cotejaron
contra los SHA-256 del índice oficial JSON:
- Go 1.27.5: `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`.
- Go 1.24.0: `dea9ca38a0b852a74e81c26134671af7c0fbe65d81b0dc1c5bfe22cf7d4c8858`.

Ambos contienen wasm_exec.js con el SHA fijado. Se cambia la versión
en las entradas ordinarias de shell y Node, el verificador, el gate
general, Android jar y WISP. Los tres módulos Go declaran la toolchain
sugerida 1.27.5 sin cambiar su mínimo de lenguaje; el CI fija
GOTOOLCHAIN=local y el verificador exige versión exacta. No se edita la
evidencia histórica ni los workflows de experimentos específicos
AOSP/nativo o Pages que fijan refs, hashes y ramas ajenas. Estos últimos
no prueban el nuevo candidato ni se activan en esta rama.
El gate general se activa en la rama aislada; la publicación de release
sigue restringida a tags. No se crea tag alguno.

`APKC_GOROOT=<Go-1.27.5> GOTOOLCHAIN=local sh tools/wasm-exec-hash.sh`
PASS, y con el Go 1.24.0 exacto la guardia rechaza la versión pese a
coincidir el SHA. Los guiones shell y JS modificados pasan sintaxis, y
los cuatro workflows se parsearon con PyYAML. `node studio/prueba.js`
PASS (13 omisiones declaradas, no se presentan como ejecutadas);
`go -C tools/androidjar test ./...` con Go 1.27.5 PASS.
La matriz adicional compara los dos SHA y toolchains con el mismo
API 34 generado y JDK17, suite Go nativa y WASM sin filtros, y
conserva logs, hashes de artefactos y errores. La calificación de
esta configuración de CI todavía está pendiente.

### Falsación de reproducibilidad de los JAR con Go 1.27.5

Run 53064162695, candidato 1988c160: fallo real en la comparación de
SHA de los JAR intermedios (job 164316042030). Se generaron localmente
con ambos Go, fuentes AOSP verificadas por `descarga-aosp-base.sh` y
`descarga-enum-pilot-aosp.sh`, mismos flags de la matriz. En cada uno
de los tres JAR intermedios las 5134 entradas tienen exactamente el
mismo nombre, orden, bytes descomprimidos, CRC, tamaño descomprimido,
fecha, tipo, extras, flags y atributos ZIP; cambian 4830/4831/4831
tamaños comprimidos (Deflate de la biblioteca estándar).

| Perfil | Go 1.24.0 | Go 1.27.5 |
|---|---|---|
| base | 71d5312c28053c5449522daa39a9a4b2168089a8de31b85476105e3ab3ad086a | 6ab6c4ebf9b6682646371ecaf76a1b1c0f0672596e082a928245489b3822c320 |
| interface-code | e7a142500a1fea8f111445e24d60e4cc36207dd2250016c1de8cc98af00a83bf | 79407a6cdecf1cfb48993e54f92fd97e368bbcfb2f1cd6bcb8e464a33b141fc9 |
| interface | 65b5ee7abf2bd8ef7174b0b3539c3fdd003fb69350680b3690396e07069ecc98 | 3fc1b81da515e073e97cbac2d9dcc2429c85d861f3763c07a078c75c0a7c12ce |
| candidato final | 520e51f40735aef6864404382b28b2a0e718e1b6dde1a14ee18e9819fd0c6ae1 | 520e51f40735aef6864404382b28b2a0e718e1b6dde1a14ee18e9819fd0c6ae1 |

El mismo SHA del candidato final se obtuvo después de conservar
el oráculo del extractor de firmas y todas sus comprobaciones. El
script de metadatos acepta únicamente las dos versiones de SHA exactas
del JAR interface; se comprobó rechazo de un byte añadido sin crear
el resultado. La CI exige las tres huellas intermedias exactas por
versión y mantiene la huella final original sin cambios. Los scripts
de producción y las pruebas no aceptan un JAR por CRC o por nombre.

Reproducción de la comparación (archivos locales generados por el
comando de .github/workflows/go-toolchain-qualification.yml):

```python
import zipfile
with zipfile.ZipFile(base) as a, zipfile.ZipFile(mantenido) as b:
    assert a.namelist() == b.namelist()
    campos = ("filename", "date_time", "compress_type", "comment",
              "extra", "create_system", "create_version", "extract_version",
              "flag_bits", "volume", "internal_attr", "external_attr",
              "CRC", "file_size")
    assert all(all(getattr(x,k) == getattr(y,k) for k in campos)
               for x,y in zip(a.infolist(), b.infolist()))
    assert all(a.read(n) == b.read(n) for n in a.namelist())
```

Además `verifica-interface-code.py` devuelve 128 interfaces y 572
métodos default/static corregidos, otros miembros intactos. Con JDK
Temurin 17.0.21.1 descargado y SHA verificado se repite la suite nativa
local con el stub exacto y HOME escribible; la primera corrida sin
esas entradas era roja por entorno y no se traslada a la calificación.

### Control del test incremental heredado

En ambas versiones de Go, `go test -run
'^TestClasesAlDiaSigueAlContenidoDelJar$' -count=1 -v .` dio rojo con
la misma aserción: el estado sintético del test no reproducía la prueba
de propiedad ahora exigida por el emisor. No es una regresión de Go.
El fixture reproduce el plan y registro de propiedad mediante las
funciones reales; se añade el caso negativo explícito de reutilización
sin propiedad y se conservan todas las aserciones de contenido y fecha.
Go 1.27.5: prueba focal más los dos tests de propiedad PASS. No se
modifica el compilador ni la decisión fail-closed.

Los seis tests de recursos/check también fallaban en la corrida local
por una ruta del SDK sin `platforms/android-34/android.jar`; al montar
el mismo archivo final en esa ruta, los seis pasan con Go 1.27.5.
`TestCheckTiempo`: 43,2 ms sin R, 18,6 ms con R (umbral previo intacto).
El CI de matriz prepara esa ruta desde el origen.

### Gate general y falsación de oráculos nativos en WASM

`1988c16001ff09f7cfdb1b683e8864430b54b175`: WISP
53064162565 ambos jobs verdes, Android jar 53064162566 verde,
gate 53064162581 verde (Chromium 288 comprobaciones, APK/AAB verificados
por aapt2/d8/apksigner/zipalign/jarsigner, inventario y ciclo de vida;
WebKit Linux 3/3 rc=0, WebKit Playwright macOS rc=0). ART omitido por
KVM=no, publicación omitida. `bb243ccd4cbc2dfc4b14a40c3e4a25c96543adc3`:
gate 53065143936 y Android jar 53065143957 verdes, mismas fronteras
de ART y publicación. WISP no cambió sus fuentes ni la toolchain
entre esos dos SHA.

En la matriz 53065143952, candidato bb243ccd (artefacto 18371916830,
SHA-256 ZIP `62551ee48a740068591bf55f684bb3d59564156593cda78b2e67389bb609291a`):
suite nativa completa **PASS** con 31.856 nodos pass y 161 skip
(no todos son tests superiores). WASM 31.018 pass, 188 skip y ocho
nodos de test fallidos, todos por oráculos externos que llaman
os/exec en GOOS=js: dos subcasos y padre de ProtoXmlAXMLAapt2Oracle,
AAR, bucket pre21, multidex pre21, multidex moderno y PreviewDiceLoMismoQueAapt2.
Omitir esos tests eliminaría parte de la prueba de paquetes producidos.

El mismo fallo se verificó en la base inmutable Go1.24.0 dos veces:
artefactos 18371742299
(`93030492e4f7c56ec792630f6f5a3765b34ca151972c9cd711a0577bf8b6289c`)
y 18370449842
(`f50b938016a1b2949d1dfb209eafba01283131f45601176ee903fcbfa4975961`).
Base: nativo un fallo de fixture de propiedad, WASM los mismos ocho
nodos de oráculo más el de propiedad; el comparador exige exactamente
esos nombres, el único paquete fallido, mensajes y resultados failure.
No convierte las suites antiguas en PASS: certifica que la falsación
se reprodujo. Se ejecutó el comparador sobre ambos ZIP con resultado
correcto; un candidato failure se rechaza y se exige native/WASM success.

Se añade `ejecutarOraculoSDK` exclusivamente en ficheros `_test.go`.
Nativo sigue invocando os/exec con los mismos argumentos. Node/WASM
requiere opt-in APKC_TEST_NODE_ORACLES=1, resuelve las herramientas
existentes del PATH/SDK y ejecuta solo las operaciones de consulta y
verificación listadas (aapt2 dump xmltree, apksigner verify, zipalign -c,
dexdump, unzip -l) sin shell, con timeout 120 s y límite 128 MiB de salida
(el primer ensayo con 16 MiB demostró ENOBUFS de dexdump). Una prueba
negativa rechaza comandos, acciones o rutas no autorizados. Go list
GOOS=js confirma sdk_oracle_wasm_test.go en TestGoFiles, no en GoFiles;
ninguna capacidad se añade a la aplicación/servidor de producción.
El entorno de Node para las pruebas se limita a los insumos explícitos
para no rebasar el límite de argv/env del runtime WASM.

El test del emulador materializado se modifica en su fuente real,
en la rama aislada de apkc-emulador
`09c535230bf459c03a20e77a239e7a2e3a44a9b5`; apkc-studio
`a58571de197ffdd0c7f7f410374b68b23d12665d` apunta a ese gitlink.
No hay cambio de código del emulador ni Studio de producción: solo una
llamada de test y su puntero, que deben integrarse con el ayudante del
padre. Se verifica recursivamente el puntero del SHA exacto.

Prueba focal con SDK Google build-tools 34.0.0 (descarga según índice
repository2-1.xml, SHA-1 publicado
`d6d58e0c6925a9e4d9a541e84cd1f405c2f9d2a9`, aapt2 2.19-10229193;
JDK17 y el mismo JAR final comprobado):
- Go nativo: siete pruebas de propiedad/oráculos de SDK PASS, 24,291 s.
- Go/WASM: diez pruebas superiores focales, incluidos los controles
  de recursos y negativo de capacidad, PASS 92,615 s; 18 llamadas
  reales de SDK sobre bytes generados por WASM devuelven rc=0.
  No se suprimió ninguna aserción, incluidos los dos DEX, el .so del
  AAR, las firmas y alineación, cache y geometría externa de aapt2.

Comando focal (variables de SDK/JAR/JDK y ejecutor de
go-toolchain-qualification.yml configurados):

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -count=1 -v \
  -exec="$lanzador" -run '^(TestProtoXmlAXMLAapt2Oracle|TestAarEnJarAportaRecursosYNativos|TestBucketDeDependenciasNoSeDexaBajoApi21|TestCompilaAppPre21FijaElDexPrimario|TestCompilaAppConVariosDexEnElApk|TestPreviewDiceLoMismoQueAapt2|TestClasesAlDiaSigueAlContenidoDelJar|TestOraculoSDKWASMRechazaAccionesAjenas|TestCheckMarcoCacheadoCorruptoNoFalsifica|TestCheckMarcoCacheadoMideElAhorro)$' .
```

La calificación de la suite completa y el gate del nuevo árbol queda
pendiente de CI, no se extrapolan los tests focales.
