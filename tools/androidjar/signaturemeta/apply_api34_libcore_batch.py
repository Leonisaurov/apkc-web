#!/usr/bin/env python3
"""Apply the bounded, audited libcore generic API34 batch to the candidate."""
import argparse
import json
from pathlib import Path
import subprocess
import sys

import apply_pilot
import audit

BASE_SHA256 = "5af0198b963498038b638be3487c0f62a3cc0b25e0a295312fd7a21315c05a95"
SOURCE_SHA256 = "2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171"
OWNERS = apply_pilot.SECOND_OWNERS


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
    changes, skipped = apply_pilot.select(report, target, OWNERS)
    if skipped or not changes or set(changes) - OWNERS:
        raise ValueError("bounded libcore metadata differs from the exact API34 source or fails audit")
    apply_pilot.write_candidate(a.base, a.out, changes)

    candidate = audit.read_jar(a.out)
    checked = audit.plan(report, candidate)
    class_status = {c["name"]: c["status"] for c in checked["classes"]}
    method_status = {(m["owner"], m["name"] + m["descriptor"]): m["status"] for m in checked["methods"]}
    if any(class_status.get(owner) != "equal" for owner in OWNERS) or any(
        method_status.get((owner, method)) != "equal"
        for owner, records in changes.items() for method in records if method is not None
    ):
        raise ValueError("post-write Signature audit did not return exact equality")
    consumer = next((c for c in checked["classes"] if c["name"] == "java/util/function/Consumer"), None)
    consumer_methods = {m["name"] + m["descriptor"]: m for m in checked["methods"] if m["owner"] == "java/util/function/Consumer"}
    consumer_expected = {
        "accept(Ljava/lang/Object;)V": "(TT;)V",
        "andThen(Ljava/util/function/Consumer;)Ljava/util/function/Consumer;":
            "(Ljava/util/function/Consumer<-TT;>;)Ljava/util/function/Consumer<TT;>;",
    }
    if not consumer or consumer.get("signature") != "<T:Ljava/lang/Object;>Ljava/lang/Object;" or any(
        consumer_methods.get(key, {}).get("signature") != value for key, value in consumer_expected.items()
    ):
        raise ValueError("Consumer no conserva la firma oficial usada por el gate de lambda")
    provenance = {
        "api": 34,
        "sourceRelease": "android-14.0.0_r75",
        "baseSHA256": apply_pilot.digest(a.base),
        "sourceSHA256": apply_pilot.digest(a.source),
        "outputSHA256": apply_pilot.digest(a.out),
        "outputBytes": a.out.stat().st_size,
        "changedClasses": sorted(changes),
        "addedClassSignatures": sum(None in records for records in changes.values()),
        "addedMethodSignatures": sum(len(records) - (None in records) for records in changes.values()),
        "policy": "apply_pilot.SECOND_OWNERS; source-derived records only; no conflicts or skipped records",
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
