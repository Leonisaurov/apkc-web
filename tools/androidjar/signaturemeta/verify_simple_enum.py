#!/usr/bin/env python3
"""Check private replay, reference enum shape and bounded archive delta."""
import argparse
import json
from pathlib import Path
import zipfile
from audit_enum_java_shape import JAR_PINS, check, inspect_binary, digest
from project_interface_code import verifier
from project_enum_pilot import inner_access_offset
import audit

PLAN={29:"f5df6ec75a6bd864e9ca6c850927c203cd689700fa63d20800a038484b2058f9",
      30:"8b32b5be1d6877e8fe350a251065ffc2cd2fa68582e5c0da7f24877b9efe5f56"}
CANDIDATE={29:"6e2d11177095eb415a9ede2eea00dabc18b4d29661a46cd175262492caf2999e",
           30:"0882b0293401880da17467ca4158faa03a4f49f7ae69dfbe324219d8da7478a5"}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=PLAN)
    for n in ("base","candidate","replay","plan","reference"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,sha in ((a.base,JAR_PINS[a.api]),(a.candidate,CANDIDATE[a.api]),
                     (a.replay,CANDIDATE[a.api]),(a.plan,PLAN[a.api]),(a.reference,JAR_PINS[34])):
        check(path,sha)
    expected=json.loads(a.plan.read_text())
    with zipfile.ZipFile(a.base) as before, zipfile.ZipFile(a.candidate) as after, zipfile.ZipFile(a.reference) as ref:
        if before.namelist()!=after.namelist():raise ValueError("archive entries differ")
        changed={n for n in before.namelist() if before.read(n)!=after.read(n)}
        if changed!=set(expected["changes"]):raise ValueError("unexpected archive differences")
        for n in expected["eligible"]:
            got=inspect_binary(a.candidate,n); oracle=inspect_binary(a.reference,n)
            # The reference also includes compiler-private enum initialization
            # implementation; a compile-only stub must not pretend to implement it.
            ignored={"$values()[L"+n+";","<clinit>()V"}
            if set(oracle["memberDescriptors"])-set(got["memberDescriptors"])!=ignored:
                raise ValueError("unexpected reference implementation members")
            oracle["memberDescriptors"]=[k for k in oracle["memberDescriptors"] if k not in ignored]
            if got!=oracle:raise ValueError("enum compile-only shape differs")
            k=n+".class"
            old=verifier.parse_class(before.read(k));new=verifier.parse_class(after.read(k))
            if old[1]!=new[1]:raise ValueError("enum declared fields differ")
            _,f,m,_=verifier.parse_class(ref.read(k))
            if any(f[k][0]!=v[0] for k,v in new[1].items()):
                raise ValueError("reference enum constant flags differ")
            for key,(flags,attrs) in new[2].items():
                expected_code=(b"\x00\x01"+bytes([0,3 if key[0]==b"<init>" else 1 if key[0]==b"valueOf" else 0])
                               +b"\x00\x00\x00\x02\x01\xbf\x00\x00\x00\x00")
                if attrs.get("Code")!=expected_code:
                    raise ValueError("non-inert or malformed stub body")
            outer=n.rsplit("$",1)[0]+".class"
            old,new=before.read(outer),after.read(outer)
            pos=inner_access_offset(new,n)
            if old!=new[:pos]+b"\x40\x09"+new[pos+2:]:
                raise ValueError("outer extra changes")
        for n in expected["quarantine"]:
            if before.read(n+".class")!=after.read(n+".class"):
                raise ValueError("quarantined enum modified")
        enum="java/lang/Enum.class"
        old,new=(verifier.parse_class(z.read(enum)) for z in (before,after))
        if old[0]!=new[0] or old[1]!=new[1] or old[2].keys()!=new[2].keys():
            raise ValueError("Enum prerequisite descriptor/flag changes")
        for key,(flags,attrs) in old[2].items():
            nf,na=new[2][key]
            if flags!=nf or {k:v for k,v in na.items() if k!="Signature"}!=attrs:
                raise ValueError("Enum method changed beyond Signature")
    print(json.dumps({"api":a.api,"candidateSHA256":digest(a.candidate),"changed":sorted(changed),
                      "referenceEnumShape":"equal excluding private implementation members",
                      "replay":"byte-identical","argumented":"quarantined"},indent=2,sort_keys=True))

if __name__=="__main__":main()
