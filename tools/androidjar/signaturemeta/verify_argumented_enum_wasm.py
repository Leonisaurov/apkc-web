#!/usr/bin/env python3
"""Actual WASM/D8 differential, exact private SDK arguments; compile-only."""
import argparse
import hashlib
import json
from pathlib import Path
import re
from audit_enum_java_shape import check,JAR_PINS
from verify_argumented_enum import CANDIDATE
from verify_argumented_enum_javac import CASES
from verify_simple_enum_wasm import SHIM_SHA,EXEC_SHA,run,sha,symbols

WASM_SHA="6cfe4bdc6ea776dc5cb44e2395852d7286b260aed4747dad41e201ae0deba6e7"
D8_SHA="305622ad00535684534eb8f742cbf5e628a9abc09d8ea4d39d1babb95bf0cee5"
DEXDUMP_SHA="ef273cb9e5a01ccbba046ea7c80d73203f0c908d2779b4c58e21091753c86049"
ORACLE_SHA="ca2548ef4e8e39197a69122ea208ecd38ccd37df83d309f37646e9496f73191c"
CLASS_SHA="e6e171b9f34c2327988ceebc9e1fa454c2640a94fba8039d2ce015ff8827687d"

def dex_symbols(path):
    """Keep exact symbolic invocation targets and cast operands, not register layout."""
    rows=[]
    for l in path.read_text().splitlines():
        m=(re.search(r"\b(invoke-[a-z/-]+)\b.*?\},\s*(L[^\s]+)\s+//\s*method@",l)
           or re.search(r"\b(check-cast)\b.*?,\s*(L[^\s]+;)\s+//\s*type@",l)
           or re.search(r"\b([is](?:get|put)(?:-[a-z]+)?)\b.*?,\s*(L[^\s]+)\s+//\s*field@",l))
        if m:rows.append([m[1].split("/")[0],m[2]])
    return sorted(rows)

def dex_instruction_rows(path):
    rows=[]
    for l in path.read_text().splitlines():
        m=re.match(r"^[0-9a-f]+:\s+([0-9a-f]{4}(?:\s+[0-9a-f]{4})*)\s+\|[0-9a-f]+:",l)
        if m:rows.append(m[1].split())
    return rows


def disassembly_without_positions(path):
    return [l for l in path.read_text().splitlines()
            if not l.startswith(("Processing ","Opened ")) and not re.match(r"^\s+0x[0-9a-f]+ line=[0-9]+$",l)]


