#!/usr/bin/env python3
"""Apply pinned libcore and Android generic metadata to the API34 candidate."""
import argparse
import json
from pathlib import Path
import subprocess
import sys
import tempfile

import apply_pilot
import audit

BASE_SHA256 = "5af0198b963498038b638be3487c0f62a3cc0b25e0a295312fd7a21315c05a95"
SOURCE_SHA256 = "2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171"
CURRENT_SHA256 = "534c650e768abf5f669376b6d4529ce12f5844343f3600d45f3072ed51eee961"
OWNERS = apply_pilot.SECOND_OWNERS | frozenset({
    "java/security/PrivilegedAction",
    "android/widget/AdapterView",
    "android/widget/ArrayAdapter",
    "android/os/Parcelable$Creator",
    "android/os/Parcelable$ClassLoaderCreator",
})
CLICK_OWNER = "android/widget/AdapterView$OnItemClickListener"
CLICK_METHOD = "onItemClick(Landroid/widget/AdapterView;Landroid/view/View;IJ)V"
CLICK_SIGNATURE = "(Landroid/widget/AdapterView<*>;Landroid/view/View;IJ)V"


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("current", type=Path, help="SHA-256-verified Android current.txt")
    p.add_argument("libcore", type=Path, help="SHA-256-verified libcore-current.txt")
    p.add_argument("extractor", type=Path, help="built signaturemeta extractor")
    p.add_argument("base", type=Path, help="default-interface API34 candidate")
    p.add_argument("out", type=Path, help="new output path; must not exist")
    a = p.parse_args()
    if a.current.name != "current.txt" or apply_pilot.digest(a.current) != CURRENT_SHA256:
        raise ValueError("framework source is not the pinned API34 input")
    if a.libcore.name != "libcore-current.txt" or apply_pilot.digest(a.libcore) != SOURCE_SHA256:
        raise ValueError("libcore source is not the pinned API34 input")
    if apply_pilot.digest(a.base) != BASE_SHA256:
        raise ValueError("base JAR is not the reproducible interface-code candidate")
    if a.out.exists():
        raise ValueError("output must be new")

    with tempfile.TemporaryDirectory(prefix="apkc-api34-signatures-") as td:
        combined = Path(td) / "combined-current.txt"
        combined.write_bytes(a.current.read_bytes() + b"\n" + a.libcore.read_bytes())
        report = json.loads(subprocess.check_output([str(a.extractor.resolve()), str(combined)]))
    target = audit.read_jar(a.base)
    changes, skipped = apply_pilot.select(report, target, OWNERS)
    if skipped or not changes or set(changes) - OWNERS:
        raise ValueError("bounded API34 metadata differs from the exact source or fails audit")
    checked = audit.plan(report, target)
    click = next((m for m in checked["methods"] if m["owner"] == CLICK_OWNER and
                  m["name"] + m["descriptor"] == CLICK_METHOD), None)
    if not target.get(CLICK_OWNER) or not click or click["status"] != "add" or click["signature"] != CLICK_SIGNATURE:
        raise ValueError("AdapterView.OnItemClickListener signature differs from exact API34 source")
    changes.setdefault(CLICK_OWNER, {})[CLICK_METHOD] = CLICK_SIGNATURE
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
    exact_signatures = {
        "android/widget/AdapterView": "<T::Landroid/widget/Adapter;>Landroid/view/ViewGroup;",
        "android/widget/ArrayAdapter": "<T:Ljava/lang/Object;>Landroid/widget/BaseAdapter;Landroid/widget/Filterable;Landroid/widget/ThemedSpinnerAdapter;",
        "android/os/Parcelable$Creator": "<T:Ljava/lang/Object;>Ljava/lang/Object;",
        "android/os/Parcelable$ClassLoaderCreator": "<T:Ljava/lang/Object;>Ljava/lang/Object;Landroid/os/Parcelable$Creator<TT;>;",
        "java/security/PrivilegedAction": "<T:Ljava/lang/Object;>Ljava/lang/Object;",
    }
    for owner, signature in exact_signatures.items():
        item = next((c for c in checked["classes"] if c["name"] == owner), None)
        if not item or item.get("signature") != signature or item["status"] != "equal":
            raise ValueError("post-write Signature audit mismatch: " + owner)
    click = next((m for m in checked["methods"] if m["owner"] == CLICK_OWNER and
                  m["name"] + m["descriptor"] == CLICK_METHOD), None)
    if not click or click.get("signature") != CLICK_SIGNATURE or click["status"] != "equal":
        raise ValueError("post-write OnItemClickListener audit mismatch")
    provenance = {
        "api": 34,
        "sourceRelease": "android-14.0.0_r75",
        "baseSHA256": apply_pilot.digest(a.base),
        "currentSHA256": apply_pilot.digest(a.current),
        "libcoreSHA256": apply_pilot.digest(a.libcore),
        "outputSHA256": apply_pilot.digest(a.out),
        "outputBytes": a.out.stat().st_size,
        "changedClasses": sorted(changes),
        "addedClassSignatures": sum(None in records for records in changes.values()),
        "addedMethodSignatures": sum(len(records) - (None in records) for records in changes.values()),
        "policy": "apply_pilot.SECOND_OWNERS plus exact current.txt owners; source-derived records only; no conflicts or skipped records",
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
