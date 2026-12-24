#!/usr/bin/env python3
"""Read-only SDK coverage matrix: source declarations, exact descriptors and flags.

Private candidates absent at a level are explicitly unmeasured; the official
API34 reference is a separate role. No JAR writing or compiler bypass.
"""
import argparse
import collections
import hashlib
import json
from pathlib import Path
import subprocess
import zipfile

import audit
import apply_doclava
import apply_legacy_graph
from audit_modern_enum_frontier import BASE as MODERN_BASE, OFFICIAL34, EXTRACTOR
from project_interface_code import verifier

GENERATOR="5da9a666001bb29e34b83bab0adb9bb78b0e919e46c8c76e86634ab7136d3199"
INVENTORY="465a32d76bf713f00ea8fbaa14bd585c33f62a8f2ba07f0341415c5bf73bbf23"
COMBINED_INVENTORY="12b0face3ed62180c66c47bde0599fd794bef60b411429eefd3a709838811fe3"
BASE={
    27:"d4b4aac43be4c02d3ac539373d4e4215f0791812ba5f1d99e5a6c2391b93f9a3",
    28:"0710ae393fc46ff13d6a3aae378a9a2cdfd1977a28ad47dc971dbf5fd180d987",
    29:"ac3a575625fbea0d915342610c9b1d4a0ae543f3abd02b16e5c0e70777b13771",
    30:"d2a870072b5448c957c59cc9bbe3e892bb0cc97639a91630f72b466f1d642499",
    **MODERN_BASE,
}
# Java declaration semantic flag masks; ignore VM implementation-only bits
# (ACC_SUPER, synthetic, bridge). Do not interpret stub Code as runtime.
CLASS_MASK=0x6611
INNER_MASK=0x661F
METHOD_MASK=0x0DBF
FIELD_MASK=0x40DF
PACKAGES={"android.app","android.content","android.content.pm","android.content.res","android.graphics",
          "android.graphics.drawable","android.view","android.widget","android.os","android.bluetooth",
          "android.net","android.webkit","android.provider"}
ESSENTIAL={
    "android/app/Activity","android/app/Dialog","android/app/AlertDialog","android/content/Context",
    "android/content/Intent","android/content/ClipData","android/content/ContentResolver",
    "android/content/pm/PackageManager","android/content/pm/ApplicationInfo","android/content/pm/PackageInfo",
    "android/content/res/Resources","android/graphics/Paint","android/graphics/Paint$Style",
    "android/graphics/Canvas","android/graphics/drawable/Drawable","android/view/View","android/view/ViewGroup",
    "android/widget/TextView","android/widget/EditText","android/widget/Button","android/widget/ListView",
    "android/widget/LinearLayout","android/widget/FrameLayout","android/os/Bundle","android/os/Handler",
    "android/net/Uri","android/bluetooth/BluetoothAdapter","android/webkit/WebView",
}
MANIFESTS=Path(__file__).resolve().parents[1]/"aosp"
REPORT_PINS={
    29:"748e3cce493cb708c1bbc694cf76980ee479ee19809a83205666977f5097847f",
    30:"effabb1fc1d5a25513f9897fabcfcc5ffa3dafd9ae4e3368f132cd82157a721b",
    31:"2209f71626827735e0054a8fd6e5d4fa16a375171b1d8f5231cae3de9d906040",
    32:"49f140521dd3624886e65bfea23c3aa7e4aeefb280b056d2da4f670537456787",
    33:"f27a2a3975c2c1d5d88071066c1126c92cf79691d6ef14aa06d190ca47c65974",
    34:"1d567197d82a5fc727fcca0d6dff75d06670f4f762b8f6ce19425997e9c24399",
    35:"c42d9c749e4484e890e118ccaf276cce3abca373e54dcd8e03874de22cf793dc",
}

def digest(path):
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def check(path,sha):
    if digest(path)!=sha:raise ValueError("pin mismatch: "+str(path))

def source_components():
    return {f"{a}-{kind}":name for a in range(27,36) for kind,name in
            ([("framework","current.txt")]+([("libcore","libcore-current.txt")] if a>=31 else [])+
             ([("bluetooth","bluetooth-current.txt")] if a>=33 else []))}

