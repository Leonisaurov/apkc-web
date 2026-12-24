#!/usr/bin/env python3
"""Inspect actual javac class references and compare against every admitted owner descriptor."""
import argparse
import json
from pathlib import Path
import re
import subprocess
from audit_enum_java_shape import check
from verify_instance_owner import PLAN

JAVAC_ORACLE="7e3a4f1489eed3549fc1383d8199a41e0d29fb7df8688f4f38d3aa2b07d34119"

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("jdk","plan29","plan30","javac_oracle","out"):p.add_argument(n,type=Path)
    a=p.parse_args()
    check(a.plan29,PLAN[29]);check(a.plan30,PLAN[30])
    if not JAVAC_ORACLE:raise ValueError("no verified javac oracle")
    check(a.javac_oracle/"summary.json",JAVAC_ORACLE)
    s=json.loads((a.javac_oracle/"summary.json").read_text())
    plan29=json.loads(a.plan29.read_text());plan30=json.loads(a.plan30.read_text())
    keys=lambda plan:{m["name"]+":"+m["descriptor"] for m in plan["allTypedOwnerMethods"]}
    common=keys(plan29);extra=keys(plan30)-common
    if not common<=keys(plan30) or plan29["owner"]!=plan30["owner"] or not extra:raise ValueError("owner cross-level inventory differs")
    a.out.mkdir();rows=[]
    for target,case,expected in (("candidate29","PackageOwnerGood",common),("candidate30","PackageOwnerMimeGood",extra)):
        cf=a.javac_oracle/"results"/target/case/"classes"/(case+".class")
        hashes=s["positiveHashes"][case]
        if not s["positiveClassBytesEqual"][case] or len(set(hashes.values()))!=1:raise ValueError("oracle positives not byte equal")
        check(cf,hashes[target])
        result=subprocess.check_output([str(a.jdk/"javap"),"-c","-s","-p",str(cf)])
        (a.out/(case+".log")).write_bytes(result)
        real=set(re.findall(r"Method "+re.escape(plan29["owner"])+r"\.([^\s]+)",result.decode()))
        if real!=expected:raise ValueError("fixture failed to exercise complete owner inventory")
        rows.append({"case":case,"classSHA256":hashes[target],"exactOwnerInvocations":sorted(real),"count":len(real)})
    (a.out/"summary.json").write_text(json.dumps(rows,indent=2,sort_keys=True)+"\n");print(json.dumps(rows,indent=2))

if __name__=="__main__":main()
