#!/usr/bin/env python3
"""Read-only proof of simple versus argumented nested enum source shapes.

The whole supplied Java file is scanned for public-inventory enum candidates.
Neither source proof nor Google reference permits automatic SDK mutation.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import zipfile

import audit
from project_interface_code import verifier

JAVA_PINS={
    29:{"Collector.java":("libcore","2b72e0b8486db652721095e55f1f068b41989ce0","ojluni/src/main/java/java/util/stream/Collector.java","2cfa35bea68423c6f7cf383f18f8600d19e2094c7551981281957a245ff2e420"),
        "Paint.java":("frameworks/base","57bb140be9e48cf08acba131f7463e461777bb8e","graphics/java/android/graphics/Paint.java","155a0cb182f1054acb87bf55ffd36adc1bd83a3affbb9d85d859faf41b2fd8fd")},
    30:{"Collector.java":("libcore","fe163dc550e4182ab9785a48afda9e1bac98f6f0","ojluni/src/main/java/java/util/stream/Collector.java","2cfa35bea68423c6f7cf383f18f8600d19e2094c7551981281957a245ff2e420"),
        "Paint.java":("frameworks/base","34a1b9c951c38537ab96b69bc308f6e0884823f5","graphics/java/android/graphics/Paint.java","54fcf61ed94b510ac640c59d4e92b5fc93a84d913e74299fa78a8d3f1cb366f9")},
    34:{"Collector.java":("libcore","1427ca186dbe7baf8b75cff1d40a19491b69ecc3","ojluni/src/main/java/java/util/stream/Collector.java","2c40775adef5c2a04bd0b8c319cd25579743a9bf0aea4cbb964225978edd362c"),
        "Paint.java":("frameworks/base","e0bc3c7701a52f8c9bdf67adb7353312c48e5aff","graphics/java/android/graphics/Paint.java","af6c0f43545b29e26fa8bbd83b98806b10c08daba7a6737f37e5c94f326029f5")},
}
REPORT_PINS={29:"748e3cce493cb708c1bbc694cf76980ee479ee19809a83205666977f5097847f",
             30:"effabb1fc1d5a25513f9897fabcfcc5ffa3dafd9ae4e3368f132cd82157a721b",
             34:"1d567197d82a5fc727fcca0d6dff75d06670f4f762b8f6ce19425997e9c24399"}
JAR_PINS={29:"ac3a575625fbea0d915342610c9b1d4a0ae543f3abd02b16e5c0e70777b13771",
          30:"d2a870072b5448c957c59cc9bbe3e892bb0cc97639a91630f72b466f1d642499",
          34:"6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"}
MANIFESTS=Path(__file__).resolve().parents[1]/"aosp"
TOKEN=re.compile(r'''(?P<comment>//[^\n]*|/\*.*?\*/)|(?P<literal>"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(?P<id>[A-Za-z_$][A-Za-z0-9_$]*)|(?P<number>[0-9]+)|(?P<symbol>[^\s])''',re.S)
IDENT=re.compile(r"^[A-Za-z_$][A-Za-z0-9_$]*$")
CONSTANT=re.compile(r"^[A-Z][A-Z0-9_]*$")

def digest(path):
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def check(path,sha):
    if digest(path)!=sha:raise ValueError("unrecognized pin: "+str(path))

def tokens(text):
    if re.search(r"\\u[0-9A-Fa-f]{4}",text) or '"""' in text:
        raise ValueError("unsupported Java lexical escape/text block")
    return [m[0] for m in TOKEN.finditer(text) if m.lastgroup!="comment"]

def end_of(t,start,op="(",cl=")"):
    if t[start]!=op:raise ValueError("expected "+op)
    depth=0
    for i in range(start,len(t)):
        if t[i]==op:depth+=1
        elif t[i]==cl:
            depth-=1
            if depth==0:return i
    raise ValueError("unclosed "+op)

def declaration(t,name,kinds=("class","interface","enum"),lo=0,hi=None):
    hi=len(t) if hi is None else hi
    indices=[i for i in range(lo,hi-1) if t[i] in kinds and t[i+1]==name]
    if len(indices)!=1:raise ValueError("ambiguous or missing declaration "+name)
    i=indices[0]
    try:opening=t.index("{",i+2,hi)
    except ValueError:raise ValueError("declaration lacks body "+name)
    if ";" in t[i+2:opening]:raise ValueError("ambiguous declaration boundary")
    return i,opening,end_of(t,opening,"{","}")

def split_list(t):
    if not t:return []
    out=[];begin=0;nest=[]
    for i,v in enumerate(t):
        if v in ("(","[","{"):nest.append({"(":")","[":"]","{":"}"}[v])
        elif v in (")","]","}"):
            if not nest or nest.pop()!=v:raise ValueError("unbalanced argument")
        elif v=="," and not nest:
            out.append(t[begin:i]);begin=i+1
    if nest:raise ValueError("unbalanced argument")
    out.append(t[begin:]);return out

