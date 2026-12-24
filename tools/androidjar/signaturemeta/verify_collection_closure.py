#!/usr/bin/env python3
"""Independent closed-cohort signature-only archive delta and replay check."""
import argparse
import json
from pathlib import Path
import zipfile
import audit
from apply_pilot import insert_signatures
from project_interface_code import verifier
from audit_enum_java_shape import check,digest,REPORT_PINS
from verify_argumented_enum import CANDIDATE as BASE

PLAN={29:"ddf8bf67c59f24cccb447288c7bee7ff0ae1d567331679e81d380ace6a485cf6",
      30:"3105dbcf4712397ef77ebb3eae0ba13fc0089c30094fbb05bebea572a372c099"}

FULL={29:"2881cacf79f1172576e97ad5c17edca33782e34305a446046de2c2493f462f9f",
      30:"d841d52f2008dc5af7c50f9847b2f8004b29073d90216e72bcdaae43a40f2fec"}
LEAF={29:"919cc3e7954788289f508a7296c1a6cbb5758041af74f49c3198f9e9d63fbbdd",
      30:"1557032b667f6b6e1c83b73363649cd4587dabc4197c26e79e8a894be83219f6"}


def verify_delta(base,out,replay,plan,kind):
    if digest(out)!=digest(replay):raise ValueError("replay differs")
    changes=plan[kind+"Changes"]
    with zipfile.ZipFile(base) as src,zipfile.ZipFile(out) as dst:
        if src.namelist()!=dst.namelist():raise ValueError("archive inventory differs")
        actual={n for n in src.namelist() if src.read(n)!=dst.read(n)}
        if actual!={n+".class" for n in changes}:raise ValueError("unexpected changed entries")
        for n,record in sorted(changes.items()):
            old,new=(z.read(n+".class") for z in (src,dst))
            expected={}
            if record["classSignature"] is not None:expected[None]=record["classSignature"]
            expected.update(record["methodSignatures"])
            # insert_signatures validates exact byte reversal internally.
            if insert_signatures(old,expected)!=new:raise ValueError("signature-only reversal differs")
            h,f,m,a=verifier.parse_class(old);h2,f2,m2,a2=verifier.parse_class(new)
            if h!=h2 or f!=f2 or m.keys()!=m2.keys():raise ValueError("class/field/method descriptor changed")
            for k,(flag,attrs) in m.items():
                nf,na=m2[k]
                key=(k[0]+k[1]).decode()
                if flag!=nf:raise ValueError("method flags changed")
                if key in expected:
                    if "Signature" in attrs or set(na)!=set(attrs)|{"Signature"} or any(na[v]!=attrs[v] for v in attrs):
                        raise ValueError("method attrs changed beyond added signature")
                elif attrs!=na:raise ValueError("unselected method changed")
            if record["classSignature"] is not None:
                if "Signature" in a or set(a2)!=set(a)|{"Signature"} or any(a2[v]!=a[v] for v in a):
                    raise ValueError("class attrs changed beyond added signature")
            elif a!=a2:raise ValueError("unselected class attrs changed")
    return {"sha256":digest(out),"changedEntries":len(actual),"replay":"exact","metadataOnly":"verified delta and reversal"}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=PLAN)
    for n in ("base","full","full_replay","leaf","leaf_replay","plan","report"):p.add_argument(n,type=Path)
    a=p.parse_args();check(a.base,BASE[a.api]);check(a.plan,PLAN[a.api]);check(a.report,REPORT_PINS[a.api])
    check(a.full,FULL[a.api]);check(a.full_replay,FULL[a.api]);check(a.leaf,LEAF[a.api]);check(a.leaf_replay,LEAF[a.api])
    plan=json.loads(a.plan.read_text())
    full=verify_delta(a.base,a.full,a.full_replay,plan,"full");leaf=verify_delta(a.base,a.leaf,a.leaf_replay,plan,"leaf")
    report=json.loads(a.report.read_text())
    for out,cohort in ((a.full,plan["closure"]),(a.leaf,plan["leafClosure"])):
        checked=audit.plan(report,audit.read_jar(out))
        remains=[r for r in checked["classes"] if r["name"] in cohort and r["status"]!="equal"]
        remains+=[r for r in checked["methods"] if r["owner"] in cohort and r["status"]!="equal"]
        if remains:raise ValueError("incomplete selected source owner closure")
    print(json.dumps({"api":a.api,"full":full,"leaf":leaf,"fullCounts":plan["fullCounts"],"leafCounts":plan["leafCounts"],
                      "closureComplete":"all selected source signatures exact after projection"},indent=2,sort_keys=True))

if __name__=="__main__":main()
