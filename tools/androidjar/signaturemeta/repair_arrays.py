#!/usr/bin/env python3
"""Exact-source and official API34 corroborated Arrays Signature repair/admission."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import tempfile
import zipfile
import audit
import apply_utility
from apply_pilot import SOURCE,digest,insert_signatures
from project_interface_code import verifier

BASE={34:"2cf4b0b8759eb0c70a730d3f7fbe919a89452b7bee589e222f3e898d5d539810",
      35:"6c9f3f90b02147604115bb1fb1a9023a033209ccf1c326d7f1849c6e269f98c3"}
OFFICIAL34="6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"
OWNER="java/util/Arrays"
ENTRY=OWNER+".class"
CONFLICTS={"compare([Ljava/lang/Comparable;II[Ljava/lang/Comparable;II)I",
           "compare([Ljava/lang/Comparable;[Ljava/lang/Comparable;)I",
           "parallelSort([Ljava/lang/Comparable;)V","parallelSort([Ljava/lang/Comparable;II)V"}


def signature_pointer(data,parsed,key):
    m=parsed["methods"][key]
    pos=m["countAt"]+2
    found=[]
    for _ in range(audit.u2(data,m["countAt"])):
        name=parsed["cp"][audit.u2(data,pos)]
        size=audit.u4(data,pos+2)
        if name==(1,"Signature"):
            if size!=2:raise ValueError("bad Signature length")
            found.append(pos+6)
        pos+=6+size
    if pos!=m["end"] or len(found)!=1:raise ValueError("bad Signature attribute")
    return found[0]


def replace_signatures(data,replacements):
    """Only replace existing verified attribute's UTF8 index; exact inverse."""
    parsed=audit.parse_class(data)
    count=parsed["cpCount"]
    indexes={v[1]:i for i,v in parsed["cp"].items() if v[0]==1}
    tail=bytearray();new_count=count
    result=bytearray(data);undo_pointers=[]
    for key,(old,new) in sorted(replacements.items()):
        if parsed["methods"][key]["signature"]!=old or not old or old==new:
            raise ValueError("old Signature differs or replacement not needed")
        pos=signature_pointer(data,parsed,key)
        orig=audit.u2(data,pos)
        if new not in indexes:
            raw=new.encode("ascii")
            if new_count>=65535 or len(raw)>65535:raise ValueError("constant pool limit")
            indexes[new]=new_count;new_count+=1
            tail.extend(b"\x01"+struct.pack(">H",len(raw))+raw)
        result[pos:pos+2]=struct.pack(">H",indexes[new]);undo_pointers.append((pos,orig))
    result[parsed["cpEnd"]:parsed["cpEnd"]]=tail
    result[8:10]=struct.pack(">H",new_count)
    result=bytes(result)
    updated=audit.parse_class(result)
    reverse=bytearray(result)
    for key,(_,new) in replacements.items():
        if updated["methods"][key]["signature"]!=new:raise ValueError("Signature not replaced")
    del reverse[parsed["cpEnd"]:updated["cpEnd"]]
    for pos,old in undo_pointers:reverse[pos:pos+2]=struct.pack(">H",old)
    reverse[8:10]=struct.pack(">H",count)
    if reverse!=data:raise ValueError("replacement not exactly reversible")
    return result


def verify_only_signatures(before,after,expected):
    h,f,m,a=verifier.parse_class(before);h2,f2,m2,a2=verifier.parse_class(after)
    if (h,f,a,m.keys())!=(h2,f2,a2,m2.keys()):raise ValueError("class metadata changed")
    remaining=set(expected)
    for k,(flags,attrs) in m.items():
        key=b"".join(k).decode("ascii")
        flag2,attrs2=m2[k]
        target=expected.get(key)
        if target is not None:
            remaining.remove(key)
            old,new=target
            old_attr=(1,old.encode()) if old else None
            if attrs.get("Signature")!=old_attr or attrs2.get("Signature")!=(1,new.encode()):raise ValueError("Signature pair differs")
            attrs={k:v for k,v in attrs.items() if k!="Signature"}
            attrs2={k:v for k,v in attrs2.items() if k!="Signature"}
        if flags!=flag2 or attrs!=attrs2:raise ValueError("non-Signature method metadata changed")
    if remaining:raise ValueError("unverified method")


