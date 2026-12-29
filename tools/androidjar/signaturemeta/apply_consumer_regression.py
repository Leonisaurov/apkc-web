#!/usr/bin/env python3
"""Apply only source-proven Consumer generic metadata to the API34 candidate."""
import argparse
import json
from pathlib import Path
import subprocess
import sys

import apply_pilot
import audit

BASE_SHA256 = "5af0198b963498038b638be3487c0f62a3cc0b25e0a295312fd7a21315c05a95"
SOURCE_SHA256 = "2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171"
OWNER = "java/util/function/Consumer"
EXPECTED = {
    None: "<T:Ljava/lang/Object;>Ljava/lang/Object;",
    "accept(Ljava/lang/Object;)V": "(TT;)V",
    "andThen(Ljava/util/function/Consumer;)Ljava/util/function/Consumer;":
        "(Ljava/util/function/Consumer<-TT;>;)Ljava/util/function/Consumer<TT;>;",
}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("source", type=Path, help="SHA-256-verified libcore-current.txt")
    p.add_argument("extractor", type=Path, help="built signaturemeta extractor")
    p.add_argument("base", type=Path, help="default-interface API34 candidate")
    p.add_argument("out", type=Path, help="new output path; must not exist")
    a = p.parse_args()
    if a.source.name != "libcore-current.txt" or apply_pilot.digest(a.source) != SOURCE_SHA256:
        raise ValueError("libcore source is not the pinned API34 input")
    if apply_pilot.digest(a.base) != BASE_SHA256:
        raise ValueError("base JAR is not the reproducible interface-code candidate")
    if a.out.exists():
        raise ValueError("output must be new")

    report = json.loads(subprocess.check_output([str(a.extractor.resolve()), str(a.source)]))
    target = audit.read_jar(a.base)
    changes, skipped = apply_pilot.select(report, target, frozenset({OWNER}))
    if skipped or changes != {OWNER: EXPECTED}:
        raise ValueError("Consumer metadata differs from the exact API34 source or fails audit")
    apply_pilot.write_candidate(a.base, a.out, changes)

    candidate = audit.read_jar(a.out)
    checked = audit.plan(report, candidate)
    owner = next((c for c in checked["classes"] if c["name"] == OWNER), None)
    methods = {m["name"] + m["descriptor"]: m for m in checked["methods"] if m["owner"] == OWNER}
    if not owner or owner["status"] != "equal" or any(
        methods.get(key, {}).get("status") != "equal" for key in EXPECTED if key is not None
    ):
        raise ValueError("post-write Signature audit did not return exact equality")
    provenance = {
        "api": 34,
        "sourceRelease": "android-14.0.0_r75",
        "owner": OWNER,
        "baseSHA256": apply_pilot.digest(a.base),
        "sourceSHA256": apply_pilot.digest(a.source),
        "outputSHA256": apply_pilot.digest(a.out),
        "outputBytes": a.out.stat().st_size,
        "classSignature": EXPECTED[None],
        "methodSignatures": {k: v for k, v in EXPECTED.items() if k is not None},
        "changedClasses": [OWNER],
        "rejectedOrSkipped": skipped,
        "postWriteAudit": "equal",
    }
    a.out.with_name("PROCEDENCIA.json").write_text(
        json.dumps(provenance, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    print(json.dumps(provenance, indent=2, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"{type(exc).__name__}: {exc}", file=sys.stderr)
        raise SystemExit(1)
