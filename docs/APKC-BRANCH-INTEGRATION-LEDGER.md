# APKC retained branch integration ledger

Snapshot 2026-12-31 UTC, after git fetch/prune of all three Leonisaurov repositories. This file is on the Web review line. No branch was deleted, rewritten, merged, force-pushed, or promoted in this audit.

## Pins and review checkpoints

| Repo | default ref / SHA | qualified comparison anchor / SHA | APK Share review / SHA |
|---|---|---|---|
| Web | `origin/main` / `8e7b014162d1bfd5c0d26f15fde7acc87005a173` | `origin/fix/register-before-preview-2026-12-30` / `63569e1d282bca6a4f64958287f5369d0369bc23` | `fix/apkshare-firefox-regressions` / `5c59fe31d3c71b7fd2df0bb4c38950225a3180fd` |
| Studio | `origin/main` / `16fc3031c376faacc3e8be26d897d4c8c8c20afa` | `origin/fix/register-before-preview-2026-12-30` / `92ce8327aff8e5dd44836906f9aa972c876caef5` | `fix/apkshare-firefox-regressions` / `f3340b6192e1887d08fcc4ecbf49be9fa9c52d90` |
| Emulador | `origin/emulador-modulo` / `b7854d6ad010518676e42f0090914c53eba89fda` | `origin/fix/register-before-preview-2026-12-30` / `9c8ddb79b743d34e126188f4f7244f9f50850829` | `fix/apkshare-firefox-bridge` / `d6a76e475f2ba6f158d88c7a1477b2164e6d0ad4` |

The qualified anchors are lifecycle source lines; defaults are separate. Each branch row below records ancestry divergence vs the qualified anchor. Ahead means commits unique to the listed branch; behind means anchor commits absent from it. Ahead/behind counts and tip subjects are triage only, never test qualification.

## Findings and next actions

- Studio EditText commits 95dd4b37d483c818f45d108ed196086cfeb7be98 (keyboard) and 13a3c5bc7bfaa449b6317506dc86da89df9c4727 (typed text/flush/paint) are ancestors of Studio qualified pin 92ce8327aff8e5dd44836906f9aa972c876caef5. This is not split loss. Review Studio f3340b6192e1887d08fcc4ecbf49be9fa9c52d90 adds the busy-worker retry and native hint treatment; targeted Node tests pass.
- Share is genuinely held on divergent lines. Studio 4ca1bca6911ef3da9ce0840f242aa2b3bb5d177c adds local share offer/materialization and tests. Emulator e9daa2018607338ad777634c2dcb249b87396457 adds FileProvider/Intent chooser modeling; 2282ed76b4273c351986b9897f32829db4e90b0e adds a session capability-token worker bridge and first-party guest APK fixture/tests. These commits are not ancestors of qualified Studio 92ce… / Emulator 9c8ddb79…. Preserve them. Safe next port is a narrow guest provider + chooser + capability bridge with explicit user consent, digest/size verification, path confinement, cancellation, and no automatic outbound share. Do not merge the divergent tips wholesale.
- Current APK Share review checkpoints: Web 5c59fe31d3c71b7fd2df0bb4c38950225a3180fd, Studio f3340b6192e1887d08fcc4ecbf49be9fa9c52d90, Emulator d6a76e475f2ba6f158d88c7a1477b2164e6d0ad4. The Emulator row-list hit metadata and Studio hint/busy-worker fixes pass focused tests. Chromium broad runner returned 98/0, but the interactive APK section did not execute because /android/build-tools was unavailable. No local Firefox binary. These branches remain unqualified for full user flow.
- Open Studio PRs #5–#17 target integration/studio-evolution; #8 is legacy-to-UUID migration, #7 ProjectIdentity/ProjectStore, #9–#13 SDK manager/selection, #14–#17 DocumentStore/conflict/OPFS. Preserve heads; do not assume integrated in main or release pin. Closed #1–#4 are listed as merged by GitHub API. Open Emulator PR #1 is coordination documentation only (head chatgpt/dalvik-development 971ddb3d9e91ee1435c592462d811ed9f21d6cd8 → codex/emulador-audit). Web PR API returned none.

## PR head inventory

| Repo | PR | status | head ref | exact SHA | base |
|---|---:|---|---|---|---|
| Studio | #17 | open | `work/local/A3.3-opfs-reemplazo` | `f4d7fd80b02ce459c317c14029bfdc65c0114b1d` | `integration/studio-evolution` |
| Studio | #16 | open | `work/local/A3.3-c3-conflictos-guardado` | `c595ce49363abd8e5409b30980d8f4c1b812220b` | `integration/studio-evolution` |
| Studio | #15 | open | `work/local/A3.3-c2-editor-ui` | `e526b6768b5967c8bd625adab8bea606bfd491e2` | `integration/studio-evolution` |
| Studio | #14 | open | `work/local/A3.3-c-editor` | `b4eb60003d159ab4e716d80a862d95564293b0c4` | `integration/studio-evolution` |
| Studio | #13 | open | `work/local/A2.3-c-sdk-canonico-build` | `64451370e0088edc076d7572e16269dfa85d2656` | `integration/studio-evolution` |
| Studio | #12 | open | `work/local/A3.3-b-adaptador` | `847f928b616efb89eef24a592c98fc9084460e63` | `integration/studio-evolution` |
| Studio | #11 | open | `work/local/A2.3-b-gestor-ui` | `5b32f9b1af3722e56f55f5d77267196f70423617` | `integration/studio-evolution` |
| Studio | #10 | open | `work/local/A3.3-document-store` | `cfa52b4173c227fa7b85c331ef4b0cad0de548e4` | `integration/studio-evolution` |
| Studio | #9 | open | `work/local/A2.3-gestor-sdk` | `3bc68d3b2787984197a8adff04c3cb6950767e9c` | `integration/studio-evolution` |
| Studio | #8 | open | `work/local/A3.2-migracion-legacy` | `1326eeaae884e3d3d271ec192f08baf6b103908e` | `integration/studio-evolution` |
| Studio | #7 | open | `work/local/A3.1-project-store` | `49c690fd3f92411e7905f092846e8a4a84ee4e9f` | `integration/studio-evolution` |
| Studio | #6 | open | `work/local/A2.2-e-migracion-opfs` | `59fd84dfc641f7b85df7fc4443f97373f334f915` | `integration/studio-evolution` |
| Studio | #5 | open | `work/local/A2.2-d-opfs-seleccion` | `61e99fe8d6866d04f807e686caad091d206d0666` | `integration/studio-evolution` |
| Emulador | #1 | open | `chatgpt/dalvik-development` | `971ddb3d9e91ee1435c592462d811ed9f21d6cd8` | `codex/emulador-audit` |

## Exhaustive remote branch tip snapshot

All current origin refs are listed below with full SHA. ahead is commits unique to the listed branch; behind is anchor-only commits. Both are relative to the qualified comparison anchor above. Git ancestry is not a test claim.

### Web

| remote ref | full tip SHA | ahead | behind | tip subject |
|---|---|---:|---:|---|
| `origin` | `8e7b014162d1bfd5c0d26f15fde7acc87005a173` | 2063 | 0 | docs(agents): exige evidencia propia antes de cerrar una fase |
| `origin/chatgpt/androidjar-development` | `54b1f96a60d5b7e9c74d80617549d96c4c990773` | 758 | 0 | D19: close minimal Android stub JAR over emitted class dependencies |
| `origin/chatgpt/aosp-runtime-l1` | `0583102a8f26120140118a0eac09cc65dfda2f27` | 711 | 0 | fix(aosp): match Oreo zlib source layout and module flags from retrieved Android.bp |
| `origin/chatgpt/aosp-runtime-l2` | `a5c5db02e93323460c6f12a03f7daf1eee1fac54` | 705 | 0 | ci(aosp): compare scalar codegen without altering the native engine |
| `origin/chatgpt/aosp-runtime-l3` | `e15a46aaf4b757a15e5e25a1cfc11fc9fd8617f3` | 703 | 0 | test(aosp): lock Oreo source revisions and restore PNG NEON module with row-filter differential |
| `origin/chatgpt/aosp-runtime-l4` | `06cf66f96d20b19afa7d12bb9fdae9b791869f2e` | 699 | 0 | fix(bionic): restrict C compatibility include to C/C++; build complete ARM64 syscall object module |
| `origin/chatgpt/aosp-runtime-l4-2` | `ae5e47337ecba263e48d4abcdab5f41cfc0479f7` | 681 | 0 | fix(bionic): use ARMv8-A inline atomics to avoid compiler-rt pre-libc CPU detection constructors |
| `origin/chatgpt/aosp-runtime-l4-3` | `0038106d665c99d9c1db1a89b9e006edc8eeb173` | 669 | 0 | L4.3/L5: execute extended source-only root with reconstructed linker |
| `origin/chatgpt/aosp-runtime-l5-1` | `5c23ec0d00f9039cbf567fe66a1e3b16de9cfd83` | 662 | 0 | L5.1: close SDK oracle libstdc++ dependency and fail CI explicitly on any differential failure |
| `origin/chatgpt/aosp-runtime-l6` | `02fd99130631800c1870d60b602217e41ab57157` | 660 | 0 | Document measured L5.1/L6 results and remaining ABI/IPC gates |
| `origin/chatgpt/aosp-runtime-l6-2` | `b072652eab55682b07c6f7f7aaeae2af86b08039` | 644 | 0 | L6.2: persist source builds, ABI gains, reproducibility, HIDL generation and kernel Binder blockers |
| `origin/chatgpt/aosp-runtime-l6-3` | `718fe6248c69c34441ac5e0676d5b2185a134040` | 631 | 0 | docs(l63): record verified builds, HIDL generator and remaining runtime blockers |
| `origin/chatgpt/aosp-runtime-l6-4` | `1cd2cdbe54d2f02688c336cfe83d71eef86e50c6` | 618 | 0 | L6.4 checkpoint: green CRT lifecycle and eight-library unload closure; HIDL and nativeloader candidates |
| `origin/chatgpt/aosp-runtime-l6-5` | `2380d1a9dc2f31cddefa9dbc03a4c4aa9fdd763e` | 603 | 0 | L6.5 checkpoint: integrated source CRT, four HIDL interfaces and reproducible ICU with regenerated data |
| `origin/chatgpt/aosp-runtime-l6-6` | `23e0155dd732b9d6ca6fc4f586e5c9b4d62961aa` | 329 | 0 | L6.32c: execute exact original daemon with verified source dependencies and isolated trusted process diagnostic |
| `origin/chatgpt/dalvik-resources` | `6773c1c79fb3a299a04b500bc4a63c34ab1e8889` | 760 | 0 | fix(resources): accept positional array map entries with zero names |
| `origin/chatgpt/native-development` | `1752cb3a0c23395c0ea7b4d6d59471848c9993ba` | 586 | 0 | N9: gate actual JNI return using independent CLI trace |
| `origin/chatgpt/native-n10-godot` | `c4bf75ac322aebd5e45c5da8fe8194d8c7c5e4a5` | 458 | 0 | N15.6bo: verify complete original Godot vector layout block and stack writes |
| `origin/chatgpt/native-n3-staging` | `b6cca302bf24ab0189acf224db4945a78d7a727e` | 720 | 0 | CI N3: verify original Bionic and Termux; recover official system image |
| `origin/chatgpt/native-n4-staging` | `4e8d4819a3b6fcc0120da5773c90ec8cb739add3` | 695 | 0 | CI N4: full D16, native memory protections, official system and Godot gate |
| `origin/chatgpt/native-n5-staging` | `4f1ba97d8f2a144a8cd955d337d967f627785741` | 678 | 0 | N5: validate D17 overlay, ARM64 and legacy packed relocation fixtures in CI |
| `origin/chatgpt/native-n6-staging` | `0413de77ac98364e781cf78481a9b0fbf6543ebf` | 661 | 0 | N6: data memory barriers in serial AArch64 interpreter |
| `origin/chatgpt/native-n7-staging` | `56bbeddd35ad98b8422658b280e835f3273dd1c6` | 633 | 0 | N7: integrated D19 CI, native TLS and QEMU SIMD corpus |
| `origin/chatgpt/native-n8-staging` | `7db84fde445b00e69862e8feb683de608c3cef81` | 608 | 0 | N8: D20 native integration, QEMU and mandatory Godot load gate |
| `origin/chatgpt/native-n9-staging` | `49489b732cc723b64efee32123ce7f8bfff418f6` | 588 | 0 | N9: full CI for JNI, assets, and Godot initialize gate |
| `origin/codex/emulador-audit` | `ef2f35dd448797e4a121ec20b33a5c443bccdb4f` | 796 | 0 | docs: record Termux DSO execution in Chromium |
| `origin/codex/termux-final` | `bcf6b20e491800f716f4ac48518a6cc3300e8bd1` | 761 | 0 | feat(emulator): unload dynamic ARM64 DSOs on dlclose |
| `origin/experiment/java-selective-manifest-io` | `af22ea28d085506843542ee0c245edd020f2fae5` | 44 | 1 | Measure and reduce selective Java manifest I/O |
| `origin/fix/android34-sdk-metadata-parity` | `dba71adae29566ad83640dc61092dd797dbe2400` | 19 | 0 | fix(androidjar): preserve core annotation retention metadata |
| `origin/fix/android34-sdk-metadata-parity-resolver` | `a8aa7170dbaa43237092c1ddeab03fd94102ad32` | 15 | 0 | Incluye diagnóstico de requests en prueba de Resolver |
| `origin/fix/androidjar-verifier-emulator-source` | `d13e087b97b912c28921eebcf7fbd1942e6e6bfb` | 62 | 0 | docs(androidjar): registrar verificación de fuente combinada |
| `origin/fix/apkshare-firefox-regressions` | `5c59fe31d3c71b7fd2df0bb4c38950225a3180fd` | 0 | 1 | test: pin APK Share regression candidate |
| `origin/fix/emulator-app-inventory-lifecycle` | `529d447f201f3ef703e67f2bc8fa784e912c6444` | 2 | 0 | ci: qualify inventory preview with verified wasm |
| `origin/fix/hotswap-valid-dex-fixture` | `01881364129f7159673cb45abb3fee699a47a816` | 14 | 0 | test(web): pin valid hot-swap fixture qualification |
| `origin/fix/register-before-preview-2026-12-30` | `63569e1d282bca6a4f64958287f5369d0369bc23` | 0 | 0 | test(web): gate installed APK lifecycle on real service worker |
| `origin/integracion-apkc-web` | `f5ad8242fbd3d6aca21c083d179f314428425f8e` | 68 | 0 | Test Android Jar with the verified emulator on the integration branch |
| `origin/integration/opfs-dirty-close-review` | `2f3c7213d196dafec5ef9fa2eb527950238fea36` | 8 | 0 | test(web): pin worker bootstrap allowlist |
| `origin/integration/reconciled-apkc-2026-12-29` | `64d7e2113d792c2119b2c869352d2db7c3cf51ea` | 44 | 0 | docs: record passing Studio candidate retry |
| `origin/integration/release-compose-back-2026-12-28` | `e2b6a7f2ba3912f70c93823950c2fd60012870d4` | 39 | 0 | docs: record final Compose release qualification |
| `origin/main` | `8e7b014162d1bfd5c0d26f15fde7acc87005a173` | 2063 | 0 | docs(agents): exige evidencia propia antes de cerrar una fase |
| `origin/preview/github-pages-functional-2026-12-29` | `0cf5f9d0ad1fc1809ef767599014efdad0b8827e` | 0 | 6 | Use verified Pages SDK artifact run |
| `origin/respaldo/androidjar-propio-fuentes-2026-12-16` | `6d8659da1d444a8977143d92cd14f86f1e872f8b` | 68 | 37 | Recuperar APIs de cadenas de libcore en los SDK de Oreo |
| `origin/studio-api27-oreo-preview` | `fd48162e15aa5dd63d753342d2424fe513163345` | 68 | 2 | Retain manifest min and target SDK when Oreo lacks compile metadata |
| `origin/studio-api35-offset16-preview` | `6293ffb7a592676ab36edaf68bb92be3048f1b9b` | 68 | 1 | Read Android resource table offset16 and compact keys with bounds checks |
| `origin/studio-compat-api27` | `3d78bc079036f0fbedfcfca7956e24d0dfc506d7` | 68 | 2 | Aceptar metadatos de compilación auténticos de Android 8.1 |
| `origin/studio-public-scalar-alias-preview` | `140a4385544ac5f12123958a59d731732285fa06` | 68 | 3 | Resolve public same-type framework scalar aliases when linking compiled resources |
| `origin/test/broad-studio-runner-2026-12-29` | `1b9b9f0cdb8be99c9dd35af807bae23c89989403` | 32 | 0 | ci(web): avoid javac version output contamination |
| `origin/test/i18n-studio-preflight-2026-12-30` | `ce5896156c0b43d546bc0e1cb13cb11a6265b40e` | 7 | 0 | test(web): pin studio locale and bootstrap regressions |
| `origin/web` | `1cc3344fd46bcdc3f5aa994e4f2433fe0f3a52be` | 946 | 0 | docs(auditoria): cierra apps, licencia, relays y tests F-Droid |
| `origin/work/dots/final-20261224-compiler-sdk-source` | `171d7965a584c5c33c93a9b14fa55c09d4b1a7be` | 67 | 0 | WIP: preserve exact accumulated APKC Web compiler and SDK source checkpoint; full latest composition not certified |
| `origin/work/dots/final-20261224-compiler-sdk-wip` | `2cb67862aff4d4d1d37d18122dcd282c49d62f6f` | 68 | 2 | Document exact Web recovery and archive independent SDK/arity deltas; retain integration base tree |

