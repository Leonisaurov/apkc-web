#!/usr/bin/env python3
"""Differential browser-shaped APKC compiler matrix, compile-only; no builds/downloads."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess as s
from audit_enum_java_shape import JAR_PINS, check
from verify_simple_enum import CANDIDATE

WASM_SHA="5adad5dc524076d8b64c9a81fb6270bc445880e0fdcf7778cbcd5d60d9c70d39"
SHIM_SHA="1f288edaf9f76276c01676c550920bffbc800cb186ca3784482d2a6bca9b4541"
EXEC_SHA="0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14"
CASES=("EnumIntrinsicsGood","EnumComparableGood","EnumBoundBad","EnumCompareBad",
       "SimpleEnumConstructBad","SimpleEnumGood","SimpleEnumWrongTypeBad","EnumIntrinsicsDirectGood")

def run(args, log):
    p=s.run([str(x) for x in args],stdout=s.PIPE,stderr=s.STDOUT,timeout=600)
    log.write_bytes(p.stdout);return p.returncode

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()

def symbols(log):
    rows=[]
    for l in log.splitlines():
        if "descriptor:" in l:rows.append(["descriptor", l.split("descriptor:",1)[1].strip()])
        m=re.match(r"^\s*Signature:\s*#\d+\s*//\s*(.*)$",l)
        if m:rows.append(["signature",m[1].strip()])
        m=re.match(r"^\s*\d+:\s+(invoke\w+|(?:get|put)(?:field|static)|checkcast|anewarray|new)\s+#\d+.*?//\s*(.*)",l)
        if m:rows.append([m[1],m[2].strip()])
    return rows

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","base29","base30","candidate29","candidate30","reference34","out"):p.add_argument(n,type=Path)
    p.add_argument("--target",action="append")
    p.add_argument("--case",action="append",choices=CASES)
    a=p.parse_args()
    for path,digest in [(a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),
       (a.base29,JAR_PINS[29]),(a.base30,JAR_PINS[30]),(a.candidate29,CANDIDATE[29]),(a.candidate30,CANDIDATE[30]),(a.reference34,JAR_PINS[34])]:check(path,digest)
    fixtures=Path(__file__).resolve().parent/"fixtures"/"legacyenum"
    targets={"base29":a.base29,"base30":a.base30,"candidate29":a.candidate29,"candidate30":a.candidate30,"reference34":a.reference34}
    if a.target:
        if set(a.target)-set(targets):p.error("unknown target")
        targets={n:targets[n] for n in a.target}
    a.out.mkdir()
    summary={"wasmSHA256":WASM_SHA,"shimSHA256":SHIM_SHA,"wasmExecSHA256":EXEC_SHA,
             "scope":"browser-shaped Node, fresh in-memory filesystem, not runtime/UI", "results":[]}
    for target,jar in targets.items():
        for n in (a.case or CASES):
            src=fixtures/n/(n+".java")
            d=a.out/target/n;d.mkdir(parents=True)
            classes=d/"javac";classes.mkdir(); jcf=classes/(n+".class");wcf=d/"wasm.class"
            jrc=run([a.jdk/"javac","-source","8","-target","8","-bootclasspath",jar,"-d",classes,src],d/"javac.log")
            wrc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{src}:/src/{n}.java",
                    "--exportar",f"/out/{n}.class:{wcf}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{n}.java"],d/"wasm.log")
            log=(d/"wasm.log").read_text();tree=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M))
            jc=sorted(str(x.relative_to(classes)) for x in classes.rglob("*.class"))
            expected=not target.startswith("base") and n.endswith("Good")
            row={"target":target,"case":n,"sdkSHA256":sha(jar),"sourceSHA256":sha(src),
                 "expectedAcceptance":expected,"javacRC":jrc,"javacClasses":jc,
                 "wasmRC":wrc,"wasmClasses":tree,"wasmExport":wcf.is_file()}
            row["javacOracleMatches"]=(jrc==0)==expected and jc==([n+".class"] if expected else [])
            row["wasmDecisionMatchesOracle"]=(wrc==0)==expected and tree==([n+".class"] if expected else []) and wcf.is_file()==expected
            row["wasmDiagnostic"]=[l for l in log.splitlines() if "[compile]" in l][:10]
            row["negativeCompilerDiagnostic"]=any("\x1b[31m[compile]" in l for l in row["wasmDiagnostic"]) if not expected else None
            if expected and jcf.is_file() and wcf.is_file():
                rc=run([a.jdk/"javap","-v","-p",jcf,wcf],d/"javap.log")
                blocks=re.split(r"(?m)^Classfile ",(d/"javap.log").read_text())[1:]
                row["symbolicClassEqual"]=rc==0 and len(blocks)==2 and symbols(blocks[0])==symbols(blocks[1])
                if len(blocks)==2:
                    row["symbols"]={"javac":symbols(blocks[0]),"wasm":symbols(blocks[1])}
                for label,cf in (("javac",jcf),("wasm",wcf)):
                    dex=d/(label+".dex")
                    rc=run(["node",a.shim,"--montar",f"{cf}:/classes/{n}.class","--exportar",f"/classes.dex:{dex}",
                            a.wasm,"dex","-o","/classes.dex","/classes"],d/(label+"-dex.log"))
                    row[label+"DexRC"]=rc
                    if dex.is_file():row[label+"DexSHA256"]=sha(dex)
                row["dexEqual"]=row.get("javacDexRC")==row.get("wasmDexRC")==0 and bool(row.get("javacDexSHA256")) and row.get("javacDexSHA256")==row.get("wasmDexSHA256")
            summary["results"].append(row)
            (a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
            print(json.dumps({k:v for k,v in row.items() if k!="symbols"}),flush=True)
    if not all(r["javacOracleMatches"] and r["wasmDecisionMatchesOracle"] and
               ((r.get("symbolicClassEqual") and r.get("dexEqual")) if r["expectedAcceptance"] else r.get("negativeCompilerDiagnostic"))
               for r in summary["results"]):
        raise SystemExit(1)

if __name__=="__main__":main()
