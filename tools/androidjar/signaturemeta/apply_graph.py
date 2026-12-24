#!/usr/bin/env python3
"""Dry-run first: bounded deterministic dependency-closed Signature admission."""
import argparse
import collections
import hashlib
import json
from pathlib import Path
import re
import subprocess

import audit
from apply_pilot import SOURCE, digest, write_candidate

BASE = {34: "41a789dd7cce2093144929d32c64767abced35189ebc8f97c9b091efe082895b",
        35: "fcba38a6b2f0108aa1c5c8bafb196bd2603c599febd4913f6bc4e70144364f93"}
ROUND2_BASE = {34: "02e84da89572f1213a818ca3186158906199a7a9ac1d5d036e7fa88f370d261e",
               35: "7a266543145797356092172cb191da917887fa2e2333645bba11addbcd3e062b"}
ROUND3_BASE = {34: "fd08bf6219990f0a5760b25c27f2802de7d51631a022d9eca7473515e2e3f177",
               35: "b34af61320792d6b1b9c67c535e058194aa8b51437c4aa55f770b477c0213f3d"}
ROUND4_BASE = {34: "c790f24922ad0d1a17c86f3dec678a534f89fca20eac41f0753411eb36db2473",
               35: "7d435c5d00e93646fe324cdd04b8394344e342b5b45f6a70ea88e71ed45c3e26"}
ROUND5_BASE = {34: "8137a103c03dde6ad687947abe679780828c0880674693cb46e60cc04e0aa79a",
               35: "9128eecb17bb86f1b9774928afe0404f12a9ce02a053ecf721f90ddcad0d1376"}
ROUND6_BASE = {34: "120fca706ba5fa88855eb419fa0c29ef9babbc3d754a6cc361229da9326f3d60",
               35: "99f8ba9806a4eea62afde72e10b46c8ff719a95a242b1952d5f5096358d4d325"}
ROUND7_BASE = {34: "aa35a39c78835528498877f3ea3883e32b66457bdacc524b1005f51e7c94ef12",
               35: "ec771605170f2de855437e368cc8643e73071e12cae9dca61ee5456cc79ac008"}
ROUND8_BASE = {34: "b0d55149838231ad2a466b628e388588df4b03d588c3adf484073ea991d8fd4b",
               35: "fe9c503c2424cae309210c1de7361daab803eb092cf8846816038f8aeaf7d95d"}
MAX_CLASSES = 8
MAX_METHODS = 60


