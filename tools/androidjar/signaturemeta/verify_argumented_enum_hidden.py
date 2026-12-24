#!/usr/bin/env python3
"""Direct receiver negative to separate field lookup from chained field parsing."""
import argparse
import json
from pathlib import Path
import re
from audit_enum_java_shape import check,JAR_PINS
from verify_argumented_enum import CANDIDATE
from verify_argumented_enum_wasm import WASM_SHA,SHIM_SHA,EXEC_SHA,run,sha

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","candidate29","candidate30","reference34","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    for path,digest in ((a.wasm,WASM_SHA),(a.shim,SHIM_SHA),(a.shim.with_name("wasm_exec.js"),EXEC_SHA),
                        (a.candidate29,CANDIDATE[29]),(a.candidate30,CANDIDATE[30]),(a.reference34,JAR_PINS[34])):check(path,digest)
    src=Path(__file__).resolve().parent/"fixtures"/"argumentedenum"/"PaintEnumHiddenDirectBad"/"PaintEnumHiddenDirectBad.java"
    a.out.mkdir();results=[]
    for target,jar in (("candidate29",a.candidate29),("candidate30",a.candidate30),("reference34",a.reference34)):
        d=a.out/target;d.mkdir();classes=d/"javac";classes.mkdir()
        jrc=run([a.jdk/"javac","-source","8","-target","8","-bootclasspath",jar,"-d",classes,src],d/"javac.log")
        row={"target":target,"sourceSHA256":sha(src),"javacRC":jrc,"javacClasses":sorted(x.name for x in classes.rglob("*.class")),
             "javacSpecific":"cannot find symbol" in (d/"javac.log").read_text()}
        if target!="reference34":
            wcf=d/"wasm.class"
            rc=run(["node",a.shim,"--montar",f"{jar}:/sdk.jar","--montar",f"{src}:/src/{src.name}",
                    "--exportar",f"/out/{src.stem}.class:{wcf}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{src.name}"],d/"wasm.log")
            log=(d/"wasm.log").read_text()
            row.update(wasmRC=rc,wasmExport=wcf.is_file(),
                wasmClasses=sorted(re.findall(r"^\s+/out/(.*\.class)\s+\d+ bytes$",log.split("--- ficheros en la memoria simulada:")[-1],re.M)),
                compilerErrors=[l for l in log.splitlines() if "\x1b[31m[compile]" in l])
        results.append(row);(a.out/"summary.json").write_text(json.dumps(results,sort_keys=True,indent=2)+"\n");print(json.dumps(row),flush=True)
    if not all(r["javacRC"]==1 and not r["javacClasses"] and r["javacSpecific"] and
        (r["target"]=="reference34" or r["wasmRC"]==1 and not r["wasmClasses"] and not r["wasmExport"] and bool(r["compilerErrors"])) for r in results):
        raise SystemExit(1)

if __name__=="__main__":main()
