#!/usr/bin/env python3
"""Read-only check of selected enum metadata against pinned SDK34 evidence."""
import argparse
from pathlib import Path
import zipfile
import audit
from apply_pilot import digest
from project_enum_pilot import inner_access_offset

HASHES=("6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad",
        "f1f68ba608790e17e8208883789a5b20b98a2fa7e35cca60527b6c8ae9d30e56",
        "0a9ba61fc34362a1a775e3def2e146c3916a949a0f097d3ccb2429979785c889")

def shape(data):
    c=audit.parse_class(data)
    name=c["name"]
    keys=["<init>(Ljava/lang/String;I)V","values()[L"+name+";","valueOf(Ljava/lang/String;)L"+name+";"]
    return (c["super"],c["interfaces"],c["signature"],audit.u2(data,c["cpEnd"]),
            [(k,audit.u2(data,c["methods"][k]["countAt"]-6),c["methods"][k]["signature"]) for k in keys])

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("official34","candidate34","candidate35"):p.add_argument(n,type=Path)
    a=p.parse_args()
    if tuple(digest(x) for x in (a.official34,a.candidate34,a.candidate35))!=HASHES:
        raise ValueError("inputs not pinned")
    with zipfile.ZipFile(a.official34) as off,zipfile.ZipFile(a.candidate34) as x,zipfile.ZipFile(a.candidate35) as y:
        for n in ("java/time/Month.class","java/util/stream/Collector$Characteristics.class"):
            r,s,t=map(shape,(off.read(n),x.read(n),y.read(n)))
            if r!=s or r!=t or x.read(n)!=y.read(n):
                raise ValueError("enum metadata mismatch: "+n)
            print(n,r)
        outer="java/util/stream/Collector.class"
        nested="java/util/stream/Collector$Characteristics"
        flags=[audit.u2(z.read(outer),inner_access_offset(z.read(outer),nested)) for z in (off,x,y)]
        if flags != [0x4019]*3:
            raise ValueError("nested access mismatch")
        print("inner access",flags)

if __name__=="__main__":
    main()
