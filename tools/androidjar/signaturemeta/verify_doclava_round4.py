#!/usr/bin/env python3
"""Read-only verification of a Doclava Android interface round4 candidate."""
import argparse
import json
from pathlib import Path
import zipfile

from apply_doclava import ROUND4_BASE, SOURCE
from project_interface_code import signature_only_extension
from verify_legacy29_round3 import verify


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    for key in ("base", "candidate", "plan"):
        cli.add_argument(key, type=Path)
    args = cli.parse_args()
    plan = json.loads(args.plan.read_text())
    api = plan["api"]
    if plan["sourceSHA256"] != SOURCE[api] or plan["baseSHA256"] != ROUND4_BASE[api]:
        raise ValueError("not a pinned historical Doclava round4 plan")
    owners = {row["owner"] for row in plan["selectedRecords"]}
    if not owners or any(not n.startswith("android/") for n in owners) or not owners <= set(plan["admittedOwners"]):
        raise ValueError("non-Android or unadmitted selected owner")
    normalized = dict(plan, sourceQuarantine={
        "excludedOwners": [row["owner"] for row in plan["sourceQuarantine"]]
    })
    result = verify(args.base, args.candidate, normalized)
    with zipfile.ZipFile(args.base) as old, zipfile.ZipFile(args.candidate) as new:
        for owner in owners:
            name = owner + ".class"
            signature_only_extension(old.read(name), new.read(name))
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
