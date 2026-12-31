# Synthetic historical rendering fixture
This contains only authored Java/XML and an 8×4 synthetic bitmap. Build with the APKC Go compiler/linker and a test-only debug signing key outside this checkout. No built APK or signing key is retained here.

```sh
cd tools/fixtures/visual-history
apkc build -compiler go -linker go -signer go -android-jar /path/to/verified/android-stub-34.jar -sdk-version 34 -codename 14 -keystore /path/to/test-only.keystore
# From Web root:
python3 tools/prueba-renderer-historico-apk-browser.py --site /path/to/assembled/site --apk tools/fixtures/visual-history/build/app.apk
```

The actual unqualified drawable has no density metadata, so this fixture proves the explicit fitCenter property, real bitmap and theme pixels, and live click preservation on an actual compiled APK. The separate prueba-renderer-historico-browser.py tests the exact mdpi distinction (288 pixels explicitly declared versus 32 omitted). The current Go linker did not resolve a drawable-mdpi-only source; do not interpret that negative experiment as an emulator failure or claim complete density qualifier support.
