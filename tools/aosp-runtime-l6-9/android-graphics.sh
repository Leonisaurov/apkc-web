#!/usr/bin/env bash
set -euo pipefail
T=$(realpath "$1"); A=$(realpath "$2"); E=$(realpath "$3")
SDK=${ANDROID_SDK_ROOT:-/usr/local/lib/android/sdk}
export ANDROID_HOME="$SDK" ANDROID_SDK_ROOT="$SDK"
export PATH="$SDK/platform-tools:$PATH"
# Use the precise image acquired and hashed in the previous step, not a newer API.
mkdir -p "$T/image-unpacked" "$T/avd/apkc26.avd" "$T/sdk"
unzip -q "$T/api26/image.zip" -d "$T/image-unpacked"
SYSIMG=$(dirname "$(find "$T/image-unpacked" -name system.img -type f -print -quit)")
test -s "$SYSIMG/system.img"
export ANDROID_AVD_HOME="$T/avd"
cat > "$ANDROID_AVD_HOME/apkc26.ini" <<EOF
avd.ini.encoding=UTF-8
path=$ANDROID_AVD_HOME/apkc26.avd
target=android-26
EOF
cat > "$ANDROID_AVD_HOME/apkc26.avd/config.ini" <<EOF
AvdId=apkc26
avd.ini.displayname=apkc26
avd.ini.encoding=UTF-8
abi.type=arm64-v8a
hw.cpu.arch=arm64
hw.cpu.ncore=4
hw.ramSize=2048
hw.lcd.width=480
hw.lcd.height=800
hw.lcd.density=160
hw.keyboard=yes
hw.gpu.enabled=yes
hw.gpu.mode=swiftshader_indirect
hw.audioInput=no
hw.audioOutput=no
hw.camera.back=none
hw.camera.front=none
disk.dataPartition.size=1073741824
image.sysdir.1=$SYSIMG/
tag.id=default
tag.display=Default
skin.name=480x800
skin.path=_no_skin
showDeviceFrame=no
fastboot.forceColdBoot=yes
EOF
EMU="$SDK/emulator/emulator"
if ! test -x "$EMU"; then (set +o pipefail; yes | "$SDK/cmdline-tools/latest/bin/sdkmanager" --install emulator platform-tools > "$E/sdkmanager.log" 2>&1);fi
test -x "$EMU"
adb start-server
"$EMU" -version >"$E/emulator-current.version" 2>&1 || true
find "$SDK/emulator" -name '*aarch64*' >"$E/emulator-arm64-files.txt" || true
# The current emulator may drop cross-architecture ARM support. Try the API26
# image first, then the documented older official archive if startup rejects it.
start(){
 local exe="$1" log="$2"
 "$exe" -avd apkc26 -sysdir "$SYSIMG" -no-window -no-audio -no-boot-anim -no-snapshot -wipe-data -accel off -gpu swiftshader_indirect -port 5554 >"$log" 2>&1 &
 EPID=$!
}
stop(){ set +e; adb -s emulator-5554 emu kill >/dev/null 2>&1; if [ -n "${EPID:-}" ];then kill "$EPID" 2>/dev/null;wait "$EPID" 2>/dev/null;fi;set -e; }
trap stop EXIT
boot(){
 for i in $(seq 1 180); do
  kill -0 "$EPID" 2>/dev/null||return 1
  if [ "$(timeout 3 adb -s emulator-5554 shell getprop sys.boot_completed 2>/dev/null|tr -d '\r'||true)" = 1 ];then return 0;fi
  sleep 5
 done
 return 1
}
start "$EMU" "$E/emulator-current.log"
if ! boot; then
 stop
 mkdir -p "$T/old-emulator"
 curl -fL --retry 1 --max-time 300 https://dl.google.com/android/repository/emulator-linux_x64-7600983.zip -o "$T/old-emulator.zip"
 sha256sum "$T/old-emulator.zip" > "$E/emulator-old.sha256"
 unzip -q "$T/old-emulator.zip" -d "$T/old-emulator"
 EMU="$T/old-emulator/emulator/emulator"; "$EMU" -version > "$E/emulator-old.version" 2>&1
 start "$EMU" "$E/emulator-old.log";boot
