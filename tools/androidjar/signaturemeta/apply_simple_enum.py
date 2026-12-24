#!/usr/bin/env python3
"""Explicit, digest-gated compile-only enum projection for legacy SDKs."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import struct
import tempfile
import zipfile

import audit
import audit_enum_java_shape as proof
from apply_pilot import insert_signatures
from project_enum_pilot import inner_access_offset, with_inner_access
from project_interface_code import verifier


def u2(x): return struct.pack(">H", x)
def u4(x): return struct.pack(">I", x)


def emit_enum(data, owner, signature):
    c = audit.parse_class(data)
    h, fields, methods, attrs = verifier.parse_class(data)
    if (c["name"], c["super"], c["interfaces"], c["signature"], h[1]) != (
            owner, "java/lang/Object", [], "", 0x4021):
        raise ValueError("old enum hierarchy/flags differ")
    if signature != "Ljava/lang/Enum<L"+owner+";>;":
        raise ValueError("enum signature differs")
    old_method = (b"<init>", b"()V")
    if set(methods) != {old_method} or methods[old_method][0] != 1:
        raise ValueError("not sole artificial public constructor")
    old_code = methods[old_method][1]
    if set(old_code) != {"Code"}:
        raise ValueError("unexpected constructor attributes")
    body = old_code["Code"]
    # Verify the old generated code, including symbolic Object.<init>()V.
    if len(body) != 17 or body[:10] != b"\x00\x02\x00\x01\x00\x00\x00\x05\x2a\xb7" or body[12:] != b"\xb1\x00\x00\x00\x00":
        raise ValueError("unexpected artificial constructor code")
    cp = c["cp"]
    ref = cp[audit.u2(body,10)]
    if ref[0] != 10:
        raise ValueError("constructor reference tag differs")
    cls, nt = (cp[audit.u2(ref[1],i)] for i in (0,2))
    if cls[0] != 7 or nt[0] != 12 or cp[audit.u2(cls[1],0)] != (1,"java/lang/Object") or tuple(cp[audit.u2(nt[1],i)] for i in (0,2)) != ((1,"<init>"),(1,"()V")):
        raise ValueError("constructor target differs")
    # No other class attributes or fields are rewritten. All added methods
    # are non-native compile-only throw bodies, like classfile.go stubs.
    tail = bytearray()
    count = c["cpCount"]
    def add(raw):
        nonlocal count
        if count >= 65535:
            raise ValueError("constant pool limit")
        index = count
        count += 1
        tail.extend(raw)
        return index
    strings = {v[1]:k for k,v in cp.items() if v[0]==1}
    def utf8(s):
        if s not in strings:
            b=s.encode("ascii")
            strings[s]=add(b"\x01"+u2(len(b))+b)
        return strings[s]
    def attr(name, value): return u2(utf8(name))+u4(len(value))+value
    def method(name, desc, flags, locals_, sig=None):
        code = u2(1)+u2(locals_)+u4(2)+b"\x01\xbf\x00\x00\x00\x00"
        return (u2(flags)+u2(utf8(name))+u2(utf8(desc))+u2(1+(sig is not None))
                +attr("Code",code)+(attr("Signature",u2(utf8(sig))) if sig else b""))
    new_methods = (
        method("<init>","(Ljava/lang/String;I)V",2,3,"()V")+
        method("values","()[L"+owner+";",9,0)+
        method("valueOf","(Ljava/lang/String;)L"+owner+";",9,1))
    super_index = add(b"\x07"+u2(utf8("java/lang/Enum")))
    sig_attr = attr("Signature",u2(utf8(signature)))
    p = c["methods"]["<init>()V"]["countAt"]-6
    if audit.u2(data,p-2)!=1 or c["methods"]["<init>()V"]["end"]!=c["countAt"]:
        raise ValueError("unexpected member boundaries")
    inner_pos=inner_access_offset(data,owner)
    if audit.u2(data,inner_pos)!=0x4009:
        raise ValueError("unexpected enum InnerClasses flags")
    data=with_inner_access(data,inner_pos,0x4019)
    off=c["cpEnd"]
    result=(data[:8]+u2(count)+data[10:off]+tail+
            u2(0x4031)+data[off+2:off+4]+u2(super_index)+data[off+6:p-2]+
            u2(3)+new_methods+u2(audit.u2(data,c["countAt"])+1)+data[c["countAt"]+2:]+sig_attr)
    after=audit.parse_class(result)
    h2, f2, m2, a2=verifier.parse_class(result)
    if (after["name"]!=owner or after["signature"]!=signature or
            after["super"]!="java/lang/Enum" or after["interfaces"] or
            f2!=fields or h2[1]!=0x4031 or set(a2)!=set(attrs)|{"Signature"}):
        raise ValueError("enum delta failed verification")
    if {k:v[0] for k,v in m2.items()} != {
            (b"<init>",b"(Ljava/lang/String;I)V"):2,
            (b"values",("()[L"+owner+";").encode()):9,
            (b"valueOf",("(Ljava/lang/String;)L"+owner+";").encode()):9}:
        raise ValueError("enum generated member flags differ")
    if after["methods"]["<init>(Ljava/lang/String;I)V"]["signature"]!="()V" or audit.u2(result,inner_access_offset(result,owner))!=0x4019:
        raise ValueError("enum constructor/inner metadata differs")
    return bytes(result)


def plan(api, java_root, source_root, report_root, base):
    checked=proof.verify_group(java_root,source_root,report_root,api,base)
    report=json.loads((report_root/f"signature-{api}-combined.json").read_text())
    classes={r["name"]:r for r in report["classes"]}
    candidates=sorted(n for n,r in checked.items() if r["baselineGuard"]["simpleShapeCandidateOnly"])
    if not candidates: raise ValueError("no proven simple enum")
    replacement={}
    with zipfile.ZipFile(base) as z:
        # Prerequisite generic declarations must match exact same-level
        # source, existing hierarchy and present erased compareTo methods.
        for n in ("java/lang/Comparable","java/lang/Enum"):
            data=z.read(n+".class"); old=audit.parse_class(data); row=classes[n]
            if any(issue["owner"]==n for issue in report["issues"]):
                raise ValueError("unresolved enum prerequisite declaration")
            if (old["super"],old["interfaces"])!=(row["super"],row["interfaces"]) or not set(row["references"])<=set(x.removesuffix(".class") for x in z.namelist()):
                raise ValueError("enum prerequisite hierarchy differs")
            signatures={}
            if not old["signature"]:
                signatures[None]=row["signature"]
            elif old["signature"]!=row["signature"]:
                raise ValueError("enum prerequisite signature differs")
            rows=[m for m in report["methods"] if m["owner"]==n and m["name"]=="compareTo"]
            if len(rows)!=1: raise ValueError("enum compareTo source ambiguous")
            m=rows[0]; key=m["name"]+m["descriptor"]
            if m["ownerSignature"]!=row["signature"]:
                raise ValueError("enum compareTo owner signature differs")
            target=old["methods"][key]
            if not target["signature"]: signatures[key]=m["signature"]
            elif target["signature"]!=m["signature"]: raise ValueError("enum compareTo differs")
            if signatures: replacement[n+".class"]=insert_signatures(data,signatures)
        for n in candidates:
            row=checked[n]; name=n+".class"
            replacement[name]=emit_enum(z.read(name),n,row["publicShape"]["signature"])
            outer=n.rsplit("$",1)[0]+".class"
            old=replacement.get(outer,z.read(outer)); pos=inner_access_offset(old,n)
            if audit.u2(old,pos)!=0x4009: raise ValueError("outer InnerClasses flags differ")
            replacement[outer]=with_inner_access(old,pos,0x4019)
        changes={n:{"before":hashlib.sha256(z.read(n)).hexdigest(),
                    "after":hashlib.sha256(v).hexdigest()} for n,v in sorted(replacement.items())}
    return {"api":api,"baseSHA256":proof.JAR_PINS[api],"scope":"private compile-only metadata",
            "eligible":candidates,"quarantine":sorted(set(checked)-set(candidates)),"changes":changes}, replacement


def write(base,out,replacements):
    fd,name=tempfile.mkstemp(prefix=".enum-simple-",dir=out.parent)
    os.close(fd);tmp=Path(name)
    try:
        with zipfile.ZipFile(base) as src, zipfile.ZipFile(tmp,"w") as dst:
            dst.comment=src.comment
            for entry in src.infolist():
                dst.writestr(copy.copy(entry),replacements.get(entry.filename,src.read(entry)))
        with zipfile.ZipFile(base) as src, zipfile.ZipFile(tmp) as dst:
            if src.namelist()!=dst.namelist() or {n for n in src.namelist() if src.read(n)!=dst.read(n)}!=set(replacements):
                raise ValueError("unexpected archive delta")
        os.link(tmp,out)
    finally:tmp.unlink(missing_ok=True)


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=(29,30))
    for name in ("java_root","source_root","report_root","base"):p.add_argument(name,type=Path)
    p.add_argument("--out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    result,replacements=plan(a.api,a.java_root,a.source_root,a.report_root,a.base)
    encoded=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode()
    sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode cannot accept digest")
        print(encoded.decode(),end="");return
    if a.out.exists() or a.verified_plan_sha!=sha:
        raise ValueError("new private output and exact dry-run digest required")
    write(a.base,a.out,replacements)
    print(json.dumps({"planSHA256":sha,"outputSHA256":proof.digest(a.out),"plan":result},sort_keys=True,indent=2))


if __name__=="__main__":main()
