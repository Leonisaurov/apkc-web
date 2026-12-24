#!/usr/bin/env python3
"""Private complete generic graph closure, with optional dependency-only unbounded leaves."""
import argparse
import collections
import hashlib
import json
from pathlib import Path
import re
import struct
import zipfile

import audit
import audit_enum_java_shape as provenance
import apply_graph
import apply_legacy_graph
from apply_pilot import write_candidate
from project_interface_code import verifier
from project_enum_pilot import inner_access_offset
from verify_argumented_enum import CANDIDATE as BASE

INVENTORY_SHA="465a32d76bf713f00ea8fbaa14bd585c33f62a8f2ba07f0341415c5bf73bbf23"
MAX_CHANGED=24
MAX_METHODS=133

def ref_deps(row,classes):
    return ((set(row["references"] or [])&classes.keys()) |
            set(re.findall(r"L([A-Za-z0-9_$/]+)<",row["signature"])) |
            set(row.get("enclosing") or []))

def closure(root,edges):
    seen=set();todo=[root]
    while todo:
        n=todo.pop()
        if n not in seen:
            if n not in edges:raise ValueError("unknown dependency "+n)
            seen.add(n);todo.extend(edges[n]-seen)
    return seen

def groups(names,edges):
    """Canonical SCCs; all direct/reverse reachability remains in graph."""
    seen=set();out=[]
    for n in sorted(names):
        if n in seen:continue
        comp={x for x in closure(n,edges)&names if n in closure(x,edges)}
        seen.update(comp);out.append(sorted(comp))
    return out

def method_flag_guard(source_flags,target_flags,owner_flags,source_line,attrs,descriptor=None):
    """Only exact known compile-stub normalization, no unknown flag changes."""
    if len(source_flags)!=1:raise ValueError("ambiguous method source flags")
    sf=source_flags[0]
    interface=bool(owner_flags&0x200)
    default=" default " in source_line
    if interface:
        if default or sf&8:
            if target_flags!=sf or "Code" not in attrs:
                raise ValueError("interface default/static method code differs")
            if descriptor is not None:
                code=(struct.pack(">HHI",1,verifier.locals_count(descriptor,bool(sf&8)),2)+
                      b"\x01\xbf\x00\x00\x00\x00")
                if attrs["Code"]!=code:raise ValueError("interface compile-only body differs")
        elif target_flags!=sf|0x400 or "Code" in attrs:
            raise ValueError("interface implicit abstract flags differ")
    elif target_flags!=sf:
        if target_flags!=sf|0x100 or sf&0x400 or "Code" in attrs:
            raise ValueError("unexpected native stub flags")
    if target_flags&0x500 and "Code" in attrs:
        raise ValueError("abstract/native method cannot carry Code")
    return {"sourceFlags":hex(sf),"targetFlags":hex(target_flags),
            "interfaceDefault":default,"hasCode":"Code" in attrs}

def verify_source_scope(z,source_lines,inventory,classes,methods,names):
    """Cross-check report methods and class flags with separately pinned source dump."""
    verified={}
    for n in sorted(names):
        row=classes[n]
        if row["status"] not in ("add","equal"):raise ValueError("unproven class "+n)
        raw=z.read(n+".class");h,_,declared,attrs=verifier.parse_class(raw)
        cf=audit.parse_class(raw);inv=inventory[n]
        if cf["name"]!=n or (cf["super"],cf["interfaces"])!=(row["super"],row["interfaces"]):
            raise ValueError("class hierarchy differs "+n)
        # Enum shape was already separately projected on this exact predecessor.
        enum_shape=bool(inv["Flags"]&0x4000) and row["super"]=="java/lang/Enum" and row["status"]=="equal"
        expected_flags=inv["Flags"]|0x10 if enum_shape else inv["Flags"]
        if h[1]!=expected_flags:raise ValueError("class flags differ "+n)
        if "$" in n:
            expected_inner=inv["InnerFlags"]|0x10 if enum_shape else inv["InnerFlags"]
            if audit.u2(raw,inner_access_offset(raw,n))!=expected_inner:
                raise ValueError("nested class flags differ "+n)
        method_flags={(x["Name"].encode(),x["Descriptor"].encode()):x["Flags"]
                      for x in inv["Members"] if x["Kind"]=="method"}
        verified[n]={}
        for m in methods[n]:
            if m["status"] not in ("add","equal"):
                raise ValueError("unproven method "+n+"."+m["name"])
            key=(m["name"].encode(),m["descriptor"].encode())
            if key not in method_flags or key not in declared:
                raise ValueError("unknown declared method "+n)
            # Exact source row, not guessed owner metadata.
            line=source_lines[m["source"]["line"]-1].strip()
            target_flags,attrs=declared[key]
            info=method_flag_guard(method_flags[key],target_flags,h[1],line,attrs,key[1])
            if m["status"]=="add":verified[n][m["name"]+m["descriptor"]]=info
    return verified

def additions(names,classes,methods):
    changes={}
    for n in sorted(names):
        c=classes[n]
        if c["status"]=="add":changes.setdefault(n,{})[None]=c["signature"]
        for m in methods[n]:
            if m["status"]=="add":changes.setdefault(n,{})[m["name"]+m["descriptor"]]=m["signature"]
    return changes

def serial_changes(changes):
    return {n:{"classSignature":m.get(None),"methodSignatures":{k:v for k,v in m.items() if k is not None}}
            for n,m in changes.items()}

