#!/usr/bin/env python3
"""Read-only SDK27–33 route audit of already reconstructed local inputs."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import audit
import apply_graph
from apply_pilot import digest

BASE = {
 29:"c8eb5aec0269fb0d7becf6afc8c3c41c40ce6b250275857ed3beea2c8624c943",
 30:"c8c2ffe34b199956ebc0b3503ad881e11f3c9f4719bf7b5f4d4bccbe8e8dcbf4",
 31:"7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722",
 32:"1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934",
 33:"4ec4068e5018acc9dd56530c34054422f2da68f70bdd9f594028f0946a83c5f0"
}

def route(root,extractor):
    root=Path(root)
    manifest_dir=Path(__file__).resolve().parent.parent/"aosp"
    out=[]
    for api in range(27,34):
        base=root/"legacy-baselines"/f"api{api}"/"base"
        if api==27:base=root/"legacy27-candidate/base"
        source=base/("libcore-current.txt" if api>=31 else "current.txt")
        with source.open() as f: header=f.readline().strip()
        man={name:sha for sha,name in (line.split() for line in (manifest_dir/f"{api}.sha256").read_text().splitlines())}
        source_hash=digest(source)
        if man[source.name]!=source_hash: raise ValueError("source not pinned")
        rec={"api":api,"source":source.name,"sourceSHA256":source_hash,"header":header,"sizeBytes":source.stat().st_size}
        if api<29:
            rec["status"]="Doclava historical: do not run Metalava-only application; needs version-specific parser/fixtures"
            out.append(rec)
            continue
        if header!="// Signature format: 2.0":raise ValueError("unexpected source format")
        jar=root/"legacy-baselines"/f"api{api}"/("full" if api>=31 else "plain")/f"android-stub-{api}.jar"
        if digest(jar)!=BASE[api]:raise ValueError("jar not pinned")
        rec["baseSHA256"]=BASE[api]
        r=json.loads(subprocess.check_output([str(Path(extractor).resolve()),str(source)]))
        rec.update(declaredClasses=r["declaredClasses"],declaredMethods=r["declaredMethods"],
                   candidateClasses=len(r["classes"]),candidateMethods=len(r["methods"]),
                   issueCount=len(r["issues"]),issueSample=r["issues"][:4])
        target=audit.read_jar(jar)
        checked=audit.plan(r,target);rec["auditCounts"]=checked["counts"]
        plan,_=apply_graph.graph_plan(r,target,40,200,True)
        rec.update(candidateOwnerRejections=len(plan["rejected"]),eligibleRoots=len(plan["roots"]),
                   wouldSelect=plan["selected"],unassignedSourceIssues=len(plan.get("unassignedSourceIssues",[])))
        out.append(rec)
    return out

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("legacy_data_root",type=Path)
    p.add_argument("extractor",type=Path)
    a=p.parse_args()
    print(json.dumps(route(a.legacy_data_root,a.extractor),indent=2))

if __name__=="__main__":
    main()
