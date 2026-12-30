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

Positive package rebuilt with the correct WebAssembly artifact and the previously verified API34
stub:

```bash
$ ANDROID_STUB_JAR=/workspace/apkc-release-bundle-work/native-ci-evidence/APKC-API34-native-qualification-dba71ada/stubs/android-stub-34-candidate.jar APKC_GOROOT=/workspace/apkc-release-bundle-work/sdk/go APKC_WASM=/tmp/apkc-inventory-apkc-correct.wasm sh tools/sitio.sh /tmp/apkc-inventory-site-defensive
wasm_exec: sha256 0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14 (go go1.24.0) OK
sitio: /tmp/apkc-inventory-site-defensive (76 ficheros, version a7bbbd495479)
zip: /tmp/apkc-inventory-site-defensive.zip (16635164 bytes)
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
`520e51f40735aef6864404382b28b2a0e718e1b6dde1a14ee18e9819fd0c6ae1`, Compose fixture SHA
`bb31c50b762aea3587a719abfd6aed28f4a7cb86951ce20712e04d9e51a00bb2`, and translated APK fixture
SHA `869cee29d04eedf95d65bfda6d42bf1f88b81f20ec20ff00ad094c118b14cbca`.

The same browser run exercised the Compose session `Pulsos: 0` → `Pulsos: 1` → `Detalle 7` →
`Volver` with `Pulsos: 1`, localized `Hola!`/`Hello!`/`Hola!`, same-origin request guards, and
OPFS reload persistence. The focused emulator Go suite passed from `studio/apkc-emulador/javase`
using Go 1.24.0. No physical-device equivalence is claimed. The owner's “Chat App Util” APK was
not provided, so installed-package behavior was qualified with the two first-party APK fixtures.

The exact review composition is Web review branch `fix/emulator-app-inventory-lifecycle`, Studio
`fix/emulator-app-inventory-lifecycle`, Emulator `fix/installed-apps-package-manager`; their final
SHAs and hosted status are recorded in the handoff after CI completes. No Pages or stable Surge
deployment was performed in this qualification.
