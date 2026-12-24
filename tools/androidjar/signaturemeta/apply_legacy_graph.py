#!/usr/bin/env python3
"""Read-only dry-run plus separately digest-gated API29–33 metadata pilot."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import audit
import apply_graph
from apply_pilot import digest, write_candidate

SOURCE={29:"542d4115065177ec3872f4de3757d1d5607411c918ce433e0024713fd8009aee",
        30:"6d47e06890825e07701ab909a2d0d0dd9ce70e2110358b1df353379aa2c38418",
        31:"f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af",
        32:"f4adc5be403a7972f6895d84eed031c3fcac090d3bc0d8d59b748bc8f9a953af",
        33:"485d70679c9da7d5d25c1181fabbbbd45c699e0bdadc24d9936eb9dc20f9a18e"}
BASE={
    29:"46216e052571d747f205dbb36cb9e0e7464df4222affc173a24943985675736f",
    30:"a8b7bdbed1964b7cf89ba9088c26580ef36ffbfaf640b93979152bb2d75c47a6",
    31:"7c920716e6e1531e4eba88d84d0fe7abf94e471662117c2e8387e9d9ed6c2722",
    32:"1a9c2ab598b88ae168dd453a55d34ca4db026c5bdba032cd5b78ee0d253d5934",
    33:"1520ad23d5a1f4fccf96d8823b8216b62d1553d04a6c8775d568227e979a8a96"
}

ROUND2_BASE={29:"73dfd1af5f32f6d4ea4524c8267110230484f066a62cbeb6b3f1e736000aad0d",
             30:"0b74ccef0bdbc7a0d9c93729eee87b5b82be8e3dd785990ee7074d16ba192fda",
             31:"366811c4d5c7173cdf45be768b6d72edddcaa2733b54fd7cea511eb91f80c166",
             32:"27b7ec5b5a6847fd4ab7ae1a0edd7521617268c791eaf7395b3cea208d587d7a",
             33:"767a505cb400b95501a4d293b4f45cbfe1b7a58db354595fa963c6012be57aeb"}
ROUND3_BASE={29:"361f3ca837de60429c7691e6142868ac871725587e111805f76cd68a8c7f12d2",
             30:"a60698fcff1b6e1f125152a9ab143f4d618ff98a978fdefd5caad7ff6ca29d6f",
             31:"c31770749cd371c2bb56b90245ab073997766f23d026ca2450a48fe1edcba4dd",
             32:"a9c00e52b49f895c21e1401d7858f223ebea2b994a1a04e0def2e2cfb35f5a07",
             33:"a898407da28e2b929397cbbcda6a6fb6f74038a377daba328d5bdca4857bd90f"}
ROUND4_BASE={31:"c1ad759dbcd327f0504c239971aa55ade29adb8c6e364238e28dd68d8939d54a",
             32:"e5dd5654f801272c185107ad08701b1268a71186002392aadfe291841175165f",
             33:"df282c6dc37e60289299615a0358ac68a19f11ddbc5b4e1d5176fce0e008b4c4"}
ROUND5_BASE={31:"31bb06158ac2fd43bd44435e4ef80f674fe608777f751b02b5942803e0778601",
             32:"14f0ae7529a13f3f8290a42ea112c2efccd06b79c02aba8872eba1bcc166ed61",
             33:"26ff6937dd923abf34aa981d0d0f8a33ee8f620415bbc49c31bbcea31bd774e6"}
ROUND6_BASE={31:"20a1fb1fc681b5e01c74e21a566559b56998e9795ddee84dd3ba1b0f0bff1aa5",
             32:"7a74808450f449133e95a75ef69865e0c807705fe2744235faf1978cf7b573cd",
             33:"237eaca6e862fd602c0bfbf81719756772dbb444200a1e6e624d43c8e193ef6d"}
ROUND7_BASE={31:"cbfa054df9f67e19f03cfdde4ae6a0633caed93dfa63a53e4cea8b5b66ca7a80",
             32:"8980e1f3d8c1a62994a8ff96bf57974275e3151b3e240b69b3025e0e4842a559",
             33:"d3b7c7d94086e8d74ea7eba6eb53779c51a1a1174750b910d17f3708c2c2285d"}
ROUND8_BASE={31:"25914e7cba9779c2c45a552638d93aed8cc6c62bc0d01af1f2b75b3fa35c8a90",
             32:"498be21f985209459bfc26da19f4a2a5997aeba081d6c5995072f3b87a2803dd",
             33:"969fd57448cc16c2c7bd70fca282235750789b417736ec0f1df2b4387273b626"}

# The pinned API29/30 texts use Class<T> in a nongeneric owner and
# do not declare T for this constructor. Erasure alone does not prove
# any generic scope. Preserve the issue and every dependent owner;
# never normalize this declaration or accept another parse error.
QUARANTINE_OWNER="android/hardware/camera2/params/OutputConfiguration"
QUARANTINE_LINE={29:17375,30:17926}
QUARANTINE_DECL="ctor public OutputConfiguration(@NonNull android.util.Size, @NonNull Class<T>);"


def isolate_legacy_issue(api,report,source_lines):
    line=QUARANTINE_LINE[api]
    issue={"owner":QUARANTINE_OWNER,"source":{"file":"current.txt","line":line},"reason":"unresolved type T"}
    if report["issues"]!=[issue] or source_lines[line-1].strip()!=QUARANTINE_DECL:
        raise ValueError("unrecognized source issue; no mutation allowed")
    excluded={QUARANTINE_OWNER}
    rows=[(c["name"],c) for c in report["classes"]]+[(m["owner"],m) for m in report["methods"]]
    while True:
        added={owner for owner,row in rows if (set(row.get("references") or [])|set(row.get("enclosing") or [])) & excluded}-excluded
        if not added:break
        excluded.update(added)
    filtered=dict(report,classes=[c for c in report["classes"] if c["name"] not in excluded],
                  methods=[m for m in report["methods"] if m["owner"] not in excluded],issues=[])
    evidence={"originalIssues":report["issues"],"sourceDeclaration":QUARANTINE_DECL,
              "excludedOwners":sorted(excluded),"excludedClasses":len(report["classes"])-len(filtered["classes"]),
              "excludedMethods":len(report["methods"])-len(filtered["methods"])}
    return filtered,evidence


# Accept only unbounded formal declarations (Object class bound, no
# interface/secondary bounds). Other formal shapes need explicit compiler
# proof, including simple class bounds, F-bounds and intersection bounds.
UNBOUNDED_FORMALS = re.compile(r"^<(?:[A-Za-z_$][A-Za-z0-9_$]*:Ljava/lang/Object;)+>")

def has_nontrivial_formals(signature):
    return signature.startswith("<") and UNBOUNDED_FORMALS.match(signature) is None

def pending_bound_owners(report, target):
    checked = audit.plan(report, target)
    blocked = {}
    for c in checked["classes"]:
        if has_nontrivial_formals(c["signature"]):
            blocked.setdefault(c["name"], []).append("compiler-bound-class")
    for m in checked["methods"]:
        if m["status"] == "add" and has_nontrivial_formals(m["signature"]):
            blocked.setdefault(m["owner"], []).append(
                "compiler-bound-method:" + m["name"] + m["descriptor"])
    return {owner: sorted(set(reasons)) for owner, reasons in sorted(blocked.items())}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--round",type=int,choices=(1,2,3,4,5,6,7,8),default=1)
    p.add_argument("api",type=int,choices=BASE)
    for n in ("source","extractor","base"):p.add_argument(n,type=Path)
    p.add_argument("--out",type=Path)
    p.add_argument("--verified-plan-sha")
    a=p.parse_args()
    bas={1:BASE,2:ROUND2_BASE,3:ROUND3_BASE,4:ROUND4_BASE,5:ROUND5_BASE,6:ROUND6_BASE,7:ROUND7_BASE,8:ROUND8_BASE}[a.round].get(a.api)
    if bas is None or a.source.name!=("current.txt" if a.api<31 else "libcore-current.txt") or digest(a.source)!=SOURCE[a.api] or digest(a.base)!=bas:
        raise ValueError("source/base not pinned")
    report=json.loads(subprocess.check_output([str(a.extractor.resolve()),str(a.source)]))
    quarantine=None
    if a.api<31:
        report,quarantine=isolate_legacy_issue(a.api,report,a.source.read_text().splitlines())
    target=audit.read_jar(a.base)
    bound_owners=pending_bound_owners(report,target) if a.api<31 and a.round==3 else None
    options={"blocked_owners":bound_owners} if bound_owners is not None else {}
    plan,changes=apply_graph.graph_plan(report,target,**options,**({"max_classes":20 if a.round==8 else 16,"max_methods":20 if a.round==8 else 120,"multiple":True} if a.round>=2 else {}))
    if quarantine is not None:plan["sourceQuarantine"]=quarantine
    if bound_owners is not None:plan["compilerBoundQuarantine"]=bound_owners
    plan.update(api=a.api, sourceSHA256=SOURCE[a.api], baseSHA256=bas)
    encoded=(json.dumps(plan,sort_keys=True,indent=2)+"\n").encode()
    sha=hashlib.sha256(encoded).hexdigest()
    if a.out is None:
        if a.verified_plan_sha:p.error("plan-only mode does not take --verified-plan-sha")
        print(encoded.decode(),end="")
        return
    if a.out.exists() or not changes or a.verified_plan_sha!=sha:
        raise ValueError("new output, nonempty plan and exact dry-run digest required")
    write_candidate(a.base,a.out,changes)
    print(json.dumps({"planSHA256":sha,"outputSHA256":digest(a.out),"selected":plan["selected"]},indent=2))


if __name__=="__main__":main()
