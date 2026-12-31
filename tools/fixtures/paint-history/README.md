# Paint history fixture
Source recovered from historical Emulator 62b7fcf. The manifest declares a launcher for the actual browser guest import. No compiled APK or signing keys are included.
Build from this folder with APKC's Go compiler/linker/signer and verified Android API 34 stub, using a test-only keystore outside this checkout. Then run tools/prueba-paint-historico-apk-browser.py with the assembled site and the generated APK. The separate renderer witness tests explicit styles and compatibility of old models at device pixel ratios 1 and 2.
