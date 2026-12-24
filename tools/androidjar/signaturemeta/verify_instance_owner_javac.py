#!/usr/bin/env python3
"""Actual Java compiler oracle for entire typed instance owner (baseline/raw controls)."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess as s
from audit_enum_java_shape import check,JAR_PINS
from verify_collection_closure import FULL
from verify_instance_owner import CANDIDATE

COMMON=("PackageOwnerGood","PackageOwnerReturnBad","PackageOwnerListBad","PackageOwnerPreferredBad","PackageOwnerSetBad")
MIME=("PackageOwnerMimeGood","PackageOwnerMimeBad")
RAW_ACCEPT={"PackageOwnerListBad","PackageOwnerPreferredBad","PackageOwnerSetBad","PackageOwnerMimeBad"}

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("jdk","base29","base30","candidate29","candidate30","reference34","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.base29,FULL[29]),(a.base30,FULL[30]),(a.candidate29,CANDIDATE[29]),(a.candidate30,CANDIDATE[30]),(a.reference34,JAR_PINS[34])):check(path,digest)
    root=Path(__file__).resolve().parent/"fixtures";fixtures=root/"instanceowner"
    a.out.mkdir();runner=a.out/"runner";runner.mkdir()
    s.run([str(a.jdk/"javac"),"-d",str(runner),str(root/"collectionclosure"/"CollectionClosureOracle.java")],check=True,timeout=120)
    targets={n:getattr(a,n) for n in ("base29","base30","candidate29","candidate30","reference34")}
    expected={}
    for n in targets:
        # Preserve 29 lack of API30 descriptors as explicit controls.
        for case in COMMON+MIME:
            if n.endswith("29") and case in MIME:ok=False
            elif n.startswith("base"):ok=case in RAW_ACCEPT
            else:ok=case.endswith("Good")
            expected[(n,case)]=ok
    manifest=a.out/"cases.tsv";manifest.write_text("".join(n+"\t"+c+"\n" for n,c in expected))
    result=s.run([str(a.jdk/"java"),"-Xmx512m","-cp",str(runner),"CollectionClosureOracle",str(fixtures),str(manifest),str(a.out/"results"),
                  *[k+"="+str(v) for k,v in targets.items()]],stdout=s.PIPE,stderr=s.PIPE,check=True,timeout=600)
    (a.out/"oracle.tsv").write_bytes(result.stdout)
    rows=[];hashes={}
    for line in result.stdout.decode().splitlines():
        n,c,ok,count,codes=line.split("\t");expected_ok=expected[(n,c)];accepted=ok=="true";count=int(count)
        d=a.out/"results"/n/c;classes=sorted(x.name for x in (d/"classes").rglob("*.class"))
        log=(d/"javac.log").read_text()
        row={"target":n,"case":c,"expected":expected_ok,"accepted":accepted,"classes":classes,
             "diagnosticCodes":codes.split(",") if codes else [],"decision":accepted==expected_ok and count==(1 if expected_ok else 0) and classes==([c+".class"] if expected_ok else [])}
        if expected_ok and classes==[c+".class"]:
            if not n.startswith("base"):
                hashes.setdefault(c,{})[n]=sha(d/"classes"/(c+".class"))
            else:row["rawControlAccepted"]=True
        elif not expected_ok:
            # 29 explicitly lacks the two 30 descriptors. For other
            # negatives require actual incompatibility / method-resolution
            # diagnostics, not errors caused by absent tooling.
            needles=("cannot find symbol",) if n.endswith("29") and c in MIME else ("incompatible types","cannot be applied","cannot be converted","cannot find symbol")
            row["specificDiagnostic"]=any(x in log for x in needles)
        rows.append(row)
    if {(r["target"],r["case"]) for r in rows}!=set(expected) or len(rows)!=len(expected):raise ValueError("wrong oracle coverage")
    equal={c:len(set(v.values()))==1 for c,v in hashes.items()}
    summary={"results":rows,"positiveHashes":hashes,"positiveClassBytesEqual":equal,
             "allDecisions":all(r["decision"] and r.get("specificDiagnostic",True) for r in rows)}
    (a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n");print(json.dumps(summary,indent=2))
    if not summary["allDecisions"] or not all(equal.values()) or set(equal)!={"PackageOwnerGood","PackageOwnerMimeGood"}:raise SystemExit(1)

if __name__=="__main__":main()
