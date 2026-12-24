#!/usr/bin/env python3
"""Source-proven, private compile-only projection of a narrow enum constructor family."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile

import audit
import audit_enum_java_shape as proof
from apply_simple_enum import emit_enum, write
from project_enum_pilot import inner_access_offset, with_inner_access
from project_interface_code import verifier
from verify_simple_enum import CANDIDATE


def argumented_shape(text, owner):
    """Admit only exact single-int storage constructors; nothing inferred."""
    source=proof.classify_java(text,owner)
    if source["classification"]!="explicit-int-constructor-arguments":
        raise ValueError("not exact argumented enum family")
    params=source["constructors"][0]["parameters"]
    if len(params)!=1:
        raise ValueError("only one proven int constructor parameter")
    param=params[0][1]
    for c in source["constantOrder"]:
        val=c["args"][0][0]
        if not re.fullmatch(r"0|[1-9][0-9]*",val) or int(val)>2147483647:
            raise ValueError("unsupported int literal")
    parent,simple=owner.rsplit("/",1)[1].split("$")
    t=proof.tokens(text)
    _,begin,end=proof.declaration(t,parent)
    ei,eb,ee=proof.declaration(t,simple,("enum",),begin+1,end)
    if t[ei-1]!="public" or t[ei+2:eb]:
        raise ValueError("enum declaration not public/plain")
    try:sep=t.index(";",eb+1,ee)
    except ValueError:raise ValueError("enum constants not delimited")
    members=t[sep+1:ee]
    visibility=["private"] if source["constructors"][0]["visibility"]=="private" else []
    prefix=visibility+[simple,"(","int",param,")","{","this","."]
    if members[:len(prefix)]!=prefix or len(members)!=len(prefix)+9:
        raise ValueError("unknown enum constructor or extra member body")
    field=members[len(prefix)]
    if not proof.IDENT.fullmatch(field) or members[len(prefix)+1:]!=["=",param,";","}","final","int",field,";"]:
        raise ValueError("enum storage assignment not proven")
    return {"field":field,"parameter":param,"constants":source["constantOrder"],
            "sourceDeclaration":" ".join(t[ei-1:ee+1])}


def public_inventory_only(rows, row, constants):
    start=row["source"]["line"]-1
    expected="  public enum "+row["name"].rsplit("/",1)[1].replace("$",".")+" {"
    if rows[start]!=expected:
        raise ValueError("unexpected public enum header")
    end=next((i for i in range(start+1,len(rows)) if rows[i]=="  }"),None)
    prefix="    enum_constant public static final "+row["name"].replace("/",".").replace("$",".")+" "
    if end is None or sorted(rows[start+1:end])!=sorted(prefix+n+";" for n in constants):
        raise ValueError("public enum API contains nonconstant member")


def class_shape(data, owner):
    h,f,m,_=verifier.parse_class(data)
    c=audit.parse_class(data)
    return c,h,f,m


def verify_shapes(owner, shape, old, actual, official, projected):
    """Actual extracted javac vs normalized reference, no runtime claim."""
    c0,h0,f0,m0=class_shape(old,owner)
    ca,ha,fa,ma=class_shape(actual,owner)
    co,ho,fo,mo=class_shape(official,owner)
    cp,hp,fp,mp=class_shape(projected,owner)
    sig="Ljava/lang/Enum<L"+owner+";>;"
    normal_ctor=(b"<init>",b"(Ljava/lang/String;I)V")
    actual_ctor=(b"<init>",b"(Ljava/lang/String;II)V")
    intrinsics={(b"values",("()[L"+owner+";").encode()):9,
                (b"valueOf",("(Ljava/lang/String;)L"+owner+";").encode()):9}
    pub_fields={(x["name"].encode(),("L"+owner+";").encode()):0x4019 for x in shape["constants"]}
    for c,h,fields,methods,data in ((ca,ha,fa,ma,actual),(co,ho,fo,mo,official),(cp,hp,fp,mp,projected)):
        if (c["name"],c["super"],c["interfaces"],c["signature"],h[1])!=(owner,"java/lang/Enum",[],sig,0x4031):
            raise ValueError("enum class hierarchy mismatch")
        if audit.u2(data,inner_access_offset(data,owner))!=0x4019:
            raise ValueError("enum inner flags mismatch")
        if {k:v[0] for k,v in fields.items() if v[0]&5}!=pub_fields:
            raise ValueError("source-visible fields differ")
        if {k:v[0] for k,v in methods.items() if v[0]&5}!=intrinsics:
            raise ValueError("source-visible methods differ")
    if {k:v[0] for k,v in f0.items()}!=pub_fields or f0!=fp:
        raise ValueError("old fields differ or projected fields changed")
    # The exact source includes only its package-private final int storage;
    # javac adds a private synthetic values array. Neither is public API.
    private_field=(shape["field"].encode(),b"I")
    if fa.get(private_field,(None,))[0]!=0x10:
        raise ValueError("actual package-storage flags differ")
    if private_field in fo or private_field in fp:
        raise ValueError("nonpublic storage leaked into compile SDK")
    for c,m,key,signature in ((ca,ma,actual_ctor,"(I)V"),(co,mo,normal_ctor,"()V"),(cp,mp,normal_ctor,"()V")):
        constructors={k:v[0] for k,v in m.items() if k[0]==b"<init>"}
        if constructors!={key:2} or c["methods"]["<init>"+key[1].decode()]["signature"]!=signature:
            raise ValueError("constructor normalization mismatch")
    expected_methods={**intrinsics,normal_ctor:2}
    if {k:v[0] for k,v in mp.items()}!=expected_methods:
        raise ValueError("unexpected projected methods")
    for k,(flags,attrs) in mp.items():
        locals_=3 if k==normal_ctor else 0 if k[0]==b"values" else 1
        body=b"\x00\x01\x00"+bytes([locals_])+b"\x00\x00\x00\x02\x01\xbf\x00\x00\x00\x00"
        if attrs.get("Code")!=body:raise ValueError("not inert compile-only method")
    return {"actualSHA256":hashlib.sha256(actual).hexdigest(),
            "officialSHA256":hashlib.sha256(official).hexdigest(),
            "actualConstructor":{"descriptor":actual_ctor[1].decode(),"signature":"(I)V","flags":"0x2"},
            "normalizedConstructor":{"descriptor":normal_ctor[1].decode(),"signature":"()V","flags":"0x2"},
            "publicConstants":sorted(x.decode() for x,d in pub_fields),
            "publicMethodFlags":{(n+d).decode():hex(flags) for (n,d),flags in intrinsics.items()}}


def compile_extracted(javac, declarations):
    # Compile original nested declarations (token-preserving, comments omitted)
    # in minimal enclosing owner. No full AOSP implementation is executed.
    by_outer={}
    for owner,shape in declarations.items():
        outer=owner.rsplit("$",1)[0]
        by_outer.setdefault(outer,[]).append(shape["sourceDeclaration"])
    with tempfile.TemporaryDirectory(prefix="argument-enum-proof-") as d:
        t=Path(d);files=[]
        for outer,decls in sorted(by_outer.items()):
            pkg,name=outer.rsplit("/",1);p=t/(outer+".java");p.parent.mkdir(parents=True,exist_ok=True)
            p.write_text("package "+pkg.replace("/",".")+"; public class "+name+" { "+" ".join(decls)+" }\n")
            files.append(p)
        q=subprocess.run([str(javac),"--release","8","-d",str(t),*map(str,files)],stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
        if q.returncode:raise ValueError("extracted enum javac failed: "+q.stderr.decode())
        return {n:(t/(n+".class")).read_bytes() for n in declarations}


def plan(api, java_root, source_root, report_root, baseline, simple, ref, javac):
    proof.check(simple,CANDIDATE[api]);proof.check(ref,proof.JAR_PINS[34])
    checked=proof.verify_group(java_root,source_root,report_root,api,baseline)
    ref_checked=proof.verify_group(java_root,source_root,report_root,34,ref)
    report=json.loads((report_root/f"signature-{api}-combined.json").read_text())
    rows={r["name"]:r for r in report["classes"]}
    ref_report=json.loads((report_root/"signature-34-combined.json").read_text())
    ref_rows={r["name"]:r for r in ref_report["classes"]}
    # Source-visible enum inventory and strict shape, no named enum allowlist.
    shapes={};ref_shapes={}
    for n,r in checked.items():
        if r["proof"]["classification"]!="explicit-int-constructor-arguments":continue
        if not r["baselineGuard"]["wrongBaseShapeExact"]:
            raise ValueError("unexpected old enum shape")
        source_name=n.rsplit("/",1)[1].split("$")[0]+".java"
        shape=argumented_shape((java_root/str(api)/source_name).read_text(),n)
        ref_shape=argumented_shape((java_root/"34"/source_name).read_text(),n)
        if shape!=ref_shape:
            raise ValueError("historical/reference enum source shape differs")
        for level,rr,ss in ((api,rows[n],shape),(34,ref_rows[n],ref_shape)):
            public_inventory_only((source_root/str(level)/rr["source"]["file"]).read_text().splitlines(),
                                  rr,[c["name"] for c in ss["constants"]])
        if r["publicShape"]!=ref_checked[n]["publicShape"] or not ref_checked[n]["binaryShapeExact"]:
            raise ValueError("public hierarchy differs from reference")
        shapes[n]=shape;ref_shapes[n]=ref_shape
    if not shapes:raise ValueError("no proven argumented enum candidates")
    actual=compile_extracted(javac,shapes);actual_ref=compile_extracted(javac,ref_shapes)
    replacement={};proven={}
    with zipfile.ZipFile(baseline) as old,zipfile.ZipFile(simple) as base,zipfile.ZipFile(ref) as official:
        for n,shape in sorted(shapes.items()):
            entry=n+".class";raw=base.read(entry)
            if raw!=old.read(entry):raise ValueError("old enum changed in simple predecessor")
            if actual[n]!=actual_ref[n]:raise ValueError("extracted historical/reference javac differs")
            new=emit_enum(raw,n,checked[n]["publicShape"]["signature"])
            proven[n]=verify_shapes(n,shape,raw,actual[n],official.read(entry),new)
            replacement[entry]=new
            outer=n.rsplit("$",1)[0]+".class"
            if base.read(outer)!=old.read(outer):raise ValueError("outer changed in simple predecessor")
            data=replacement.get(outer,base.read(outer));pos=inner_access_offset(data,n)
            if audit.u2(data,pos)!=0x4009:raise ValueError("old outer InnerClasses differs")
            replacement[outer]=with_inner_access(data,pos,0x4019)
        changes={n:{"before":hashlib.sha256(base.read(n)).hexdigest(),"after":hashlib.sha256(v).hexdigest()}
                 for n,v in sorted(replacement.items())}
    return {"api":api,"baseSHA256":CANDIDATE[api],"oldSHA256":proof.JAR_PINS[api],
            "referenceSHA256":proof.JAR_PINS[34],"scope":"private compile-only, normalized argumented enum constructors",
            "eligible":sorted(shapes),"proof":proven,"changes":changes},replacement


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=(29,30))
    for n in ("java_root","source_root","report_root","baseline","simple","reference34","javac"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    result,replacements=plan(a.api,a.java_root,a.source_root,a.report_root,a.baseline,a.simple,a.reference34,a.javac.resolve())
    encoded=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode()
    sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode cannot accept digest")
        print(encoded.decode(),end="");return
    if a.out.exists() or a.verified_plan_sha!=sha:raise ValueError("exact dry-run digest and new private output required")
    write(a.simple,a.out,replacements)
    print(json.dumps({"planSHA256":sha,"outputSHA256":proof.digest(a.out),"plan":result},sort_keys=True,indent=2))


if __name__=="__main__":main()
