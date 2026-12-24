#!/usr/bin/env python3
"""Digest-gated generic methods on explicitly nongeneric static utility owners."""
import argparse
import collections
import hashlib
import json
from pathlib import Path
import re
import subprocess
import zipfile
import audit
import apply_graph
from apply_pilot import SOURCE,digest,write_candidate
from explain_graph import ROUND8_FINAL as BASE

# First bounded front only; extend package families after their own evidence.
PACKAGES={"java.util","java.util.stream"}
OWNER=re.compile(r"  public (final )?class ([A-Za-z_$][A-Za-z0-9_$]*) \{")
STATIC=re.compile(r"^    method (?:@[A-Za-z0-9_.$]+(?:\([^\n]*?\))? )*public static (final )?")
ROUND2_BASE={34:"2c74cee5ba551cdffcd6e70fcc573c35f80af6db261f21ad807a6efee549fa89",
             35:"31594ba6ce19e58eb96f416d01150b7f1708aa88d894cdfe418d67e75aeaa9ec"}
MAX_OWNERS=2
MAX_METHODS=120


def source_owners(lines):
    """Prove only simple top-level classes with no type formals or parents.

    Record exact line ranges. Any other class shape is not evidence.
    A utility owner must have exclusively public static method declarations;
    other constructs are not silently interpreted as that grammar.
    """
    pkg=None
    found={}
    skip=[]
    i=0
    while i<len(lines):
        line=lines[i]
        if line.startswith("package ") and line.endswith(" {"):
            pkg=line[8:-2]
        elif line=="}":pkg=None
        elif pkg in PACKAGES and line.startswith("  ") and not line.startswith("    ") and line.endswith(" {"):
            start=i
            i+=1
            while i<len(lines) and lines[i]!="  }":
                if not lines[i].startswith("    "):
                    raise ValueError("unrecognized member boundary in utility package")
                i+=1
            if i==len(lines):raise ValueError("unterminated source class")
            owner=OWNER.fullmatch(line)
            rows=lines[start+1:i]
            if not owner or not rows or any(not (STATIC.match(r) or r.startswith("    field ")) for r in rows):
                skip.append({"line":start+1,"declaration":line.strip(),"reason":"unsupported owner or non-static member"})
            else:
                name=pkg.replace(".","/")+"/"+owner.group(2)
                if name in found:raise ValueError("duplicate source owner")
                found[name]={"line":start+1,"endLine":i+1,"declaration":line.strip(),"final":bool(owner.group(1))}
        i+=1
    return found,skip


