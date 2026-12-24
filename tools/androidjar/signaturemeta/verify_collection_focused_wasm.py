#!/usr/bin/env python3
"""Actual javac/WASM isolated generic bounds, checked throws, erased-argument adaptation."""
import argparse
import json
from pathlib import Path
import re
import subprocess as s
from audit_enum_java_shape import check,JAR_PINS
from verify_collection_closure import FULL
from verify_argumented_enum_wasm import WASM_SHA,D8_SHA,DEXDUMP_SHA,dex_instruction_rows
from verify_simple_enum_wasm import SHIM_SHA,EXEC_SHA,run,sha,symbols
from verify_collection_owner_wasm import extended_dex_symbols

CASES=("EnumValueOfBoundGood","EnumValueOfBoundBad","OptionalThrowGood","GenericArgumentCastGood")

def exception_attrs(text):
    lines=text.splitlines()
    return [lines[i+1].strip() for i,l in enumerate(lines[:-1]) if l.strip()=="Exceptions:"]

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","d8","dexdump","full29","full30","reference34","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),
                        (a.d8,D8_SHA),(a.dexdump,DEXDUMP_SHA),(a.full29,FULL[29]),(a.full30,FULL[30]),(a.reference34,JAR_PINS[34])):
        check(path,digest)
    root=Path(__file__).resolve().parent/"fixtures";fixtures=root/"collectionfocused"
    a.out.mkdir();runner=a.out/"runner";runner.mkdir()
    s.run([str(a.jdk/"javac"),"-d",str(runner),str(root/"collectionclosure"/"CollectionClosureOracle.java")],check=True,timeout=120)
    targets={"full29":a.full29,"full30":a.full30,"reference34":a.reference34}
    expected={(target,n):n.endswith("Good") for target in targets for n in CASES}
    manifest=a.out/"cases.tsv";manifest.write_text("".join(t+"\t"+n+"\n" for t,n in expected))
    q=s.run([str(a.jdk/"java"),"-Xmx512m","-cp",str(runner),"CollectionClosureOracle",str(fixtures),str(manifest),str(a.out/"javac"),
             *[n+"="+str(p) for n,p in targets.items()]],stdout=s.PIPE,stderr=s.PIPE,check=True,timeout=600)
    (a.out/"javac-oracle.tsv").write_bytes(q.stdout)
    oracle={};jhash={}
    for line in q.stdout.decode().splitlines():
        t,n,ok,count,codes=line.split("\t")
        good=expected[t,n];accepted=ok=="true";classes=int(count)
        if accepted!=good or classes!=(1 if good else 0) or (not good and not codes):
            raise ValueError("javac focused oracle differs "+line)
        oracle[t,n]={"accepted":accepted,"classes":classes,"diagnosticCodes":codes.split(",") if codes else []}
        if good:
            cf=a.out/"javac"/t/n/"classes"/(n+".class")
            jhash.setdefault(n,{})[t]=sha(cf)
    if set(oracle)!=set(expected) or any(len(set(v.values()))!=1 for v in jhash.values()):
        raise ValueError("javac focused coverage/positive byte parity differs")
    summary={"wasmSHA256":WASM_SHA,"scope":"browser-shaped WASM compile-only; actual javac source oracle",
             "javacCases":len(oracle),"javacHashes":jhash,"results":[]}
    for api,jar in ((29,a.full29),(30,a.full30)):
        target="full"+str(api)
        for n in CASES:
            d=a.out/"wasm"/target/n;d.mkdir(parents=True)
            source=fixtures/n/(n+".java");good=expected[target,n]
            jcf=a.out/"javac"/target/n/"classes"/(n+".class");wcf=d/"wasm.class"
            rc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{source}:/src/{n}.java",
                    "--exportar",f"/out/{n}.class:{wcf}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{n}.java"],d/"wasm.log")
            log=(d/"wasm.log").read_text();tree=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M))
            errors=[l for l in log.splitlines() if "\x1b[31m[compile]" in l]
            row={"api":api,"case":n,"sourceSHA256":sha(source),"javacOracle":oracle[target,n],"wasmRC":rc,
                 "wasmClasses":tree,"wasmExport":wcf.is_file(),"errors":errors,
                 "decisionMatches":(rc==0)==good and tree==([n+".class"] if good else []) and wcf.is_file()==good and (good or bool(errors))}
            if wcf.is_file():row["wasmClassSHA256"]=sha(wcf)
            if not good and wcf.is_file():
                if run([a.jdk/"javap","-v","-p",wcf],d/"invalid-javap.log")==0:
                    row["invalidSymbols"]=symbols((d/"invalid-javap.log").read_text())
            if good and wcf.is_file():
                if run([a.jdk/"javap","-v","-p",jcf,wcf],d/"javap.log")==0:
                    blocks=re.split(r"(?m)^Classfile ",(d/"javap.log").read_text())[1:]
                    if len(blocks)==2:
                        row["classSymbols"]={"javac":symbols(blocks[0]),"wasm":symbols(blocks[1])}
                        row["classSymbolsEqual"]=row["classSymbols"]["javac"]==row["classSymbols"]["wasm"]
                        row["exceptionAttrs"]={"javac":exception_attrs(blocks[0]),"wasm":exception_attrs(blocks[1])}
                        row["exceptionAttrsEqual"]=row["exceptionAttrs"]["javac"]==row["exceptionAttrs"]["wasm"]
                for label,cf in (("javac",jcf),("wasm",wcf)):
                    dex=d/(label+".dex")
                    row[label+"DexRC"]=run(["node",a.shim,"--montar",f"{cf}:/classes/{n}.class","--exportar",f"/classes.dex:{dex}",
                                           a.wasm,"dex","-o","/classes.dex","/classes"],d/(label+"-dex.log"))
                    if dex.is_file():
                        row[label+"DexSHA256"]=sha(dex)
                        if run([a.dexdump,"-d",dex],d/(label+"-dexdump.log"))==0:row[label+"DexSymbols"]=extended_dex_symbols(d/(label+"-dexdump.log"))
                row["ownDexEqual"]=row.get("javacDexRC")==row.get("wasmDexRC")==0 and bool(row.get("javacDexSHA256")) and row.get("javacDexSHA256")==row.get("wasmDexSHA256")
                if (d/"javac-dexdump.log").is_file() and (d/"wasm-dexdump.log").is_file():
                    instructions=dex_instruction_rows(d/"javac-dexdump.log")
                    row["ownInstructionsEqual"]=bool(instructions) and instructions==dex_instruction_rows(d/"wasm-dexdump.log")
                dest=d/"d8";dest.mkdir()
                row["d8RC"]=run([a.jdk/"java","-Xmx512m","-cp",a.d8,"com.android.tools.r8.D8","--debug","--min-api",str(api),
                                 "--lib",a.reference34,"--output",dest,jcf],d/"d8.log")
                if (dest/"classes.dex").is_file() and run([a.dexdump,"-d",dest/"classes.dex"],d/"d8-dexdump.log")==0:
                    row["d8DexSHA256"]=sha(dest/"classes.dex");row["d8Symbols"]=extended_dex_symbols(d/"d8-dexdump.log")
                row["allDexSymbolsEqual"]=bool(row.get("d8Symbols")) and row.get("d8Symbols")==row.get("wasmDexSymbols")==row.get("javacDexSymbols")
            summary["results"].append(row);(a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
            print(json.dumps({k:v for k,v in row.items() if not k.endswith("Symbols")}),flush=True)
    if not all(r["decisionMatches"] and (not r["javacOracle"]["accepted"] or r.get("classSymbolsEqual") and r.get("exceptionAttrsEqual") and r.get("allDexSymbolsEqual")) for r in summary["results"]):
        raise SystemExit(1)

if __name__=="__main__":main()