def zip_replace(base,out,changed):
    with zipfile.ZipFile(base) as src,zipfile.ZipFile(out,"w") as dst:
        dst.comment=src.comment
        for info in src.infolist():dst.writestr(copy.copy(info),changed if info.filename==ENTRY else src.read(info))
    with zipfile.ZipFile(base) as a,zipfile.ZipFile(out) as b:
        if a.namelist()!=b.namelist() or {n for n in a.namelist() if a.read(n)!=b.read(n)}!={ENTRY}:
            raise ValueError("unexpected ZIP change")


def plan_repair(report,target,reference,source_lines):
    if report["issues"]:raise ValueError("source extractor issues")
    ref=reference[OWNER];base=target[OWNER]
    for c in (ref,base):
        if c["signatureSeen"] or c["super"]!="java/lang/Object" or c["interfaces"]:raise ValueError("owner proof differs")
    checked=audit.plan(report,target)
    proof,_=apply_utility.source_owners(source_lines)
    if OWNER not in proof or any(c["name"]==OWNER for c in checked["classes"]):raise ValueError("owner source shape differs")
    rows=[m for m in checked["methods"] if m["owner"]==OWNER]
    keys=[m["name"]+m["descriptor"] for m in rows]
    if len(keys)!=29 or len(set(keys))!=len(keys):raise ValueError("unexpected source candidates")
    replaces={};adds={}
    for m,key in zip(rows,keys):
        if m["ownerSignature"] or m.get("enclosing") or m["source"]["file"]!="libcore-current.txt" or not proof[OWNER]["line"]<m["source"]["line"]<proof[OWNER]["endLine"]:
            raise ValueError("method owner proof differs")
        # Independent exact SDK34 classfile corroborates the source. In 35
        # the exact source hash, owner and descriptors are also required;
        # reference binary is only API34, not asserted to be API35.
        refm=ref["methods"].get(key)
        if not refm or not refm["signatureSeen"] or refm["signature"]!=m["signature"]:raise ValueError("reference declaration differs")
        if m["status"]=="existing-conflict":replaces[key]=(m["existing"],m["signature"])
        elif m["status"]=="add":adds[key]=m["signature"]
        elif m["status"]!="equal":raise ValueError("method prerequisite or descriptor differs")
    if set(replaces)!=CONFLICTS or len(adds)!=23:raise ValueError("unexpected conflict/addition set")
    return rows,replaces,adds


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=BASE)
    for n in ("source","extractor","base","official34"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    if a.source.name!="libcore-current.txt" or digest(a.source)!=SOURCE or digest(a.base)!=BASE[a.api] or digest(a.official34)!=OFFICIAL34:
        raise ValueError("source/base/reference not pinned")
    report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(a.source)]))
    lines=a.source.read_text().splitlines();target=audit.read_jar(a.base)
    rows,replacements,adds=plan_repair(report,target,audit.read_jar(a.official34),lines)
    with zipfile.ZipFile(a.base) as z:old=z.read(ENTRY)
    repaired=replace_signatures(old,replacements)
    verify_only_signatures(old,repaired,replacements)
    # Re-run existing whole-owner utility admission on repaired bytes, not
    # a hand-picked member list. The four conflicts must now be equal and
    # every remaining generic prerequisite and flag must pass unchanged.
    with tempfile.TemporaryDirectory() as t:
        intermediate=Path(t)/"repair.jar";zip_replace(a.base,intermediate,repaired)
        utility,changes=apply_utility.plan_utility(report,audit.read_jar(intermediate),lines,intermediate,max_owners=1,max_methods=30)
    if changes!={OWNER:adds} or utility["rejectedOwners"].get(OWNER):raise ValueError("whole-owner admission rejected")
    final=insert_signatures(repaired,adds)
    verify_only_signatures(old,final,{**replacements,**{k:("",v) for k,v in adds.items()}})
    plan={"api":a.api,"sourceSHA256":SOURCE,"baseSHA256":BASE[a.api],"official34SHA256":OFFICIAL34,
          "replacements":replacements,"additions":adds,"sourceRecords":rows,"utilityAdmission":utility["selectedOwners"]}
    encoded=(json.dumps(plan,sort_keys=True,indent=2)+"\n").encode();sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(),end="");return
    if a.out.exists() or a.verified_plan_sha!=sha:raise ValueError("new output and exact plan digest required")
    a.out.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix=".arrays-",dir=a.out.parent);os.close(fd);path=Path(tmp)
    try:
        zip_replace(a.base,path,final);os.link(path,a.out)
    finally:path.unlink(missing_ok=True)
    print(json.dumps({"planSHA256":sha,"outputSHA256":digest(a.out),"replacements":len(replacements),"additions":len(adds)},indent=2))

if __name__=="__main__":main()
