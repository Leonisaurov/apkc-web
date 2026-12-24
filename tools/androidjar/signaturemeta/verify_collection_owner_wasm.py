#!/usr/bin/env python3
"""Actual WASM current-pin collection/owner matrix against verified javac and D8."""
import argparse
import json
from pathlib import Path
import re
from audit_enum_java_shape import check,JAR_PINS
from verify_collection_closure import FULL
from verify_instance_owner import CANDIDATE as OWNER
from verify_argumented_enum_wasm import WASM_SHA,D8_SHA,DEXDUMP_SHA,dex_symbols,dex_instruction_rows,disassembly_without_positions
from verify_simple_enum_wasm import SHIM_SHA,EXEC_SHA,run,sha,symbols

COLLECTION_ORACLE_SHA="c7b2ccb015ccb0b6f1301b9bcf883da382cf7f70934360f0bba93210f92d7e52"
OWNER_ORACLE_SHA="7e3a4f1489eed3549fc1383d8199a41e0d29fb7df8688f4f38d3aa2b07d34119"
COLLECTION_CASES=("CollectionGood","BoundedMethodsGood","BaseStreamBoundBad","EnumValueOfBad","OptionalThrowBad","OptionalCheckedBad")
OWNER_CASES=("PackageOwnerGood","PackageOwnerReturnBad","PackageOwnerPreferredBad")
MIME_CASES=("PackageOwnerMimeGood","PackageOwnerMimeBad")

def extended_dex_symbols(path):
    rows=dex_symbols(path)
    for l in path.read_text().splitlines():
        m=re.search(r"\b(new-array|new-instance|const-class|instance-of)\b.*?,\s*(\[*L[^\s]+;)\s+//\s*type@",l)
        if m:rows.append([m[1],m[2]])
    return sorted(rows)


