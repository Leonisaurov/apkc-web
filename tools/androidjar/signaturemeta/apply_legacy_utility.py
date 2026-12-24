#!/usr/bin/env python3
"""Bounded historical utility-method proof on exact SDK31–33 graph closure."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import audit
from apply_pilot import digest,write_candidate
from apply_legacy_graph import SOURCE
from apply_utility import plan_utility

BASE={31:"f660054eeb0a32f07471fe2bb1c5ec145ea81de31611873f5e31c4ec10118b73",
      32:"eaa0728478e4afc99f0ab959890455a6020df204f177d3b080cfd57b77f591fe",
      33:"6f59da59cb68a8cb9570dde92e0c692850be99b2a1d838c405c789cfb99a522f"}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=BASE)
    for n in ("source","extractor","base"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    if a.source.name!="libcore-current.txt" or digest(a.source)!=SOURCE[a.api] or digest(a.base)!=BASE[a.api]:
        raise ValueError("source/base not pinned")
    report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(a.source)]))
    plan,changes=plan_utility(report,audit.read_jar(a.base),a.source.read_text().splitlines(),a.base,max_owners=3,max_methods=30)
    plan.update(api=a.api,sourceSHA256=SOURCE[a.api],baseSHA256=BASE[a.api])
    encoded=(json.dumps(plan,sort_keys=True,indent=2)+"\n").encode();sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(),end="");return
    if a.out.exists() or not changes or a.verified_plan_sha!=sha:
        raise ValueError("new output, nonempty plan and exact dry-run digest required")
    write_candidate(a.base,a.out,changes)
    print(json.dumps({"planSHA256":sha,"outputSHA256":digest(a.out),"selectedOwners":plan["selectedOwners"],"methodAdds":plan["methodAdds"]},indent=2))

if __name__=="__main__":main()
