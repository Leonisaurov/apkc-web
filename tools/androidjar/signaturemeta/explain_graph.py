#!/usr/bin/env python3
"""Read-only explanation of residual Signature candidates, no SDK edits."""
import argparse
import collections
import json
from pathlib import Path
import subprocess
import audit
import apply_graph
from apply_pilot import SOURCE, digest

BASE = {34: "f911d7250cceccbbee04a6cb905171fefa9381096a2954349b675f41bf9f363d",
        35: "81cfcc649c62130acfabd96d72061be3eee10643fa966be08b11c70d40ce827a"}
ROUND8_FINAL = {34: "63ad35fe4a86a83dfb9c546dac3ffd86cbc403bc318e67044e61f6f4f76255c5",
                35: "831718c5eb23f2b57f1c344d136077eae745e3417e3ef0d7bc8382aecf0040aa"}
OFFICIAL34 = "6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"


def explain(report, target, reference=None):
    checked = audit.plan(report, target)
    graph, changes = apply_graph.graph_plan(report, target, 40, 200, True)
    classes = {c["name"]: c for c in checked["classes"]}
    rejected = graph["rejected"]
    direct = {n for n, rs in rejected.items() if any(not r.startswith("rejected-dependency:") for r in rs)}
    hierarchy = []
    for n in sorted(direct):
        c = classes[n]
        t = target.get(n)
        if c["status"] == "hierarchy-mismatch" and t:
            entry = {"name": n, "source": c["source"], "sourceSuper": c["super"],
                     "targetSuper": t["super"], "sourceInterfaces": c["interfaces"],
                     "targetInterfaces": t["interfaces"]}
            if reference is not None:
                ref = reference.get(n)
                entry["official34"] = {"super": ref["super"], "interfaces": ref["interfaces"],
                                        "signature": ref["signature"]} if ref else None
            hierarchy.append(entry)
    causes = {n: {n} if n in direct else set() for n in rejected}
    while True:
        updated = {n: v | set().union(*(causes.get(r.split(":",1)[1], set())
                                    for r in rejected[n] if r.startswith("rejected-dependency:")))
                   for n,v in causes.items()}
        if updated == causes:
            break
        causes = updated
    affected = collections.Counter()
    for n in rejected.keys()-direct:
        affected.update(causes[n])
    no_owner = set(graph["unprovenMethodOwners"])
    return {"candidateCounts": checked["counts"], "eligibleRootCount": len(graph["roots"]),
            "newChanges": len(changes), "directOwnerCount": len(direct),
            "propagatedOwnerCount": len(rejected)-len(direct),
            "rejectedOwnerClassStatus": dict(collections.Counter(classes[n]["status"] for n in rejected)),
            "directHierarchy": hierarchy, "propagatedRootCounts": dict(affected),
            "unprovenMethodOwnerCount": len(no_owner),
            "unprovenMethodStatus": dict(collections.Counter(m["status"] for m in checked["methods"] if m["owner"] in no_owner)),
            "conflictingMethods": [m for m in checked["methods"] if m["status"] in ("existing-conflict","owner-prerequisite")]}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api", type=int, choices=BASE)
    p.add_argument("source", type=Path)
    p.add_argument("extractor", type=Path)
    p.add_argument("jar", type=Path)
    p.add_argument("--round8", action="store_true")
    p.add_argument("--official34", type=Path)
    a=p.parse_args()
    if a.source.name != "libcore-current.txt" or digest(a.source) != SOURCE or digest(a.jar) != (ROUND8_FINAL if a.round8 else BASE)[a.api]:
        raise ValueError("source or SDK not pinned")
    if a.official34 and (a.api != 34 or digest(a.official34) != OFFICIAL34):
        raise ValueError("official34 reference not pinned or wrong level")
    report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(a.source)]))
    result=explain(report,audit.read_jar(a.jar),audit.read_jar(a.official34) if a.official34 else None)
    print(json.dumps(result,sort_keys=True,indent=2))


if __name__=="__main__":
    main()
