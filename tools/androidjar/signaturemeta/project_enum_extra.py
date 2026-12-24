#!/usr/bin/env python3
"""Project only automatically admitted, generator-proven top-level enums."""
import argparse
import copy
import os
from pathlib import Path
import tempfile
import zipfile
import audit
from apply_pilot import digest
from verify_enum_pilot import shape

HASHES = {
 34: ("96258918c29138096216656e452d1f23797bc3d2f538cd5a4a25277b1ae68865",
      "e3e338c96257fb3f0b2901dd151707284c4f41de0651dec05dcd94674098c35e",
      "f1f68ba608790e17e8208883789a5b20b98a2fa7e35cca60527b6c8ae9d30e56"),
 35: ("cc5c38fe388e6559570e19bf2270de20a685dba2a1ebbcfb9424c2a4f16ddff4",
      "ae144ca3dd0793541abf06400228d87f8e6d4b6a13e34b6af49113b3dd0b2faf",
      "0a9ba61fc34362a1a775e3def2e146c3916a949a0f097d3ccb2429979785c889")
}
OFFICIAL34="6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"


def prove(old,new):
    a,b=map(audit.parse_class,(old,new))
    if (a["name"]!=b["name"] or "$" in a["name"]
            or a["super"]!="java/lang/Object" or b["super"]!="java/lang/Enum"
            or a["interfaces"]!=b["interfaces"] or a["signatureSeen"]
            or not audit.u2(old,a["cpEnd"])&0x4000
            or audit.u2(new,b["cpEnd"])!=audit.u2(old,a["cpEnd"])|0x10):
        raise ValueError("unexpected enum transition")
    name=b["name"]
    if not b["signature"].startswith("Ljava/lang/Enum<L"+name+";>;"):
        raise ValueError("enum self-type signature not present")
    remove={"<init>()V"}
    added={"<init>(Ljava/lang/String;I)V","values()[L"+name+";","valueOf(Ljava/lang/String;)L"+name+";"}
    if (a["methods"].keys()-b["methods"].keys()!=remove or b["methods"].keys()-a["methods"].keys()!=added):
        raise ValueError("unexpected enum member changes")
    for k in a["methods"].keys() & b["methods"].keys():
        if (a["methods"][k]["signature"]!=b["methods"][k]["signature"]
            or audit.u2(old,a["methods"][k]["countAt"]-6)!=audit.u2(new,b["methods"][k]["countAt"]-6)):
            raise ValueError("existing enum method flags/metadata changed")
    if [m[1:] for m in shape(new)[4]]!=[(2,"()V"),(9,""),(9,"")]:
        raise ValueError("new enum constructor/method flags mismatch")


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=HASHES)
    for n in ("before","after","candidate","out"):p.add_argument(n,type=Path)
    p.add_argument("--official34",type=Path)
    a=p.parse_args()
    if (digest(a.before),digest(a.after),digest(a.candidate))!=HASHES[a.api] or a.out.exists():
        raise ValueError("source outputs not pinned or output exists")
    if a.official34 and digest(a.official34)!=OFFICIAL34:
        raise ValueError("reference not pinned")
    a.out.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix=".enum-extra-",dir=a.out.parent)
    os.close(fd)
    temp=Path(tmp)
    try:
        with zipfile.ZipFile(a.before) as before,zipfile.ZipFile(a.after) as after,zipfile.ZipFile(a.candidate) as src:
            if before.namelist()!=after.namelist():
                raise ValueError("generator inventory changed")
            changed={n for n in before.namelist() if before.read(n)!=after.read(n)}
            if not changed or len(changed)>4:
                raise ValueError("unexpected batch size")
            for n in sorted(changed):
                if not n.endswith(".class") or before.read(n)!=src.read(n):
                    raise ValueError("baseline class bytes differ")
                prove(before.read(n),after.read(n))
            if a.official34:
                with zipfile.ZipFile(a.official34) as ref:
                    for n in sorted(changed):
                        if shape(after.read(n))!=shape(ref.read(n)):
                            raise ValueError("official reference metadata differs")
            with zipfile.ZipFile(temp,"w") as dst:
                dst.comment=src.comment
                for entry in src.infolist():
                    dst.writestr(copy.copy(entry),after.read(entry.filename) if entry.filename in changed else src.read(entry))
            with zipfile.ZipFile(temp) as dst:
                if src.namelist()!=dst.namelist() or {n for n in src.namelist() if src.read(n)!=dst.read(n)}!=changed:
                    raise ValueError("unexpected ZIP difference")
        os.link(temp,a.out)
    finally:
        temp.unlink(missing_ok=True)
    print(digest(a.out),sorted(changed))

if __name__=="__main__":
    main()
