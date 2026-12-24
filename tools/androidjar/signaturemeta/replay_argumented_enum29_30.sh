#!/usr/bin/env bash
# Caller-provided pinned Java/API sources and private JARs; no downloads/publication.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_argumented_enum29_30.sh API JAVA_ROOT SOURCE_ROOT REPORT_ROOT OLD_ROUND3 SIMPLE_JAR GOOGLE34_JAR JAVAC NEW_DIR}
java=$(realpath "${2:?}");source=$(realpath "${3:?}");reports=$(realpath "${4:?}")
old=$(realpath "${5:?}");simple=$(realpath "${6:?}");ref=$(realpath "${7:?}");javac=$(realpath "${8:?}")
out=$(realpath -m "${9:?}")
case "$api" in
 29) expected=896b6f3a3779e005865b62a7493e2445f6ddf08933812122737e54f2779a3aff;;
 30) expected=8720b5cbef23aabab44167ef11759b92e446400ca9b32c996f3fe2ffece000ef;;
 *) exit 2;;
esac
mkdir -- "$out"
args=("$api" "$java" "$source" "$reports" "$old" "$simple" "$ref" "$javac")
python3 "$here/apply_argumented_enum.py" "${args[@]}" > "$out/plan.json"
printf '%s  %s\n' "$expected" "$out/plan.json" | sha256sum --strict -c -
for target in candidate replay; do
 python3 "$here/apply_argumented_enum.py" "${args[@]}" --verified-plan-sha "$expected" --out "$out/$target.jar" > "$out/$target.json"
done
cmp "$out/candidate.jar" "$out/replay.jar"
cmp "$out/candidate.json" "$out/replay.json"
python3 "$here/verify_argumented_enum.py" "$api" "$simple" "$out/candidate.jar" "$out/replay.jar" "$out/plan.json" "$ref" > "$out/oracle.json"