def read_source_pins(path):
    rows=json.loads(path.read_text()); expected=source_components(); result={}
    for row in rows:
        key=row["Key"]; p=Path(row["Path"]); a=int(key.split("-")[0])
        if key not in expected or key in result or p.name!=expected[key]:
            raise ValueError("unknown or duplicate source component")
        pins={name:sha for sha,name in (line.split() for line in (MANIFESTS/f"{a}.sha256").read_text().splitlines())}
        if row["SHA256"]!=pins[p.name]:raise ValueError("manifest source pin mismatch")
        check(p,row["SHA256"]);result[key]=p
    if set(result)!=set(expected):raise ValueError("missing source component")
    return result

def read_combined_pins(path,sources):
    result={}
    for row in json.loads(path.read_text()):
        key=row["Key"]; api=int(key.split("-")[0]);p=Path(row["Path"])
        if key!=f"{api}-combined" or not 31<=api<=35 or api in result:raise ValueError("invalid combined source key")
        h=hashlib.sha256()
        for part in (["libcore","framework"]+(["bluetooth"] if api>=33 else [])):
            h.update(sources[f"{api}-{part}"].read_bytes());h.update(b"\n")
        if h.hexdigest()!=row["SHA256"]:raise ValueError("combined source not exact concatenation")
        check(p,row["SHA256"]);result[api]=p
    if set(result)!=set(range(31,36)):raise ValueError("missing combined source")
    return result

def resolved_components(separate,combined):
    owners={c["Name"]:c for c in combined}
    all_names=[c["Name"] for rows in separate.values() for c in rows]
    if len(owners)!=len(combined) or len(set(all_names))!=len(all_names) or set(owners)!=set(all_names):
        raise ValueError("component owner provenance mismatch")
    return {k:[owners[c["Name"]] for c in rows] for k,rows in separate.items()}

def read_binary(path):
    out={}
    with zipfile.ZipFile(path) as z:
        for name in z.namelist():
            if not name.endswith(".class"):continue
            h,fields,methods,attrs=verifier.parse_class(z.read(name))
            n=name[:-6]
            if n in out:raise ValueError("duplicate classfile")
            if h[2]!=(7,(1,n.encode())):raise ValueError("class identity mismatch")
            inner=None
            if "$" in n:
                rows=[r[3] for r in attrs.get("InnerClasses",()) if r[0]==h[2]]
                if len(rows)>1:raise ValueError("duplicate inner metadata")
                if rows:inner=rows[0]
            members={}
            for kind,rows in (("field",fields),("method",methods)):
                for (mn,desc),(flags,ma) in rows.items():
                    members[(kind,mn.decode(),desc.decode())]=(flags,"Signature" in ma)
            out[n]={"flags":h[1],"innerFlags":inner,"hasSignature":"Signature" in attrs,"members":members}
    return out

def package(name):
    return name.rsplit("/",1)[0].replace("/",".") if "/" in name else ""

def source_totals(rows):
    counts=collections.Counter({"classes":len(rows),"fields":0,"methods":0,"constructors":0})
    for c in rows:
        for m in c["Members"]:
            counts[m["Kind"]+"s"]+=1
            counts["constructors"]+=m["Kind"]=="method" and m["Name"]=="<init>"
    return dict(counts)