def plan_utility(report,target,lines,jar,max_owners=MAX_OWNERS,max_methods=MAX_METHODS):
    proof,unsupported=source_owners(lines)
    if report["issues"]:raise ValueError("source extractor issues")
    raw=[(m["owner"],m["name"],m["descriptor"]) for m in report["methods"]]
    if len(raw)!=len(set(raw)):raise ValueError("duplicate source method candidate")
    c_names=[c["name"] for c in report["classes"]]
    if len(c_names)!=len(set(c_names)):raise ValueError("duplicate source class candidate")
    checked=audit.plan(report,target)
    classes={c["name"]:c for c in checked["classes"]}
    graph,_=apply_graph.graph_plan(report,target)
    grouped=collections.defaultdict(list)
    for m in checked["methods"]:
        if m["owner"] in proof:grouped[m["owner"]].append(m)
    viable=[]
    rejected={}
    with zipfile.ZipFile(jar) as z:
        for n,rows in sorted(grouped.items()):
            pr=proof[n]
            t=target.get(n)
            reasons=[]
            if n in classes or t is None or t["signatureSeen"] or t["super"]!="java/lang/Object" or t["interfaces"]:
                rejected[n]=["owner-shape-or-existing-Signature"];continue
            data=z.read(n+".class")
            flags=audit.u2(data,t["cpEnd"])
            if not flags&1 or flags&(0x0200|0x0400|0x2000|0x4000) or bool(flags&0x0010)!=pr["final"]:
                rejected[n]=["owner-flags"];continue
            adds={}
            for row in rows:
                key=row["name"]+row["descriptor"]
                src=row["source"]
                line=src["line"]
                if row["ownerSignature"] or row.get("enclosing") or src["file"]!="libcore-current.txt" or not pr["line"]<line<pr["endLine"]:
                    reasons.append(key+":owner-scope");continue
                declaration=lines[line-1]
                match=STATIC.match(declaration)
                if not match or not re.search(r"(?<![A-Za-z0-9_$])"+re.escape(row["name"])+r"\(",declaration):
                    reasons.append(key+":source-member");continue
                if row["status"] not in ("add","equal"):
                    reasons.append(key+":"+row["status"]);continue
                # No class Signature is added here. Every generic reference
                # must already have exact independently admitted metadata.
                refs=set(row.get("references") or [])&classes.keys()
                refs|=set(re.findall(r"L([A-Za-z0-9_$/]+)<",row["signature"]))
                unresolved=sorted(x for x in refs if x not in classes or classes[x]["status"]!="equal" or x in graph["rejected"])
                if unresolved:
                    reasons.append(key+":generic-prerequisite:"+",".join(unresolved));continue
                old=t["methods"][key]
                mflags=audit.u2(data,old["countAt"]-6)
                if mflags&9 != 9 or bool(mflags&0x10)!=bool(match.group(1)) or bool(mflags&0x80)!=("..." in declaration):
                    reasons.append(key+":member-flags");continue
                if row["status"]=="add":adds[key]=row["signature"]
            # Keep whole-owner transactions; no partial promotion past conflict.
            if reasons:rejected[n]=sorted(reasons)
            elif adds:viable.append((n,adds))
    selected={}
    for n,adds in sorted(viable,key=lambda p:(-len(p[1]),p[0])):
        if len(selected)>=max_owners:break
        if sum(len(v) for v in selected.values())+len(adds)<=max_methods:selected[n]=adds
    result={"sourceOwnerProofs":proof,"unsupportedDeclarations":unsupported,"rejectedOwners":rejected,
            "eligibleOwners":[{"owner":n,"methodAdds":len(v)} for n,v in sorted(viable)],
            "selectedOwners":sorted(selected),"methodAdds":sum(len(v) for v in selected.values()),
            "budget":{"owners":max_owners,"methods":max_methods},
            "selectedRecords":[m for n in sorted(selected) for m in grouped[n] if m["name"]+m["descriptor"] in selected[n]]}
    return result,selected


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--round",type=int,choices=(1,2),default=1)
    p.add_argument("api",type=int,choices=BASE)
    for n in ("source","extractor","base"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path)
    p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    bas=(BASE if a.round==1 else ROUND2_BASE)[a.api]
    if a.source.name!="libcore-current.txt" or digest(a.source)!=SOURCE or digest(a.base)!=bas:
        raise ValueError("source/base not pinned")
    report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(a.source)]))
    plan,changes=plan_utility(report,audit.read_jar(a.base),a.source.read_text().splitlines(),a.base,**({"max_owners":3,"max_methods":20} if a.round==2 else {}))
    plan.update(api=a.api,sourceSHA256=SOURCE,baseSHA256=bas)
    encoded=(json.dumps(plan,sort_keys=True,indent=2)+"\n").encode()
    sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(),end="");return
    if a.out.exists() or not changes or a.verified_plan_sha!=sha:
        raise ValueError("new output, nonempty plan and exact dry-run digest required")
    write_candidate(a.base,a.out,changes)
    print(json.dumps({"planSHA256":sha,"outputSHA256":digest(a.out),"selectedOwners":plan["selectedOwners"],"methodAdds":plan["methodAdds"]},indent=2))

if __name__=="__main__":main()
