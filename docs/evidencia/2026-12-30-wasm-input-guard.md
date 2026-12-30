# APKC: WASM input guard

## Cause

The first generated `apkc.wasm` was a host ELF. The build invocation omitted
`GOOS=js GOARCH=wasm`; the manifest faithfully hashed the wrong bytes, and Chromium's existing
header check correctly rejected them. The worker integrity predicate was not relaxed.

The packaging entry point now verifies the WebAssembly 1.0 header before touching its destination.
This closes the actual build-input failure at `tools/sitio.sh`, so an ELF cannot be packaged with
plausible size and hashes.

## Exact checks

Negative packaging control:

```bash
$ APKC_WASM=/bin/true sh tools/sitio.sh /tmp/apkc-wasm-elf-reject
APKC_WASM no es un módulo WebAssembly 1.0 (se esperaba 00 61 73 6d 01 00 00 00)
exit=1
$ test ! -e /tmp/apkc-wasm-elf-reject
exit=0
```

Positive package rebuilt with the correct WebAssembly artifact and the previously verified full
API34 deployment stub (3,201,318 bytes; SHA-256
`747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`), including its AOSP notices:

```bash
$ ANDROID_STUB_JAR=/path/to/verified/android-stub-34.jar APKC_GOROOT=/path/to/go1.24.0 APKC_WASM=/path/to/apkc.wasm sh tools/sitio.sh /tmp/apkc-inventory-site
wasm_exec: sha256 0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14 (go go1.24.0) OK
sitio: /tmp/apkc-inventory-site (84 ficheros, version 18c85d6ab921)
zip: /tmp/apkc-inventory-site.zip (16732808 bytes)
exit=0
```

The packaged WASM had header `0061736d01000000`, size `27561920`, and SHA-256
`2e5ea9e81519587fc0a0961e7a1630de965495f598378590bcad729d5c3182ff`. The generated manifest
matched those exact bytes. The zipped package SHA-256 was
`d1a162032106cef36f93c705943c785de64537e0e391e87e58e241f2cd50213e`.

## Browser and native evidence

Studio's standalone integrity test passed one valid WASM and three independent negative cases
(tampered header, tampered payload with unchanged header/length, and wrong expected size).
Chromium `prueba-pestana.js` passed 102/102 checks with normal COOP/COEP headers and 106/106 checks
with `SIN_CABECERAS=1`, including poisoned service-worker gzip recovery. The headerless run
explicitly treats OPFS reads as unavailable while cross-origin isolation is absent; the normal
run verifies the dependency bytes and descriptor across reload. Both runs used the same corrected
WASM SHA above, API34 stub SHA
`747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674`, Compose fixture SHA
`bb31c50b762aea3587a719abfd6aed28f4a7cb86951ce20712e04d9e51a00bb2`, and translated APK fixture
SHA `869cee29d04eedf95d65bfda6d42bf1f88b81f20ec20ff00ad094c118b14cbca`.

The same browser run exercised the Compose session `Pulsos: 0` → `Pulsos: 1` → `Detalle 7` →
`Volver` with `Pulsos: 1`, localized `Hola!`/`Hello!`/`Hola!`, same-origin request guards, and
OPFS reload persistence. The focused emulator Go suite passed from `studio/apkc-emulador/javase`
using Go 1.24.0. No physical-device equivalence is claimed. The owner's “Chat App Util” APK was
not provided, so installed-package behavior was qualified with the two first-party APK fixtures.

The exact review composition under qualification is Web `18c85d6ab92130fb1a44b21eff9081295c17e990`,
Studio `532d7515743182450b14bd085dbc127227319982`, and Emulator
`76acb21b7839ad1dc692ac43181f8c351b6e51f9`. Studio's hosted run `52736792267` completed green for
both Node and Chromium jobs. No Pages or stable Surge deployment was performed in this qualification.

With the full Pages API34 artifact, the fresh standard browser run ended `102 comprobaciones bien,
0 mal`. A separate fresh headerless run with a deliberately corrupt service-worker gzip ended
`106 comprobaciones bien, 0 mal`; it still verified the valid decompressed module and OPFS resolver
artifact/descriptor persistence. Both used the same WASM, Compose fixture, and translated APK hashes
listed above. A fresh static package smoke also exercised the first-party APK inventory and app
lifecycle paths; the owner's Chat App Util APK remains unavailable, so that exact APK was not tested.
