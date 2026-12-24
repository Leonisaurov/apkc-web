#!/usr/bin/env python3
"""Independent archive/metadata delta check for private argumented-enum projection."""
import argparse
import hashlib
import json
from pathlib import Path
import zipfile
import audit
from audit_enum_java_shape import check, inspect_binary, JAR_PINS, digest
from project_interface_code import verifier
from project_enum_pilot import inner_access_offset,with_inner_access
from verify_simple_enum import CANDIDATE as SIMPLE

PLAN={29:"896b6f3a3779e005865b62a7493e2445f6ddf08933812122737e54f2779a3aff",
      30:"8720b5cbef23aabab44167ef11759b92e446400ca9b32c996f3fe2ffece000ef"}


CANDIDATE={29:"c5d2c1bee2f54441a2eb16b092d4cbf7a9f2f47032bc9370066e7cace3a07dc1",
           30:"6ed145f2abc16c7f002e1a99f5a2c3dea658c72dd21f346723cb680e6d112d70"}


def inner_refs(z,names):
    found={n:[] for n in names}
    encoded={n.encode():n for n in names}
    for entry in z.namelist():
        if not entry.endswith(".class"):continue
        data=z.read(entry)
        if not any(n in data for n in encoded):continue
        _,_,_,attrs=verifier.parse_class(data)
        for row in attrs.get("InnerClasses",()):
            name=row[0][1][1]
            if name in encoded:found[encoded[name]].append((entry,row[3]))
    return {n:sorted(rows) for n,rows in found.items()}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=PLAN)
    for n in ("simple","candidate","replay","plan","reference34"):p.add_argument(n,type=Path)
    a=p.parse_args()
    check(a.simple,SIMPLE[a.api]);check(a.plan,PLAN[a.api]);check(a.reference34,JAR_PINS[34])
    check(a.candidate,CANDIDATE[a.api]);check(a.replay,CANDIDATE[a.api])
    expected=json.loads(a.plan.read_text())
    names=set(expected["eligible"]);outer_names={n.rsplit("$",1)[0]+".class" for n in names}
    with zipfile.ZipFile(a.simple) as before,zipfile.ZipFile(a.candidate) as after,zipfile.ZipFile(a.reference34) as ref:
        if before.namelist()!=after.namelist():
            raise ValueError("archive entry list differs")
        changed={n for n in before.namelist() if before.read(n)!=after.read(n)}
        if changed!=set(expected["changes"]) or changed!={n+".class" for n in names}|outer_names:
            raise ValueError("unexpected changed entries")
        for n in changed:
            hashes={k:hashlib.sha256(z.read(n)).hexdigest() for k,z in (("before",before),("after",after))}
            if hashes!=expected["changes"][n]:raise ValueError("changed entry digest differs")
        for n,shape in expected["proof"].items():
            got=inspect_binary(a.candidate,n);oracle=inspect_binary(a.reference34,n)
            ignored={"$values()[L"+n+";","<clinit>()V"}
            if set(oracle["memberDescriptors"])-set(got["memberDescriptors"])!=ignored:
                raise ValueError("unexpected reference implementation-only methods")
            oracle["memberDescriptors"]=[m for m in oracle["memberDescriptors"] if m not in ignored]
            if got!=oracle or got["enumConstantNames"]!=shape["publicConstants"]:
                raise ValueError("normalized enum reference shape differs")
            entry=n+".class";old=verifier.parse_class(before.read(entry));new=verifier.parse_class(after.read(entry))
            if old[1]!=new[1]:raise ValueError("enum fields changed")
            if any(v[0]&5==0 for v in new[1].values()):
                raise ValueError("nonpublic fields exposed")
            old_outer=n.rsplit("$",1)[0]+".class"
            if audit.u2(before.read(old_outer),inner_access_offset(before.read(old_outer),n))!=0x4009:
                raise ValueError("old outer flags differ")
        for outer in outer_names:
            old=before.read(outer);new=after.read(outer)
            for n in names:
                if n.rsplit("$",1)[0]+".class"!=outer:continue
                offset=inner_access_offset(new,n)
                if audit.u2(new,offset)!=0x4019:raise ValueError("unexpected resulting outer flags")
                new=with_inner_access(new,offset,0x4009)
            if old!=new:raise ValueError("outer changed beyond four flags")
        old_ref=inner_refs(before,names);new_ref=inner_refs(after,names)
        refs_expected={n:sorted([(n+".class",0x4009),(n.rsplit("$",1)[0]+".class",0x4009)]) for n in names}
        if old_ref!=refs_expected or new_ref!={n:[(entry,0x4019) for entry,_ in refs] for n,refs in refs_expected.items()}:
            raise ValueError("unhandled InnerClasses references")
    print(json.dumps({"api":a.api,"candidateSHA256":digest(a.candidate),"replay":"byte-identical",
                      "changed":sorted(changed),"sourceVisibleShape":"matches official34",
                      "outerAndAllInnerReferences":"exact flag-only transition"},sort_keys=True,indent=2))

if __name__=="__main__":main()
