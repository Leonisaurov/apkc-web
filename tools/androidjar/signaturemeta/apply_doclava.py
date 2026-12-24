#!/usr/bin/env python3
"""Bounded Doclava interface Signature pilot; no inferred generic parent types."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile
import audit
import apply_graph
from apply_pilot import digest, write_candidate
from apply_legacy_graph import pending_bound_owners
from project_interface_code import verifier

SOURCE={27:"e3c135a1bfbd639351ae10f4f9db1b0567d3382e7cacf59e512368a8dbf05bb9",
        28:"a238eec0246c6e105566303031b22d4c02c8b9a63dba7017cffdb4f3555d2573"}
BASE={27:"c83e2ce8f6a6ca489108ebf38ef992ae7bcdc47a524c329c12cf7766624c0926",
      28:"fd3b959732ec4f53541230464dec075a34624c0c386723501dcd51df6bc7569e"}
ROUND2_BASE={27:"b2f190430b3d84cde8752fb7032f1248d22271f6bfa8ac9df29c77f44d401123",
             28:"b1f1d8e100b3fefc3ff8fa8340a86aa9bcccb0d3d77c3ddd46507b4f693bb4b5"}
ROUND3_BASE={27:"2746f6fa0dd2c8d9d561c8015c073f4cd8d0734af8c9015bd54a43dde56de5f9",
             28:"4175123f5afe0a281138ca412bc716b08a111e943f5a7ef18eb84a2424d9f968"}
ROUND4_BASE={27:"09795d4099c4ca5c8442a4874987a787aa19b418a9431ac502ce32c3247aed7a",
             28:"3b7de8c60e183c5ae9af853875383ff7e68c4aa668a7235dc591f60c45adb251"}
PACKAGE="java.util.function"
# This initial grammar accepts only top-level interfaces without parents,
# with explicitly declared simple formal variables. Doclava commonly
# erases parent arguments; even a matching erased hierarchy cannot prove
# a parameterized superclass. All unsupported forms remain quarantined.
OWNER=re.compile(r"  public abstract interface ([A-Za-z][A-Za-z0-9]*)(?:<[A-Z](?:, [A-Z])*>){0,1} \{")
MEMBER=re.compile(r"    method public (?:abstract|default|static) [A-Za-z0-9_.$<>, ?\[\]]+\([A-Za-z0-9_.$<>, ?\[\]]*\);")


def project(lines):
    out=[""]*len(lines)
    excluded=[]
    admitted=[]
    object_seen=False
    pkg=None
    start=None
    for i,line in enumerate(lines):
        if line.startswith("package ") and line.endswith(" {"):
            if start is not None:raise ValueError("unclosed declaration")
            pkg=line[8:-2]
            if pkg in ("java.lang",PACKAGE):out[i]=line
        elif line=="}" and pkg is not None:
            if start is not None:raise ValueError("unclosed declaration")
            if pkg in ("java.lang",PACKAGE):out[i]=line
            pkg=None
        elif pkg=="java.lang" and line=="  public class Object {":
            if object_seen or start is not None:raise ValueError("duplicate Object declaration")
            start=i
        elif pkg==PACKAGE and line.startswith("  ") and not line.startswith("    ") and line.endswith(" {"):
            if start is not None:raise ValueError("nested or unclosed declaration")
            start=i
        elif line=="  }" and start is not None:
            block=lines[start:i+1]
            if pkg=="java.lang":
                # Only an index declaration for Object, not member metadata.
                out[start],out[i]=block[0],block[-1];object_seen=True
            elif pkg==PACKAGE:
                owner=OWNER.fullmatch(block[0])
                if owner and all(MEMBER.fullmatch(s) for s in block[1:-1]):
                    out[start:i+1]=block
                    admitted.append(PACKAGE.replace(".","/")+"/"+owner.group(1))
                else:excluded.append({"line":start+1,"declaration":block[0].strip(),"reason":"unsupported Doclava owner/member form"})
            else:raise ValueError("unexpected package")
            start=None
        elif pkg==PACKAGE and start is None and line.strip():
            raise ValueError("unrecognized package content")
    if start is not None or not object_seen or not admitted or len(admitted)!=len(set(admitted)):
        raise ValueError("incomplete/duplicate projected source")
    return "\n".join(out)+"\n",admitted,excluded


# Expand the historical grammar only to public parentless interfaces in
# java.lang/java.util with explicit type formals. Doclava interface integer
# constants are retained verbatim, but never provide generic metadata.
EXPANDED_PACKAGES={"java.lang","java.util",PACKAGE}
# New Android projection is deliberately limited to top-level, parentless
# generic interfaces with simple explicit formal names. No inferred raw
# parents, nested owners or declaration of absent generic fields.
ANDROID_OWNER=re.compile(r"  public abstract interface ([A-Za-z][A-Za-z0-9]*)<[A-Za-z_$][A-Za-z0-9_$]*(?:, [A-Za-z_$][A-Za-z0-9_$]*)*> \{")
CONSTANT=re.compile(r"    field public static final int [A-Za-z][A-Za-z0-9_]* = -?[0-9]+; // 0x[0-9a-fA-F]+")


def project_expanded(lines, android_interfaces=False):
    out=[""]*len(lines)
    admitted={}
    excluded=[]
    context=False
    pkg=None
    def projected_package(pkg):
        return pkg in EXPANDED_PACKAGES or (android_interfaces and pkg is not None and pkg.startswith("android."))
    i=0
    while i<len(lines):
        line=lines[i]
        if line.startswith("package ") and line.endswith(" {"):
            pkg=line[8:-2]
            if projected_package(pkg):out[i]=line
        elif line=="}":
            if projected_package(pkg):out[i]=line
            pkg=None
        elif projected_package(pkg) and line.startswith("  ") and not line.startswith("    ") and line.endswith(" {"):
            start=i
            i+=1
            while i<len(lines) and lines[i]!="  }":
                if not lines[i].startswith("    "):raise ValueError("unrecognized Doclava declaration boundary")
                i+=1
            if i==len(lines):raise ValueError("unclosed Doclava declaration")
            if pkg=="java.lang" and line=="  public class Object {":
                if context:raise ValueError("duplicate Object declaration")
                out[start],out[i]=line,lines[i];context=True
            else:
                owner=(ANDROID_OWNER if pkg.startswith("android.") else OWNER).fullmatch(line)
                if owner and (pkg==PACKAGE or "<" in line) and all(MEMBER.fullmatch(s) or CONSTANT.fullmatch(s) for s in lines[start+1:i]):
                    name=pkg.replace(".","/")+"/"+owner.group(1)
                    if name in admitted:raise ValueError("duplicate Doclava owner")
                    out[start:i+1]=lines[start:i+1]
                    admitted[name]=(start,i)
                elif "interface " in line and (pkg==PACKAGE or "<" in line):
                    excluded.append({"line":start+1,"declaration":line.strip(),"reason":"unsupported Doclava owner/member form"})
        elif projected_package(pkg) and line.strip():
            raise ValueError("unrecognized Doclava package content")
        i+=1
    if not context or not admitted:raise ValueError("incomplete projection")
    return out,admitted,excluded


def extract_closed(lines,extractor,android_interfaces=False):
    """Quarantine whole unresolved owner blocks, re-extract until closed.

    No global parse error is swallowed. The only attributable failure allowed
    is an unresolved type in a retained owner, on a line inside that owner;
    its exact source and error are carried in the plan. Any dependent owner
    will subsequently become unresolved and be quarantined too.
    """
    projected,admitted,excluded=project_expanded(lines,android_interfaces=android_interfaces)
    quarantine=[]
    with tempfile.TemporaryDirectory() as t:
        f=Path(t)/"current.txt"
        while True:
            projection="\n".join(projected)+"\n"
            f.write_text(projection)
            report=json.loads(subprocess.check_output([str(extractor.resolve()),str(f)]))
            if not report["issues"]:break
            bad={}
            for issue in report["issues"]:
                owner=issue["owner"]
                src=issue["source"]
                if owner not in admitted or src["file"]!="current.txt" or not (admitted[owner][0]+1<=src["line"]<=admitted[owner][1]+1) or not issue["reason"].startswith("unresolved type "):
                    raise ValueError("unrecognized Doclava source issue: "+str(issue))
                bad.setdefault(owner,[]).append(issue)
            for owner,issues in sorted(bad.items()):
                start,end=admitted.pop(owner)
                quarantine.append({"owner":owner,"line":start+1,"declaration":lines[start].strip(),"issues":issues})
                projected[start:end+1]=[""]*(end-start+1)
    return projection,sorted(admitted),excluded,quarantine,report


def verify_flags(report,selected,source,jar):
    result={"abstract":0,"default":0,"static":0}
    with zipfile.ZipFile(jar) as z:
        for row in report["methods"]:
            if row["owner"] not in selected:continue
            text=source[row["source"]["line"]-1].strip()
            kind=text.split()[2]
            h,_,methods,_=verifier.parse_class(z.read(row["owner"]+".class"))
            if not h[1]&0x0200 or h[1]&0x2000:raise ValueError("not an interface")
            key=(row["name"].encode(),row["descriptor"].encode())
            flags,attrs=methods[key]
            if not flags&1 or bool(flags&8)!=(kind=="static") or bool(flags&0x0400)!=(kind=="abstract") or ("Code" in attrs)!=(kind!="abstract"):
                raise ValueError("interface flag/Code differs from Doclava declaration")
            result[kind]+=1
    return result


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--round",type=int,choices=(1,2,3,4),default=1)
    p.add_argument("api",type=int,choices=BASE)
    for n in ("source","extractor","base"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path)
    p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    bas={1:BASE,2:ROUND2_BASE,3:ROUND3_BASE,4:ROUND4_BASE}[a.round][a.api]
    if a.source.name!="current.txt" or digest(a.source)!=SOURCE[a.api] or digest(a.base)!=bas:
        raise ValueError("source/base not pinned")
    lines=a.source.read_text().splitlines()
    quarantine=None
    if a.round==1:
        projection,admitted,excluded=project(lines)
        with tempfile.TemporaryDirectory() as t:
            f=Path(t)/"current.txt";f.write_text(projection)
            report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(f)]))
    else:
        projection,admitted,excluded,quarantine,report=extract_closed(lines,a.extractor,android_interfaces=(a.round==4))
    if report["issues"]:raise ValueError("projected source unresolved: "+str(report["issues"]))
    target=audit.read_jar(a.base)
    bounds=pending_bound_owners(report,target) if a.round==4 else None
    options={"blocked_owners":bounds} if bounds is not None else {}
    plan,changes=apply_graph.graph_plan(report,target,max_classes={1:4,2:8,3:16,4:8}[a.round],max_methods={1:20,2:60,3:20,4:40}[a.round],multiple=True,**options)
    if a.round==4:
        if any(not n.startswith("android/") for n in changes):
            raise ValueError("unexpected non-Android Signature delta")
        plan["compilerBoundQuarantine"]=bounds
    if not set(changes)<=set(admitted):raise ValueError("unadmitted owner")
    plan.update(api=a.api,sourceSHA256=SOURCE[a.api],baseSHA256=bas,projectionSHA256=hashlib.sha256(projection.encode()).hexdigest(),admittedOwners=admitted,excludedOwnerDeclarations=excluded,
                verifiedExistingInterfaceFlags=verify_flags(report,changes,lines,a.base))
    if quarantine is not None:plan["sourceQuarantine"]=quarantine
    encoded=(json.dumps(plan,sort_keys=True,indent=2)+"\n").encode()
    sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(),end="");return
    if a.out.exists() or not changes or a.verified_plan_sha!=sha:
        raise ValueError("new output, nonempty plan and exact dry-run digest required")
    write_candidate(a.base,a.out,changes)
    print(json.dumps({"planSHA256":sha,"outputSHA256":digest(a.out),"selected":plan["selected"]},indent=2))

if __name__=="__main__":main()