def graph_plan(report, target, max_classes=MAX_CLASSES, max_methods=MAX_METHODS, multiple=False, blocked_owners=None):
    blocked_owners = blocked_owners or {}
    raw_classes = [c["name"] for c in report.get("classes", [])]
    raw_methods = [(m["owner"], m["name"], m["descriptor"]) for m in report.get("methods", [])]
    if len(set(raw_classes)) != len(raw_classes) or len(set(raw_methods)) != len(raw_methods):
        raise ValueError("duplicate source candidate")
    checked = audit.plan(report, target)
    classes = {c["name"]: c for c in checked["classes"]}
    if len(classes) != len(checked["classes"]):
        raise ValueError("duplicate class candidate")
    grouped = collections.defaultdict(list)
    member_keys = set()
    for m in checked["methods"]:
        key = (m["owner"], m["name"], m["descriptor"])
        if key in member_keys:
            raise ValueError("duplicate method candidate")
        member_keys.add(key)
        grouped[m["owner"]].append(m)
    source_issues = collections.defaultdict(list)
    canonical = {n.replace("/", ".").replace("$", "."): n for n in classes}
    global_issues = []
    for i in report["issues"]:
        owner = i["owner"]
        if owner in classes:
            source_issues[owner].append(i["reason"])
        elif owner in canonical:
            source_issues[canonical[owner]].append(i["reason"])
        else:
            # Unassignable parse failures cannot be attributed safely. Dry
            # run remains available, but no mutation can be admitted.
            global_issues.append(i)
    rejected = {}
    deps = {}

    def ref_deps(row):
        # Conservative: require every referenced class with a proposed
        # Signature, even raw use; in nested owner syntax the extractor's
        # complete binary references supplement the parameterized tokens.
        refs = set(row["references"] or [])
        typed = set(re.findall(r"L([A-Za-z0-9_$/]+)<", row["signature"]))
        return (refs & classes.keys()) | typed | set(row.get("enclosing") or [])

    for n, c in sorted(classes.items()):
        problems = list(blocked_owners.get(n, ()))
        if c["status"] not in ("add", "equal"):
            problems.append("class:" + c["status"])
        if source_issues[n]:
            problems.append("source-issue")
        # No partial class promotion: all candidate member metadata must
        # be admissible or already exact. Conflicts are not overwritten.
        for m in grouped[n]:
            if m["status"] not in ("add", "equal"):
                problems.append("method:" + m["name"] + m["descriptor"] + ":" + m["status"])
            if m["ownerSignature"] and m["ownerSignature"] != c["signature"]:
                problems.append("method-owner-signature-mismatch")
        d = ref_deps(c)
        for m in grouped[n]:
            d |= ref_deps(m)
        d.discard(n)
        deps[n] = d
        missing = sorted(d - classes.keys())
        if missing:
            problems.extend("unproven-generic-reference:" + x for x in missing)
        if problems:
            rejected[n] = sorted(set(problems))

    # Reject dependency chains to fixed point, preserving exact reason.
    while True:
        blocked = {n: ["rejected-dependency:" + d for d in sorted(ds & rejected.keys())]
                   for n, ds in deps.items() if n not in rejected and ds & rejected.keys()}
        if not blocked:
            break
        rejected.update(blocked)

    def closure(root):
        todo = [root]
        seen = set()
        while todo:
            n = todo.pop()
            if n not in seen:
                seen.add(n)
                todo.extend(deps[n] - seen)
        return seen

    def additions(names):
        out = {}
        for n in sorted(names):
            c = classes[n]
            if c["status"] == "add":
                out.setdefault(n, {})[None] = c["signature"]
            for m in grouped[n]:
                if m["status"] == "add":
                    out.setdefault(n, {})[m["name"] + m["descriptor"]] = m["signature"]
        return out

    def counts(changes):
        return sum(None in v for v in changes.values()), sum(len(v)-(None in v) for v in changes.values())

    roots = []
    for n in sorted(classes.keys() - rejected.keys()):
        ns = closure(n)
        changes = additions(ns)
        nclass, nmeth = counts(changes)
        if changes:
            roots.append({"root": n, "closure": sorted(ns), "classAdds": nclass, "methodAdds": nmeth,
                          "changedClasses": len(changes), "withinBudget": len(changes) <= max_classes and nmeth <= max_methods})
    # Deterministic rank: highest method coverage among dependency-closed
    # small groups, then fewest modified classes, then binary root name.
    viable = sorted((x for x in roots if x["withinBudget"]),
                    key=lambda x: (-x["methodAdds"], x["changedClasses"], x["root"]))
    chosen = viable[0] if viable and not global_issues else None
    if multiple and not global_issues:
        union = set()
        picks = []
        # Re-rank by actual marginal additions after overlaps. Do not split
        # a closure to fit: only the full union is budgeted.
        while True:
            current = additions(union)
            _, prior_methods = counts(current)
            options = []
            for root in viable:
                combined = union | set(root["closure"])
                proposed = additions(combined)
                _, total_methods = counts(proposed)
                new_classes = len(proposed) - len(current)
                new_methods = total_methods - prior_methods
                if (new_classes or new_methods) and len(proposed) <= max_classes and total_methods <= max_methods:
                    options.append((-new_methods, new_classes, root["root"], combined))
            if not options:
                break
            _, _, name, union = min(options, key=lambda x: x[:3])
            picks.append(name)
        combined = additions(union)
        class_adds, method_adds = counts(combined)
        chosen = {"roots": picks, "closure": sorted(union), "classAdds": class_adds,
                  "methodAdds": method_adds, "changedClasses": len(combined),
                  "withinBudget": True} if combined else None
    changes = additions(chosen["closure"]) if chosen else {}
    selected_records = []
    for n, v in sorted(changes.items()):
        if None in v:
            selected_records.append({"owner": n, "signature": v[None], "kind": "class", "source": classes[n]["source"],
                                     "super": classes[n]["super"], "interfaces": classes[n]["interfaces"]})
        for m in grouped[n]:
            key = m["name"]+m["descriptor"]
            if key in v:
                selected_records.append({"owner": n, "signature": v[key], "kind": "method", "name": m["name"],
                                         "descriptor": m["descriptor"], "source": m["source"]})
    unproven_owner = sorted({m["owner"] for m in checked["methods"] if m["owner"] not in classes})
    return {"candidateCounts": checked["counts"], "rejected": rejected,
            "unprovenMethodOwners": unproven_owner, "extractorIssues": report["issues"],
            **({"unassignedSourceIssues": global_issues} if global_issues else {}),
            "roots": roots, "selected": chosen, "selectedRecords": selected_records,
            "budget": {"changedClasses": max_classes, "methods": max_methods}}, changes


def main():
    q = argparse.ArgumentParser(description=__doc__)
    q.add_argument("--round", type=int, choices=(1,2,3,4,5,6,7,8), default=1)
    q.add_argument("api", type=int, choices=BASE)
    q.add_argument("source", type=Path)
    q.add_argument("extractor", type=Path)
    q.add_argument("base", type=Path)
    q.add_argument("--out", type=Path)
    q.add_argument("--verified-plan-sha")
    a = q.parse_args()
    base_hash = {1: BASE, 2: ROUND2_BASE, 3: ROUND3_BASE, 4: ROUND4_BASE, 5: ROUND5_BASE, 6: ROUND6_BASE, 7: ROUND7_BASE, 8: ROUND8_BASE}[a.round][a.api]
    if a.source.name != "libcore-current.txt" or digest(a.source) != SOURCE or digest(a.base) != base_hash:
        raise ValueError("source/base not pinned")
    report = json.loads(subprocess.check_output([str(a.extractor.resolve()), str(a.source)]))
    plan, changes = graph_plan(report, audit.read_jar(a.base), **({"max_classes": 40, "max_methods": 200, "multiple": True} if a.round >= 2 else {}))
    plan.update(api=a.api, sourceSHA256=SOURCE, baseSHA256=base_hash)
    encoded = (json.dumps(plan, sort_keys=True, indent=2) + "\n").encode()
    plan_sha = hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:
            q.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(), end="")
        return
    if a.out.exists() or not changes or a.verified_plan_sha != plan_sha:
        raise ValueError("new output, nonempty plan and exact dry-run digest required")
    write_candidate(a.base, a.out, changes)
    print(json.dumps({"planSHA256": plan_sha, "outputSHA256": digest(a.out), "selected": plan["selected"]}, indent=2))


if __name__ == "__main__":
    main()
