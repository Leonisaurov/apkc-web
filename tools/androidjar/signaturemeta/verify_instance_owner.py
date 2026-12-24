#!/usr/bin/env python3
"""Independent typed owner signature-only delta and historical/reference corroboration."""
import argparse
import json
from pathlib import Path
import zipfile
import audit
from audit_enum_java_shape import check,REPORT_PINS,JAR_PINS,digest
from verify_collection_closure import FULL,verify_delta

PLAN={29:"bb49754ab11d25ef0e07ada019701a8df4acd2e82e7216a5d4c1ad3318aeff0d",
      30:"547369875915670d23bc58d3638ad734eed5bb53339fce056b337dbdff962ace"}
CANDIDATE={29:"54189bc2decc84c3d04917378a160b4d0c10aaf138b76163a238837b9a5d1b55",
           30:"67df72e27d469bd101212302eb90990bc27651ab8768db8517e99f4efcf4fcb8"}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=(29,30))
    for n in ("full","candidate","replay","plan","report","reference34","report34"):p.add_argument(n,type=Path)
    a=p.parse_args()
    if a.api not in PLAN or a.api not in CANDIDATE:raise ValueError("unverified owner plan pins")
    for path,sha in ((a.full,FULL[a.api]),(a.candidate,CANDIDATE[a.api]),(a.replay,CANDIDATE[a.api]),
                     (a.plan,PLAN[a.api]),(a.report,REPORT_PINS[a.api]),(a.reference34,JAR_PINS[34]),(a.report34,REPORT_PINS[34])):check(path,sha)
    plan=json.loads(a.plan.read_text());owner=plan["owner"]
    added={m["name"]+m["descriptor"]:m["signature"] for m in plan["allTypedOwnerMethods"] if m["status"]=="add"}
    result=verify_delta(a.full,a.candidate,a.replay,{"ownerChanges":{owner:{"classSignature":None,"methodSignatures":added}}},"owner")
    report=json.loads(a.report.read_text());ref_report=json.loads(a.report34.read_text())
    declared={m["name"]+m["descriptor"]:m["signature"] for m in report["methods"] if m["owner"]==owner}
    reference={m["name"]+m["descriptor"]:m["signature"] for m in ref_report["methods"] if m["owner"]==owner}
    if declared!={m["name"]+m["descriptor"]:m["signature"] for m in plan["allTypedOwnerMethods"]}:
        raise ValueError("not all historical owner methods accounted for")
    with zipfile.ZipFile(a.candidate) as jar,zipfile.ZipFile(a.reference34) as ref:
        own=audit.parse_class(jar.read(owner+".class"))
        official=audit.parse_class(ref.read(owner+".class"))
        if own["signatureSeen"]:raise ValueError("nongeneric owner got class signature")
        for key,sig in declared.items():
            if (own["methods"][key]["signature"]!=sig or reference.get(key)!=sig or
                official["methods"].get(key,{}).get("signature")!=sig):
                raise ValueError("historical/reference typed method mismatch "+key)
    print(json.dumps({"api":a.api,"owner":owner,"candidate":result,"typedOwnerMethods":len(declared),
                      "official34SignatureEqual":len(declared),"ownerClassSignature":"absent as source","added":len(added)},
                     indent=2,sort_keys=True))

if __name__=="__main__":main()