def compare(rows,target,details=False):
    result=collections.Counter()
    misses=[]; differences=[]
    for c in rows:
        n=c["Name"]; result["class_expected"]+=1;t=target.get(n)
        if t is None:
            result["class_missing"]+=1
            if details:misses.append({"owner":n,"kind":"class"})
        else:
            result["class_present"]+=1;result["class_signature_present"]+=t["hasSignature"]
            observed=t["innerFlags"] if "$" in n else t["flags"]
            expected=c["InnerFlags"] if "$" in n else c["Flags"]
            mask=INNER_MASK if "$" in n else CLASS_MASK
            if observed is None:result["class_flags_unmeasured"]+=1
            elif observed&mask==expected&mask:result["class_flags_equal"]+=1
            else:
                result["class_flags_mismatch"]+=1
                if details:differences.append({"owner":n,"kind":"class","expected":hex(expected&mask),"actual":hex(observed&mask)})
        for m in c["Members"]:
            kind=m["Kind"];result[kind+"_expected"]+=1
            key=(kind,m["Name"],m["Descriptor"])
            observed=t["members"].get(key) if t else None
            if observed is None or not observed[0]&5:
                result[kind+"_missing"]+=1
                if t is None:result[kind+"_missing_by_class"]+=1
                else:result[kind+"_missing_in_class"]+=1
                if observed is not None:result[kind+"_inaccessible"]+=1
                if details:misses.append({"owner":n,"kind":kind,"name":m["Name"],"descriptor":m["Descriptor"],"ownerAbsent":t is None})
                continue
            result[kind+"_present"]+=1;result[kind+"_signature_present"]+=observed[1]
            mask=METHOD_MASK if kind=="method" else FIELD_MASK
            expectations={v&mask for v in m["Flags"]}
            if len(expectations)!=1:result[kind+"_flags_unmeasured"]+=1
            elif observed[0]&mask in expectations:
                result[kind+"_flags_equal"]+=1
                if kind=="method":result["method_flags_excluding_native_equal"]+=1
            else:
                result[kind+"_flags_mismatch"]+=1
                if kind=="method":
                    if ((observed[0]&mask)^next(iter(expectations)))==0x0100:
                        result["method_flags_native_only"]+=1
                        result["method_flags_excluding_native_equal"]+=1
                    else:result["method_flags_excluding_native_mismatch"]+=1
                if details:differences.append({"owner":n,"kind":kind,"name":m["Name"],"descriptor":m["Descriptor"],
                    "expected":hex(next(iter(expectations))),"actual":hex(observed[0]&mask)})
    return {"counts":dict(result),"missing":misses,"flagDifferences":differences} if details else dict(result)

def check_oracle(counts,oracle):
    expected=(counts.get("class_expected",0),counts.get("class_present",0),
              counts.get("field_expected",0)+counts.get("method_expected",0),
              counts.get("field_present",0)+counts.get("method_present",0))
    reported=tuple(oracle["total"][k] for k in ("clases_oraculo","clases_iguales","miembros_oraculo","miembros_iguales"))
    if expected!=reported:
        raise ValueError(f"descriptor audit mismatch {expected} != {reported}")

def run_json(args):
    return json.loads(subprocess.check_output([str(a) for a in args]))

