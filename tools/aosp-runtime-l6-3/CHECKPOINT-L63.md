# APKC AOSP runtime L6.3 — checkpoint 2026-12-11

Branch chatgpt/aosp-runtime-l6-3, baseline L6.2 b072652eab55682b07c6f7f7aaeae2af86b08039. Independent L branch, no edits to N/D/main. Latest implementation commit 9481f2b57f84888d4cef1cedc1131792abeb4f8a.

## Verified
- 29/117 real AOSP candidate DSOs (24.79%), 1 placeholder excluded, 87 unbuilt, 0 release-approved. 5,828,688 bytes. New: libpackagelistparser, libprocessgroup, libappfuse, libusbhost, libdebuggerd_client, libnativehelper. 14/14 objects, 6/6 link, 6/6 actual load/provider checks, 6/6 repeat SHA256. No hardware/JVM functionality claimed.
- CI 48900691211, 48901141228, 48901348619: SDK close 6/6, source close 0/6; hybrid original linker + source DSOs also 0/6, with source providers and no SDK-library fallback. SIGSEGV; debuggerd clone then returns EINVAL. Not proven root cause. Next isolate Bionic and destructors, use minimal reproducer.
- HIDL generator: GDB 48900151197 identified static FQName regex initialization. Function-local static patterns 8790b99; null superType typeChain correction 940c874. CI 48900642647 passes 8/8 generation, invalid name rejected, 21 generated files (4 cpp,17 headers), SHA256 manifest. Host compile 35.99s, peak RSS 308788 KiB. Authentic generated sources, not target DSO success.
- HIDL target: 48900962609 and 48901348610 still fail, transport 4/8 objects, base 0/2. Preinclude atomic did not solve macro collisions in old libc++ memory header (memory_order_seq_cst etc.). No link or IPC validation. Next isolate cutils/trace.h C stdatomic macro pollution and include ordering, retain genuine generated sources.
- N10.3a ffa3ee32fd088fa3717e47c36947d0aa3903abc8: CI 48899942552, 276 tests (Go/WASM each SDK 3/46, zlib AOSP 46/46, source Bionic+zlib 0/46); LD1 opcode 0x0d409161 PC 0x100f3b14. Coordinated via apkc-emulador PR1 comment 7639086374; do not edit N.
- First HIDL diagnostic run 48899803936 failed and artifact upload failed (colon in filenames); later diagnostics archived. 48901348619 additional independent reproducibility run triggered by broad workflow path filter; same result.
- No release approval, no original SDK binaries intentionally packaged, SPDX diagnostic NOASSERTION, license/ABI audit still required. GCC unwinder, Binder IPC, L8/L9 pending. No graphical tests performed.

Evidence: APKC-L63-evidencia.zip, APKC-L63-candidatos.zip, APKC-L63-cobertura-117.csv, APKC-L63-ABI.csv, CHECKPOINT_AOSP_L63.md in shared library. Prioritize HIDL atomic include fix, dlclose isolation, native loader; keep source commits pinned and run independent checks.