def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","d8","dexdump","candidate29","candidate30","reference34","javac_oracle","out"):p.add_argument(n,type=Path)
    p.add_argument("--api",action="append",type=int,choices=(29,30))
    a=p.parse_args()
    for path,digest in ((a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),
                        (a.d8,D8_SHA),(a.dexdump,DEXDUMP_SHA),(a.candidate29,CANDIDATE[29]),(a.candidate30,CANDIDATE[30]),
                        (a.reference34,JAR_PINS[34]),(a.javac_oracle/"summary.json",ORACLE_SHA)):check(path,digest)
    oracle=json.loads((a.javac_oracle/"summary.json").read_text())
    rows={(r["target"],r["case"]):r for r in oracle["results"]}
    fixtures=Path(__file__).resolve().parent/"fixtures"/"argumentedenum"
    a.out.mkdir()
    summary={"wasmSHA256":WASM_SHA,"shimSHA256":SHIM_SHA,"wasmExecSHA256":EXEC_SHA,"d8SHA256":D8_SHA,
             "dexdumpSHA256":DEXDUMP_SHA,"javacOracleSHA256":ORACLE_SHA,"scope":"browser-shaped Node compile-only, no actual UI/runtime","results":[]}
    for api in (a.api or (29,30)):
        jar=a.candidate29 if api==29 else a.candidate30
        target="candidate"+str(api)
        for n in CASES:
            src=fixtures/n/(n+".java");d=a.out/str(api)/n;d.mkdir(parents=True)
            wcf=d/"wasm.class";jcf=a.javac_oracle/"results"/target/n/"classes"/(n+".class")
            expected=n.endswith("Good");assert rows[(target,n)]["decision"] and jcf.is_file()==expected
            if expected:check(jcf,CLASS_SHA)
            rc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{src}:/src/{n}.java","--exportar",f"/out/{n}.class:{wcf}",
                    a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{n}.java"],d/"wasm.log")
            log=(d/"wasm.log").read_text();tree=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M))
            errors=[l for l in log.splitlines() if "\x1b[31m[compile]" in l]
            row={"api":api,"case":n,"sdkSHA256":sha(jar),"sourceSHA256":sha(src),"javacOracle":rows[(target,n)],
                 "expectedAcceptance":expected,"wasmRC":rc,"wasmClasses":tree,"wasmExport":wcf.is_file(),"compilerErrors":errors}
            row["decisionMatches"]=(rc==0)==expected and tree==([n+".class"] if expected else []) and wcf.is_file()==expected and (expected or bool(errors))
            if expected:
                # Independent D8 on exact javac class with official pinned
                # reference only as library, never distributed or executed.
                dexdir=d/"d8";dexdir.mkdir()
                row["d8RC"]=run([a.jdk/"java","-Xmx512m","-cp",a.d8,"com.android.tools.r8.D8","--debug","--min-api",str(api),
                                 "--lib",a.reference34,"--output",dexdir,jcf],d/"d8.log")
                if (dexdir/"classes.dex").is_file():
                    row["d8DexSHA256"]=sha(dexdir/"classes.dex")
                    if run([a.dexdump,"-d",dexdir/"classes.dex"],d/"d8-dexdump.log")==0:
                        row["d8Symbols"]=dex_symbols(d/"d8-dexdump.log")
                if wcf.is_file():
                    rc=run([a.jdk/"javap","-v","-p",jcf,wcf],d/"javap.log")
                    blocks=re.split(r"(?m)^Classfile ",(d/"javap.log").read_text())[1:]
                    row["classSymbolsEqual"]=rc==0 and len(blocks)==2 and symbols(blocks[0])==symbols(blocks[1])
                    if len(blocks)==2:row["classSymbols"]={"javac":symbols(blocks[0]),"wasm":symbols(blocks[1])}
                    for label,cf in (("javac",jcf),("wasm",wcf)):
                        dex=d/(label+".dex")
                        row[label+"DexRC"]=run(["node",a.shim,"--montar",f"{cf}:/classes/{n}.class","--exportar",f"/classes.dex:{dex}",
                                               a.wasm,"dex","-o","/classes.dex","/classes"],d/(label+"-dex.log"))
                        if dex.is_file():
                            row[label+"DexSHA256"]=sha(dex)
                            if run([a.dexdump,"-d",dex],d/(label+"-dexdump.log"))==0:
                                row[label+"DexSymbols"]=dex_symbols(d/(label+"-dexdump.log"))
                    row["ownDexEqual"]=row.get("javacDexRC")==row.get("wasmDexRC")==0 and bool(row.get("javacDexSHA256")) and row.get("javacDexSHA256")==row.get("wasmDexSHA256")
                    row["d8SymbolEqual"]=bool(row.get("d8Symbols")) and row.get("d8Symbols")==row.get("wasmDexSymbols")==row.get("javacDexSymbols")
                    if (d/"javac-dexdump.log").is_file() and (d/"wasm-dexdump.log").is_file():
                        instructions=dex_instruction_rows(d/"javac-dexdump.log")
                        row["ownInstructionsEqual"]=bool(instructions) and instructions==dex_instruction_rows(d/"wasm-dexdump.log")
                        row["ownInstructionCount"]=len(instructions)
                        row["ownDisassemblyEqualIgnoringLineNumbers"]=disassembly_without_positions(d/"javac-dexdump.log")==disassembly_without_positions(d/"wasm-dexdump.log")
            summary["results"].append(row);(a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
            print(json.dumps({k:v for k,v in row.items() if not k.endswith("Symbols")}),flush=True)
    if not all(r["decisionMatches"] and (not r["expectedAcceptance"] or r.get("classSymbolsEqual") and r.get("ownInstructionsEqual") and r.get("ownDisassemblyEqualIgnoringLineNumbers") and r.get("d8SymbolEqual")) for r in summary["results"]):
        raise SystemExit(1)

if __name__=="__main__":main()