### Studio

| remote ref | full tip SHA | ahead | behind | tip subject |
|---|---|---:|---:|---|
| `origin` | `16fc3031c376faacc3e8be26d897d4c8c8c20afa` | 166 | 0 | fix(pruebas): la falsificación del gate externo usa una lista incompleta de 4 |
| `origin/ci/dots/responsive-768-diagnostic` | `15dcaf83cc3e67c47f7ad40bf1f5b2052b5b9b8d` | 166 | 361 | Diagnose tablet tab reveal race without changing product or gate |
| `origin/codex/emulador-audit` | `7333393a6403f2f892d7e98b2c530a37aef1ddbe` | 36 | 0 | chore(emulador): pin dlclose unload regression |
| `origin/coord/local-a2.1-r3` | `58d40ad3d110e44675497fd87be29c5be81c0967` | 166 | 118 | A2.1/A2.4: registrar cambios atendidos, smoke y A2.4-a aprobada |
| `origin/coord/local-a2.1-r4` | `a6368e36195c57404579b27381ddbee5e6eb8b37` | 166 | 260 | Registrar fix OPFS fff4586 y ronda 2 de A3.3-c3 |
| `origin/coord/studio-evolution` | `613777c8525462ff956272036ff12690edb12c50` | 166 | 459 | docs(coord): checkpoint validated Studio integration and SDK 32 |
| `origin/emulador-sin-topes` | `4a17f84919d8a7b08df9a43845b5b70791ea2f47` | 419 | 0 | chore(emulador): actualiza el gitlink al decodificador de monitores |
| `origin/fix/apkshare-firefox-regressions` | `f3340b6192e1887d08fcc4ecbf49be9fa9c52d90` | 0 | 1 | fix: restore APK list taps and EditText hints |
| `origin/fix/checked-exception-emulator-pin` | `7fff901bbbfa7a5bd6b4c50da27a78795f27e6fb` | 22 | 0 | chore(emulator): pin checked exception control update |
| `origin/fix/emulator-app-inventory-lifecycle` | `532d7515743182450b14bd085dbc127227319982` | 3 | 0 | test: verify launcher lifecycle on static bundle |
| `origin/fix/hotswap-valid-dex-fixture` | `b2519b04da9916983a9dd250aae984dfcc1d1140` | 17 | 0 | test(studio): keep hot-swap fixture DEX valid |
| `origin/fix/register-before-preview-2026-12-30` | `92ce8327aff8e5dd44836906f9aa972c876caef5` | 0 | 0 | test(studio): qualify installed APK lifecycle in Chromium |
| `origin/fix/resolver-cdp-body-proof` | `5e9428eab16e2a0ac22a6538cad9e5155458e71d` | 18 | 0 | Traza peticiones al abrir la vista de dependencias |
| `origin/github-pages-preview` | `38c8903a59ef60a00858956e0a594d505005acff` | 166 | 90 | [deploy-pages] Publicar la barra estable y el margen del buscador Android |
| `origin/guarded-android-session-preview` | `caa8c4d8c2dad97c31a35e7343fd08dea136c578` | 166 | 15 | Conectar el controlador común al Worker real de Studio sin otra instancia |
| `origin/integration/apkc-reconciled-2026-12-29` | `26e26c4563a459e6b4e2d63700cfff5c027845e9` | 30 | 0 | integration: pin qualified APKC emulator split fix |
| `origin/integration/release-compose-back-2026-12-28` | `2ab0a763ddbc9a2535ed035ecb05a63317641ee1` | 27 | 0 | test: count actual dispatched build flags |
| `origin/integration/studio-evolution` | `d2ca17b34123b441d37ff9c295d560f6377de4f3` | 166 | 366 | Avoid remaining redundant hidden writes in closed image inspector |
| `origin/main` | `16fc3031c376faacc3e8be26d897d4c8c8c20afa` | 166 | 0 | fix(pruebas): la falsificación del gate externo usa una lista incompleta de 4 |
| `origin/perf/opfs-readonly-mirror` | `4ebbbc699aa05668af98c3c6e0e8eaa7d058ad01` | 9 | 0 | test(studio): pin exact local worker bootstrap modules |
| `origin/preview/github-pages-subpath-2026-12-29` | `0aba6f5caf54c44da15a2c12c643f997c511a6e6` | 24 | 0 | docs(studio): documenta gate de subruta Pages |
| `origin/test/broad-studio-runner-2026-12-29` | `2fb397ffe59f207163c067d02195fdda99e207a2` | 23 | 0 | test(studio): registra detalles CDP de Resolver |
| `origin/test/i18n-fixture-preflight` | `ea8904cd562f2b4ae8bec50e1963fb4826c87ff0` | 8 | 0 | test(studio): fail closed on locale fixture and bound bootstrap requests |
| `origin/work/dots/A1.1-shell-commands` | `f40dff26a83c86aa7c7f37c9615b8dbc6fcbd96f` | 166 | 93 | A1.1-c: conectar el registro de comandos con la paleta de Studio |
| `origin/work/dots/A1.2-navigation` | `f183a71026338deac18d1c0f5da2c8230ea86219` | 166 | 94 | A1.2: dejar una sola navegación global sin mezclar pestañas |
| `origin/work/dots/A1.3-mobile-appearance` | `caf8dd18a6c6f2cda288f70457deab93f99789e0` | 166 | 99 | A1.3-c: abrir el mismo menú Apariencia desde Inicio móvil |
| `origin/work/dots/A1.3-panel-keyboard` | `ab708ab9b08ce37b8a92e8ed835fc92436c5be55` | 166 | 103 | feat: support keyboard navigation in the lower Studio panel |
| `origin/work/dots/A1.3-responsive` | `2b87c2e8b3b8b5300cb3df69948d70b65c685ce8` | 166 | 95 | A1.3-a: proteger el foco modal y la rotación en modo teléfono |
| `origin/work/dots/A1.3-tablet-keyboard` | `c6ca6fa2ef9b47ebec146ad57965c8f7c437c305` | 166 | 102 | test: preserve editor focus and text during tablet rotation |
| `origin/work/dots/A1.4-appearance` | `3c2e803e8c78ac1a324bbc71adedc5a1712f5364` | 166 | 96 | A1.4-a: hacer accesible Apariencia por teclado sin cambiar temas |
| `origin/work/dots/A1.4-light-system` | `e2f7838bfdd4e955b2065ccd3bbcaec4750c53f0` | 166 | 98 | A1.4-b: usar el control de tema exacto en el gate sin persistencia |
| `origin/work/dots/A1.5-shell-ci` | `47506c6cd405e9af14ae78a99445f7df7f1b20b4` | 166 | 101 | A1.5-a: esperar la restauración de OPFS antes del toque a Inicio |
| `origin/work/dots/A2.1-integration-check` | `9d2806d46ce28fa0116b6bacf14f77a1949bbc1d` | 166 | 118 | Merge Local A2.1 into the current Studio integration candidate |
| `origin/work/dots/A2.2-a-integration-check` | `d5e9c93b678844ff56ad5f967c6072c1ce7a31fa` | 166 | 130 | ci: gate SDK catalog on the Studio candidate |
| `origin/work/dots/A2.2-b-integration-check` | `49fd73cc68ed53b806939eeb29671db0d35efb47` | 166 | 135 | Merge reviewed SDK inventory core without connecting storage |
| `origin/work/dots/A2.2-c-integration-check` | `63bf9727a04237fa6db24b8a2a63f7f60455aa3a` | 166 | 139 | Merge reviewed SDK build capture and verify it in evolution CI |
| `origin/work/dots/A2.2-d-integration-check` | `a1499b484459357d01e8b1680f1a89d2a2232b7f` | 166 | 153 | ci: guard SDK persistence across browser windows and reload |
| `origin/work/dots/A2.2-e-after-manager` | `671cf9b83f13e54d8a49b5bcd49a82ce41a0bfa5` | 166 | 156 | fix: keep browser SDK verification fresh after SDK manager integration |
| `origin/work/dots/A2.2-e-review` | `6a5e18db1ecf3566fb42467b4f2fe636a1debcbd` | 166 | 155 | fix: verify the SDK jar from OPFS before building and guard migrations |
| `origin/work/dots/A2.3-a-review` | `ae9281d246827eda9aabb9f166d87f55dbdc7914` | 166 | 155 | feat: stage testable SDK manager contract without wiring runtime |
| `origin/work/dots/A2.3-c-gate-64451` | `bb9360fca24296d3be338fee0ca8ce3c6bfaf21e` | 166 | 160 | A2.3-c: integrar el gestor y la compilación SDK canónica (Local 6445137) |
| `origin/work/dots/A2.3-sdk-fixture` | `25011ec014b3de51069de2742032208e862cfc42` | 166 | 160 | CI SDK: exigir compilación canónica con SDK auténtico y rechazar pruebas omitidas |
| `origin/work/dots/A2.4-a-integration-check` | `b4e3a487d541dca4441ad634086dc74f7f17f21f` | 166 | 127 | Merge Local A2.4-a onto the checked A2.1 candidate |
| `origin/work/dots/A2.4-tango-usb` | `2a81f386fd15eb1e53c039f6c905a12b513b545b` | 166 | 116 | Tango: retirar confirmación si Android se desconecta antes de instalar |
| `origin/work/dots/A3-busqueda-proveedor-versionada` | `eccc39eea68ec2a0873e5a79f5768f1fbad55bf9` | 166 | 332 | A3: versioned project search and safe draft batch editing |
| `origin/work/dots/A3-catalogo-ciclo-vida` | `c0e7a09bce59f3cbba6fe5a740e2c749f3183909` | 166 | 328 | A3: fixture catalogue lifecycle with versioned restoration |
| `origin/work/dots/A3-cuota-inmutable-audit` | `bd5a6a62c5ef9defd9ba0cc44bc387202f4ad1df` | 166 | 332 | A3: audit immutable storage usage without mutation |
| `origin/work/dots/A3-dependencias-proveedores` | `64976ed04c9c4a9b2bf24a0870b8845cfe3249b5` | 166 | 324 | A3: inventario de dependencias y lock común por UUID, consulta versionada |
| `origin/work/dots/A3-diseno-proveedor-snapshot` | `1fa0894a664777342ffa7aebd198a3e0db7235fc` | 166 | 329 | A3: design from verified project snapshot and document preview draft |
| `origin/work/dots/A3-documentstore-snapshot` | `ec8523f03f94ef6b1b3c06ba29725dc8fae64f71` | 166 | 309 | A3: conectar DocumentStore real con escritor snapshot explícito |
| `origin/work/dots/A3-duplicar-fixture-recovery` | `771128f860176b4372c49cf152e4e3474d375e65` | 166 | 333 | A3: duplicate committed fixture snapshot by UUID; add native browser regression gates |
| `origin/work/dots/A3-editor-proveedor-real` | `0a2400410510228c80155cd9ba7ff53248da61d4` | 166 | 315 | A3: frontera real de proveedor del editor y fixtures fuera de distribución |
| `origin/work/dots/A3-editor-servicios-fixture` | `b1a6d8c21728c748cd26aa78181c8c6d526e56a8` | 166 | 316 | A3: exportar ZIP y compilar APK Debug desde el editor experimental real |
| `origin/work/dots/A3-escritor-snapshot-fixture` | `8ea5ab0234f6eaba99782cab547c094eaa2efcb1` | 166 | 308 | A3: escritor experimental transaccional con recuperación CAS |
| `origin/work/dots/A3-estructura-diseno-versionada` | `3bf9546bcf8d3c69978f392790ad7044b61b98c7` | 166 | 333 | A3: canonical versioned structural layout editing and coherent merged drafts |
| `origin/work/dots/A3-firma-deps-lote-fixture` | `0350b14aaa06cb9f2b40e15e6c26d28eba81732b` | 166 | 326 | A3: clave Debug persistente y activación de dependencias transaccional en fixture por UUID |
| `origin/work/dots/A3-fuente-snapshot-build` | `2e74aea5f5e4bb1e765a48721b86d392637202f3` | 166 | 303 | A3: BuildService de snapshot versionado del mismo UUID, contrato experimental |
| `origin/work/dots/A3-importar-png-versionado` | `59cbcbc56ee4e8ebfec1c52fc2dd31ee01e11d07` | 166 | 334 | A3: import new validated PNG resources transactionally |
| `origin/work/dots/A3-integracion-ci-presupuesto` | `3456dd19f12392d4c0f15f05bd5ce00797de1c9c` | 166 | 331 | A3: consolidate versioned editor and allow complete evolution CI to finish |
| `origin/work/dots/A3-integracion-estilos-recuperacion-fix` | `dc695c19ff6f12a75dc41866319ceca194885039` | 166 | 331 | A3/A43: integrate styles, versioned editor and robust offline shell/panel focus |
| `origin/work/dots/A3-lectura-editor-snapshot` | `1527bb88149b726a4883ccc31f9075d1d4469bac` | 166 | 305 | A3: leer editor y explorador desde la captura común verificada |
| `origin/work/dots/A3-mapa-import-build` | `bd1528e1f79e3b1ccd97ab7b994e424fe5ebc96b` | 166 | 301 | A3: valida importación de ZIP y build de copia UUID independiente |
| `origin/work/dots/A3-panel-ciclo-vida` | `92f5f15b50814b1aac26caede969dff1a38f9586` | 166 | 330 | A3: accessible reversible lifecycle controls for project fixture |
| `origin/work/dots/A3-presencia-journal` | `e610a272d1c8a1b9133470baf1c43c6284f57fc9` | 166 | 299 | A3 presencia cooperativa UUID y guarda de preparación del journal |
| `origin/work/dots/A3-recuperacion-seleccion` | `8863f2a21574c23eb2ac0a40d43be327393a02eb` | 166 | 333 | A3: retain drafts and recover explicitly after obsolete project selection |
| `origin/work/dots/A3-referencias-fixture` | `4009c06fef2372f28201ca37837063b8b9f5d314` | 166 | 302 | A3: laboratorio de referencias inmutables y CAS del mismo UUID |
| `origin/work/dots/A3-registro-debug-frontera` | `69963e6bbf12e3a809a287a67ca4ec5c486098e2` | 166 | 325 | A3: validar publicación local Debug por UUID y revisión bajo candado |
| `origin/work/dots/A3-registro-v2-fixture` | `936728e23d8d7191b0fec0a0e09f873326760806` | 166 | 319 | A3: registro experimental persistente para proyectos nuevos y recuperación comprobada |
| `origin/work/dots/A3-renombre-recursos-versionado` | `efcf090ebb68c64184016e2eae84bd2ef89df436` | 166 | 334 | A3: versioned resource rename with draft-only transaction |
| `origin/work/dots/A3-sdk-canonico-proveedores` | `4578d73114e7231b521432e30e24e6cef78fc088` | 166 | 323 | A3: lector SDK canónico verificado por UUID común a proveedores |
| `origin/work/dots/A3-seleccion-proveedor-fixture` | `89d18c25eb9edd3e1c2838998a897b1e6a493e78` | 166 | 310 | A3: transición experimental de proveedor con mismo UUID y recuperación |
| `origin/work/dots/A3-selector-proveedor-neutro` | `9ec70d9b6a0d6ac9edd4221e10531f96d80eadb0` | 166 | 320 | A3: separar selección persistente de proveedor y reclamo legacy |
| `origin/work/dots/A3-sesion-editor-fixture` | `769cd914f7449e76b0605f07d7285b865b384f20` | 166 | 313 | A3: sesión de editor experimental remapea rutas por identidad y conserva historial |
| `origin/work/dots/A3-ui-duplication-cuota-recovery` | `a06edac5e3a0c57f8ed3e293d58121552ecb6f25` | 166 | 334 | A3: accessible duplication recovery and read-only project storage inventory |
| `origin/work/dots/A3-visor-png-proveedores` | `e8bd682ac6831fa821e1eb01521517966df12ac8` | 166 | 321 | A3: lectura PNG compartida y conservación de selección al cerrar visor |
| `origin/work/dots/A3.1-integration-check` | `2f2412319b7e757b9b12227717221bc35c0458bf` | 166 | 143 | Merge reviewed project identity contract without touching persistence |
| `origin/work/dots/A3.1-r4-after-sdk` | `b02a92f0cd7b17574168b00c9e32317d56b65d3d` | 166 | 154 | fix: assign canonical folder to legacy project imports |
| `origin/work/dots/A3.1-r4-check` | `bf319314a861689934089f56bda4184332752497` | 166 | 144 | fix: preserve canonical project root on legacy import |
| `origin/work/dots/A3.2-build-copia` | `fd44528b257f46f7266a5781fab15a2471bf0cb5` | 166 | 177 | Compilar copias editables en trabajadores aislados por proyecto |
| `origin/work/dots/A3.2-build-copia-verificada` | `7cbfbca9ab885250e8b3f4ad5aff9942058a6dca` | 166 | 178 | Recuperar la primera clave debug sin rotar firmas existentes |
| `origin/work/dots/A3.2-compilar-desde-editor` | `11f92d743fa3c4d2e88850e1a721bcc06595ad52` | 166 | 180 | Aislar cambios de SDK y conservar una descarga verificada inmutable |
| `origin/work/dots/A3.2-consulta-copias` | `39900245b8e4cd97c67f0acad70e0460acf990cd` | 166 | 172 | Consultar copias verificadas en una pestaña de solo lectura |
| `origin/work/dots/A3.2-consulta-copias-offline` | `7422a1493179f08aef29438f6104b778fb3c2aa9` | 166 | 173 | Verificar regreso offline desde el enlace real del visor |
| `origin/work/dots/A3.2-copia-explicita` | `8fb96c2e22878e3ce89eba90a0d07d851cb48c3a` | 166 | 169 | Preparar copias confirmadas y recuperables de proyectos guardados |
| `origin/work/dots/A3.2-descarga-copia` | `95960233493d2320ff3495a2c96969b5cea9d792` | 166 | 170 | Empaquetar solamente una copia registrada y verificada |
| `origin/work/dots/A3.2-editor-copia` | `6c48f64a389d20b4212b6435f64781ad9b3b9d1b` | 166 | 176 | Abrir una copia editable en una pestaña con guardado manual |
| `origin/work/dots/A3.2-emulador-copia` | `03abe80328b8b82a532bc8608c7dd42d140b3bb9` | 166 | 183 | Servir el montaje de copias también en desarrollo y probar cancelación |
| `origin/work/dots/A3.2-integration-check` | `1b4aeaba7ab1539833d65e3b50631495c3be27f2` | 166 | 157 | feat: stage the reviewed non-destructive legacy migration contract |
| `origin/work/dots/A3.2-origen-migracion` | `d4e5750f135c981d680cd755f82f17fdfedd24dd` | 166 | 167 | Verificar el proyecto original antes de registrar su copia (OPFS real en CI) |
| `origin/work/dots/A3.2-panel-copias` | `8e262d2f237b813e42d0cc350c3f2b405524df60` | 166 | 171 | Mostrar el flujo explícito de copias y descarga en Archivo |
| `origin/work/dots/A3.2-panel-copias-foco` | `f161f6339aadf326bf7b599c208f20eb731e3eb6` | 166 | 171 | Mostrar copias guardadas en Archivo y restituir foco al cerrar |
| `origin/work/dots/A3.2-proyecto-editable` | `315e18b9b6ca48e29af489bd9aa01157f28d5ab9` | 166 | 174 | Preparar proyectos editables con identidad y archivos aislados |
| `origin/work/dots/A3.2-proyecto-editable-recuperacion` | `b98a861c780b605decf8954ce8541744d7dce609` | 166 | 175 | Recuperar un proyecto nuevo sin borrar los datos de una reserva interrumpida |
| `origin/work/dots/A3.2-recuperar-ultimo-apk` | `dda4050e16f8a1b6d9a2e0a760d5facd1a0cd346` | 166 | 181 | Recuperar y descargar el último APK verificado de cada copia |
| `origin/work/dots/A3.3-a-gate-cfa52` | `1347b4e260edc8fb319918345f1894bac6b48a40` | 166 | 158 | A3.3-a: integrar contrato de documentos con vaciado acotado (Local cfa52b4) |
| `origin/work/dots/A3.3-aviso-previa-conserva` | `6e9bd24af4f134c22a8434093f5c3a5cb5cf51f2` | 166 | 164 | No cerrar el emulador al fallar la vista automática de un build |
| `origin/work/dots/A3.3-b-gate-40769` | `bb03d495028e575ddb9c5f62f843d9a5cefb298b` | 166 | 159 | A3.3-b: validar adaptador de documentos y reintentos (Local 407695a) |
| `origin/work/dots/A3.3-b-gate-847f9` | `f2a0397958f00559425c6317874742affa7142ef` | 166 | 159 | A3.3-b: integrar adaptador de documentos revisado (Local 847f928) |
| `origin/work/dots/A3.3-borradores` | `4fa1f439bf107a212ae809fcf043e7b616f4f370` | 166 | 197 | Studio: keep manual drafts while switching project files |
| `origin/work/dots/A3.3-browser-multiventana` | `7e6f5b0ea47893534325062ebe2686189c6b02d8` | 166 | 178 | QA: esperar el modelo real y comprobar dos clics Android en Chromium |
| `origin/work/dots/A3.3-c1-gate-b4eb6` | `1e575d011713f432fdbe5bee13c48c1b6db83ef1` | 166 | 161 | A3.3-c1: preparar fachada revisada de documentos para integración |
| `origin/work/dots/A3.3-c1-gate-caeff` | `61759a91f0f65c805a6b2544f19ed51fbbe4a085` | 166 | 161 | A3.3-c1: integrar fachada del editor con cierre explícito (Local caefffd) |
| `origin/work/dots/A3.3-c2-gate-e526b` | `3164036c89fb71e08d69abb0154ddb6f08c2e4ec` | 166 | 162 | A3.3-c2: preparar para CI el puente de lectura del editor de Local |
| `origin/work/dots/A3.3-c3-candidato-rebasado` | `afc2763a0c7619ece194972ce4000fba09bf34fc` | 166 | 165 | C3: documentos y vista bajo demanda sobre la integración segura |
| `origin/work/dots/A3.3-c3-gate-375ce` | `8c0df7f356ad99b5fb21d175cbbbd542213be5e6` | 166 | 163 | A3.3-c3: preparar para CI el bloqueo de compilación y exportación en conflicto |
| `origin/work/dots/A3.3-c3-gate-a8c9e` | `58d846beb835a4447827e6a66145b970fde956d8` | 166 | 164 | A3.3-c3: candidato para cerrar el guardado del editor |
| `origin/work/dots/A3.3-c3-intencion-apertura` | `6da7976092ae270448b7ad403385a8139e857b94` | 166 | 165 | No sustituir una apertura manual con la vista diferida de un build |
| `origin/work/dots/A3.3-c3-memoria-runner` | `1c7eb9a6d43e8e7759efd74d126e0ea6f01e9146` | 166 | 167 | Medir la caída del emulador en un runner de GitHub aislado |
| `origin/work/dots/A3.3-c3-memoria-runner-143` | `32fd3308f414250111f82a6adcb7cdc519d39cd5` | 166 | 168 | Aislar Chromium 143 con el mismo binario local en el runner |
| `origin/work/dots/A3.3-c3-memoria-runner-143-base` | `8af7b27b1689adc604dc16e338861690c7913ccd` | 166 | 165 | Comparar compatibilidad con Chrome 143 estable en la integración actual |
| `origin/work/dots/A3.3-c3-memoria-runner-143-full` | `ed4d6ae716c7752d8378d6fe344649e5d148ef98` | 166 | 169 | Contrastar Chrome 143 completo y headless-shell en el mismo arnés |
| `origin/work/dots/A3.3-c3-memoria-runner-143-stable` | `32a5324a9e06c212c6960b3b4609cb871b766c3a` | 166 | 170 | Distinguir la compilación 143 temprana del parche estable de Chrome 143 |
| `origin/work/dots/A3.3-c3-memoria-runner-143-tier` | `a756f0fe87e22e32551246d7c351633a3237a4b9` | 166 | 171 | Aislar la optimización Wasm de Chrome 143 solo en la sonda |
| `origin/work/dots/A3.3-c3-previa-demanda-gate` | `cc3537b156099a0e2abf7a13f4d06c83f3216f04` | 166 | 164 | A3.3: verificar guardado y diferir la vista previa hasta abrir Emulador |
| `origin/work/dots/A3.3-c3-previa-fallo-no-destructivo` | `26d7b3ac67e0f9de72de276547c3d4aeac94ee88` | 166 | 166 | Conservar la sesión Android si falla una vista automática |
| `origin/work/dots/A3.3-c3-wasm-gate` | `0a74f7cd7e8e645bc5453005e8a528d16a157fc6` | 166 | 164 | A3.3-c3: validar compilación única de Wasm con guardado completo |
| `origin/work/dots/A3.3-cache-wasm-aislada` | `6c647270d370e97c55f5826f627ccdaa71dcdc2d` | 166 | 167 | Wasm: reutilizar el módulo compilado sin reutilizar instancias de Go |
| `origin/work/dots/A3.3-cache-wasm-matriz` | `14b9b827730246fde12a366937f63548b0d4df66` | 166 | 168 | Diagnóstico aislado: matriz Chrome con y sin caché WASM |
| `origin/work/dots/A3.3-cache-wasm-tras-migracion` | `6f6aab873d5f9637d8da80c1b331ecea8ab80b9d` | 166 | 168 | Wasm: reutilizar el módulo compilado sin reutilizar instancias de Go |
| `origin/work/dots/A3.3-deshacer-rehacer` | `2e0261785aa0d32b1853756d0222beb75caa31c8` | 166 | 200 | Studio: connect copy editor undo and redo to document history |
| `origin/work/dots/A3.3-documentos-guardas-ci` | `9a066760aeda2259fec3e2024d6fc1978c901085` | 166 | 166 | Autoguardado validado y reemplazo seguro, con prueba real de dos pestañas |
| `origin/work/dots/A3.3-documentos-guardas-generacion` | `6c65bf445b591f300999287d3716ac38925fd467` | 166 | 166 | Autoguardado validado con revisiones canónicas y reemplazo seguro entre pestañas |
| `origin/work/dots/A3.3-documentos-sin-cache` | `45d2c1681184574ef98a3a241b8c5d5b66d35618` | 166 | 166 | Aplicar retención y autoguardado validado de documentos sin cambiar Wasm |
| `origin/work/dots/A3.3-opfs-gate-36409` | `c0c961b3154fa9c0a4b3c0ddd691af3aee4167c8` | 166 | 163 | A3.3: corregir reintento y conservar versiones en OPFS |
| `origin/work/dots/A3.3-opfs-gate-f4d7f` | `0b4e6ac4aa7c560984e40563e061ae3e55c687b3` | 166 | 163 | A3.3: validar bloqueo de conflictos y reintento con lectores OPFS independientes |
| `origin/work/dots/A3.3-pestanas-archivo` | `dc21ae6eb1e703e1bdb9cd7337efd2fda7cbc934` | 166 | 198 | Studio: add accessible tabs for open project files |
| `origin/work/dots/A3.3-restaurar-pestanas` | `4fa1a952e0bb77f75a7d6dcc6e50e5f86a5d5c7e` | 166 | 199 | Studio: restore open file tabs across reloads |
| `origin/work/dots/A3.3-sesion-editor` | `24319f10d2368f902707e24e1518bd55d6bb5f1e` | 166 | 196 | Studio: restore the editor view per project and browser tab |
| `origin/work/dots/A3.3-solo-previa-demanda` | `5a02b2264ed491fbec6689c4e5ae3e736dd5435e` | 166 | 165 | Diferir la ejecución del APK verificado hasta mostrar el emulador |
| `origin/work/dots/A3.3-solo-previa-runner-143` | `8bf78c3bd2fb1fdb37f6aa616304942a1a53c122` | 166 | 166 | Medir la corrección acotada con Chrome 143 y emulador visible |
| `origin/work/dots/A3.3-solo-previa-runner-159` | `a2b388bd45338c2ad83910bea4053982ef3c797c` | 166 | 166 | Probar el arreglo solo de vista diferida con Chrome actual |
| `origin/work/dots/A3.4-crear-plantilla` | `3e2076ea2b497cdc812444cc524e768f20bea1bd` | 166 | 188 | A3.4: Crear proyectos independientes desde plantillas de Inicio |
| `origin/work/dots/A3.4-crear-plantilla-r2` | `243e70f456d50932f7e9988e3e1dff125bf7fc27` | 166 | 188 | A3.4: Crear proyectos independientes desde plantillas de Inicio |
| `origin/work/dots/A3.4-duplicar-proyecto` | `e811469d1e9cdadbca3d0b4b8e5f50b2c753e5e8` | 166 | 189 | Studio: duplicate saved projects in independent roots |
| `origin/work/dots/A3.4-exportar-copia` | `5c9a3aafc1d914714b8579a4e6d2d914177d0dba` | 166 | 185 | A3.4: Exportar fuentes guardadas de cada copia editable |
| `origin/work/dots/A3.4-importar-zip` | `1cfb4f5966dc3ce9b61e25f9f96a54823c268d5f` | 166 | 187 | A3.4: Importar ZIP de fuentes como proyecto independiente |
| `origin/work/dots/A3.4-papelera` | `7bff491f2f7cd8e0c2f9dfa2b11429f55a1148cd` | 166 | 195 | Studio: add reversible trash for editable projects |
| `origin/work/dots/A3.4-proyectos-inicio` | `d94df7e7520842c22dca25f01b429ab3827189e3` | 166 | 184 | A3.4: Retomar proyectos editables desde Inicio |
| `origin/work/dots/A3.4-proyectos-recientes` | `72ceb6c55fb533b9ab2bddb2bfb64cf35e342423` | 166 | 190 | Studio: order editable projects by successful opening |
| `origin/work/dots/A3.4-renombrar-copia` | `dc60da494a68fa1a2b52ce0e81850ec6946186e7` | 166 | 186 | A3.4: Renombrar proyectos editables desde Inicio |
| `origin/work/dots/A3.4-sdk-por-proyecto` | `2de2be29043b91145255ff562a161b7e9293bc21` | 166 | 191 | Studio: remember the selected SDK separately for each copy |
| `origin/work/dots/A3.4-selector-proyectos` | `ca305864d921e6c85a78f5dd5a39ddce279315ea` | 166 | 194 | Keep the picker test independent of legacy autosave timing |
| `origin/work/dots/A3.5-arbol-carpetas` | `8f2c7ae0e964c2fe6dd6a4f937ad650d4ec11c39` | 166 | 203 | Studio: browse editable project files in a folder tree |
| `origin/work/dots/A3.5-buscar-archivo` | `93e9af756486303e154a979fff02ff0a6de90d2c` | 166 | 202 | Studio: close quick file search on first Escape |
| `origin/work/dots/A3.5-descarga-archivo` | `7d205a06336b18a8e1e2175b026dee40e4ade7a2` | 166 | 207 | Studio: download individual saved files without saving drafts |
| `origin/work/dots/A3.5-sesion-arbol` | `bf331953cdbc5accfa8d934e38fd83cd1a336894` | 166 | 205 | Studio: seed oversized tree state before entering the editor |
| `origin/work/dots/A3.5-visor-png` | `e5496e33466640790a75a0eb9004a756fa9dd084` | 166 | 206 | Studio: preview bounded PNG resources without editing sources |
| `origin/work/dots/A35-A44-shell-module-fix` | `967a5eefa239f6f806a30ab189d6936bdc1d62e8` | 166 | 348 | fix(studio): serve new document creation module in offline shell |
| `origin/work/dots/A35-buscador-copia` | `df59eef34399496f1498315ab951a0ba43f7a0f2` | 166 | 237 | Extraer el controlador de Abrir archivo rápido |
| `origin/work/dots/A35-create-real-uuid-sources` | `f9016b7384601b01a9e12c949ad1c653b98e8a7a` | 166 | 346 | feat(studio): create source files transactionally in real UUID editor |
| `origin/work/dots/A35-inventario-copia` | `4aaa088209a79c7a03aded154e40a26e2a199d5d` | 166 | 235 | Compartir el inventario de archivos de la copia |
| `origin/work/dots/A35-inventario-remoto` | `4d50eb70f2b76ba2844867377b49ae45e3906775` | 166 | 236 | Sincronizar el inventario PNG entre pestañas de la copia |
| `origin/work/dots/A35-ruta-relativa` | `173ede7ba0382bb0b66ae4589dfb63b69e5e84c0` | 166 | 240 | Ofrecer la ruta relativa de cada archivo de la copia |
| `origin/work/dots/A36-comparar-fuentes` | `c98c95fcbad84d33a2657e6289006535f576fc88` | 166 | 242 | Compara las fuentes guardadas con la APK verificada |
| `origin/work/dots/A36-origen-apk` | `ab320e668aeadc5208f5c88175289d35a7d76f95` | 166 | 241 | Mostrar el origen y la huella de la APK de cada copia |
| `origin/work/dots/A4-altura-texto` | `f596370466ac9f8c75a6ea2d79db9172767e9671` | 166 | 214 | Studio: edit height and text from the canonical layout property sheet |
| `origin/work/dots/A4-ancho-inspector` | `383f00eaca42c24de6f6c9b2cb9bfe169476dd4d` | 166 | 213 | Studio: edit Android layout width through the document inspector |
| `origin/work/dots/A4-arrastre-hermanos` | `e09abcfc0f8de0873cb5addd449f5627c87a10a3` | 166 | 219 | Arrastrar hermanos de LinearLayout desde la jerarquía |
| `origin/work/dots/A4-estilo-orientacion` | `6ed6de088db0170b905f2c8879604763e63ab038` | 166 | 220 | Editar fondo, color, pista y orientación desde Diseño |
| `origin/work/dots/A4-geometria-inspector` | `cfd51e2d088a7ff540192fed0046ecd686d0711e` | 166 | 222 | No ofrecer alineaciones que la vista previa no aplica |
| `origin/work/dots/A4-orden-accesible` | `b06d2caac664ee7e30842b4551201fd5b1fb4b0a` | 166 | 216 | Reordenar componentes de LinearLayout sin arrastrar |
| `origin/work/dots/A4-paleta-basica` | `e19c0d325d4d3227207afe6ca7b49bb639332773` | 166 | 215 | Permitir insertar componentes en layouts del editor por proyecto |
| `origin/work/dots/A4-peso-lineal` | `524382926fe0267c630d0367f1782fcca029205d` | 166 | 223 | Editar el peso de hijos de LinearLayout desde Diseño |
| `origin/work/dots/A4-quitar-componente` | `2ca42ecad9648a3e98d3edce84da551993343eaf` | 166 | 218 | Mostrar la confirmación y enfocar Cancelar también en pantallas bajas |
| `origin/work/dots/A4-render-valido` | `59dbe38f8f91eb8b41ed38d84065e20aa40b4737` | 166 | 227 | Adaptar el arnés al render auxiliar y al estado anterior |
| `origin/work/dots/A4-selector-recursos` | `0f947fad92ba8266a6a6dd8f9cac4caeee40b47d` | 166 | 225 | Ofrecer recursos base del proyecto en el inspector |
| `origin/work/dots/A4-tipo-raiz` | `f221c50c3bc6cc2522f8bea7929e6b19951653e9` | 166 | 224 | Cambiar el contenedor raíz de un layout desde Diseño |
| `origin/work/dots/A4.1-inspector` | `089090b975d73e073eb2be7a71023ac4d1f3608e` | 166 | 209 | Studio: inspect Android layout hierarchy and XML attributes offline |
| `origin/work/dots/A4.1-layouts` | `c6021f7518e990264722ec88a6941ea010a8d154` | 166 | 208 | Studio: open and preview editable Android layouts without building |
| `origin/work/dots/A4.1-recursos-base` | `e4e1c6ac52c83f544fb557175754d583b7dbd6e9` | 166 | 212 | Studio: ignore a stale close event after reopening the project picker |
| `origin/work/dots/A4.1-vista-dividida` | `c626c036be48681ae159b029111d31130c26c048` | 166 | 210 | Studio: edit Android XML beside its live preview |
| `origin/work/dots/A41-G01-cursor-safe` | `ee5394db0031007c1a7d67d4db2d88ed3affcdbf` | 166 | 351 | fix(studio): distinguish inspection from explicit XML navigation |
| `origin/work/dots/A41-canvas-selection-xml` | `eff7a4eaddd8a8181b5bc6c3f8e978071582221c` | 166 | 349 | feat(studio): select XML nodes directly from shared design canvas |
| `origin/work/dots/A43-adopta-caret-no-destructivo` | `17c60dd50124eed7a94ecaf8cb89944d8da336ef` | 166 | 253 | Adopta el caret no destructivo del EditText canónico |
| `origin/work/dots/A43-adopta-etiquetas` | `d4f7dab2f39f86149c252df029e082a561e0203d` | 166 | 248 | Adopta las etiquetas Android canónicas y corrige fichas verificadas |
| `origin/work/dots/A43-caret-after-a54` | `f35194089c4cd38f01125c27cc858712a57869bd` | 166 | 259 | Adopta caret no destructivo de Emulator sobre la evolución del editor |
| `origin/work/dots/A43-diseno-rtl-manifiesto` | `4531e2bf4cfb4eefdbf811d0c129447ee54af3de` | 166 | 322 | Studio: Diseño usa manifiesto vigente del proyecto y pin canónico RTL sólo en evolución |
| `origin/work/dots/A43-drawable-roots-refresh` | `cc571d9910a778def90364cd6d3520309eee0ef1` | 166 | 342 | fix(studio): isolate drawable roots and stale preview refreshes |
| `origin/work/dots/A43-edittext-hint-studio` | `4464131d95b9ac6d8b32cb0b97a1dae282bc6a2f` | 166 | 317 | Studio: color de pista canónico y prueba real del paquete |
| `origin/work/dots/A43-estilos-diseno-canonico` | `7a6902c08008523f6d576752346d26cb2eaacae7` | 166 | 331 | A43: consume canonical Emulator style geometry in both Studio design paths |
| `origin/work/dots/A43-etiquetas-after-lote` | `8e32718109d24750600f378b88f52df199234b10` | 166 | 250 | Adopta las etiquetas Android canónicas y corrige fichas verificadas |
| `origin/work/dots/A43-gravity-A3-mapa` | `bc07d27f4259677298eb9518d974fcb84cc0fd29` | 166 | 300 | A4.3 gravedad canónica y A3 snapshot lógico aislado; pin sólo CI de evolución |
| `origin/work/dots/A43-inspector-relativo-canonico` | `61768be9a70c9c15ad739638237aca8a3bb21130` | 166 | 327 | Studio: inspector relativo y diseño RTL consumen componente canónico de Emulator |
| `origin/work/dots/A43-layout-draft-snapshot` | `b70c3ba7c52fd2c59c08d93d579fe39e496ff41b` | 166 | 344 | fix(studio): keep layout preview bound to verified draft snapshot |
| `origin/work/dots/A43-layout-source-roots` | `da82b40d3f1190664d840b1b2ff5f1eb7558ab1a` | 166 | 339 | fix(studio): align preview layout with canonical source roots |
| `origin/work/dots/A43-layout-source-roots-message-fix` | `9c0466d22088bb3201a6204281657a2cff5f1169` | 166 | 340 | fix(studio): preserve established preview layout instruction |
| `origin/work/dots/A43-layout-studio` | `ba4729c860241fe0af8c1d69f755bf4ace334ca3` | 166 | 292 | A4.3 Studio consume módulo de diseño exacto de Emulator |
| `origin/work/dots/A43-layoutparams-canonico` | `805a07454677adb69a30830c3b29c65838ee3acf` | 166 | 332 | A43: pin canonical inherited LayoutParams and prove actual editor dimensions |
| `origin/work/dots/A43-minimos-journal` | `28b2f46f992b0013f5c144222f7da705e42f28d7` | 166 | 298 | A4.3 mínimos canónicos y A3 preparación recuperable OPFS/IDB sin renombre |
| `origin/work/dots/A43-shared-string-snapshot` | `7e0422f9cf2b6d7081355a698b2d6124a31529e5` | 166 | 338 | fix(studio): resolve legacy preview strings using canonical resource snapshot |
| `origin/work/dots/A43-shared-text-bearing-pin` | `3d5365da2ac070ada0cbaffdca36504befe0c5fa` | 166 | 336 | Pin verified shared Emulator painter and unify color resource snapshot |
| `origin/work/dots/A43-studio-diagnostico` | `799677128c96b8b0e4c1c2b891ceead94e94ebf5` | 166 | 245 | Muestra las limitaciones con el módulo compartido de Emulator |
| `origin/work/dots/A43-studio-diagnostico-v2` | `071d1f304ffdd7e689d003119a738cb7cd4ea3ce` | 166 | 246 | Muestra las limitaciones con el módulo compartido de Emulator |
| `origin/work/dots/A43-textview-gravity-studio` | `3bfded8c9f98327a0f20ac7f03b3c7abf85449a0` | 166 | 307 | Studio: consume renderer canónico y verifica gravedad y sesiones compartidas |
| `origin/work/dots/A43-textview-vertical-studio` | `bc7e4d17bde3fff4643fdffd8b50510a9b625722` | 166 | 311 | Studio: renderer canónico con TextView vertical y revisión del bloque de emulación |
| `origin/work/dots/A43-weight-journal-studio` | `29a7f799da0f0c692f2635f2c881e97c6a0b3485` | 166 | 296 | CI: amplía presupuesto a 30 minutos para suite acumulada sin reducir cobertura |
| `origin/work/dots/A44-consumir-espaciado` | `efe01211bc33f98617d0a8f711c294afb271cbf4` | 166 | 239 | Comprobar con aapt2 el margen generado desde Diseño |
| `origin/work/dots/A44-inspector-canonical-pin` | `fed93b9b671af855b18a2af7e6abe7a22872af2e` | 166 | 347 | feat(studio): consume canonical text inspector and visibility module |
| `origin/work/dots/A45-ancho-zoom` | `0af6728dac8520ed643f58b1baffb1e5bc9b9576` | 166 | 228 | Comprobar reflujo del diseñador en anchos reducidos |
| `origin/work/dots/A45-importar-png` | `f2149e7b8737f868b075d2c5b304f0b6be9287db` | 166 | 232 | Comprobar bytes del ZIP en Node sin serializar el proyecto |
| `origin/work/dots/A45-png-runtime` | `c7108c8fc801977748386b1739612aedee91db20` | 166 | 233 | Verificar el PNG de Diseño en el ZIP y la ejecución Android |
| `origin/work/dots/A45-selector-png` | `6a8ca750f29273a760d6be0366f774412819f452` | 166 | 234 | Elegir PNG base del proyecto desde el inspector |
| `origin/work/dots/A5-discard-draft-verified` | `a31717f0c5880aa7f07b634ec3b0e77f8bd4f081` | 166 | 340 | fix(studio): discard drafts only after verified in-place read |
| `origin/work/dots/A5-discard-draft-verified-state` | `933269abd6ab13ca524683acc468a99fa2be25c0` | 166 | 341 | fix(studio): discard drafts without losing verified manual state |
| `origin/work/dots/A5-document-open-binary-aware` | `7c82b05cf62119721a3fba4f66e45b33b3ab3a53` | 166 | 345 | fix(studio): distinguish verified binary files from failed reads |
| `origin/work/dots/A5-document-open-verified` | `c029a3f1ee3fe3dcb0e62a5fcbf4e3b847e26156` | 166 | 343 | fix(studio): preserve active document until new read succeeds |
| `origin/work/dots/A5-editor-ime-atajos` | `2844a5a351c057e089f07de943150c7fe7e224c9` | 166 | 337 | A5: respect IME composition and explicit editor shortcuts |
| `origin/work/dots/A51-busqueda-texto` | `2011fe6782231b84ad4894da75ea648f03203e94` | 166 | 245 | Corrige el BOM esperado en la prueba offline de búsqueda |
| `origin/work/dots/A51-indice-incremental` | `3d24371201e34d4463866303ce005f7f808c93af` | 166 | 252 | Reutiliza el índice de texto solo tras verificar los bytes |
| `origin/work/dots/A51-ir-linea` | `ce6b0a22c2eda520e66847080acca8f46711fb2d` | 166 | 243 | Añade navegación por número de línea en el editor de copia |
| `origin/work/dots/A51-reemplazo-lote-contrato` | `53523dc4238d89cee615d264363920f983c9e0d9` | 166 | 248 | Define el contrato de vista previa del reemplazo por lote |
| `origin/work/dots/A51-reemplazo-lote-ui` | `9a3b0742e8c6203fdd5728e28fd8e638d223a11e` | 166 | 249 | Previsualiza el reemplazo múltiple y deshace el lote como una unidad |
| `origin/work/dots/A51-reemplazo-seleccion` | `e421a757e7cc89c3b935ca4d4c6bdedf70d64776` | 166 | 247 | Previsualiza y aplica un reemplazo reversible en el borrador |
| `origin/work/dots/A52-esquema-after-etiquetas` | `5fdcc6b4e611c52414bd380da0e62bb6c43fd664` | 166 | 251 | Navega la estructura sintáctica de Java y XML sin editar |
| `origin/work/dots/A52-plegado-codigo` | `7de9b0dd1b4a0caa1cb72aa6a15584aa0b3bcf61` | 166 | 253 | Pliega los cuerpos de Java y XML con una proyección reversible |
| `origin/work/dots/A52-plegado-interaccion` | `7721525286f4e36f3916b87c2f8727867fd3d5f5` | 166 | 254 | Conserva navegación y entrada nativa en la vista plegada |
| `origin/work/dots/A53-autocompletado-usdk` | `c9ab15b6050afeb8bd3944ff35c3cb0d1fad4666` | 166 | 257 | Completa desde el SDK seleccionado y los recursos locales |
| `origin/work/dots/A53-diagnostico-vivo` | `d3a3f839e11edcd5f553ca832dff294286b6aff0` | 166 | 255 | Conecta el diagnóstico local Java/XML de fuentes UUID |
| `origin/work/dots/A53-errores-build` | `eabbd9f37f137f4d03d0e2cc190597ac19af370d` | 166 | 256 | Navega errores reales de compilación con fuente registrada |
| `origin/work/dots/A54-array-relative-studio` | `1e6f4e3f2af799dbe93eeafe81294800b032192a` | 166 | 293 | A4.3 y A5.4: paridad relativa y renombre XML de arrays y plurals |
| `origin/work/dots/A54-formato-java` | `091a34c23813929358525f7653e6ddf05da593c6` | 166 | 260 | Ofrece formato léxico Java con revisión y prueba durable del caret Android |
| `origin/work/dots/A54-formato-xml` | `5ea107d0e97667401761f89492a3db5adfdb1da2` | 166 | 258 | Previsualiza y aplica formato XML como un cambio reversible |
| `origin/work/dots/A54-renombre-recurso` | `af8de7db97b4d132900c59484850464ea61ed725` | 166 | 290 | A5.4 Renombra recursos XML con previsualización y deshacer lote |
| `origin/work/dots/A55-division-contrato` | `eb0ec4f7180dc04d0c3ad3e579f892fdfbb7063f` | 166 | 261 | Define contrato de dos paneles sobre el mismo almacén de documentos |
| `origin/work/dots/A55-division-gate` | `a837098c888800438b85e4ab27e7a6ea80c3c38e` | 166 | 263 | A5.5 prueba entrada directa, scroll independiente y composición IME |
| `origin/work/dots/A55-division-vista` | `d29fce54edebe319dc59471673bf83d2164da31a` | 166 | 262 | A5.5 monta dos documentos con sesión y foco independientes |
| `origin/work/dots/A56-busqueda-lectura` | `cb80a1fd55e99b49fec3725ac77fa158b4fa9dc0` | 166 | 269 | A5.6 busca sobre una captura OPFS compartida, con métricas y regresión |
| `origin/work/dots/A61-dialogo-guardado` | `bbe1fd2afcfa91b64c2e43ca6c54e5305bf689a7` | 166 | 279 | A6.1 Diálogos guardados sobre módulo común y acciones vigentes |
| `origin/work/dots/A61-edittext-guardado` | `e622200c33cdca0983f24097a72cc74cb6fccf96` | 166 | 277 | A6.1 adopta campo editable nativo guardado y pruebas reales |
| `origin/work/dots/A61-menu-compartido` | `614c69d2ead5815485cb21087cd28ffb1120732d` | 166 | 272 | A6.1 menú real, reinicio exacto y pantalla completa en biblioteca/copia |
| `origin/work/dots/A61-permisos-guardados` | `e0d4a483dbe248dfff5b4db99294b138a0d29137` | 166 | 284 | A6.1 Permisos Android virtuales limitados y comprobados |
| `origin/work/dots/A61-permisos-localserver` | `b5b7d5245023f038c44c1c8c3fdb95fb25643d36` | 166 | 285 | A6.1 Registro de permiso simulado en servidor local y caché |
| `origin/work/dots/A61-scroll-guardado` | `9ed34d69f681bc2f24009d20661637415e76835d` | 166 | 281 | A6.1 Scroll Android con destino de fila autenticado por sesión |
| `origin/work/dots/A62-biblioteca-registro` | `44c2b5a6ea8dd6a5dbf883b07d3577ee27ab755a` | 166 | 268 | A6.2 biblioteca por huella y registro invitado compartido |
| `origin/work/dots/A62-config-compact` | `b3cf728a1f6411f31b2f26ce1297a288d6ee0743` | 166 | 291 | A6.2 Pin de locale compacto y medidas experimentales no expuestas |
| `origin/work/dots/A62-edittext-padding-studio` | `2ba62c609845657311141ea37bf9c76746c63745` | 166 | 304 | Studio consume EditText compartido a82c953, CI mide geometría del paquete |
| `origin/work/dots/A62-locale` | `25e447522706df73562aa65f54d9355b4fdc9eab` | 166 | 288 | A6.2 Instancia locale invitada y reinicia mismos bytes |
| `origin/work/dots/A62-marco-visual` | `145776711e330da38c513c05cf45617fc1cdea13` | 166 | 286 | A6.2 Marco visual ajustable y guía final de interacción |
| `origin/work/dots/A62-perfil-studio` | `aad9630e03f44e2ffe0c0122450e0988f2e18db4` | 166 | 294 | A6.2 Studio consume perfil invitado compartido, con preflight y pruebas offline |
| `origin/work/dots/A62-recarga-apk` | `bb5c78c7eac8715c41173bd9daa58f83f0f34557` | 166 | 289 | A6.2 Reinicio consentido con nueva APK verificada |
| `origin/work/dots/A63-primario-after-a71` | `9a7e09f69eeedf24b3f41e265fd7fea995ce5461` | 166 | 265 | A6.3 adopta gesto Android primario canónico después del inventario |
| `origin/work/dots/A71-activacion-gate-ciclo` | `63e7276fd63a81a707b91c5111bd8ac75db1e93a` | 166 | 267 | Corrige separación de planes puros y verifica ciclo de compilación A7.5 |
| `origin/work/dots/A71-activacion-real` | `d3adaeaf4b0a803f40843580715b5837ca235ce5` | 166 | 266 | A7.1 activa dependencias locales con revisión, candado y restauración |
| `origin/work/dots/A71-after-split` | `fbce9385b0abf90afc7d03a2640a9d721b5d5054` | 166 | 264 | A7.1 integra inventario y lock desde el editor dividido |
| `origin/work/dots/A71-inventario-contrato` | `bb16f07fdfa48bc809849d151fbc022d3feb0490` | 166 | 261 | A7.1 inventario descriptivo portátil de dependencias guardadas |
| `origin/work/dots/A71-inventario-vista` | `f05174d7ac17d228f7a60780e8c194f9ab37a021` | 166 | 262 | A7.1 vista del inventario guardado, exportación y prueba OPFS offline |
| `origin/work/dots/A71-lock-guardado` | `55b9e55c79973b9149c221c0110ad1973e9e9858` | 166 | 263 | A7.1 guarda el primer lock revisado bajo el candado de proyecto |
| `origin/work/dots/A72-catalogo-verificado` | `98ec1fc6e1813db92fee50a08a3e3fe4b5798b05` | 166 | 271 | A7.2 catálogo estático explícito y verificación de dependencias en proyecto |
| `origin/work/dots/A72-procedencia-lock` | `e3d5f4a27518ad8fe1a76bd7aef3d5d97e257a95` | 166 | 274 | A7.2 procedencia verificada y actualización explícita del lock por proyecto |
| `origin/work/dots/A73-revocacion` | `57feeba8496ff7f7d0ca99a8b12ece06ec3becd3` | 166 | 276 | A7.3 protege revocación Maven y conserva alternativa de catálogo local |
| `origin/work/dots/A74-archivo-release` | `c031f3549433a909b9e1a7ed24efab9597312300` | 166 | 275 | A7.4 archivo local release explícito por build y descarga verificada por huella |
| `origin/work/dots/A74-firma-release` | `c747c61bef5d618ec00e19b5782e116c4a3971c2` | 166 | 273 | A7.4 firma release APK/AAB local verificada y recuperación de staging |
| `origin/work/dots/A8-arbol-accesible-recovery` | `8b97b4a128dc217b0658081e0fe433fddcd68a9f` | 166 | 335 | A8: deep file-tree responsive indents and keyboard regression gate |
| `origin/work/dots/A81-arbol-estable` | `5ec7b033efd8088edef691b5bee3ce73fe7ae88f` | 166 | 314 | A8: actualizar sólo archivos cuyo estado cambió |
| `origin/work/dots/A81-cuota` | `18cc85e8875a36b83490eab6c4e66c1663db0bba` | 166 | 282 | A8.1 Estimación informativa del almacenamiento local |
| `origin/work/dots/A81-dialogos-accesibles` | `9a6cd5c321da048b79e99707b1111ed5872c0709` | 166 | 280 | A8.1 Herramientas de código: foco, contraste y tamaño de controles |
| `origin/work/dots/A81-estados-estables` | `409ac212fe09f75ec21c34d7a14e6fba29934a3d` | 166 | 318 | A8.1: evitar mutaciones redundantes en estados vivos y acciones del editor |
| `origin/work/dots/A81-inactivo-cache` | `4ce0c3e7f4683de953ee547d93fdcd0cf3240ea0` | 166 | 312 | A8: normalizar texto del panel inactivo sólo ante cambio exacto |
| `origin/work/dots/A81-lectura-arranque` | `20fc469c6653389b7fda7c1c3e44c9338cf50117` | 166 | 287 | A8.1 Comparte lectura concurrente de biblioteca sin guardar caché obsoleta |
| `origin/work/dots/A81-montaje-idle` | `51fe888147d4ea76fb84d72ffc85ac6e0719ad47` | 166 | 270 | A8 verifica ausencia de repintado oculto y retirada de montajes; espera toggle |
| `origin/work/dots/A81-overflow` | `35146ba70570af9680df2796add1e10fd0118c87` | 166 | 283 | A8.1 Corrige desbordamiento del diagnóstico sin ocultar contenido |
| `origin/work/dots/A81-pestanas-estables` | `0d1e090706c197ac329090bc6907421710971ed5` | 166 | 306 | A8: evitar mutaciones DOM/ARIA redundantes mientras se teclea |
| `origin/work/dots/A81-projects-turn` | `b889e948f2b1e696a54ea03484921e7251ca9d7b` | 166 | 297 | A8.1 Comparte lectura de proyectos únicamente en el mismo turno y categoría |
| `origin/work/dots/A82-guia` | `31048bbf5cf1f60a97df396e90eaceb537d78f47` | 166 | 278 | A8.2 Documenta contratos comprobados y límites de Studio |
| `origin/work/dots/G01-uuid-editor-route` | `df4cf3c2cff6c09cd96d9f9889c57741cb8d3461` | 166 | 350 | feat(studio): preserve UUID editor context across dependencies and publish |
| `origin/work/dots/a11-uuid-command-palette` | `8d58a62d651e1f51d9ff96dcb896db3b57cc4271` | 166 | 363 | Connect UUID editor to shared command registry and tested palette |
| `origin/work/dots/a13-inspector-touch` | `eb17ab8e5f83f2fb0e8e0f2f431dac4e59afbe6a` | 166 | 361 | Make inspector navigation and resource controls touch-accessible |
| `origin/work/dots/a13-responsive-tabs-touch` | `0e7eaff2d57b3513a28c5be7d4b660f4d28fe1f1` | 166 | 360 | Keep active tabs visible and split controls accessible on mobile |
| `origin/work/dots/a22-project-compile-sdk` | `307f66851a112d36aade41bee2aebc142c1019c8` | 166 | 365 | Persist verified per-project compile SDK and protect fresh Run receipts |
| `origin/work/dots/a33-a25-draft-run-composite` | `7f189f6646144ed6fdc89ca8f32f0e98765a0cf8` | 166 | 355 | Recover private UUID drafts and run exact current build through shared emulator |
| `origin/work/dots/a33-legacy-reload-gate` | `e979b41d177adf0667b746e74b531ef7673a8c36` | 166 | 356 | Exercise explicit draft recovery before legacy reload tree and PNG assertions |
| `origin/work/dots/a35-presence-frame-regression` | `1c69ff21038141544564e84d5c11f00026d29ebe` | 166 | 358 | Restore canonical frame reorder compatibility and enforce safe cooperative UUID writer presence |
| `origin/work/dots/a35-reentrant-capture-lease` | `a011f0d7ea36455ae0118cdda6f152fc797c11c4` | 166 | 359 | Avoid reentrant project capture deadlock with scoped presence lease |
| `origin/work/dots/a42-palette-selection-reopen` | `bb82c9032a041905e59e185a1c74bae5a9158681` | 166 | 352 | Preserve inspector selection on reopen and support nested container palette |
| `origin/work/dots/a44-studio-spacing-adapter` | `80b3757857f70e5015dbfc0ff61e95491b184c3f` | 166 | 354 | Expose canonical dimension references and safe spacing axes in Studio inspector |
| `origin/work/dots/a45-a8-reorder-watchdog` | `35d5d8b3fd5779ff4e029320cafbffc771011311` | 166 | 357 | Pin verified canonical XML reordering and diagnose individual browser gates |
| `origin/work/dots/a52-declaration-tablet-fix` | `82dcfd2efbc7dac6d9bb9aa1536238510c1751f8` | 166 | 364 | Navigate resource declarations and fix coalesced tablet viewport resize |
| `origin/work/dots/a52-java-declaration` | `0a7680d814a78b990c5bea58c91d30a15f5bf029` | 166 | 367 | feat(studio): navigate known Java declarations in workspace snapshots |
| `origin/work/dots/a8-final-hidden-idempotence` | `d2ca17b34123b441d37ff9c295d560f6377de4f3` | 166 | 366 | Avoid remaining redundant hidden writes in closed image inspector |
| `origin/work/dots/a8-inspector-idempotence` | `f6116662f3d396379e5a1bd43cc08d45788b90b6` | 166 | 362 | Avoid redundant closed inspector DOM writes during tab switches |
| `origin/work/dots/final-20261224-studio-sdk-completion` | `e9ec6c3168a5990458fd19c88dba76d163e04acf` | 166 | 367 | WIP: archive exact Studio SDK completion and declaration-navigation patch for handoff |
| `origin/work/dots/final-20261224-studio-source` | `9a6bc513566670e226fe5729c23e89626d031685` | 166 | 367 | WIP: preserve exact Studio Java declaration and revision-aware SDK completion candidate |
| `origin/work/dots/g01-home-history-direction` | `958a05ac9a76f15ea0cf846d89863536051b02b7` | 166 | 353 | Preserve selection direction through history and navigate Home in the same tab |
| `origin/work/local/A2.1-b-build-run` | `b8d654c5a18ac2e66adb27995e6e82c4b1223c3a` | 166 | 104 | A2.1-b: releer la pestaña activa en cada vuelta del guardado |
| `origin/work/local/A2.1-build-host` | `d364e3a9c1850239fe57e6b7fec14a34059f8659` | 166 | 95 | A2.1-a: atender la revisión adversarial del contrato de build |
| `origin/work/local/A2.1-c-ejecucion` | `2680d89bb0c45294458886f5b3c328d5ab517791` | 166 | 116 | A2.1: limpiar contraseña release en toda salida de compilarCon |
| `origin/work/local/A2.2-a-catalogo-sdk` | `da05915f22a2e4a8a0beda76bcc3a7b355fb20ef` | 166 | 129 | A2.2-a: revisiones honestas, licencia sin conclusión y pruebas de duplicados |
| `origin/work/local/A2.2-b-inventario-sdk` | `491cc6b6d80e6d0b7a4a71d988570504c7b6643a` | 166 | 135 | Merge remote-tracking branch 'origin/integration/studio-evolution' into work/local/A2.2-b-inventario-sdk |
| `origin/work/local/A2.2-c-captura-sdk` | `0da70e7eb23b75cce16c792d38930f86bc36cf71` | 166 | 137 | Merge remote-tracking branch 'origin/work/local/A2.2-b-inventario-sdk' into work/local/A2.2-c-captura-sdk |
| `origin/work/local/A2.2-d-opfs-seleccion` | `61e99fe8d6866d04f807e686caad091d206d0666` | 166 | 153 | A2.2-d: refrescar el JAR desde disco antes de verificar bajo lock |
| `origin/work/local/A2.2-e-migracion-opfs` | `59fd84dfc641f7b85df7fc4443f97373f334f915` | 166 | 164 | Merge remote-tracking branch 'origin/work/local/A2.2-d-opfs-seleccion' into work/local/A2.2-e-migracion-opfs |
| `origin/work/local/A2.3-b-gestor-ui` | `5b32f9b1af3722e56f55f5d77267196f70423617` | 166 | 159 | A2.3-b: importar JAR por descriptor exacto a ruta canónica y no prometer build con copia solo canónica |
| `origin/work/local/A2.3-c-sdk-canonico-build` | `64451370e0088edc076d7572e16269dfa85d2656` | 166 | 168 | A2.3-c: recibo de selección coherente con la escritura propia |
| `origin/work/local/A2.3-gestor-sdk` | `3bc68d3b2787984197a8adff04c3cb6950767e9c` | 166 | 145 | A2.3-a: congelar instantánea de archivos y afinar estado inválido/preflight |
| `origin/work/local/A2.4-a-destinos` | `dd7be771be3a0d314f121426cd9f6c2ac6077b94` | 166 | 124 | Merge branch 'work/local/A2.1-c-ejecucion' into work/local/A2.4-a-destinos |
| `origin/work/local/A3.1-project-store` | `49c690fd3f92411e7905f092846e8a4a84ee4e9f` | 166 | 139 | A3.1: rechazar raíz heredada legacy y cubrir traversal/actualización |
| `origin/work/local/A3.2-migracion-legacy` | `1326eeaae884e3d3d271ec192f08baf6b103908e` | 166 | 162 | Merge remote-tracking branch 'origin/integration/studio-evolution' into work/local/A3.2-migracion-legacy |
| `origin/work/local/A3.3-b-adaptador` | `847f928b616efb89eef24a592c98fc9084460e63` | 166 | 176 | A3.3-b: revalidar conflicto bajo candado antes y después de escribir |
| `origin/work/local/A3.3-c-editor` | `b4eb60003d159ab4e716d80a862d95564293b0c4` | 166 | 164 | A3.3-c: cerrarTodo falla si queda documento abierto y neutraliza temporizador al cancelar |
| `origin/work/local/A3.3-c2-editor-ui` | `e526b6768b5967c8bd625adab8bea606bfd491e2` | 166 | 165 | A3.3-c2: conectar lectura, BOM y cierre del editor al DocumentStore |
| `origin/work/local/A3.3-c3-conflictos-guardado` | `c595ce49363abd8e5409b30980d8f4c1b812220b` | 166 | 167 | A3.3-c3: actualizar comentarios de cabecera al contrato c3 |
| `origin/work/local/A3.3-document-store` | `cfa52b4173c227fa7b85c331ef4b0cad0de548e4` | 166 | 169 | A3.3-a: conservar autosave pendiente al salir por cota de vaciado |
| `origin/work/local/A3.3-opfs-reemplazo` | `f4d7fd80b02ce459c317c14029bfdc65c0114b1d` | 166 | 166 | fs-fragmento: O_CREAT/O_EXCL sobre OPFS, rename(a,a) y rollback sin tocar destinos no respaldados |

