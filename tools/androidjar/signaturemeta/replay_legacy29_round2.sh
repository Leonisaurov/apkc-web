#!/usr/bin/env bash
# Recreate private signature-only candidates from exact historical sources.
# No downloads, compiler builds, installation or publication.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
api=${1:?usage: replay_legacy29_round2.sh API SOURCE_DIR GENERATOR EXTRACTOR NEW_DIR}
source_dir=$(realpath "${2:?verified historical AOSP directory required}")
generator=$(realpath "${3:?existing androidjar generator required}")
extractor=$(realpath "${4:?existing signature extractor required}")
out=$(realpath -m "${5:?new private output directory required}")
case "$api" in
  29)
    tag=android-10.0.0_r1
    plain=c8eb5aec0269fb0d7becf6afc8c3c41c40ce6b250275857ed3beea2c8624c943
    interface=46216e052571d747f205dbb36cb9e0e7464df4222affc173a24943985675736f
    round1=73dfd1af5f32f6d4ea4524c8267110230484f066a62cbeb6b3f1e736000aad0d
    plan1=d636b8182bc13cd97194bc0e06b061ff9b7e1c7ac875f9e2f227baefa02c76a7
    plan2_expected=b8c5dc97f855f490ec8524211f31895418669399be1ad96c206bd92f8da70b89
    final=361f3ca837de60429c7691e6142868ac871725587e111805f76cd68a8c7f12d2
    ;;
  30)
    tag=android-11.0.0_r1
    plain=c8c2ffe34b199956ebc0b3503ad881e11f3c9f4719bf7b5f4d4bccbe8e8dcbf4
    interface=a8b7bdbed1964b7cf89ba9088c26580ef36ffbfaf640b93979152bb2d75c47a6
    round1=0b74ccef0bdbc7a0d9c93729eee87b5b82be8e3dd785990ee7074d16ba192fda
    plan1=fb7b462e495d94abb91a00d81237edf92875c86d18dd54171251b067429f1fd2
    plan2_expected=9b7b568b5dda1b726edf9f80b4314ea6e00bd5a4fce4fc9cc7275d0f389432ed
    final=a60698fcff1b6e1f125152a9ab143f4d618ff98a978fdefd5caad7ff6ca29d6f
    ;;
  *) echo "Only API29/30 accepted" >&2; exit 2 ;;
esac
[[ -x "$generator" && -x "$extractor" ]]
(cd "$source_dir" && sha256sum --strict -c "$here/../aosp/$api.sha256")
mkdir -- "$out"
check_sha() { printf '%s  %s\n' "$1" "$2" | sha256sum --strict -c -; }
sha_file() { sha256sum "$1" | cut -d' ' -f1; }
"$generator" -api "$api" -tag "$tag" -in "$source_dir" -out "$out/plain"
check_sha "$plain" "$out/plain/android-stub-$api.jar"
"$generator" -api "$api" -tag "$tag" -in "$source_dir" -preserve-interface-code -out "$out/interface"
check_sha "$interface" "$out/interface/android-stub-$api.jar"
python3 "$here/../verifica-interface-code.py" "$out/plain/android-stub-$api.jar" "$out/interface/android-stub-$api.jar"
graph() { python3 "$here/apply_legacy_graph.py" "$@"; }
args=("$api" "$source_dir/current.txt" "$extractor")
graph "${args[@]}" "$out/interface/android-stub-$api.jar" > "$out/round1-plan.json"
check_sha "$plan1" "$out/round1-plan.json"
graph "${args[@]}" "$out/interface/android-stub-$api.jar" --out "$out/round1.jar" --verified-plan-sha "$plan1" > "$out/round1-report.json"
check_sha "$round1" "$out/round1.jar"
args=(--round 2 "${args[@]}" "$out/round1.jar")
graph "${args[@]}" > "$out/round2-plan.json"
graph "${args[@]}" > "$out/round2-replay-plan.json"
cmp "$out/round2-plan.json" "$out/round2-replay-plan.json"
python3 - "$out/round2-plan.json" <<'PYPLAN'
import json, sys
with open(sys.argv[1], encoding="utf-8") as stream:
    plan = json.load(stream)
selected = plan["selected"]
if (plan["budget"] != {"changedClasses": 16, "methods": 120}
        or selected is None or selected["changedClasses"] != 16
        or selected["methodAdds"] != 120 or not selected["withinBudget"]):
    raise SystemExit("Recovered round2 selection mismatch")
PYPLAN
check_sha "$plan2_expected" "$out/round2-plan.json"
plan2=$(sha_file "$out/round2-plan.json")
# Candidate remains in caller's private directory; a mismatch is a hard stop.
graph "${args[@]}" --out "$out/round2.jar" --verified-plan-sha "$plan2" > "$out/round2-report.json"
check_sha "$final" "$out/round2.jar"
graph "${args[@]}" --out "$out/round2-replay.jar" --verified-plan-sha "$plan2" > "$out/round2-replay-report.json"
cmp "$out/round2.jar" "$out/round2-replay.jar"
cmp "$out/round2-report.json" "$out/round2-replay-report.json"
"$generator" -audit-api "$source_dir/current.txt" -audit-jar "$out/round2.jar" -audit-jar-base "$out/round1.jar" -audit-json -audit-detalle -audit-exigir > "$out/round2-delta.json"
