# APKC Web — source-only handoff (2026-12-24)

This WIP archive preserves private candidate source; it does not promote main, deploy Pages, publish SDK binaries, or claim aggregate CI success.

Base: `f5ad8242fbd3d6aca21c083d179f314428425f8e` (integration-apkc-web). Compiler/SDK exact local tip: `6b0fc0c926942959ab813dc5dccd530510df76f9` (SAM checked exceptions, retention, earlier generic and SDK fixes). Restore into separate branch from base:

```sh
cat handoff/web-compiler-sdk.patch.gz.b64.part* | base64 -d | gzip -d > /tmp/web-compiler-sdk.patch
sha256sum /tmp/web-compiler-sdk.patch
# expected 73b25aeaeb26741eed4d87a2726ba9e973480a75da370425b3e89d90ca8b120b
git switch -c recovery/compiler-sdk f5ad8242fbd3d6aca21c083d179f314428425f8e
git apply --check /tmp/web-compiler-sdk.patch
git apply /tmp/web-compiler-sdk.patch
```

The two relative patches reconstruct the independent candidates from the compiler tip tree; do NOT apply both on the same tree. Copy them outside the archive branch first. Arity candidate: `21a24e4dd04ac1f0f07df9e72bb8e6b086ed4ff2`. Launch34 candidate: `489533197a627648e9c4315840525f50779bc436`.

Previous aggregate tests: 1,557 passed, 80 conditionally skipped, no failures on the earlier composition. New individual SAM tests 11/11 both native and WASM. Full later composition not certified. Candidate SDKs not published; no APK/JAR/DEX binaries in these patches. Re-run appropriate native/WASM and SDK evidence gates before integration.
