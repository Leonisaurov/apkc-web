#!/usr/bin/env python3
"""Actual javac oracle for collection closure and complete leaf stages."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess as s
from audit_enum_java_shape import check,JAR_PINS
from verify_collection_closure import PLAN,FULL,LEAF
from verify_argumented_enum import CANDIDATE as BASE

FULL_CASES=("LeafFunctionsGood","LeafFunctionsBad","CollectionGood","CollectionGetBad","CollectionAssignBad",
            "StreamTypeBad","BaseStreamBoundBad","BoundedMethodsGood","EnumValueOfBad","OptionalThrowBad","OptionalCheckedBad")
BASE_CASES=("LeafFunctionsGood","CollectionGood","BoundedMethodsGood")
LEAF_CASES=("LeafFunctionsGood","LeafFunctionsBad","CollectionGood","BoundedMethodsGood")
POSITIVE={"LeafFunctionsGood","CollectionGood","BoundedMethodsGood"}
RECEIPTS={29:"321c6be1c634f366f2a17087367836ef6fd12141e5253eeb1a869c5857739525",
          30:"20b912bcffbfcf2c048a97d40cf427404a069ee984a7491ab4e7cb94e4963110"}

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("jdk","base29","base30","leaf29","leaf30","full29","full30","report29","report30","reference34","out"):
        p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.base29,BASE[29]),(a.base30,BASE[30]),(a.reference34,JAR_PINS[34])):check(path,digest)
    for api,report in ((29,a.report29),(30,a.report30)):
        check(report,RECEIPTS[api])
        verified=json.loads(report.read_text())
        if verified["api"]!=api:raise ValueError("wrong verification level")
        for kind,pins in (("leaf",LEAF),("full",FULL)):
            if verified[kind]["sha256"]!=pins[api] or verified[kind]["replay"]!="exact":
                raise ValueError("unverified closure receipt")
            check(getattr(a,kind+str(api)),pins[api])
    fixtures=Path(__file__).resolve().parent/"fixtures"/"collectionclosure"
    a.out.mkdir();runner=a.out/"runner";runner.mkdir()
    s.run([str(a.jdk/"javac"),"-d",str(runner),str(fixtures/"CollectionClosureOracle.java")],check=True,timeout=120)
    targets={n:getattr(a,n) for n in ("base29","base30","leaf29","leaf30","full29","full30","reference34")}
    expected={}
    for n in targets:
        cases=BASE_CASES if n.startswith("base") else LEAF_CASES if n.startswith("leaf") else FULL_CASES
        for case in cases:
            expected[(n,case)]=not n.startswith("base") and (case=="LeafFunctionsGood" if n.startswith("leaf") else case in POSITIVE)
    manifest=a.out/"cases.tsv";manifest.write_text("".join(n+"\t"+c+"\n" for n,c in expected))
    result=s.run([str(a.jdk/"java"),"-Xmx512m","-cp",str(runner),"CollectionClosureOracle",str(fixtures),str(manifest),str(a.out/"results"),
                  *[k+"="+str(v) for k,v in targets.items()]],stdout=s.PIPE,stderr=s.PIPE,check=True,timeout=600)
    (a.out/"oracle.tsv").write_bytes(result.stdout)
    rows=[];positive_hashes={}
    needles={"LeafFunctionsBad":("incompatible types",),"CollectionGetBad":("incompatible types",),
             "CollectionAssignBad":("incompatible types",),"StreamTypeBad":("incompatible types",),
             "BaseStreamBoundBad":("not within bounds",),"EnumValueOfBad":("cannot be applied","inference variable"),
             "OptionalThrowBad":("cannot be applied","inference variable"),"OptionalCheckedBad":("unreported exception",)}
    for line in result.stdout.decode().splitlines():
        n,c,ok,count,codes=line.split("\t")
        expected_ok=expected[(n,c)];accepted=ok=="true";count=int(count)
        d=a.out/"results"/n/c;classes=sorted(x.name for x in (d/"classes").rglob("*.class"))
        row={"target":n,"case":c,"expected":expected_ok,"accepted":accepted,"classes":classes,
             "diagnosticCodes":codes.split(",") if codes else [],
             "decision":accepted==expected_ok and count==(1 if expected_ok else 0) and classes==([c+".class"] if expected_ok else [])}
        if expected_ok and classes==[c+".class"]:
            positive_hashes.setdefault(c,{})[n]=sha(d/"classes"/(c+".class"))
        elif not expected_ok:
            log=(d/"javac.log").read_text()
            needle=needles.get(c,("does not take parameters","cannot be converted","not within bounds"))
            row["specificDiagnostic"]=any(x in log for x in needle)
        rows.append(row)
    if {(r["target"],r["case"]) for r in rows}!=set(expected) or len(rows)!=len(expected):raise ValueError("wrong oracle coverage")
    equal={c:len(set(v.values()))==1 for c,v in positive_hashes.items()}
    summary={"results":rows,"positiveHashes":positive_hashes,"positiveClassBytesEqual":equal,
             "allDecisions":all(r["decision"] and r.get("specificDiagnostic",True) for r in rows)}
    (a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
    print(json.dumps(summary,indent=2))
    if not summary["allDecisions"] or not all(equal.values()) or set(equal)!=POSITIVE:raise SystemExit(1)

if __name__=="__main__":main()
