#!/usr/bin/env bash
# Local, private source-only replay; never downloads or publishes SDKs.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_doclava27_28_rounds.sh API PROFILE_DIR GENERATOR EXTRACTOR NEW_DIR}
profiles=$(realpath "${2:?exact historical profiles required}")
generator=$(realpath "${3:?existing androidjar generator required}")
extractor=$(realpath "${4:?existing signature extractor required}")
out=$(realpath -m "${5:?new private output directory required}")
case "$api" in
  27)
    tag=android-8.1.0_r1
    sha_base=c83e2ce8f6a6ca489108ebf38ef992ae7bcdc47a524c329c12cf7766624c0926
    plan=(unused 2d6cc0168834fa5d1fe744990e0396e6d6c24fa927949b8049234ecac7ce7b86 3290a4e04add80bc946335e03476aa38bda7802858e1877e79aca0bda5a79edd 190a0a097fdbc133159a7581ded74c1b1efb98c220656044045eebd5ff2bda8d)
    jar=(unused b2f190430b3d84cde8752fb7032f1248d22271f6bfa8ac9df29c77f44d401123 2746f6fa0dd2c8d9d561c8015c073f4cd8d0734af8c9015bd54a43dde56de5f9 09795d4099c4ca5c8442a4874987a787aa19b418a9431ac502ce32c3247aed7a)
    plan4=62bfdebaf86da8f9d03bc5b79435dd9067d2016dd45b39a7340c61229de381f4
    jar4=d4b4aac43be4c02d3ac539373d4e4215f0791812ba5f1d99e5a6c2391b93f9a3
    specific=(-nfc-text-aosp27 "$profiles/legacy27" -flaky27-aosp "$profiles/flaky")
    required=(legacy27 flaky)
    ;;
  28)
    tag=android-9.0.0_r1
    sha_base=fd3b959732ec4f53541230464dec075a34624c0c386723501dcd51df6bc7569e
    plan=(unused 972c72442acbba69ff2fb5bf770e637cd1962823a1c826232a1bc39581d7938c 2f0ee2e8911a7cf27d9d8f3ff0229a0552e070feafc7424b144b22a066457deb 4b1c0dea8d4e008429a02264ca364f7f5ff1264cf0bbc851037dd3511db339c4)
    jar=(unused b1f1d8e100b3fefc3ff8fa8340a86aa9bcccb0d3d77c3ddd46507b4f693bb4b5 4175123f5afe0a281138ca412bc716b08a111e943f5a7ef18eb84a2424d9f968 3b7de8c60e183c5ae9af853875383ff7e68c4aa668a7235dc591f60c45adb251)
    plan4=fe23a81ee221dcc6290e6b3f53d5830f03679e0aa6eef03b30c1782d09ed035c
    jar4=0710ae393fc46ff13d6a3aae378a9a2cdfd1977a28ad47dc971dbf5fd180d987
    specific=(-nfc-inherited-aosp "$profiles/nfc" -text-inherited-aosp "$profiles/text")
    required=(nfc text)
    ;;
  *) echo "Only API27/28 accepted" >&2; exit 2 ;;
esac
[[ -x "$generator" && -x "$extractor" ]]
for dir in base annotations viewdebug dalvik strings jdkannotations keyset backup websync "${required[@]}"; do test -d "$profiles/$dir"; done
(cd "$profiles/base" && sha256sum --strict -c "$here/../aosp/$api.sha256")
source_file="$profiles/base/current.txt"
mkdir -- "$out"
check_sha() { printf '%s  %s\n' "$1" "$2" | sha256sum --strict -c -; }
graph() { python3 "$here/apply_doclava.py" "$@"; }
"$generator" -api "$api" -tag "$tag" -in "$profiles/base" "${specific[@]}" \
    -annotations-aosp "$profiles/annotations" -viewdebug-aosp "$profiles/viewdebug" \
    -dalvik-annotations-aosp "$profiles/dalvik" -strings-aosp "$profiles/strings" \
    -preserve-interface-code -jdk-annotations27-aosp "$profiles/jdkannotations" -restore-class-typevar27 \
    -legacy-keyset-aosp "$profiles/keyset" -legacy-backup-aosp "$profiles/backup" \
    -legacy-websync-aosp "$profiles/websync" -out "$out/base"
base="$out/base/android-stub-$api.jar"
check_sha "$sha_base" "$base"
for round in 1 2 3; do
    args=(--round "$round" "$api" "$source_file" "$extractor" "$base")
    graph "${args[@]}" > "$out/round$round-plan.json"
    check_sha "${plan[round]}" "$out/round$round-plan.json"
    graph "${args[@]}" --out "$out/round$round.jar" --verified-plan-sha "${plan[round]}" > "$out/round$round-report.json"
    check_sha "${jar[round]}" "$out/round$round.jar"
    base="$out/round$round.jar"
done
args=(--round 4 "$api" "$source_file" "$extractor" "$base")
graph "${args[@]}" > "$out/round4-plan.json"
graph "${args[@]}" > "$out/round4-replay-plan.json"
cmp "$out/round4-plan.json" "$out/round4-replay-plan.json"
check_sha "$plan4" "$out/round4-plan.json"
sha=$(sha256sum "$out/round4-plan.json" | cut -d' ' -f1)
graph "${args[@]}" --out "$out/round4.jar" --verified-plan-sha "$sha" > "$out/round4-report.json"
graph "${args[@]}" --out "$out/round4-replay.jar" --verified-plan-sha "$sha" > "$out/round4-replay-report.json"
cmp "$out/round4.jar" "$out/round4-replay.jar"
check_sha "$jar4" "$out/round4.jar"
cmp "$out/round4-report.json" "$out/round4-replay-report.json"
"$generator" -audit-api "$source_file" -audit-jar "$out/round4.jar" -audit-jar-base "$base" -audit-json -audit-detalle -audit-exigir > "$out/round4-delta.json"
python3 "$here/verify_doclava_round4.py" "$base" "$out/round4.jar" "$out/round4-plan.json" > "$out/round4-verifier.json"