### Emulador

| remote ref | full tip SHA | ahead | behind | tip subject |
|---|---|---:|---:|---|
| `origin` | `b7854d6ad010518676e42f0090914c53eba89fda` | 537 | 0 | feat(emulador): seis familias ausentes sobre el pin canónico |
| `origin/chatgpt/android-reference-fdroid` | `38110aca1a638f8e06d15e12fe37927d5cae53fc` | 534 | 0 | test(reference): capture and dismiss F-Droid notification prompt, verify in-app navigation |
| `origin/chatgpt/android-reference-godot` | `3e39f7a2c574ed7adb94b6f4021172068742aa17` | 529 | 0 | test(reference): verify exact New Game control and adapt Android timeouts for software emulation |
| `origin/chatgpt/dalvik-d2128-opfs-gate` | `c50bf3fcd8cec0056e4e89f015e15349311d2240` | 317 | 0 | ci: verify base blob identities and normalize historical ZIP mode bits before exact tree gate |
| `origin/chatgpt/dalvik-development` | `971ddb3d9e91ee1435c592462d811ed9f21d6cd8` | 326 | 0 | D21.7b: captured RecyclerView gestures and real adapter rebinding |
| `origin/chatgpt/dalvik-sqlite-wasm-acquire-d2115` | `4816a1502a0f40ddfde3f545aac7702283038d82` | 319 | 0 | ci: restore omitted historical diagnostic file before exact manifest verification |
| `origin/chatgpt/native-development` | `994b1ed570665b6f30d0649925182ba1c48cb35f` | 341 | 0 | N9: preserve explicit JNI trace outside capped UI warnings |
| `origin/codex/emulador-audit` | `b3456a93d93017c60fc581d5456fe18ab90e57a6` | 367 | 0 | test(emulator): assert Bionic dlclose unloads plugin |
| `origin/emulador-modulo` | `b7854d6ad010518676e42f0090914c53eba89fda` | 537 | 0 | feat(emulador): seis familias ausentes sobre el pin canónico |
| `origin/fix/apkshare-firefox-bridge` | `d6a76e475f2ba6f158d88c7a1477b2164e6d0ad4` | 0 | 1 | fix: expose AdapterView row click targets |
| `origin/fix/checked-exception-preview-test` | `7d0e0585c6fe537aad9c7701b4d069c32e3059d8` | 3 | 0 | test(preview): separate checked exception controls |
| `origin/fix/hotswap-class-reindex-test` | `ce98e12b63ee800181e570ad4c4c889ee5bf546a` | 2 | 0 | test(preview): verify full-class swap after method reindex |
| `origin/fix/installed-apps-package-manager` | `76acb21b7839ad1dc692ac43181f8c351b6e51f9` | 1 | 0 | fix(preview): align PackageManager inventory lookups |
| `origin/fix/register-before-preview-2026-12-30` | `9c8ddb79b743d34e126188f4f7244f9f50850829` | 0 | 0 | Registra metadata APK antes del emulador |
| `origin/github-pages-preview` | `8d697f46c0206b9cafa30b46dc7da16f65096328` | 15 | 90 | [deploy-pages] Publicar la barra estable y el margen del buscador Android |
| `origin/integracion-apkc-emulador` | `6d7b6269b1b624a46d89f383ce590436468b9619` | 15 | 0 | Integrate Dalvik, Native ARM64 and Java SE emulator branches |
| `origin/integrar-interprete` | `2bb7f77d4a8157b11eebac29b93077af1dbbf3f6` | 485 | 0 | feat(preview): getAdapter entrega el adaptador real y aviso de nativos no ejecutados |
| `origin/java-se-jar-intake-compat-lab` | `e832e2a5f0a6d0b06a1954e3e88d0efa9dc772b7` | 310 | 0 | Admit bounded localized resources and empty JAR class paths |
| `origin/java-se-preview` | `8d2d106d2fd688b15fa451ac754a4127d9808c25` | 61 | 27 | Inventariar avisos Debian preservando los discos Java existentes |
| `origin/java-terminal-lab` | `15e19865059ac09e3ef0465107a75fb27f505352` | 314 | 0 | Build and verify one guest disk for Swing and the native Java terminal |
| `origin/recarga-android-compartida` | `26769ab01c667f57f3725a6fc4a3096e0e88d54b` | 15 | 26 | Recargar recursos en el panel compartido sin ceder la sesión |
| `origin/renderer-android-compartido` | `1d187889f971f99996522f22e5b3fe434a70ede1` | 15 | 26 | Conservar medición de texto de Studio en el pintor Android común |
| `origin/shared-android-session-preview` | `ef1db114acd5a074d3c024446ce85ee3bbd7d86c` | 15 | 18 | Montar y probar una superficie Android compartida sin iframe |
| `origin/studio-android-back-preview` | `35db98939ac8dca092eddfc8a6335a2b5a1f3b72` | 15 | 1 | Dispatch Android Back to the current activity and support ordered finish |
| `origin/studio-exact-method-engine-preview` | `c1e894ae5ed4cd575c299b92f40afdce51a3d246` | 15 | 2 | Add isolated exact own-app method operation on the Studio-pinned engine |
| `origin/work/apkc-compose-string-split-integration` | `278f4c91398afff3f51e0bfd5e7348d827230359` | 4 | 0 | fix: reverse modeled Kotlin navigation back stack |
| `origin/work/compose-navigation-gate` | `d856a5c55d32cb0bebe81cd6a3f6b907104649d9` | 13 | 0 | Fix Compose DEX collection and boxed integer handling |
| `origin/work/dalvik-string-split-java` | `42c99bfec9185483e413f22536c8c2c634b8a0a0` | 11 | 0 | docs(dalvik): record D8 CI evidence |
| `origin/work/dots/A43-caret-no-destructivo` | `bde8bffcbc565559411b6d6b3fc5cc33e094a2a1` | 15 | 94 | Conserva el texto y posiciona el cursor al tocar EditText |
| `origin/work/dots/A43-diagnostico-canonico` | `c40a2daf9d41e86caac61203d340740e529f2900` | 15 | 92 | Expone las limitaciones desde el módulo Android canónico |
| `origin/work/dots/A43-diagnostico-compartido` | `9eaec17bcb4cd74b2adeb43fd4bd9d500288fdc1` | 15 | 93 | Comparte el diagnóstico Android entre superficies |
| `origin/work/dots/A43-diagnostico-modelo` | `0b852d7b54e940c2aab76f1d90ef7876824cf423` | 15 | 92 | Mostrar limitaciones tipadas de la sesión Android junto al visor |
| `origin/work/dots/A43-dialogo-invitado` | `438376d8704934bdfc2ddd4e6a0c6bdec131ce82` | 15 | 91 | Cubrir Search y el descarte de diálogo invitado sin parpadeo |
| `origin/work/dots/A43-edittext-hint-ci` | `9244df8e9a4753cc3343275c0ff9290558244f69` | 15 | 126 | CI aislado: color de pista y regresiones de geometría |
| `origin/work/dots/A43-etiquetas-canonicas` | `29afc28c5929a8c005cc6bbcd411c3cae35fc643` | 15 | 93 | Publica la etiqueta de aplicación desde el preview canónico |
| `origin/work/dots/A43-etiquetas-instaladas` | `6518f6b6936a9da81227b8ffefa3890dee22ca6e` | 15 | 94 | Resuelve etiquetas de aplicación en la biblioteca Android |
| `origin/work/dots/A43-frame-gravity-ci` | `ef2f619d3339c8971f99dbdda82060c5354f4214` | 15 | 115 | CI aislado sólo geometría: elimina cargador de artefacto Pages y job deploy |
| `origin/work/dots/A43-gesto-boton-primario` | `2dabc27404adf96152fa298b33502f7015136163` | 15 | 95 | Distingue el botón principal de los clics auxiliares Android |
| `origin/work/dots/A43-layout-ci` | `4288f9f07ad514539db6829c09edf30dd6bc9b49` | 15 | 108 | CI: conserva literalmente el patrón de la prueba del modelo de diseño |
| `origin/work/dots/A43-minimos-ci` | `4cffb5c0c4b279a6a4f023f1f9d40122eca3996c` | 15 | 111 | CI: mínimos sugeridos y techo de medida, sin despliegue |
| `origin/work/dots/A43-relative-ci` | `cb19953e689d9e07c3fb1fd7e335547cbb307e13` | 15 | 108 | CI sin despliegue: valida RelativeLayout inferior y espaciado |
| `origin/work/dots/A43-textview-gravity-ci` | `c8d1539526f2ada7611c2fc586ac483b37eebad7` | 15 | 118 | CI aislado: comprobar alineación real y regresiones de campo |
| `origin/work/dots/A43-textview-vertical-ci` | `b1e85d6c2b12739dfdd84ae65502ec70935db7a3` | 15 | 121 | CI aislado: geometría vertical TextView y regresiones |
| `origin/work/dots/A43-weight-ci` | `ba23b7ca23ece3e048569b93f2216e1e84c2fa93` | 15 | 110 | CI: verifica geometría de GONE/INVISIBLE y perfiles previos sin deploy |
| `origin/work/dots/A44-canonical-inspector-text-ci` | `0c6034706068ec6e8593a3920dc73c02553aaad8` | 15 | 151 | ci: verify canonical text inspector property and style precedence |
| `origin/work/dots/A44-espaciado-canonico` | `75e41f9672f2a99d072bc617a0d5b2ab95427b5d` | 15 | 91 | Verificar espaciado con espacios de nombres y píxeles reales |
| `origin/work/dots/A61-dialogo-guardado` | `a7a3e516498b21d56c89f6ab7ec042a98e49c401` | 15 | 98 | A6.1 Comparte acciones de diálogo Android y captura modal |
| `origin/work/dots/A61-edittext-guardado` | `1fcd9544126502f0a3c63c4dc4ede61a9a8c4241` | 15 | 97 | A6.1 EditText nativo y autorizado en superficie Android compartida |
| `origin/work/dots/A61-paridad-ci` | `fbaa3770636066065170ded6253771c3661a5158` | 15 | 101 | A6.1 Validación standalone no desplegable |
| `origin/work/dots/A61-paridad-standalone` | `cf2290f55d454715c76bdeb7405b061d515554f8` | 15 | 100 | A6.1 Diálogo y EditText compartidos en host Emulator |
| `origin/work/dots/A61-scroll-guardado` | `e7b0af8c6a44808a2566d8d4c23a3f697bc86354` | 15 | 99 | A6.1 Desplazamiento compartido y selección de filas registradas |
| `origin/work/dots/A62-config-ci` | `98b03b4079d6f76c09779632d6a23624b99dd885` | 15 | 104 | A6.2 CI experimental de medidas invitadas sin despliegue |
| `origin/work/dots/A62-config-compact` | `3e743acdf1095c9c7f12943831ec499a39fed94f` | 15 | 104 | A6.2 Recupera área táctil con selector locale plegable |
| `origin/work/dots/A62-config-compact-ci` | `7adfa11b11d02e97936f38578d812ad7fe814825` | 15 | 105 | A6.2 CI conjunta de locale, marco y medida sin despliegue |
| `origin/work/dots/A62-config-dp` | `35518c67ea3d166479820c1b4fe739afd1e5b833` | 15 | 103 | A6.2 Perfil experimental mdpi de medida y configuración invitada |
| `origin/work/dots/A62-edittext-padding-ci` | `3bab46ffb3bc3331d8001512ceeb5d4304d34ed1` | 15 | 117 | CI aislado: medir posición real del EditText en Chromium |
| `origin/work/dots/A62-font-raster-diagnostic` | `0ae50b23d0f3acedc32b87f16bfd22aa472a5828` | 15 | 140 | CI only: collect synthetic cross-host text raster trace without weakening strict check |
| `origin/work/dots/A62-java-input-order-ci` | `96117ab4d2d86b735189070501b83f084a32b4eb` | 15 | 124 | CI aislado: orden de eventos X11 y regresiones de ventana |
| `origin/work/dots/A62-java-window-partial-ci` | `8077e8d7e58467cbb4f81f9ae2bd9c14c5aa1ac5` | 15 | 123 | CI aislado: rechazar capturas X11 obsoletas y verificar componentes |
| `origin/work/dots/A62-locale` | `6397213d95d3f906d7680218cf015eaa9ef4a3fe` | 15 | 102 | A6.2 Idioma de recursos invitado por reinicio explícito |
| `origin/work/dots/A62-locale-ci` | `529af491de59efa8d4aced9098b1426f84443b22` | 15 | 103 | A6.2 Validación de locale no desplegable |
| `origin/work/dots/A62-marco-ci` | `7414002eba42b30968fb117aa84149b10b8804a4` | 15 | 102 | A6.2 Gate CI no desplegable de marco visual |
| `origin/work/dots/A62-marco-visual` | `cbe8ef280a2340a1b2963ce1c57003324a2963c7` | 15 | 101 | A6.2 Marco visual compartido sin alterar resolución invitada |
| `origin/work/dots/A62-perfil-ci` | `d16c7961c37c00199511acc4f4a1e5fe6427eef1` | 15 | 109 | CI sin despliegue: preflight de perfil invitado en escritorio y táctil |
| `origin/work/dots/A62-rtl-kitty-ci` | `195a64b4c3c7887dd303fcffee73e980e4592ac3` | 15 | 130 | CI aislada: manifiesto RTL y teclado Kitty exactos |
| `origin/work/dots/A62-rtl-manifest` | `bf19e4411ec6f1f5487155e2e45a9c09c9299a2c` | 15 | 128 | Diseño: determinar soporte RTL directamente desde manifiesto fuente |
| `origin/work/dots/A62-rtl-margin-java-wheel` | `73e175fc08f6ecbe6bd8863dd77bef8fff7621c1` | 15 | 131 | Emulator: márgenes RTL relativos y rueda X11 invitada negociada |
| `origin/work/dots/A62-rtl-margin-java-wheel-ci` | `0d79a0e6d06c8c22b88f803354a9ff05a23ffb76` | 15 | 132 | CI aislada: margen relativo AXML y rueda invitada con dispositivo simulado |
| `origin/work/dots/A62-rtl-margin-java-wheel-ci-fixed` | `e7f2d3f5f512f4d7092c9a7bf0939e6a60b2a968` | 15 | 132 | CI aislada corregida: ruta exacta margen relativo y rueda invitada |
| `origin/work/dots/A62-rtl-margin-java-wheel-ci-verified` | `02d04a4a4339983dbb71de3d979a8e8c0229d2c0` | 15 | 132 | CI aislada: compilar todas las fuentes del harness de rueda, sin ejecutar invitado |
| `origin/work/dots/A62-rtl-padding-kitty-celdas` | `a9ae32cda27d8c77371295e59ebd9b0d8fbd6bb1` | 15 | 130 | Emulator: padding relativo declarado y colocación Kitty por celdas con límites de panel |
| `origin/work/dots/A62-rtl-padding-kitty-celdas-ci` | `1ea5f7fffc6510530bd927f4d33e499af3c714c0` | 15 | 131 | CI aislada: padding relativo y Kitty por celdas |
| `origin/work/dots/A62-rtl-row-inspector-java-editing` | `e97ce676d2b772ce691f5796a0bbabaa33a72946` | 15 | 132 | Emulator: filas RTL, inspector relativo y controles de edición del invitado |
| `origin/work/dots/A62-rtl-row-inspector-java-editing-ci` | `247d538b4ff6bc30a4d229616566ca91cdd14c4b` | 15 | 133 | CI aislada: filas AXML RTL, inspector y teclas de edición Java |
| `origin/work/dots/A62-shared-harness-ci` | `0b8548234886f5be841ffd2c126bcabec734cf70` | 15 | 120 | CI aislado: contratos compartidos de sesión y controlador |
| `origin/work/dots/A62-style-checkbox-canonical` | `3897a919b6d7e418c118e47f0065a66b5f948ea6` | 15 | 133 | A62: canonical style geometry and Java SE checkbox interaction |
| `origin/work/dots/A62-style-checkbox-ci` | `58c97b80ada4b1391dfed5d703f06d846bd19210` | 15 | 134 | CI: validate canonical style geometry and Java checkbox without deployment |
| `origin/work/dots/A62-style-layoutparams-canonical` | `5660cbe6c5f62269e6a0464751563be17b585487` | 15 | 136 | A62: source-proven style layout dimensions and weight |
| `origin/work/dots/A62-style-layoutparams-ci` | `604d7c259358d63992387c0050191ce57f1f52fe` | 15 | 137 | CI: compare AAPT2 LayoutParams geometry to shared Android Design |
| `origin/work/dots/A62-style-text-raster-ci` | `32d064ecd2717ac8d41976219dcc556852407403` | 15 | 140 | CI: strict text pixel parity with all previous Emulator gates |
| `origin/work/dots/A62-style-text-raster-recovery` | `926b778a439253d07f15bb4f28f8541ea8eb9463` | 15 | 139 | Fix shared label clipping for measured and compiled text models |
| `origin/work/dots/A62-style-text-slider-ci` | `6e321742a87b0b0ce340ca8bc986d5e02b0d5fd3` | 15 | 139 | CI: retain canonical gates and add actual Swing/X11 and Android text style fixtures |
| `origin/work/dots/A62-style-text-slider-recovery` | `016fae6a0d8c09839bcf037787876362152ee2c1` | 15 | 138 | Java Preview private X11 JSlider and Android source-proven style text fixtures |
| `origin/work/dots/A62-terminal-cursor-color-canonical` | `b13e1e8c989b8dd4ae8724ed4874720b6773347f` | 15 | 135 | A62: virtual session cursor color set query reset |
| `origin/work/dots/A62-terminal-cursor-color-ci` | `aa27483b11f27403f987926e7dc4311c346850d7` | 15 | 136 | CI: test virtual cursor colors with native terminfo and Chromium |
| `origin/work/dots/A62-terminal-default-colors-ci` | `dbe1cf75d329d220c99ae63f74337af4bf9b1f0b` | 15 | 125 | CI aislado: colores virtuales predeterminados e indexados |
| `origin/work/dots/A62-terminal-emoji-canonical` | `d6c36b223d365f6437b4c839a5733c24c2f0dde4` | 15 | 134 | A62: bounded two-cell Unicode emoji clusters in terminal |
| `origin/work/dots/A62-terminal-emoji-ci` | `1d2ef7fca8175496d638a4b5b717210e0008c172` | 15 | 135 | CI: validate terminal emoji clusters with native fixture and Chromium |
| `origin/work/dots/A62-terminal-horizontal-margins-ci` | `49c4c94a59992afe28811a7776695141c3ce0d29` | 15 | 116 | CI aislado: verificar terminal Java escritorio y táctil, sin desplegar |
| `origin/work/dots/A62-terminal-kitty` | `2c191fae0e41c74aeea059a09e2ea5788e5919ba` | 15 | 129 | Java terminal: negociación Kitty explícita para desambiguación de teclas |
| `origin/work/dots/A62-terminal-osc-palette-ci` | `76a0ad62fff55c129fd610266c25263639c94339` | 15 | 122 | CI aislado: verificar paleta virtual y terminal completa |
| `origin/work/dots/A62-terminal-reverse-wrap` | `a5a6f1d21984f4d58589b682d8edade98f353897` | 15 | 126 | Java SE terminal: retroceso acotado entre líneas envueltas |
| `origin/work/dots/A62-terminal-reverse-wrap-ci` | `2ae6907b0316d243059249a9d586545c0ac7d2fc` | 15 | 127 | CI aislada: comprobar terminal reverse-wrap sin despliegue |
| `origin/work/dots/A62-terminal-vt52-ci` | `3d6f6ae6f17145b019380660a71ce08c2757810e` | 15 | 119 | CI aislado: comprobar terminal VT52 y regresiones de Chromium |
| `origin/work/dots/A62-text-bearing-terminal` | `c4547bb61b6a0a2c86583e396b2e9403490d7648` | 15 | 141 | Android shared painter: measure actual font left bearing on both view models |
| `origin/work/dots/A62-text-bearing-terminal-ci` | `cbbb843dc3a988f5285caf74107f25f600dc8b43` | 15 | 142 | CI: strict raster parity and full terminal classic/SGR regression |
| `origin/work/dots/A62-text-rtl` | `1a8661a748115494c0efedefd4d6c11090c6f184` | 15 | 127 | Android: alinear texto según dirección declarada de vista y párrafo |
| `origin/work/dots/A62-text-rtl-ci` | `2188922cb7ca1a11b661a1ec7185151657850a4d` | 15 | 128 | CI aislada de dirección de texto con AXML real |
| `origin/work/dots/A62-variantes-ci` | `0f772103b93c59876b41c2b5877211747e978847` | 15 | 106 | A6.2 CI de selección experimental de recursos sin despliegue |
| `origin/work/dots/A62-variantes-pantalla` | `a6e05d515ad20da5629b07334262e7dd7efde263` | 15 | 105 | A6.2 Selección experimental de recursos por perfil de pantalla |
| `origin/work/dots/A63-registro-invitado` | `bfb1e656c1fdefd10cd5d5dca9e9adddd2b0a9b6` | 15 | 96 | A6 registro invitado filtrable y apertura explícita de referencia |
| `origin/work/dots/JAVA-deccara-ci` | `46e5ff87671a126439cf221b4f1136f49fc7816c` | 15 | 113 | CI aislado: Java desktop y terminal DEC, sin publicación |
| `origin/work/dots/JAVA-xtgettcap-ci` | `8c43c66ef3c0ba11da42427df1d276b52ec9b3b0` | 15 | 114 | CI aislado: terminfo virtual y consulta XTGETTCAP con oráculos locales |
| `origin/work/dots/a44-spacing-axis` | `caf9e6f2fb431bd5315feca0b208ede8561be751` | 15 | 152 | Allow safe local dimension references and axis spacing in designer |
| `origin/work/dots/a44-spacing-axis-ci` | `d1f81257830d2fd3128640e15b662103ae768902` | 15 | 153 | CI: verify axis spacing and preserve Emulator regression gates |
| `origin/work/dots/a45-emulator-combined` | `d074710bd81b033d6ead319051222dd81cfa608a` | 15 | 154 | Combine verified X11 list and lossless XML sibling reordering |
| `origin/work/dots/a45-emulator-combined-ci` | `ec2fbf87b6457e76195d484d8da8fd6a7be3cf69` | 15 | 155 | CI: validate combined spacing, reordering and X11 list gates |
| `origin/work/dots/a45-frame-reorder-regression` | `f0ded02c48c42b36b451e30a26c9b0c0dd78d4ee` | 15 | 155 | Preserve canonical reorder support for modeled frame containers |
| `origin/work/dots/a45-frame-reorder-regression-ci` | `443af02864245411121aebee2c32323e20f355e5` | 15 | 156 | CI: retain canonical frame reorder and all prior regressions |
| `origin/work/dots/a45-xml-reorder` | `c79fb310b7710d376a683be33ee8838f6634b927` | 15 | 153 | Reorder complete sibling XML spans without modifying surrounding bytes |
| `origin/work/dots/a45-xml-reorder-ci` | `67e36f180f25b5d158fb2497eb77a5aa98e3f936` | 15 | 154 | CI: retain exact layout and emulator regressions with XML reorder |
| `origin/work/dots/a6-doubletap-harness` | `e6a56d56931fd03e2a472a1ccfb5cb66d998c450` | 15 | 157 | Make trusted mobile double-tap regression timing deterministic |
| `origin/work/dots/a6-doubletap-harness-ci` | `3ab59c78a161b9dc93eacd3241f7d0ed9f2f4264` | 15 | 158 | Run unchanged Emulator regressions with reliable trusted double-tap fixture |
| `origin/work/dots/a6-shared-edittext-hint` | `ab8b0595c7df7ddf28e484244625028cf181856f` | 15 | 159 | fix(android): apply resolved EditText hint to shared host |
| `origin/work/dots/a6-shared-edittext-hint-ci` | `ea7800893e88939569f03bda29bc55e0dab8f390` | 15 | 160 | ci: verify shared theme on desktop and touch without deployment |
| `origin/work/dots/a6-terminal-host-focus` | `50ec6703fb77f1e23ac7fadb537801e1b0078334` | 15 | 156 | Return terminal release shortcut focus to accessible host controls |
| `origin/work/dots/a6-terminal-host-focus-ci` | `a2331ce340ef2981ae387470604a874f902b39ee` | 15 | 157 | Run full historical Emulator gates with terminal host focus regression |
| `origin/work/dots/java-jlist-x11-composite` | `20ac02c85a133ac45e2d740231ab9833122b0629` | 15 | 153 | Support bounded JList interactions in private X11 compositor |
| `origin/work/dots/java-jlist-x11-composite-ci` | `4a256e5fb9f37aa49db65af62ef56d005d4dc5e1` | 15 | 154 | CI: exercise private X11 JList and unchanged general X11 gates |
| `origin/work/dots/java-modified-utf8-ci` | `fcb847a6f88675e2cf1244270601bf6dbbfb0c56` | 15 | 150 | ci: verify Java modified UTF-8 strings and Unicode combo with real JDK |
| `origin/work/dots/java-preview-textfield` | `186cc26586eb84724b4742c7f193048d5098bf57` | 15 | 143 | Java Preview: bounded JTextField editing, Enter, rollback and verified browser controls |
| `origin/work/dots/java-preview-textfield-ci` | `65e75030b009de7fb8905c67c81e239fc412a3e7` | 15 | 144 | CI: add real JTextField oracle and native/WASM profiles without removing previous gates |
| `origin/work/dots/java-preview-x11-textfield-utf8-mouse` | `bd8a845c0e1cf75e788895fea7675469b8d7f2cf` | 15 | 144 | Private X11 UTF-8 field bridge and negotiated terminal UTF-8 mouse |
| `origin/work/dots/java-preview-x11-textfield-utf8-mouse-ci` | `4f64cae87a8861be5d622f3e6deb89ce7c0872ad` | 15 | 145 | CI: exact X11 field input and Prompt Toolkit UTF-8 mouse oracle, retain full existing gates |
| `origin/work/dots/java-slider-recovery` | `d7d4d708a05b69e18ecf46da7dfbf871ab9e8ede` | 15 | 137 | Java Preview: general bounded JSlider with transactional ChangeListener; verified OpenJDK, Go and Chromium |
| `origin/work/dots/java-swing-combo-ci` | `09c0a67cab33f568ce30d128d7914ad3c25a6a9e` | 15 | 147 | ci: gate Swing JComboBox with OpenJDK and both real browser profiles |
| `origin/work/dots/java-swing-combo-x11-ci` | `aad7621583a31e4e6e66d239bd8992be2253c77f` | 15 | 148 | ci: gate actual private X11 combo focus and literal profile boundary |
| `origin/work/dots/java-swing-jlist-ci` | `4ea556d2e8b9b904ef1a4e47f194012744eeb6f9` | 15 | 152 | ci: gate bounded JList selections, arrays and real browser |
| `origin/work/dots/java-terminal-classic-mouse-recovery` | `00efaa2aa1c3f9613d7223387f729aa85cde1b42` | 15 | 140 | Terminal: implement bounded classic ncurses mouse and opt-in protocol regression |
| `origin/work/dots/java-terminal-mouse-geometry` | `d4aa9fd2133096b8c412e7972bfff53a10f93d9a` | 15 | 146 | ci: verify full Java GUI and terminal gates with stable viewport geometry |
| `origin/work/dots/java-terminal-screen-flash` | `1745ff887e68698892c710283ed02bf34017a830` | 15 | 142 | Terminal: honor Screen visual bell as bounded non-flashing notice |
| `origin/work/dots/java-terminal-screen-flash-ci` | `7428490f90e8b8c32e1ff672732c8aa998bc033d` | 15 | 143 | CI: full canonical regression including actual GNU Screen visual bell |
| `origin/work/dots/pages-java-intro-fix` | `49d24452dc06b31e1bddccb633bc508f3194744e` | 15 | 158 | fix(pages): align Java intro adaptation with supported controls |
| `origin/work/dots/pages-java-intro-fix-ci` | `9af1d1d153a78858058bc7f688be9ffc87a49f22` | 15 | 159 | ci: verify exact Pages build without publishing |
| `origin/work/dots/preview-canonical-golden-ci` | `e38e65f5366098cb4e0b5e647caa10b7ea808aa9` | 15 | 149 | ci: verify strict canonical non-Compose golden and manifest metadata |
| `origin/work/dots/preview-canonical-golden-ci-fixed` | `d5e9812654e0e9839a825f862a21c4947f026f76` | 15 | 149 | ci: fix workflow literal and verify canonical non-Compose golden |