fi
ADB=(adb -s emulator-5554)
"${ADB[@]}" shell getprop >"$E/device-properties.txt"
"${ADB[@]}" shell uname -m | tr -d '\r' | tee "$E/device-arch.txt";grep -qx aarch64 "$E/device-arch.txt"
"${ADB[@]}" shell getprop ro.build.version.sdk | tr -d '\r' | tee "$E/device-api.txt";grep -qx 26 "$E/device-api.txt"
"${ADB[@]}" shell ls -l /dev/binder /dev/hwbinder | tee "$E/binder-devices.txt"
"${ADB[@]}" shell service list > "$E/services.txt"
grep -q SurfaceFlinger "$E/services.txt"
"${ADB[@]}" shell wm dismiss-keyguard || true
"${ADB[@]}" shell input keyevent 82 || true
D=/data/local/tmp/apkc-l69
"${ADB[@]}" shell "mkdir -p $D/candidate"
"${ADB[@]}" push "$E/graphics-probe" "$D/probe"
"${ADB[@]}" shell "chmod 755 $D/probe"
# Only these four graphics libraries are replaced in this experiment.
# Android's own Binder, HIDL, libc, SurfaceFlinger and vendor gralloc/GPU remain.
mkdir -p "$T/candidate"
cp "$A/bufferqueue-native/libgui/libgui.so" "$T/candidate/"
for n in libui libEGL libGLESv2; do cp "$A/nativebridge-order/candidate-lib64/$n.so" "$T/candidate/";done
(cd "$T/candidate";sha256sum *.so) > "$E/candidate.sha256"
for f in "$T/candidate/"*.so; do "${ADB[@]}" push "$f" "$D/candidate/";done
for mode in original candidate; do
 if [ "$mode" = original ];then lib=/system/lib64;else lib="$D/candidate";fi
 set +e
 timeout 90 "${ADB[@]}" shell "LD_LIBRARY_PATH=$lib $D/probe $lib" >"$E/$mode.stdout" 2>"$E/$mode.stderr" &
 P=$!;ready=0
 for i in $(seq 1 60); do
  if grep -q FRAME_READY "$E/$mode.stdout";then ready=1;break;fi
  kill -0 "$P" 2>/dev/null||break;sleep 1
 done
 if [ "$ready" = 1 ];then
  "${ADB[@]}" exec-out screencap -p >"$E/$mode.png"
  "${ADB[@]}" shell dumpsys SurfaceFlinger >"$E/$mode-surfaceflinger.txt"
 fi
 wait "$P";echo $? >"$E/$mode.exit";set -e
 "${ADB[@]}" logcat -d -t 1000 > "$E/$mode-logcat.txt"
done
python3 - "$E" <<'PY'
from PIL import Image
import pathlib,sys,json,re
e=pathlib.Path(sys.argv[1]);rows={}
for mode in ('original','candidate'):
 s=(e/(mode+'.stdout')).read_text()
 p=e/(mode+'.png');count=0
 if p.exists() and p.stat().st_size:
  im=Image.open(p).convert('RGB')
  count=sum(r>=245 and g<=10 and b>=245 for r,g,b in im.getdata())
 rows[mode]={'exit':(e/(mode+'.exit')).read_text().strip(),'gralloc': 'GRALLOC verified=4096' in s,'surface':'SURFACE layer=0 position=0 show=0' in s,'pixel':bool(re.search(r'PIXEL 255 0 255 255 error=0',s)),'frame':'FRAME_READY' in s,'visible_magenta_pixels':count,'provider_count':len(re.findall(r'^PROVIDER ',s,re.M))}
 rows[mode]['pass']=rows[mode]['exit']=='0' and rows[mode]['gralloc'] and rows[mode]['surface'] and rows[mode]['pixel'] and rows[mode]['frame'] and count>=3000 and rows[mode]['provider_count']==4
report={'profile':'mixed diagnostic: SDK services/vendor; 4 reconstructed graphics DSOs in candidate','results':rows}
(e/'result.json').write_text(json.dumps(report,indent=2));print(json.dumps(report,indent=2))
assert all(x['pass'] for x in rows.values()),report
PY
