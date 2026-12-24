#!/usr/bin/env python3
"""Independent read-only check for the private API29/30 round3 Signature delta."""
import argparse
import json
from pathlib import Path
import zipfile

import audit
from apply_legacy_graph import has_nontrivial_formals
from apply_pilot import digest


def verify(base, candidate, plan):
    if digest(base) != plan["baseSHA256"]:
        raise ValueError("baseline digest does not match plan")
    expected = {}
    for r in plan["selectedRecords"]:
        key = None if r["kind"] == "class" else r["name"] + r["descriptor"]
        owner = r["owner"]
        if key in expected.setdefault(owner, {}):
            raise ValueError("duplicate selected record")
        if has_nontrivial_formals(r["signature"]):
            raise ValueError("nontrivial formals in selected record")
        expected[owner][key] = r["signature"]

    quarantine = set(plan["compilerBoundQuarantine"]) | set(plan["sourceQuarantine"]["excludedOwners"])
    if quarantine.intersection(expected):
        raise ValueError("quarantined owner selected")
    if len(expected) != plan["selected"]["changedClasses"]:
        raise ValueError("wrong changed class count")
    class_adds = sum(None in rows for rows in expected.values())
    method_adds = sum(len(rows) - (None in rows) for rows in expected.values())
    if (class_adds, method_adds) != (plan["selected"]["classAdds"], plan["selected"]["methodAdds"]):
        raise ValueError("wrong selected Signature counts")
    with zipfile.ZipFile(base) as old, zipfile.ZipFile(candidate) as new:
        if old.namelist() != new.namelist() or old.comment != new.comment:
            raise ValueError("ZIP inventory or archive comment changed")
        changed = {n for n in old.namelist() if old.read(n) != new.read(n)}
        if changed != {n + ".class" for n in expected}:
            raise ValueError("unexpected changed entry")
        for owner, rows in expected.items():
            old_class = audit.parse_class(old.read(owner + ".class"))
            new_class = audit.parse_class(new.read(owner + ".class"))
            for k in ("name", "super", "interfaces"):
                if old_class[k] != new_class[k]:
                    raise ValueError("class shape changed")
            if old_class["methods"].keys() != new_class["methods"].keys():
                raise ValueError("method descriptors changed")
            prior = dict(old_class["methods"])
            after = dict(new_class["methods"])
            prior[None] = old_class
            after[None] = new_class
            for key, prev in prior.items():
                nxt = after[key]
                if key in rows:
                    if prev["signatureSeen"] or not nxt["signatureSeen"] or nxt["signature"] != rows[key]:
                        raise ValueError("Signature does not match selected source record")
                elif (prev["signatureSeen"], prev["signature"]) != (nxt["signatureSeen"], nxt["signature"]):
                    raise ValueError("unselected Signature changed")
    return {"changedClasses": len(expected), "classAdds": class_adds, "methodAdds": method_adds,
            "quarantinedOwners": len(quarantine), "outputSHA256": digest(candidate)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("base", "candidate", "plan"):
        parser.add_argument(name, type=Path)
    args = parser.parse_args()
    print(json.dumps(verify(args.base, args.candidate, json.loads(args.plan.read_text())), indent=2))


if __name__ == "__main__":
    main()
