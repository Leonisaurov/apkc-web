#!/usr/bin/env python3
"""Actual javac compiler oracle across exact private candidates and reference."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess as s
from audit_enum_java_shape import check,JAR_PINS
from verify_argumented_enum import CANDIDATE,SIMPLE

CASES=("PaintEnumGood","PaintEnumCtorBad","PaintEnumCrossBad","PaintEnumHiddenBad","PaintEnumBoundBad","PaintEnumCompareBad")

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("jdk","base29","base30","candidate29","candidate30","reference34","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.base29,SIMPLE[29]),(a.base30,SIMPLE[30]),(a.candidate29,CANDIDATE[29]),(a.candidate30,CANDIDATE[30]),(a.reference34,JAR_PINS[34])):check(path,digest)
    fixtures=Path(__file__).resolve().parent/"fixtures"/"argumentedenum"
    a.out.mkdir();runner=a.out/"runner";runner.mkdir()
    s.run([str(a.jdk/"javac"),"-d",str(runner),str(fixtures/"ArgumentedEnumOracle.java")],check=True,timeout=120)
    targets={"base29":a.base29,"base30":a.base30,"candidate29":a.candidate29,"candidate30":a.candidate30,"reference34":a.reference34}
    result=s.run([str(a.jdk/"java"),"-Xmx512m","-cp",str(runner),"ArgumentedEnumOracle",str(fixtures),str(a.out/"results"),
                  *[k+"="+str(v) for k,v in targets.items()]],stdout=s.PIPE,stderr=s.PIPE,check=True,timeout=600)
    (a.out/"oracle.tsv").write_bytes(result.stdout)
    rows=[];positive_hashes={}
    expected_diagnostics={"PaintEnumCtorBad":"enum types may not be instantiated",
        "PaintEnumCrossBad":"incompatible types","PaintEnumHiddenBad":"cannot find symbol",
        "PaintEnumBoundBad":"not within bounds","PaintEnumCompareBad":"incompatible types"}
    for line in result.stdout.decode().splitlines():
        target,test,ok,count,codes=line.split("\t")
        accepted=ok=="true";count=int(count)
        expected=not target.startswith("base") and test.endswith("Good")
        directory=a.out/"results"/target/test
        classes=sorted(str(p.relative_to(directory/"classes")) for p in (directory/"classes").rglob("*.class"))
        log=(directory/"javac.log").read_text()
        row={"target":target,"case":test,"accepted":accepted,"classes":classes,"diagnosticCodes":codes.split(",") if codes else [],
             "decision":accepted==expected and count==(1 if expected else 0) and classes==([test+".class"] if expected else [])}
        if expected:
            positive_hashes[target]=sha(directory/"classes"/(test+".class"))
        else:
            needle=expected_diagnostics.get(test,"cannot find symbol")
            row["specificDiagnostic"]=needle in log
        rows.append(row)
    expected_cases={(target,case) for target in targets for case in CASES if not target.startswith("base") or case.endswith("Good")}
    if {(r["target"],r["case"]) for r in rows}!=expected_cases or len(rows)!=len(expected_cases):raise ValueError("unexpected oracle coverage")
    report={"results":rows,"positiveHashes":positive_hashes,"positiveClassBytesEqual":len(set(positive_hashes.values()))==1,
            "allDecisions":all(r["decision"] and r.get("specificDiagnostic",True) for r in rows)}
    (a.out/"summary.json").write_text(json.dumps(report,indent=2,sort_keys=True)+"\n")
    print(json.dumps(report,indent=2))
    if not report["positiveClassBytesEqual"] or not report["allDecisions"]:raise SystemExit(1)

if __name__=="__main__":main()
