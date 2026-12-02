# ARM64 ELF/JNI probe

This isolated prototype executes an Android AArch64 `.so` from a real APK with Unicorn. It maps `PT_LOAD`, applies the relocation kinds present in the fixture, supplies a deliberately small Bionic/JNI host surface, calls `JNI_OnLoad`, captures `RegisterNatives`, then invokes the registered `ConicConverter.internalConicToQuadratics` method through the guest `JNIEnv` table. Guest code runs in the CPU emulator; the host process does not `dlopen` the Android library. Unsupported imports and relocations stop the probe.

This is a feasibility tool, not the Studio preview runtime. It does not implement the full Android linker, Bionic, ART, Java objects, or arbitrary native methods. The memory mapper and JNI table cover this fixture only. It proves one real Android ARM64 `.so` load, `JNI_OnLoad`, dynamic native registration, and one float-array JNI call.

## Reproduce with the checked-in Compose APK

```sh
python3 -m pip install --target /tmp/apkc-native/pydeps -r tools/nativeprobe/requirements.txt
unzip -p /workspace/.cache/apkc-env/fixtures/navigation-fixture.apk lib/arm64-v8a/libandroidx.graphics.path.so > /tmp/apkc-native/libandroidx.graphics.path-arm64.so
PYTHONPATH=/tmp/apkc-native/pydeps python3 tools/nativeprobe/run_arm64_jni.py --api 34 --call-conic /tmp/apkc-native/libandroidx.graphics.path-arm64.so
```

Expected: `JNI_OnLoad` returns `0x10006`, registers 8 methods (7 `PathIteratorPreApi34Impl` methods and 1 `ConicConverter` method), and `internalConicToQuadratics` returns 2 with output `[2.0, 3.0, 1.6, 2.4, 0.8, 1.2]` for the fixed input in the probe.
