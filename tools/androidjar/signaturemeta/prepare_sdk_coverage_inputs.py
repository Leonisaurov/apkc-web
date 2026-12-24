#!/usr/bin/env python3
"""Prepare only pinned source manifests and same-version concatenated text."""
import argparse
import hashlib
import json
from pathlib import Path
from audit_sdk_coverage_matrix import MANIFESTS,source_components,check

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("source_root",type=Path,help="API/current.txt, libcore-current.txt and Bluetooth files per pinned profile")
    p.add_argument("new_dir",type=Path)
    a=p.parse_args()
    sources={};rows=[]
    for key,name in source_components().items():
        api=int(key.split("-")[0]);path=(a.source_root/str(api)/name).resolve()
        # A source can reside in another private directory; the manifest
        # name comes from the declared component, not a symlink target alias.
        pins={n:s for s,n in (line.split() for line in (MANIFESTS/f"{api}.sha256").read_text().splitlines())}
        check(path,pins[name]);sources[key]=path
        rows.append({"Key":key,"Path":str(path),"SHA256":pins[name]})
    a.new_dir.mkdir()
    (a.new_dir/"source-pins.json").write_text(json.dumps(rows,indent=2)+"\n")
    combined=[]
    for api in range(31,36):
        path=a.new_dir/f"{api}-combined-source.txt"
        h=hashlib.sha256()
        with path.open("xb") as out:
            for part in (["libcore","framework"]+(["bluetooth"] if api>=33 else [])):
                data=sources[f"{api}-{part}"].read_bytes()+b"\n"
                out.write(data);h.update(data)
        combined.append({"Key":f"{api}-combined","Path":str(path.resolve()),"SHA256":h.hexdigest()})
    (a.new_dir/"combined-source-pins.json").write_text(json.dumps(combined,indent=2)+"\n")
if __name__=="__main__":
    main()