def signature_report(api,sources,extractor,precomputed=None):
    base=sources[f"{api}-framework"]
    if api<29:
        projection,admitted,excluded,quarantine,report=apply_doclava.extract_closed(base.read_text().splitlines(),extractor,android_interfaces=True)
        return report,{"scope":"Doclava conservative parentless interface projection, not whole SDK",
                       "projectionSHA256":hashlib.sha256(projection.encode()).hexdigest(),
                       "admitted":len(admitted),"excludedDeclarations":len(excluded),"quarantinedOwners":quarantine}
    paths=[base] if api<31 else [sources[f"{api}-libcore"],base]+([sources[f"{api}-bluetooth"]] if api>=33 else [])
    if precomputed is not None:
        report_file=precomputed/f"signature-{api}-combined.json"
        check(report_file,REPORT_PINS[api])
        report=json.loads(report_file.read_text())
    else:
        report=run_json([extractor,*paths])
    meta={"scope":"combined pinned source components; generic class/method records only",
          "extractorIssues":report["issues"]}
    if api<31:
        report,q=apply_legacy_graph.isolate_legacy_issue(api,report,base.read_text().splitlines())
        meta["sourceQuarantine"]=q
    return report,meta

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("source_pins","inventory","combined_pins","combined_inventory","generator","extractor","official34","out"):p.add_argument(n,type=Path)
    p.add_argument("--candidate",action="append",default=[],help="Exact private API=JAR")
    p.add_argument("--signature-dir",type=Path,help="Optional precomputed exact report hashes (otherwise re-extract)")
    a=p.parse_args()
    for k in ("source_pins","inventory","combined_pins","combined_inventory","generator","extractor","official34","out"):setattr(a,k,getattr(a,k).resolve())
    check(a.inventory,INVENTORY);check(a.generator,GENERATOR);check(a.extractor,EXTRACTOR);check(a.official34,OFFICIAL34)
    sources=read_source_pins(a.source_pins);inventory=json.loads(a.inventory.read_text())
    if set(inventory)!=set(sources):raise ValueError("inventory component mismatch")
    combined_sources=read_combined_pins(a.combined_pins,sources)
    check(a.combined_inventory,COMBINED_INVENTORY)
    combined_inventory=json.loads(a.combined_inventory.read_text())
    if set(combined_inventory)!={f"{api}-combined" for api in range(31,36)}:raise ValueError("combined inventory mismatch")
    candidates={}
    for arg in a.candidate:
        api,sep,path=arg.partition("=");api=int(api);path=Path(path).resolve()
        if not sep or api not in BASE or api in candidates:raise ValueError("invalid or duplicate candidate")
        check(path,BASE[api]);candidates[api]=path
    a.out.mkdir()
    summary={"scope":"source components only; official34 reference distinct; missing private targets unmeasured; no writes to JARs",
             "sourceInventorySHA256":INVENTORY,"combinedInventorySHA256":COMBINED_INVENTORY,"generatorSHA256":GENERATOR,"extractorSHA256":EXTRACTOR,"apis":{}}
    for api in range(27,36):
        components={key.split("-",1)[1]:rows for key,rows in inventory.items() if key.startswith(str(api)+"-")}
        if api>=31:
            # Resolve simple Java types in framework/module descriptors with
            # their own same-version libcore source, without inventing names.
            components=resolved_components(components,combined_inventory[f"{api}-combined"])
        info={"privateCandidateStatus":"verified" if api in candidates else "unmeasured",
              "privateCandidateExpectedSHA256":BASE[api],
              "sourceComponents":{key:source_totals(rows) for key,rows in components.items()},
              "essentialDeclarations":{n:sorted(k for k,rows in components.items() if any(c["Name"]==n for c in rows)) for n in sorted(ESSENTIAL)},
              "targets":{}}
        report,meta=signature_report(api,sources,a.extractor,a.signature_dir)
        info["signatureSource"]={**meta,"classRecords":len(report["classes"]),"methodRecords":len(report["methods"]),"fieldRecords":"unmeasured by extractor"}
        # Extractor can report unresolved modular source types. Counts for
        # emitted records are partial observations, never admission.
        targets=({ "private":candidates[api]} if api in candidates else {})
        if api==34:targets["officialReference"]=a.official34
        for role,path in targets.items():
            actual=read_binary(path)
            target_summary={"jarSHA256":digest(path),"componentCoverage":{},"essentialCoverage":{}}
            all_rows=[c for rows in components.values() for c in rows]
            old_source=combined_sources[api] if api>=31 else sources[f"{api}-framework"]
            oracle=run_json([a.generator,"-audit-api",old_source,"-audit-jar",path,"-audit-json","-audit-detalle"])
            check_oracle(compare(all_rows,actual),oracle)
            target_summary["combinedCoverage"]={"totals":compare(all_rows,actual),"legacyOracleTotals":oracle["total"]}
            for component,rows in components.items():
                counts=compare(rows,actual)
                target_summary["componentCoverage"][component]={"totals":counts,
                    "essentialPackages":{pkg:compare([c for c in rows if package(c["Name"])==pkg],actual) for pkg in sorted(PACKAGES)}}
                for c in rows:
                    if c["Name"] in ESSENTIAL:
                        target_summary["essentialCoverage"].setdefault(c["Name"],{})[component]=compare([c],actual,details=True)
            # Duplicate/unresolved source cannot authorize metadata; this
            # read-only comparison records only emitted strict candidates.
            checked=audit.plan(report,audit.read_jar(path))
            target_summary["signatureCandidates"]={"classStatus":checked["counts"]["classes"],
                "methodStatus":checked["counts"]["methods"],"fieldStatus":"unmeasured by extractor",
                "partialSourceIssues":len(report["issues"])}
            target_summary["signatureEssential"]={
                "classes":[r for r in checked["classes"] if r["name"] in ESSENTIAL],
                "methods":[r for r in checked["methods"] if r["owner"] in ESSENTIAL]}
            info["targets"][role]=target_summary
        summary["apis"][api]=info
        (a.out/"coverage.json").write_text(json.dumps(summary,sort_keys=True,indent=2)+"\n")
        print("API",api,info["privateCandidateStatus"],"source",info["sourceComponents"],
              "signature",len(report["classes"]),len(report["methods"]),len(report["issues"]),flush=True)
if __name__=="__main__":
    main()
