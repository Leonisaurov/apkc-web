#!/usr/bin/env python3
"""Read-only source audit of the enum/F-bound frontier, API31–35.

Never writes SDKs. Without exact private candidate JARs, owner reference
counts are potential source dependencies, not residual graph results.
Only API34 is compared to the independently pinned Google reference.
"""
import argparse
import collections
import hashlib
import json
from pathlib import Path
import subprocess

import audit
from apply_legacy_graph import has_nontrivial_formals
from explain_graph import explain

SOURCE={
    31:"f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af",
    32:"f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af",
    33:"485d70679c9da7d5d25c1181fabbbbd45c699e0bdadc24d9936eb9dc20f9a18e",
    34:"2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171",
    35:"2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171",
}
BASE={
    31:"954be524373c2f865b6df2a90c3416e93735c0b4498631cc70587b8cd00199e7",
    32:"954d49faf43f8ea63dd5f1857d4d0d5dc427d03ea70ec70a37613277c7c1a02f",
    33:"6f59da59cb68a8cb9570dde92e0c692850be99b2a1d838c405c789cfb99a522f",
    34:"433d922a983f0d5b3ab400393ce0da6346e46c6db4b2baa92a90dca2154c7762",
    35:"ca9ce4a4f6be4badd051033ed30d88e49d65e61393c4f4f4137f7c3f62695873",
}
EXTRACTOR="cfb79f7bd947da4cfdc1139312f52613a5498dcf525448256e2c2c93d93e787d"
OFFICIAL34="6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"

def digest(path):
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def check(path,expected):
    if digest(path)!=expected:
        raise ValueError("pin mismatch: "+str(path))

def shape(row):
    return {k:row[k] for k in ("super","interfaces","signature")}

def enumerate_frontier(report, source_lines):
    if report["issues"]:
        raise ValueError("source extraction has unresolved issues")
    classes={c["name"]:c for c in report["classes"]}
    if len(classes)!=len(report["classes"]):
        raise ValueError("duplicate source class")
    enum_root=classes.get("java/lang/Enum")
    if enum_root is None or not has_nontrivial_formals(enum_root["signature"]):
        raise ValueError("Enum bound not proven")
    reverse=collections.defaultdict(set)
    # Both class and method source references count for owner-level potential.
    # No claim of residual/eligible graph until the exact target is provided.
    for owner,row in [(c["name"],c) for c in report["classes"]]+[(m["owner"],m) for m in report["methods"]]:
        for ref in set(row.get("references") or [])|set(row.get("enclosing") or []):
            if ref!=owner:reverse[ref].add(owner)
    def closure(root):
        reached={root}; stack=[root]
        while stack:
            for owner in sorted(reverse[stack.pop()]-reached):
                reached.add(owner);stack.append(owner)
        return reached-{root}
    def declaration(row):
        line=row["source"]["line"]
        if row["source"]["file"]!="libcore-current.txt" or not 1<=line<=len(source_lines):
            raise ValueError("bad source line")
        return source_lines[line-1].strip()
    entries={}
    for name,c in sorted(classes.items()):
        if c["super"]!="java/lang/Enum":continue
        if "enum " not in declaration(c):
            raise ValueError("enum shape not explicit in source: "+name)
        entries[name]={**shape(c),"sourceLine":c["source"]["line"],"declaration":declaration(c),
            "directPotentialOwners":sorted(reverse[name]),
            "transitivePotentialOwners":sorted(closure(name))}
    return {"enumRoot":{**shape(enum_root),"sourceLine":enum_root["source"]["line"],"declaration":declaration(enum_root)},
            "enumCount":len(entries),"classes":len(classes),"methods":len(report["methods"]),"enums":entries}

def reference_shapes(frontier,official,source_methods=()):
    result={}
    for name,entry in frontier["enums"].items():
        row=official.get(name)
        result[name]={"status":"missing-reference" if not row else ("exact" if shape(row)==shape(entry) else "shape-mismatch"),
                      "source":shape(entry),"official34":shape(row) if row else None}
    root=official.get("java/lang/Enum")
    method_rows=[]
    enum_owners=set(frontier["enums"])|{"java/lang/Enum"}
    for m in source_methods:
        if m["owner"] not in enum_owners:continue
        ref=official.get(m["owner"])
        member=ref["methods"].get(m["name"]+m["descriptor"]) if ref else None
        method_rows.append({"owner":m["owner"],"name":m["name"],"descriptor":m["descriptor"],
            "sourceLine":m["source"]["line"],"sourceSignature":m["signature"],
            "referenceSignature":member["signature"] if member else None,
            "status":"missing-descriptor" if member is None else ("exact" if member["signature"]==m["signature"] else "descriptor-only")})
    return {"enumRootExact":root is not None and shape(root)==shape(frontier["enumRoot"]),
            "counts":dict(collections.Counter(r["status"] for r in result.values())),
            "owners":result,"candidateMethodCounts":dict(collections.Counter(r["status"] for r in method_rows)),
            "candidateMethods":method_rows}

def main():
    cli=argparse.ArgumentParser(description=__doc__)
    for name in ("source_root","extractor","official34"):
        cli.add_argument(name,type=Path)
    cli.add_argument("--baseline",action="append",default=[],help="Optional exact private API=JAR (read-only).")
    args=cli.parse_args()
    check(args.extractor,EXTRACTOR);check(args.official34,OFFICIAL34)
    baselines={}
    for spec in args.baseline:
        a,sep,p=spec.partition("=")
        api=int(a)
        if not sep or api not in BASE or api in baselines:raise ValueError("invalid or duplicate baseline")
        path=Path(p);check(path,BASE[api]);baselines[api]=path
    reports={};frontiers={}
    for api,sha in SOURCE.items():
        src=args.source_root/str(api)/"libcore-current.txt";check(src,sha)
        report=json.loads(subprocess.check_output([str(args.extractor.resolve()),str(src)]))
        reports[api]=report
        frontiers[api]=enumerate_frontier(report,src.read_text().splitlines())
    common=set.intersection(*(set(f["enums"]) for f in frontiers.values()))
    stable=[n for n in sorted(common) if all(shape(f["enums"][n])==shape(frontiers[31]["enums"][n]) for f in frontiers.values())]
    official=audit.read_jar(args.official34)
    result={"sourceSHA256":SOURCE,"extractorSHA256":EXTRACTOR,"official34SHA256":OFFICIAL34,
            "privateBaselines":{api:{"sha256":sha,"status":"verified" if api in baselines else "unavailable"} for api,sha in BASE.items()},
            "scope":"source-potential only unless exact private baseline supplied; no SDK writes",
            "commonEnumRoots":sorted(common),"commonStableShapes":stable,
            "frontiers":frontiers,"official34":reference_shapes(frontiers[34],official,reports[34]["methods"]),
            "residualExact":{api:explain(reports[api],audit.read_jar(path),official if api==34 else None) for api,path in baselines.items()}}
    print(json.dumps(result,sort_keys=True,indent=2))

if __name__=="__main__":
    main()
