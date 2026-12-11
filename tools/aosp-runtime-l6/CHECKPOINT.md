# L5.1/L6 checkpoint — 2026-12-11

Base L43 0038106d665c99d9c1db1a89b9e006edc8eeb173 preserved. L5.1 tip 5c23ec0d00f9039cbf567fe66a1e3b16de9cfd83; L6 tested d1e7745280b4ab11fac9ff6e0ae1627925481a93. No main, N, D or production pin changes.

CI 48893872489 N9: Go/WASM each SDK 3/46, AOSP zlib 46/46, AOSP core 0/46 (LD1 lane opcode 0x0d409161, PC 0x100f3b14). N9 engine 994b1ed570665b6f30d0649925182ba1c48cb35f. CI 48894141059 cross-DSO exceptions/rethrow/RTTI/dynamic_cast PASS, overall FAIL because script not yet committed. CI 48894595726 false green XML/PNG original=1 candidate=0 diff=1. Fixed gate and SDK-oracle libstdc++ dependency on L5.1; CI 48895138408 original=0 candidate=0 diff=0, both ELF identical across runners. Port this one script correction to L6 before next run.

CI 48894807222 L6: libbinder 30/31 (IMemory.cpp C stdatomic.h contaminates libc++ memory macros and memory_order type); libhwbinder 10/10, libhidlbase 4/4, libhardware 1/1 strict link and local differential QEMU PASS; 261024, 67736, 6184 bytes respectively. No Binder IPC or HIDL services validated. HIDLbase 144 nominal missing exports; resolve selection and ABI. Authentic generated HIDL base/manager required for transport. 20/117 candidate implementations, 1 placeholder, 96 unbuilt, zero distribution approved. Independent L6 rebuild pending. Fix IMemory.cpp with semantics-preserving patch, record diff, no stubs. L7-L9 not complete.

Full checkpoint, inventory, diagnostic SBOM, sources/scripts and five CI archives saved in /APKC/Documentación, /APKC/Repositorios, /APKC/Pruebas (APKC-L6-evidencia.zip). Coordination PR https://github.com/Leonisaurov/apkc-emulador/pull/1. Preserve branches.