def classify_java(text,owner):
    package,outer=owner.rsplit("/",1);parent,simple=outer.split("$")
    t=tokens(text)
    i=t.index("package");j=t.index(";",i+1)
    if "".join(t[i+1:j])!=package.replace("/","."):raise ValueError("source package differs")
    _,begin,end=declaration(t,parent)
    ei,eb,ee=declaration(t,simple,("enum",),begin+1,end)
    if sum(1 if v=="{" else -1 if v=="}" else 0 for v in t[begin:ei])!=1:
        raise ValueError("enum is not a direct nested owner")
    header=t[ei+2:eb]
    b=t[eb+1:ee];constants=[];i=0
    while i<len(b):
        if b[i]==";":i+=1;break
        name=b[i];i+=1
        if not CONSTANT.fullmatch(name) or name in {r["name"] for r in constants}:
            raise ValueError("unsupported or duplicate enum constant")
        args=[];has_body=False;has_args=False
        if i<len(b) and b[i]=="(":
            j=end_of(b,i);args=split_list(b[i+1:j]);i=j+1;has_args=True
        if i<len(b) and b[i]=="{":
            i=end_of(b,i,"{","}")+1;has_body=True
        constants.append({"name":name,"args":args,"argumentSyntax":has_args,"body":has_body})
        if i==len(b):break
        if b[i]==",":i+=1;continue
        if b[i]==";":i+=1;break
        raise ValueError("unsupported enum constant boundary")
    if not constants:raise ValueError("empty enum")
    members=b[i:];ctors=[];k=0;begin_stmt=0
    while k<len(members):
        if members[k]==simple and k+1<len(members) and members[k+1]=="(":
            x=end_of(members,k+1);prefix=members[begin_stmt:k]
            if prefix not in ([],["private"]) or x+1>=len(members) or members[x+1]!="{":
                raise ValueError("constructor declaration not proven")
            params=split_list(members[k+2:x])
            ctors.append({"visibility":"private" if prefix else "implicit-private","parameters":params})
            k=end_of(members,x+1,"{","}")+1;begin_stmt=k;continue
        if members[k]=="{":
            k=end_of(members,k,"{","}")+1;begin_stmt=k;continue
        if members[k]==";":begin_stmt=k+1
        k+=1
    simple_proven=not header and not ctors and not any(c["argumentSyntax"] or c["body"] for c in constants)
    int_args_proven=(not header and len(ctors)==1 and bool(ctors[0]["parameters"])
                     and all(len(p)==2 and p[0]=="int" and IDENT.fullmatch(p[1]) for p in ctors[0]["parameters"])
                     and all(c["argumentSyntax"] and not c["body"] and len(c["args"])==len(ctors[0]["parameters"])
                             and all(len(a)==1 and re.fullmatch(r"[0-9]+",a[0]) for a in c["args"]) for c in constants))
    classification=("simple-no-explicit-constructor" if simple_proven else
                    "explicit-int-constructor-arguments" if int_args_proven else "unsupported-shape")
    return {"classification":classification,"javaHeaderTokens":header,"constantOrder":constants,"constructors":ctors,
            "proposedGuard": "eligible-for-further-proof-not-promoted" if simple_proven else "quarantine-not-promoted",
            "javacExpectedPrivateDescriptor":"(Ljava/lang/String;I"+("I"*len(ctors[0]["parameters"]) if int_args_proven else "")+")V" if simple_proven or int_args_proven else None}

def source_constants(lines,row):
    offset=row["source"]["line"]-1
    if not 0<=offset<len(lines) or "enum " not in lines[offset]:
        raise ValueError("public source enum declaration absent")
    names=[]
    for line in lines[offset+1:]:
        if line=="  }":break
        m=re.fullmatch(r"    enum_constant public static final ([A-Za-z0-9_.$]+) ([A-Z][A-Z0-9_]*);",line)
        if m:
            if m[1]!=row["name"].replace("/",".").replace("$","."):raise ValueError("enum constant source owner differs")
            names.append(m[2])
    if not names or len(names)!=len(set(names)):raise ValueError("public enum constants missing or duplicate")
    return names

