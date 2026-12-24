#!/usr/bin/env python3
"""Private compile/Dex differential for pinned Doclava27/28 round4 SDKs."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

WASM_SHA="53b4956c67bd37c7fc4fd286e9454ee048448cce904fe83ebe6cf7a20a655f15"
SHIM_SHA="1f288edaf9f76276c01676c550920bffbc800cb186ca3784482d2a6bca9b4541"
EXEC_SHA="0c949f4996f9a89698e4b5c586de32249c3b69b7baadb64d220073cc04acba14"
SDKS={
    (27,3):"09795d4099c4ca5c8442a4874987a787aa19b418a9431ac502ce32c3247aed7a",
    (28,3):"3b7de8c60e183c5ae9af853875383ff7e68c4aa668a7235dc591f60c45adb251",
    (27,4):"d4b4aac43be4c02d3ac539373d4e4215f0791812ba5f1d99e5a6c2391b93f9a3",
    (28,4):"0710ae393fc46ff13d6a3aae378a9a2cdfd1977a28ad47dc971dbf5fd180d987",
}
FIXTURES=Path(__file__).resolve().parent/"fixtures"
GROUPS=(("legacy29round2","Evaluator"),("doclava4","ValueCallback"))

def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def check(p,sha):
    if digest(p)!=sha:
        raise ValueError("unrecognized pin: "+str(p))

def run(args,log):
    proc=subprocess.run([str(a) for a in args],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
    log.write_bytes(proc.stdout)
    return proc.returncode,proc.stdout.decode(errors="replace")

def symbols(jdk,cf,log):
    status,txt=run([jdk/"javap","-s","-c","-p",cf],log)
    if status!=0:
        raise ValueError("javap failed")
    result=[]
    for line in txt.splitlines():
        if "descriptor:" in line:
            result.append(("descriptor",line.split("descriptor:",1)[1].strip()))
        m=re.search(r"\b(invoke\w+|(?:get|put)(?:field|static)|checkcast|anewarray|new)\s+#[0-9]+.*?//\s*(.*)",line)
        if m:result.append((m[1],m[2].strip()))
    return result

def no_simulated_classes(log):
    return not re.search(r"^\s+/(?:[^\n]*?)\.class\s+[0-9]+ bytes\s*$",log,re.MULTILINE)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("wasm","shim","jdk","input","out"):
        p.add_argument(n,type=Path)
    a=p.parse_args()
    for k in ("wasm","shim","jdk","input","out"):
        setattr(a,k,getattr(a,k).resolve())
    check(a.wasm,WASM_SHA);check(a.shim,SHIM_SHA);check(a.shim.parent/"wasm_exec.js",EXEC_SHA)
    for (api,round),sha in SDKS.items():
        check(a.input/f"replay{api}/round{round}.jar",sha)
    a.out.mkdir()
    summary={"wasmSHA256":WASM_SHA,"shimSHA256":SHIM_SHA,"wasmExecSHA256":EXEC_SHA,"cases":[]}
    for api in (27,28):
        for round in (3,4):
            sdk=a.input/f"replay{api}/round{round}.jar"
            for group,name in GROUPS:
                for polarity in (("Good",) if round==3 else ("Good","Bad")):
                    cls=name+polarity
                    src=FIXTURES/group/cls/(cls+".java")
                    out=a.out/f"{api}-r{round}-{cls}";out.mkdir()
                    j=out/"javac";j.mkdir();jclass=j/(cls+".class");gclass=out/"wasm.class"
                    jrc,jlog=run([a.jdk/"javac","-J-XX:ActiveProcessorCount=2","-source","8","-target","8","-bootclasspath",sdk,"-d",j,src],out/"javac.log")
                    wrc,wlog=run(["node",a.shim,"--montar",f"{sdk}:/sdk.jar","--montar",f"{src}:/src/{cls}.java","--exportar",f"/out/{cls}.class:{gclass}",a.wasm,"compile","--android-jar","/sdk.jar","-o","/out",f"/src/{cls}.java"],out/"wasm.log")
                    expected=round==4 and polarity=="Good"
                    row={"api":api,"round":round,"case":cls,"expectedAccepted":expected,"javacRC":jrc,"wasmRC":wrc,"javacClass":jclass.is_file(),"wasmClass":gclass.is_file()}
                    row["decisionEqual"]=(jrc==0)==expected and (wrc==0)==expected and jclass.is_file()==expected and gclass.is_file()==expected
                    if not expected:
                        row["javacDiagnostic"]=(("does not take parameters" if round==3 else "incompatible types") in jlog)
                        # The round3 arity diagnostic has compiler-specific wording;
                        # require genuine compile diagnostic, not I/O failure/panic.
                        row["wasmDiagnostic"]="[compile]" in wlog and ("incompatib" in wlog if round==4 else bool(re.search(r"genéric|parámetr|argument|arity",wlog,re.I)))
                        row["noClasses"]=not list(j.rglob("*.class")) and not gclass.exists() and no_simulated_classes(wlog)
                    if expected and row["decisionEqual"]:
                        jd=symbols(a.jdk,jclass,out/"javac-javap.log");gd=symbols(a.jdk,gclass,out/"wasm-javap.log")
                        row["symbolicDescriptorsEqual"]=jd==gd
                        row["symbolicJavac"]=jd;row["symbolicWasm"]=gd
                        for typ,cf in (("javac",jclass),("wasm",gclass)):
                            dst=out/(typ+".dex")
                            rc,_=run(["node",a.shim,"--montar",f"{cf}:/classes/{cls}.class","--exportar",f"/classes.dex:{dst}",a.wasm,"dex","-o","/classes.dex","/classes"],out/(typ+"-dex.log"))
                            row[typ+"DexRC"]=rc
                        row["dexEqual"]=all((out/(t+".dex")).is_file() for t in ("javac","wasm")) and digest(out/"javac.dex")==digest(out/"wasm.dex")
                    row["pass"]=row["decisionEqual"] and ((row.get("symbolicDescriptorsEqual",False) and row.get("dexEqual",False) and row.get("javacDexRC")==0 and row.get("wasmDexRC")==0) if expected else row.get("javacDiagnostic",False) and row.get("wasmDiagnostic",False) and row.get("noClasses",False))
                    summary["cases"].append(row)
                    (a.out/"summary.json").write_text(json.dumps(summary,indent=2)+"\n")
                    print(json.dumps(row),flush=True)
    # Report baseline differences separately: this is a focused round4 gate.
    candidate=[r for r in summary["cases"] if r["round"]==4]
    print("ROUND4",sum(r["pass"] for r in candidate),"/",len(candidate),flush=True)
    if not all(r["pass"] for r in candidate):raise SystemExit(1)

if __name__=="__main__":
    main()