def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","d8","dexdump","full29","full30","owner29","owner30","reference34","collection_oracle","owner_oracle","out"):p.add_argument(n,type=Path)
    p.add_argument("--api",action="append",type=int,choices=(29,30))
    a=p.parse_args()
    for path,digest in ((a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),(a.d8,D8_SHA),(a.dexdump,DEXDUMP_SHA),
                        (a.full29,FULL[29]),(a.full30,FULL[30]),(a.owner29,OWNER[29]),(a.owner30,OWNER[30]),
                        (a.reference34,JAR_PINS[34]),(a.collection_oracle/"summary.json",COLLECTION_ORACLE_SHA),(a.owner_oracle/"summary.json",OWNER_ORACLE_SHA)):check(path,digest)
    collection=json.loads((a.collection_oracle/"summary.json").read_text())
    owner=json.loads((a.owner_oracle/"summary.json").read_text())
    oracle_rows={k:{(r["target"],r["case"]):r for r in s["results"]} for k,s in (("collection",collection),("owner",owner))}
    fixtures=Path(__file__).resolve().parent/"fixtures"
    a.out.mkdir()
    summary={"wasmSHA256":WASM_SHA,"shimSHA256":SHIM_SHA,"wasmExecSHA256":EXEC_SHA,"d8SHA256":D8_SHA,"dexdumpSHA256":DEXDUMP_SHA,
             "collectionOracleSHA256":COLLECTION_ORACLE_SHA,"ownerOracleSHA256":OWNER_ORACLE_SHA,
             "scope":"browser-shaped Node, compile-only; no SDK/DEX execution", "results":[]}
    cases=[]
    for api in (a.api or (29,30)):
        cases.extend((api,"collection","full"+str(api),n,getattr(a,"full"+str(api))) for n in COLLECTION_CASES)
        cases.extend((api,"owner","candidate"+str(api),n,getattr(a,"owner"+str(api))) for n in OWNER_CASES+(MIME_CASES if api==30 else ()))
    if 29 in (a.api or (29,30)):
        cases.append((29,"raw","base29","PackageOwnerPreferredBad",a.full29))
    for api,family,target,n,jar in cases:
        group="collection" if family=="collection" else "owner"
        source=fixtures/("collectionclosure" if group=="collection" else "instanceowner")/n/(n+".java")
        receipt=oracle_rows[group][(target,n)]
        if not receipt["decision"]:raise ValueError("prior source oracle not verified")
        oracle_root=a.collection_oracle if group=="collection" else a.owner_oracle
        oracle_summary=collection if group=="collection" else owner
        jcf=oracle_root/"results"/target/n/"classes"/(n+".class")
        expected=receipt["accepted"]
        if jcf.is_file()!=expected:raise ValueError("javac artifact presence differs")
        if expected and family!="raw":check(jcf,oracle_summary["positiveHashes"][n][target])
        d=a.out/str(api)/family/n;d.mkdir(parents=True)
        wcf=d/"wasm.class"
        rc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{source}:/src/{n}.java",
                "--exportar",f"/out/{n}.class:{wcf}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{n}.java"],d/"wasm.log")
        log=(d/"wasm.log").read_text();tree=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M))
        errors=[l for l in log.splitlines() if "\x1b[31m[compile]" in l]
        row={"api":api,"family":family,"case":n,"target":target,"sdkSHA256":sha(jar),"sourceSHA256":sha(source),
             "javacExpected":expected,"javacOracle":receipt,"wasmRC":rc,"wasmClasses":tree,"wasmExport":wcf.is_file(),"compilerErrors":errors}
        row["decisionMatches"]=(rc==0)==expected and tree==([n+".class"] if expected else []) and wcf.is_file()==expected and (expected or bool(errors))
        if wcf.is_file():
            row["wasmClassSHA256"]=sha(wcf)
        if not expected and wcf.is_file():
            if run([a.jdk/"javap","-c","-s","-p",wcf],d/"invalid-wasm-javap.log")==0:
                row["invalidClassSymbols"]=symbols((d/"invalid-wasm-javap.log").read_text())
        if expected and wcf.is_file():
            row["javacClassSHA256"]=sha(jcf)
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
                    if run([a.dexdump,"-d",dex],d/(label+"-dexdump.log"))==0:row[label+"DexSymbols"]=extended_dex_symbols(d/(label+"-dexdump.log"))
            row["ownDexEqual"]=row.get("javacDexRC")==row.get("wasmDexRC")==0 and bool(row.get("javacDexSHA256")) and row.get("javacDexSHA256")==row.get("wasmDexSHA256")
            if (d/"javac-dexdump.log").is_file() and (d/"wasm-dexdump.log").is_file():
                instructions=dex_instruction_rows(d/"javac-dexdump.log")
                row["ownInstructionsEqual"]=bool(instructions) and instructions==dex_instruction_rows(d/"wasm-dexdump.log")
                row["ownInstructionCount"]=len(instructions)
                row["ownDisassemblyEqualIgnoringLineNumbers"]=disassembly_without_positions(d/"javac-dexdump.log")==disassembly_without_positions(d/"wasm-dexdump.log")
            dexdir=d/"d8";dexdir.mkdir()
            row["d8RC"]=run([a.jdk/"java","-Xmx512m","-cp",a.d8,"com.android.tools.r8.D8","--debug","--min-api",str(api),
                             "--lib",a.reference34,"--output",dexdir,jcf],d/"d8.log")
            if (dexdir/"classes.dex").is_file():
                row["d8DexSHA256"]=sha(dexdir/"classes.dex")
                if run([a.dexdump,"-d",dexdir/"classes.dex"],d/"d8-dexdump.log")==0:row["d8Symbols"]=extended_dex_symbols(d/"d8-dexdump.log")
            row["allDexSymbolsEqual"]=bool(row.get("d8Symbols")) and row.get("d8Symbols")==row.get("wasmDexSymbols")==row.get("javacDexSymbols")
        summary["results"].append(row)
        (a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
        print(json.dumps({k:v for k,v in row.items() if not k.endswith("Symbols")}),flush=True)
    if not all(r["decisionMatches"] and (not r["javacExpected"] or r.get("classSymbolsEqual") and r.get("allDexSymbolsEqual") and r.get("ownInstructionsEqual")) for r in summary["results"]):
        raise SystemExit(1)

if __name__=="__main__":main()