def inspect_binary(jar,owner):
    with zipfile.ZipFile(jar) as z:
        data=z.read(owner+".class")
        h,fields,methods,attrs=verifier.parse_class(data)
        parsed=audit.parse_class(data)
        names=sorted(n.decode() for (n,d),(flags,_) in fields.items() if flags&0x4000 and d==("L"+owner+";").encode() and flags&0x4019==0x4019)
        values="values()[L"+owner+";"
        value_of="valueOf(Ljava/lang/String;)L"+owner+";"
        method_rows={n.decode()+d.decode():flags for (n,d),(flags,_) in methods.items()}
        inner=[r[3] for r in attrs.get("InnerClasses",()) if r[0]==h[2]]
        return {"super":parsed["super"],"interfaces":parsed["interfaces"],"signature":parsed["signature"],"flags":hex(h[1]),
                "innerFlags":[hex(f) for f in inner],"enumConstantNames":names,"memberDescriptors":sorted(method_rows),
                "constructors":[{"descriptor":m[len("<init>"):],"flags":hex(flags),"signature":parsed["methods"][m]["signature"]} for m,flags in method_rows.items() if m.startswith("<init>")],
                "valuesFlags":hex(method_rows[values]) if values in method_rows else None,
                "valueOfFlags":hex(method_rows[value_of]) if value_of in method_rows else None}

def baseline_guard(binary,proof):
    # Current recovery's wrong shape is narrowly characterized; any
    # unexpected member/flag/parent is not safe for a simple projection.
    exact_wrong=(binary["super"]=="java/lang/Object" and not binary["interfaces"]
                 and binary["signature"]=="" and binary["flags"]=="0x4021"
                 and binary["innerFlags"]==["0x4009"]
                 and binary["memberDescriptors"]==["<init>()V"]
                 and binary["constructors"]==[{"descriptor":"()V","flags":"0x1","signature":""}]
                 and binary["valuesFlags"] is None and binary["valueOfFlags"] is None)
    return {"wrongBaseShapeExact":exact_wrong,
            "simpleShapeCandidateOnly":exact_wrong and proof["classification"]=="simple-no-explicit-constructor",
            "metadataPromotion":"blocked pending generator transaction and compiler proof"}

def verify_group(java_root,source_root,report_root,api,jar):
    check(jar,JAR_PINS[api])
    report_file=report_root/f"signature-{api}-combined.json";check(report_file,REPORT_PINS[api])
    report=json.loads(report_file.read_text());result={}
    pins={n:s for s,n in (line.split() for line in (MANIFESTS/f"{api}.sha256").read_text().splitlines())}
    for filename,(_,_,_,sha) in JAVA_PINS[api].items():
        java=java_root/str(api)/filename;check(java,sha);text=java.read_text();t=tokens(text)
        i=t.index("package");j=t.index(";",i+1);pkg="".join(t[i+1:j]).replace(".","/")
        outer=pkg+"/"+java.stem
        enum_rows=[c for c in report["classes"] if c["super"]=="java/lang/Enum" and c["name"].startswith(outer+"$")]
        if not enum_rows:raise ValueError("no explicit public enums in "+filename)
        for c in enum_rows:
            n=c["name"]
            if any(issue["owner"]==n for issue in report["issues"]):raise ValueError("unresolved enum source")
            src=source_root/str(api)/c["source"]["file"];check(src,pins[src.name])
            constants=source_constants(src.read_text().splitlines(),c);proof=classify_java(text,n);binary=inspect_binary(jar,n)
            java_names=[r["name"] for r in proof["constantOrder"]]
            if sorted(java_names)!=sorted(constants) or sorted(constants)!=binary["enumConstantNames"]:
                raise ValueError("enum constant identity differs "+n)
            expected="Ljava/lang/Enum<L"+n+";>;"
            if c["interfaces"] or c["signature"]!=expected or proof["javaHeaderTokens"]:
                raise ValueError("enum interface/Signature shape unproven "+n)
            shape={"super":c["super"],"interfaces":c["interfaces"],"signature":c["signature"]}
            result[n]={"baselineGuard":baseline_guard(binary,proof),"javaSourceSHA256":sha,"publicSource":c["source"],"publicConstants":constants,"proof":proof,
                       "publicShape":shape,"binary":binary,"binaryShapeExact":all(binary[k]==shape[k] for k in shape)}
    return result

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("java_root","source_root","report_root"):p.add_argument(name,type=Path)
    p.add_argument("--jar",action="append",required=True,help="29/30 private and 34 official reference API=JAR")
    a=p.parse_args();jars={}
    for spec in a.jar:
        api,sep,path=spec.partition("=");api=int(api)
        if not sep or api not in JAVA_PINS or api in jars:raise ValueError("invalid jar arguments")
        jars[api]=Path(path)
    if set(jars)!=set(JAVA_PINS):raise ValueError("all exact proof inputs required")
    result={api:verify_group(a.java_root,a.source_root,a.report_root,api,jars[api]) for api in sorted(jars)}
    print(json.dumps({"javaSourcePins":JAVA_PINS,"jarPins":JAR_PINS,"scope":"source/target shape audit only, no metadata writes","levels":result},sort_keys=True,indent=2))
if __name__=="__main__":
    main()
