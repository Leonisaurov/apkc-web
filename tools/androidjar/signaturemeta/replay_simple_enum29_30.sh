#!/usr/bin/env bash
# Uses caller-provided exact pinned input. No downloads/builds/publication.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_simple_enum29_30.sh API JAVA_ROOT SOURCE_ROOT REPORT_ROOT BASE_JAR GOOGLE34_JAR JAVAC NEW_DIR}
java=$(realpath "${2:?}"); source=$(realpath "${3:?}"); reports=$(realpath "${4:?}")
base=$(realpath "${5:?}"); reference=$(realpath "${6:?}"); javac=$(realpath "${7:?}")
out=$(realpath -m "${8:?}")
case "$api" in
 29) expected=f5df6ec75a6bd864e9ca6c850927c203cd689700fa63d20800a038484b2058f9;;
 30) expected=8b32b5be1d6877e8fe350a251065ffc2cd2fa68582e5c0da7f24877b9efe5f56;;
 *) exit 2;;
esac
mkdir -- "$out"
args=("$api" "$java" "$source" "$reports" "$base")
python3 "$here/apply_simple_enum.py" "${args[@]}" > "$out/plan.json"
printf '%s  %s\n' "$expected" "$out/plan.json" | sha256sum --strict -c -
for target in candidate replay; do
 python3 "$here/apply_simple_enum.py" "${args[@]}" --verified-plan-sha "$expected" --out "$out/$target.jar" > "$out/$target.json"
done
cmp "$out/candidate.jar" "$out/replay.jar"
cmp "$out/candidate.json" "$out/replay.json"
python3 "$here/verify_simple_enum.py" "$api" "$base" "$out/candidate.jar" "$out/replay.jar" "$out/plan.json" "$reference" > "$out/oracle.json"
for target in baseline candidate reference; do
 case "$target" in baseline) jar="$base";; candidate) jar="$out/candidate.jar";; reference) jar="$reference";; esac
 for fixture in SimpleEnumGood SimpleEnumWrongTypeBad SimpleEnumConstructBad; do
  d="$out/javac/$target/$fixture"
  mkdir -p "$d/classes"
  rc=0
  LC_ALL=C "$javac" -source 8 -target 8 -bootclasspath "$jar" -d "$d/classes" "$here/fixtures/legacyenum/$fixture/$fixture.java" > "$d/stdout" 2> "$d/stderr" || rc=$?
  count=$(find "$d/classes" -name '*.class' | wc -l)
  printf '%s %s rc=%s classes=%s\n' "$target" "$fixture" "$rc" "$count"
  if [[ "$target" != baseline && "$fixture" = SimpleEnumGood ]]; then
   [[ "$rc" = 0 && "$count" = 1 ]]
  else
   [[ "$rc" = 1 && "$count" = 0 ]]
   case "$fixture" in
    SimpleEnumGood) grep -q 'type Enum does not take parameters' "$d/stderr";;
    SimpleEnumWrongTypeBad)
      if [[ "$target" != baseline ]]; then grep -q 'inference variable E has incompatible bounds' "$d/stderr"; fi;;
    SimpleEnumConstructBad) grep -q 'enum types may not be instantiated' "$d/stderr";;
   esac
  fi
 done
done
cmp "$out/javac/candidate/SimpleEnumGood/classes/SimpleEnumGood.class" "$out/javac/reference/SimpleEnumGood/classes/SimpleEnumGood.class"
