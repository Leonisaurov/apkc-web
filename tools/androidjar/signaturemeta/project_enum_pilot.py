#!/usr/bin/env python3
"""Project exact generator-proven enum classes onto private graph4 stubs."""
import argparse
import copy
import os
from pathlib import Path
import struct
import tempfile
import zipfile
import audit
from apply_pilot import digest

HASHES = {
    34: ("f7bb48cf6fa31d3df0e1b75d039066211fec22d5d3c533fa1562313ed05b2789",
         "96258918c29138096216656e452d1f23797bc3d2f538cd5a4a25277b1ae68865",
         "f911d7250cceccbbee04a6cb905171fefa9381096a2954349b675f41bf9f363d"),
    35: ("9b996343b1c0b43a634420438a274790fe8f88cfd7bef05fa088b9896849c8c2",
         "cc5c38fe388e6559570e19bf2270de20a685dba2a1ebbcfb9424c2a4f16ddff4",
         "81cfcc649c62130acfabd96d72061be3eee10643fa966be08b11c70d40ce827a")
}
ENUMS = {"java/time/Month.class", "java/util/stream/Collector$Characteristics.class"}
SUPER = "java/lang/Enum.class"
OUTER = "java/util/stream/Collector.class"
COMPARABLE = "java/lang/Comparable.class"


def inner_access_offset(data, nested):
    c = audit.parse_class(data)
    cp = c["cp"]
    def name(index):
        tag, raw = cp[index]
        if tag != 1:
            raise ValueError("expected name")
        return raw
    p = c["countAt"]
    count = audit.u2(data,p)
    p += 2
    found=[]
    for _ in range(count):
        attr = name(audit.u2(data,p))
        size = audit.u4(data,p+2)
        p += 6
        if attr == "InnerClasses":
            n = audit.u2(data,p)
            if size != 2+8*n:
                raise ValueError("malformed InnerClasses")
            for idx in range(n):
                row = p+2+8*idx
                tag, raw = cp[audit.u2(data,row)]
                if tag != 7:
                    raise ValueError("expected Class")
                if name(audit.u2(raw,0)) == nested:
                    found.append(row+6)
        p += size
    if len(found) != 1:
        raise ValueError("nested identity absent or duplicate")
    return found[0]


def with_inner_access(data, offset, flag):
    return data[:offset] + struct.pack(">H",flag) + data[offset+2:]


def comparable_meta(data):
    c=audit.parse_class(data)
    return (c["name"],c["super"],c["interfaces"],c["signature"],
            {k:v["signature"] for k,v in c["methods"].items()})


def project(before, after, graph):
    if before.namelist() != after.namelist():
        raise ValueError("generator inventory changed")
    changed={n for n in before.namelist() if before.read(n)!=after.read(n)}
    if changed != ENUMS | {SUPER,OUTER,COMPARABLE}:
        raise ValueError("unexpected generator changes")
    replacements={}
    for n in ENUMS | {SUPER}:
        if before.read(n)!=graph.read(n):
            raise ValueError("pre-existing bytes differ: "+n)
        replacements[n]=after.read(n)
    if comparable_meta(after.read(COMPARABLE)) != comparable_meta(graph.read(COMPARABLE)):
        raise ValueError("existing Comparable metadata differs")
    nested="java/util/stream/Collector$Characteristics"
    old,new,existing=[z.read(OUTER) for z in (before,after,graph)]
    oldpos,newpos,existingpos=[inner_access_offset(x,nested) for x in (old,new,existing)]
    oldflags=audit.u2(old,oldpos)
    newflags=audit.u2(new,newpos)
    if newflags != oldflags | 0x10 or audit.u2(existing,existingpos)!=oldflags:
        raise ValueError("unexpected nested enum flag transition")
    if with_inner_access(new,newpos,oldflags)!=old:
        raise ValueError("generator outer class changed more than nested flags")
    updated=with_inner_access(existing,existingpos,newflags)
    if with_inner_access(updated,existingpos,oldflags)!=existing:
        raise ValueError("graph outer inverse bytes differ")
    replacements[OUTER]=updated
    return replacements


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=HASHES)
    for n in ("before","after","graph","out"):
        p.add_argument(n,type=Path)
    a=p.parse_args()
    if (digest(a.before),digest(a.after),digest(a.graph))!=HASHES[a.api] or a.out.exists():
        raise ValueError("input not pinned or output exists")
    a.out.parent.mkdir(parents=True,exist_ok=True)
    fd,tmpname=tempfile.mkstemp(prefix=".enum-projection-",dir=a.out.parent)
    os.close(fd)
    temp=Path(tmpname)
    try:
        with zipfile.ZipFile(a.before) as before, zipfile.ZipFile(a.after) as after, zipfile.ZipFile(a.graph) as src:
            changes=project(before,after,src)
            with zipfile.ZipFile(temp,"w") as dst:
                dst.comment=src.comment
                for entry in src.infolist():
                    dst.writestr(copy.copy(entry),changes.get(entry.filename,src.read(entry)))
            with zipfile.ZipFile(temp) as dst:
                if src.namelist()!=dst.namelist() or {n for n in src.namelist() if src.read(n)!=dst.read(n)}!=set(changes):
                    raise ValueError("unexpected ZIP difference")
        os.link(temp,a.out)
    finally:
        temp.unlink(missing_ok=True)
    print(digest(a.out),sorted(changes))


if __name__=="__main__":
    main()
