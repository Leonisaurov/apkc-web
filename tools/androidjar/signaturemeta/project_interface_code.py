#!/usr/bin/env python3
"""Apply generator-proven default/static interface Code without losing Signature."""
import argparse
import copy
import importlib.util
import os
from pathlib import Path
import struct
import tempfile
import zipfile
import audit
from apply_pilot import digest

HASHES={
 31:("7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722",
     "174a35722ba3e488cab062f878860b8f01bcf1b587a87742fb9b5ce59ea9e481",
     "2ed6481daf2ebf9035d68ead178ef19b864975c60fdf056604a659a3ae0a87f1"),
 32:("1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934",
     "cc41cfb885ab22224bc68d1eb1f7b2b46545296991ccddb5a50645b5ba337b15",
     "b01ee45a7207fe18a30d88cc069399f8d63a29d05bbd8c6e090d73320b7e4e50")
}
spec=importlib.util.spec_from_file_location("interface_verifier",Path(__file__).resolve().parent.parent/"verifica-interface-code.py")
verifier=importlib.util.module_from_spec(spec)
spec.loader.exec_module(verifier)


def proven_changes(before, after):
    h1,f1,m1,a1=verifier.parse_class(before)
    h2,f2,m2,a2=verifier.parse_class(after)
    if h1!=h2 or not h1[1]&0x0200 or h1[1]&0x2000 or f1!=f2 or a1!=a2 or m1.keys()!=m2.keys():
        raise ValueError("generator changed class shape")
    changed={}
    for k,(flags,old_attrs) in m1.items():
        new_flags,new_attrs=m2[k]
        if (flags,old_attrs)==(new_flags,new_attrs):
            continue
        code=new_attrs.get("Code")
        expected=struct.pack(">HHI",1,verifier.locals_count(k[1],bool(flags&8)),2)+b"\x01\xbf\x00\x00\x00\x00"
        if not flags&0x0400 or new_flags!=flags&~0x0400 or code!=expected or {
                k:v for k,v in new_attrs.items() if k!="Code"}!=old_attrs:
            raise ValueError("generator method change not supported")
        changed[k]=(flags,new_flags,code)
    if not changed:
        raise ValueError("empty generator difference")
    return changed


def signature_only_extension(before, candidate):
    h1,f1,m1,a1=verifier.parse_class(before)
    h2,f2,m2,a2=verifier.parse_class(candidate)
    def extends(old,new):
        return all(new.get(k)==v for k,v in old.items()) and set(new)-set(old)<= {"Signature"}
    if h1!=h2 or f1!=f2 or m1.keys()!=m2.keys() or not extends(a1,a2):
        raise ValueError("pilot class not a Signature-only extension")
    for k,(flags,attrs) in m1.items():
        flag2,attrs2=m2[k]
        if flags!=flag2 or not extends(attrs,attrs2):
            raise ValueError("pilot method not a Signature-only extension")


def patch_class(data, changes):
    parsed=audit.parse_class(data)
    old_cp=parsed["cpCount"]
    indices=[i for i,v in parsed["cp"].items() if v==(1,"Code")]
    if len(indices)>1:
        raise ValueError("duplicate Code name")
    index=indices[0] if indices else old_cp
    cp_tail=b"" if indices else b"\x01\x00\x04Code"
    if cp_tail and old_cp>=65535:
        raise ValueError("constant pool limit")
    result=bytearray(data)
    edits=[]
    for key,(oldflag,newflag,body) in changes.items():
        k=b"".join(key).decode("ascii")
        slot=parsed["methods"][k]
        pos=slot["countAt"]
        count=audit.u2(data,pos)
        if audit.u2(data,pos-6)!=oldflag or count==65535:
            raise ValueError("old method flags/count differs")
        payload=struct.pack(">HI",index,len(body))+body
        edits.append((pos,slot["end"],oldflag,newflag,payload))
    for pos,end,oldflag,newflag,payload in sorted(edits,reverse=True):
        result[pos-6:pos-4]=struct.pack(">H",newflag)
        result[pos:pos+2]=struct.pack(">H",audit.u2(result,pos)+1)
        result[end:end]=payload
    if cp_tail:
        result[parsed["cpEnd"]:parsed["cpEnd"]]=cp_tail
        result[8:10]=struct.pack(">H",old_cp+1)
    result=bytes(result)
    h1,f1,m1,a1=verifier.parse_class(data)
    h2,f2,m2,a2=verifier.parse_class(result)
    if h1!=h2 or f1!=f2 or a1!=a2 or m1.keys()!=m2.keys():
        raise ValueError("patched class shape changed")
    for key,(flag,attrs) in m1.items():
        nflag,nattrs=m2[key]
        if key in changes:
            _,expected,body=changes[key]
            if nflag!=expected or nattrs.get("Code")!=body or {k:v for k,v in nattrs.items() if k!="Code"}!=attrs:
                raise ValueError("patched method metadata changed")
        elif (flag,attrs)!=(nflag,nattrs):
            raise ValueError("unselected method changed")
    updated=audit.parse_class(result)
    undo=bytearray(result)
    removals=[]
    for key,(oldflag,newflag,body) in changes.items():
        slot=updated["methods"][b"".join(key).decode("ascii")]
        removals.append((slot["countAt"],slot["end"],oldflag,6+len(body)))
    for pos,end,oldflag,size in sorted(removals,reverse=True):
        undo[end-size:end]=b""
        undo[pos:pos+2]=struct.pack(">H",audit.u2(undo,pos)-1)
        undo[pos-6:pos-4]=struct.pack(">H",oldflag)
    if cp_tail:
        undo[parsed["cpEnd"]:updated["cpEnd"]]=b""
        undo[8:10]=struct.pack(">H",old_cp)
    if undo!=data:
        raise ValueError("Code projection not exactly reversible")
    return result


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=HASHES)
    for n in ("before","after","pilot","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    if tuple(digest(x) for x in (a.before,a.after,a.pilot))!=HASHES[a.api] or a.out.exists():
        raise ValueError("inputs not pinned or output exists")
    a.out.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix=".interface-code-",dir=a.out.parent)
    os.close(fd)
    temp=Path(tmp)
    try:
        with zipfile.ZipFile(a.before) as before,zipfile.ZipFile(a.after) as after,zipfile.ZipFile(a.pilot) as src:
            if before.namelist()!=after.namelist() or before.namelist()!=src.namelist():
                raise ValueError("ZIP inventory mismatch")
            changed={}
            count=0
            overlap=[]
            for n in before.namelist():
                old,new=before.read(n),after.read(n)
                if old==new:
                    continue
                if not n.endswith(".class"):
                    raise ValueError("generator changed non-class")
                changes=proven_changes(old,new)
                candidate=src.read(n)
                if candidate!=old:
                    signature_only_extension(old,candidate)
                    overlap.append(n)
                changed[n]=patch_class(candidate,changes)
                count+=len(changes)
            if not changed:
                raise ValueError("no interface changes")
            with zipfile.ZipFile(temp,"w") as dst:
                dst.comment=src.comment
                for info in src.infolist():
                    dst.writestr(copy.copy(info),changed.get(info.filename,src.read(info)))
            with zipfile.ZipFile(temp) as dst:
                if src.namelist()!=dst.namelist() or {n for n in src.namelist() if src.read(n)!=dst.read(n)}!=set(changed):
                    raise ValueError("unexpected ZIP edits")
        os.link(temp,a.out)
    finally:
        temp.unlink(missing_ok=True)
    print(digest(a.out), "interfaces",len(changed),"methods",count,"metadata overlap",sorted(overlap))

if __name__=="__main__":
    main()
