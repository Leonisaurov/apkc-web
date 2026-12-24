#!/usr/bin/env python3
"""Independent javac-generated bridge/ordinary overload distinction, no SDK distribution."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import zipfile
import audit
from audit_enum_java_shape import check, JAR_PINS
from project_interface_code import verifier
from verify_simple_enum_wasm import WASM_SHA, SHIM_SHA, EXEC_SHA, run, sha, symbols


def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","reference34","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),(a.reference34,JAR_PINS[34])):check(path,digest)
    source=Path(__file__).resolve().parent/"fixtures"/"bridgeoverload"
    a.out.mkdir(); classes=a.out/"libclasses";classes.mkdir()
    paths=sorted((source/"libsrc"/"bridgefixture").glob("*.java"))
    if run([a.jdk/"javac","--release","8","-d",classes,*paths],a.out/"library-javac.log"):
        raise ValueError("javac library failed")
    compiled=sorted(classes.rglob("*.class"))
    if sorted(str(x.relative_to(classes)) for x in compiled)!=["bridgefixture/Box.class","bridgefixture/Mapper.class"]:
        raise ValueError("unexpected library classes")
    data=(classes/"bridgefixture/Box.class").read_bytes()
    v=verifier.parse_class(data);meta=audit.parse_class(data)
    observed={desc.decode():flags for (name,desc),(flags,_) in v[2].items() if name==b"map"}
    expected={"(Lbridgefixture/Box;)I":1,"(I)I":1,"(Ljava/lang/Object;)I":0x1041}
    if observed!=expected or meta["signature"]!="Ljava/lang/Object;Lbridgefixture/Mapper<Lbridgefixture/Box;>;":
        raise ValueError("javac bridge fixture shape differs")
    # Derived private input: reference and javac output only. Preserve
    # reference bytes on disk and do not publish the resulting archive.
    jar=a.out/"private-classpath.jar";shutil.copyfile(a.reference34,jar)
    with zipfile.ZipFile(jar,"a") as z:
        for cf in compiled:
            entry=str(cf.relative_to(classes))
            if entry in z.namelist():raise ValueError("fixture collision")
            i=zipfile.ZipInfo(entry,(1980,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED
            z.writestr(i,cf.read_bytes())
    summary={"wasmSHA256":WASM_SHA,"referenceSHA256":JAR_PINS[34],"classpathSHA256":sha(jar),
             "librarySHA256":{str(x.relative_to(classes)):sha(x) for x in compiled},
             "boxSignature":meta["signature"],"mapMethods":{k:hex(v) for k,v in observed.items()},"cases":[]}
    for n in ("BridgeTypedGood","BridgeOrdinaryGood","BridgeWrongBad"):
        src=source/n/(n+".java");d=a.out/n;d.mkdir()
        j=d/"javac";j.mkdir();jcf=j/(n+".class");wcf=d/"wasm.class"
        jrc=run([a.jdk/"javac","-source","8","-target","8","-bootclasspath",jar,"-d",j,src],d/"javac.log")
        wrc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{src}:/src/{n}.java",
                 "--exportar",f"/out/{n}.class:{wcf}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{n}.java"],d/"wasm.log")
        log=(d/"wasm.log").read_text()
        tree=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M))
        good=n.endswith("Good")
        row={"case":n,"sourceSHA256":sha(src),"expectedAcceptance":good,"javacRC":jrc,"javacClasses":sorted(p.name for p in j.glob("*.class")),
             "wasmRC":wrc,"wasmClasses":tree,"wasmExport":wcf.is_file(),"compilerDiagnostics":[l for l in log.splitlines() if "\x1b[31m[compile]" in l]}
        row["oracleAgreement"]=((wrc==0)==good and tree==([n+".class"] if good else []) and (jrc==0)==good and jcf.exists()==good and wcf.exists()==good and (good or bool(row["compilerDiagnostics"])))
        if wcf.is_file():
            files=[jcf,wcf] if jcf.is_file() else [wcf]
            rc=run([a.jdk/"javap","-v","-p",*files],d/"javap.log")
            blocks=re.split(r"(?m)^Classfile ",(d/"javap.log").read_text())[1:]
            if rc==0:
                row["wasmSymbols"]=symbols(blocks[-1])
                if len(blocks)==2:
                    row["javacSymbols"]=symbols(blocks[0]);row["symbolicEqual"]=row["wasmSymbols"]==row["javacSymbols"]
        summary["cases"].append(row)
        (a.out/"summary.json").write_text(json.dumps(summary,indent=2,sort_keys=True)+"\n")
        print(json.dumps(row),flush=True)
    if not all(r["oracleAgreement"] and (not r["expectedAcceptance"] or r.get("symbolicEqual")) for r in summary["cases"]):
        raise SystemExit(1)

if __name__=="__main__":main()
