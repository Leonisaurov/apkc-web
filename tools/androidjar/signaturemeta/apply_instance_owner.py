#!/usr/bin/env python3
"""Private complete nongeneric instance-owner signatures, after exact collection closure."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import zipfile
import audit
import audit_enum_java_shape as provenance
import apply_legacy_graph
from apply_collection_closure import INVENTORY_SHA,verify_source_scope
from apply_pilot import write_candidate
from verify_collection_closure import PLAN,FULL

# Exact successful collection stage input pins are filled from independent
# verified candidate artifacts, never from guessed class metadata.
JAVAC_ORACLE="c7b2ccb015ccb0b6f1301b9bcf883da382cf7f70934360f0bba93210f92d7e52"


def source_header(lines, owner, method):
    """Require same public nongeneric top-level class and exact package."""
    idx=method["source"]["line"]-1
    candidates=[i for i in range(idx-1,-1,-1) if lines[i].startswith("  ") and not lines[i].startswith("    ") and lines[i].endswith(" {")]
    if not candidates:raise ValueError("no owner declaration")
    header=candidates[0];simple=owner.rsplit("/",1)[1]
    if not re.match(r"^  public (?:abstract |final )?class "+re.escape(simple)+r"(?: |\{)",lines[header]) or "<" in lines[header]:
        raise ValueError("source owner is not a proven nongeneric class")
    packages=[i for i in range(header-1,-1,-1) if lines[i].startswith("package ")]
    if not packages or lines[packages[0]]!="package "+owner.rsplit("/",1)[0].replace("/",".")+" {":
        raise ValueError("source owner package mismatch")
    if any(lines[i]=="  }" for i in range(header+1,idx)):
        raise ValueError("source method outside owner")


def instance_method_prerequisites(method,flags,closure,target_names):
    typed=set(re.findall(r"L([A-Za-z0-9_$/]+)<",method["signature"]))
    if (method["status"] not in ("equal","add") or method["ownerSignature"] or not method["signature"].startswith("(")
        or not typed or not typed<=closure or method.get("enclosing") or not set(method["references"])<=target_names
        or len(flags)!=1 or flags[0]&8 or not flags[0]&5):
        raise ValueError("incomplete instance owner method proof "+method["name"])
    return typed


def plan(api,owner,source,report_path,inventory_path,full,full_plan,javac_receipt):
    if api not in FULL or not JAVAC_ORACLE:
        raise ValueError("validated closure pins not installed")
    provenance.check(full,FULL[api]);provenance.check(full_plan,PLAN[api]);provenance.check(javac_receipt,JAVAC_ORACLE)
    provenance.check(source,apply_legacy_graph.SOURCE[api]);provenance.check(report_path,provenance.REPORT_PINS[api])
    provenance.check(inventory_path,INVENTORY_SHA)
    proof=json.loads(full_plan.read_text())
    receipt=json.loads(javac_receipt.read_text())
    if not receipt["allDecisions"] or not all(receipt["positiveClassBytesEqual"].values()):
        raise ValueError("full collection javac oracle not passed")
    closure=set(proof["closure"]);lines=source.read_text().splitlines()
    report=json.loads(report_path.read_text())
    report,quarantine=apply_legacy_graph.isolate_legacy_issue(api,report,lines)
    target=audit.read_jar(full);checked=audit.plan(report,target)
    classes={c["name"]:c for c in checked["classes"]}
    if any(classes[n]["status"]!="equal" for n in closure) or any(m["status"]!="equal" for m in checked["methods"] if m["owner"] in closure):
        raise ValueError("collection prerequisite closure incomplete")
    if "$" in owner or owner in classes or owner not in target or target[owner]["signatureSeen"] or any(i["owner"]==owner for i in report["issues"]):
        raise ValueError("owner class signature or source not proven nongeneric")
    inventory={c["Name"]:c for c in json.loads(inventory_path.read_text())[f"{api}-framework"]}
    inv=inventory[owner];actual=target[owner]
    if not inv["Flags"]&1 or inv["Flags"]&(0x200|0x4000) or (inv["Super"] or "java/lang/Object",inv["Interfaces"] or [])!=(actual["super"],actual["interfaces"]):
        raise ValueError("owner class hierarchy or kind differs")
    class_row={"name":owner,"super":actual["super"],"interfaces":actual["interfaces"],"status":"equal"}
    # All source generic candidates of this owner are admitted together
    # or none are. No list of per-application or per-method overrides.
    rows=[m for m in checked["methods"] if m["owner"]==owner]
    if not rows:raise ValueError("no typed source methods")
    changes={}
    method_flags={(v["Name"],v["Descriptor"]):v["Flags"] for v in inv["Members"] if v["Kind"]=="method"}
    records=[]
    for m in rows:
        flags=method_flags[(m["name"],m["descriptor"])]
        typed=instance_method_prerequisites(m,flags,closure,target.keys())
        source_header(lines,owner,m)
        records.append({"name":m["name"],"descriptor":m["descriptor"],"signature":m["signature"],
                        "source":m["source"],"typedPrerequisites":sorted(typed),"status":m["status"]})
        if m["status"]=="add":changes[m["name"]+m["descriptor"]]=m["signature"]
    if not changes:raise ValueError("no signature additions")
    with zipfile.ZipFile(full) as z:
        flags=verify_source_scope(z,lines,inventory,{owner:class_row},{owner:rows},{owner})[owner]
    return {"api":api,"owner":owner,"baseSHA256":FULL[api],"collectionPlanSHA256":PLAN[api],"javacOracleSHA256":JAVAC_ORACLE,
            "sourceSHA256":apply_legacy_graph.SOURCE[api],"reportSHA256":provenance.REPORT_PINS[api],"inventorySHA256":INVENTORY_SHA,
            "scope":"private complete nongeneric instance owner metadata; no method subset or catalog publication",
            "sourceQuarantine":quarantine,"methodAdds":len(changes),"allTypedOwnerMethods":records,"verifiedNewFlags":flags},{owner:changes}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=(29,30));p.add_argument("owner")
    for n in ("source","report","inventory","full","full_plan","javac_receipt"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args();result,changes=plan(a.api,a.owner,a.source,a.report,a.inventory,a.full,a.full_plan,a.javac_receipt)
    encoded=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode();sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode cannot accept digest")
        print(encoded.decode(),end="");return
    if a.out.exists() or a.verified_plan_sha!=sha:raise ValueError("new private output and exact plan digest required")
    write_candidate(a.full,a.out,changes)
    print(json.dumps({"planSHA256":sha,"outputSHA256":provenance.digest(a.out),"methodAdds":result["methodAdds"]},sort_keys=True,indent=2))

if __name__=="__main__":main()