## Explicit share-feature retention map

The two share commits remain reachable from these retained branches, which are the safest historical source refs for a selective port. They are not descendants of the current qualified lifecycle pins:

| Repo | feature commit | retained branch tip(s) containing it | role |
|---|---|---|---|
| Studio | `4ca1bca6911ef3da9ce0840f242aa2b3bb5d177c` | `origin/github-pages-preview` `38c8903a59ef60a00858956e0a594d505005acff`; `origin/integration/studio-evolution` `d2ca17b34123b441d37ff9c295d560f6377de4f3`; `origin/work/dots/A61-menu-compartido` `614c69d2ead5815485cb21087cd28ffb1120732d`; `origin/work/dots/A61-dialogo-guardado` `bbe1fd2afcfa91b64c2e43ca6c54e5305bf689a7`; `origin/work/dots/A61-edittext-guardado` `e622200c33cdca0983f24097a72cc74cb6fccf96`; `origin/work/dots/A61-scroll-guardado` `9ed34d69f681bc2f24009d20661637415e76835d` | Studio host consent panel and adjacent Android dialog/input work |
| Emulator | `e9daa2018607338ad777634c2dcb249b87396457` | `origin/github-pages-preview` `8d697f46c0206b9cafa30b46dc7da16f65096328`; `origin/work/dots/A61-dialogo-guardado` `a7a3e516498b21d56c89f6ab7ec042a98e49c401`; `origin/work/dots/A61-edittext-guardado` `1fcd9544126502f0a3c63c4dc4ede61a9a8c4241`; `origin/work/dots/A61-paridad-ci` `fbaa3770636066065170ded6253771c3661a5158`; `origin/work/dots/A61-paridad-standalone` `cf2290f55d454715c76bdeb7405b061d515554f8`; `origin/work/dots/A61-scroll-guardado` `e7b0af8c6a44808a2566d8d4c23a3f697bc86354`; `origin/work/dots/A62-shared-harness-ci` `0b8548234886f5be841ffd2c126bcabec734cf70`; `origin/work/dots/a6-shared-edittext-hint` `ab8b0595c7df7ddf28e484244625028cf181856f`; `origin/work/dots/a6-shared-edittext-hint-ci` `ea7800893e88939569f03bda29bc55e0dab8f390` | guest FileProvider/chooser model and shared harness |
| Emulator | `2282ed76b4273c351986b9897f32829db4e90b0e` | same retained Emulator branches listed in the row above | capability-token worker transport and first-party share fixture |

Other clusters remain visible in the exhaustive tip table by branch name/subject: Studio A1 shell/navigation/responsive, A2 SDK manager, A3 project/legacy/DocumentStore migration, A4 design/layout, A6/A61 dialog and input, A62 text/RTL/theme, A63 installed registry; Emulator A43/A44 view geometry, A61 interaction/share, A62 input/RTL/font and later native/Compose lines. This maps families for follow-up; it does not mark branch tips as tested or safe to merge.

## Qualification and promotion

Old Studio/Emulator feature tests ran on their historical source lines only; they do not qualify a current pin. New review checks passed were targeted Emulator row tests, Studio npm tests, and JS syntax. The broad Chromium runner’s 98/0 does not cover dynamic APK UI because the guest build-tools path was missing; no Firefox execution was available. Keep all refs/PRs. Port coherent features selectively, verify on current recursive pins, and update the authorized dev preview only after the actual browser gate passes.
