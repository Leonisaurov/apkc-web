#!/usr/bin/env bash
# Exact source-proven owner projection, private outputs only.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_instance_owner29_30.sh API CURRENT_TXT REPORT_JSON SOURCE_INVENTORY FULL_JAR FULL_PLAN JAVAC_RECEIPT GOOGLE34 REPORT34 NEW_DIR}
source=$(realpath "${2:?}");report=$(realpath "${3:?}");inventory=$(realpath "${4:?}");full=$(realpath "${5:?}")
full_plan=$(realpath "${6:?}");receipt=$(realpath "${7:?}");reference=$(realpath "${8:?}");reference_report=$(realpath "${9:?}")
out=$(realpath -m "${10:?}")
case "$api" in
 29) expected=bb49754ab11d25ef0e07ada019701a8df4acd2e82e7216a5d4c1ad3318aeff0d;;
 30) expected=547369875915670d23bc58d3638ad734eed5bb53339fce056b337dbdff962ace;;
 *) exit 2;;
esac
mkdir -- "$out"
args=("$api" android/content/pm/PackageManager "$source" "$report" "$inventory" "$full" "$full_plan" "$receipt")
python3 "$here/apply_instance_owner.py" "${args[@]}" > "$out/plan.json"
printf '%s  %s\n' "$expected" "$out/plan.json" | sha256sum --strict -c -
for target in candidate replay; do
 python3 "$here/apply_instance_owner.py" "${args[@]}" --verified-plan-sha "$expected" --out "$out/$target.jar" > "$out/$target.json"
done
cmp "$out/candidate.jar" "$out/replay.jar"
cmp "$out/candidate.json" "$out/replay.json"
python3 "$here/verify_instance_owner.py" "$api" "$full" "$out/candidate.jar" "$out/replay.jar" "$out/plan.json" "$report" "$reference" "$reference_report" > "$out/oracle.json"