def counts(changes):
    return {"changedClasses":len(changes),"classAdds":sum(None in v for v in changes.values()),
            "methodAdds":sum(len(v)-(None in v) for v in changes.values())}

def plan(api,root,source,report_file,inventory_file,base):
    provenance.check(source,apply_legacy_graph.SOURCE[api])
    provenance.check(report_file,provenance.REPORT_PINS[api])
    provenance.check(inventory_file,INVENTORY_SHA)
    provenance.check(base,BASE[api])
    source_lines=source.read_text().splitlines()
    report=json.loads(report_file.read_text())
    report,quarantine=apply_legacy_graph.isolate_legacy_issue(api,report,source_lines)
    inventory={x["Name"]:x for x in json.loads(inventory_file.read_text())[f"{api}-framework"]}
    target=audit.read_jar(base)
    checked=audit.plan(report,target);classes={c["name"]:c for c in checked["classes"]}
    methods=collections.defaultdict(list)
    for m in checked["methods"]:methods[m["owner"]].append(m)
    graph,_=apply_graph.graph_plan(report,target,max_classes=MAX_CHANGED,max_methods=MAX_METHODS)
    roots={r["root"]:r for r in graph["roots"]}
    if root not in roots or root in graph["rejected"] or not roots[root]["withinBudget"]:
        raise ValueError("requested generic root not dependency-closed/budgeted")
    edges={}
    for n in sorted(classes):
        deps=ref_deps(classes[n],classes)
        for m in methods[n]:deps |= ref_deps(m,classes)
        edges[n]=deps-{n}
    names=closure(root,edges)
    if sorted(names)!=roots[root]["closure"] or names&graph["rejected"].keys():
        raise ValueError("graph dependency closure mismatch")
    sccs=groups(names,edges)
    blocked={}
    for n in sorted(names):
        c=classes[n]
        if c["status"]=="add" and apply_legacy_graph.has_nontrivial_formals(c["signature"]):
            blocked.setdefault(n,[]).append({"kind":"class","signature":c["signature"]})
        for m in methods[n]:
            if m["status"]=="add" and apply_legacy_graph.has_nontrivial_formals(m["signature"]):
                blocked.setdefault(n,[]).append({"kind":"method","name":m["name"],"descriptor":m["descriptor"],"signature":m["signature"]})
    # Stage only complete owner closures whose new formal bounds are proved
    # by prior unbounded grammar. Never partially admit an owner/SCC.
    leaf=set().union(*(closure(n,edges) for n in names if not closure(n,edges)&blocked.keys()))
    if any(set(comp)&leaf and not set(comp)<=leaf for comp in sccs):
        raise ValueError("partial SCC in leaf stage")
    full=additions(names,classes,methods);stage=additions(leaf,classes,methods)
    if not stage or counts(full)!={k:roots[root][k] for k in ("changedClasses","classAdds","methodAdds")}:
        raise ValueError("unexpected graph additions")
    with zipfile.ZipFile(base) as z:
        verified=verify_source_scope(z,source_lines,inventory,classes,methods,names)
    full_records=serial_changes(full);leaf_records=serial_changes(stage)
    return {"api":api,"root":root,"baseSHA256":BASE[api],"sourceSHA256":apply_legacy_graph.SOURCE[api],
            "reportSHA256":provenance.REPORT_PINS[api],"sourceInventorySHA256":INVENTORY_SHA,
            "scope":"private signature metadata, full historical owner closure; bounded compiler promotion pending",
            "sourceQuarantine":quarantine,"closure":sorted(names),"sccs":sccs,
            "boundedPending":blocked,"leafClosure":sorted(leaf),
            "fullCounts":counts(full),"leafCounts":counts(stage),"fullChanges":full_records,
            "leafChanges":leaf_records,"verifiedNewMethodFlags":{n:verified[n] for n in full if verified[n]}},full,stage

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("api",type=int,choices=(29,30));p.add_argument("root")
    for n in ("source","report","inventory","base"):p.add_argument(n,type=Path)
    p.add_argument("--full-out",type=Path);p.add_argument("--leaf-out",type=Path);p.add_argument("--verified-plan-sha")
    a=p.parse_args();result,full,leaf=plan(a.api,a.root,a.source,a.report,a.inventory,a.base)
    encoded=(json.dumps(result,sort_keys=True,indent=2)+"\n").encode();sha=hashlib.sha256(encoded).hexdigest()
    if a.full_out is None and a.leaf_out is None:
        if a.verified_plan_sha:p.error("plan-only mode cannot accept digest")
        print(encoded.decode(),end="");return
    if not a.full_out or not a.leaf_out or a.full_out==a.leaf_out or a.full_out.exists() or a.leaf_out.exists() or a.verified_plan_sha!=sha:
        raise ValueError("new private destinations and exact verified plan digest required")
    # Each projected file is transactional and byte-level reversible by
    # insert_signatures/write_candidate. No source metadata or SDK catalog changed.
    write_candidate(a.base,a.full_out,full)
    write_candidate(a.base,a.leaf_out,leaf)
    print(json.dumps({"planSHA256":sha,"fullSHA256":provenance.digest(a.full_out),"leafSHA256":provenance.digest(a.leaf_out),
                      "fullCounts":result["fullCounts"],"leafCounts":result["leafCounts"]},sort_keys=True,indent=2))

if __name__=="__main__":main()
