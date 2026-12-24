#!/usr/bin/env bash
# Exact source-only metadata projection; caller retains private artifacts.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_collection_closure29_30.sh API CURRENT_TXT REPORT_JSON SOURCE_INVENTORY EXACT_ARGUMENTED_BASE NEW_DIR}
source=$(realpath "${2:?}");report=$(realpath "${3:?}");inventory=$(realpath "${4:?}");base=$(realpath "${5:?}")
out=$(realpath -m "${6:?}")
case "$api" in
 29) expected=ddf8bf67c59f24cccb447288c7bee7ff0ae1d567331679e81d380ace6a485cf6;;
 30) expected=3105dbcf4712397ef77ebb3eae0ba13fc0089c30094fbb05bebea572a372c099;;
 *) exit 2;;
esac
mkdir -- "$out"
args=("$api" java/util/List "$source" "$report" "$inventory" "$base")
python3 "$here/apply_collection_closure.py" "${args[@]}" > "$out/plan.json"
printf '%s  %s\n' "$expected" "$out/plan.json" | sha256sum --strict -c -
for target in candidate replay; do
 python3 "$here/apply_collection_closure.py" "${args[@]}" --verified-plan-sha "$expected" --full-out "$out/full-$target.jar" --leaf-out "$out/leaf-$target.jar" > "$out/$target.json"
done
cmp "$out/full-candidate.jar" "$out/full-replay.jar"
cmp "$out/leaf-candidate.jar" "$out/leaf-replay.jar"
cmp "$out/candidate.json" "$out/replay.json"
python3 "$here/verify_collection_closure.py" "$api" "$base" "$out/full-candidate.jar" "$out/full-replay.jar" "$out/leaf-candidate.jar" "$out/leaf-replay.jar" "$out/plan.json" "$report" > "$out/oracle.json"
