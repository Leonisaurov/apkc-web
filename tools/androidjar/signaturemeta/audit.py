#!/usr/bin/env python3
"""Read-only audit of candidate Signature metadata versus a target JAR.

No classfile is written. A missing Signature is only a candidate if the
existing hierarchy/descriptor and all referenced names agree. Existing
conflicts or unresolved enclosing/class prerequisites are reported, not
silently overwritten.
"""
import argparse
import collections
import hashlib
import json
import struct
import zipfile


def u2(data, offset):
    return struct.unpack_from(">H", data, offset)[0]


def u4(data, offset):
    return struct.unpack_from(">I", data, offset)[0]


def parse_class(data):
    if data[:4] != b"\xca\xfe\xba\xbe":
        raise ValueError("bad classfile")
    count = u2(data, 8)
    cp = {}
    p, i = 10, 1
    sizes = {3: 4, 4: 4, 5: 8, 6: 8, 7: 2, 8: 2, 9: 4, 10: 4, 11: 4,
             12: 4, 15: 3, 16: 2, 17: 4, 18: 4, 19: 2, 20: 2}
    while i < count:
        tag = data[p]
        p += 1
        if tag == 1:
            n = u2(data, p)
            p += 2
            cp[i] = (tag, data[p:p+n].decode("utf-8", errors="replace"))
            p += n
        else:
            n = sizes[tag]
            cp[i] = (tag, data[p:p+n])
            p += n
            if tag in (5, 6):
                i += 1
        i += 1
    cp_end = p

    def text(i):
        tag, value = cp[i]
        if tag != 1:
            raise ValueError("expected UTF8")
        return value

    def cls(i):
        if not i:
            return ""
        tag, value = cp[i]
        if tag != 7:
            raise ValueError("expected Class")
        return text(u2(value, 0))

    def attrs(p):
        count_at = p
        n = u2(data, p)
        p += 2
        signature = ""
        signature_seen = False
        for _ in range(n):
            name = text(u2(data, p))
            size = u4(data, p+2)
            p += 6
            if p + size > len(data):
                raise ValueError("truncated attribute")
            if name == "Signature":
                if size != 2 or signature_seen:
                    raise ValueError("malformed or duplicate Signature")
                signature_seen = True
                signature = text(u2(data, p))
            p += size
        return p, signature, count_at, signature_seen

    name, super_name = cls(u2(data, p+2)), cls(u2(data, p+4))
    p += 6
    interfaces = []
    n = u2(data, p)
    p += 2
    for _ in range(n):
        interfaces.append(cls(u2(data, p)))
        p += 2

    def members(p, collect):
        n = u2(data, p)
        p += 2
        out = {}
        for _ in range(n):
            key = text(u2(data, p+2)) + text(u2(data, p+4))
            p += 6
            p, sig, count_at, sig_seen = attrs(p)
            if collect:
                if key in out:
                    raise ValueError("duplicate declared member")
                out[key] = {"signature": sig, "countAt": count_at, "end": p,
                            "signatureSeen": sig_seen}
        return p, out

    p, _ = members(p, False)
    p, methods = members(p, True)
    p, signature, count_at, signature_seen = attrs(p)
    if p != len(data):
        raise ValueError("trailing classfile bytes")
    return {"name": name, "super": super_name, "interfaces": interfaces,
            "signature": signature, "signatureSeen": signature_seen, "methods": methods,
            "countAt": count_at, "end": p, "cp": cp, "cpEnd": cp_end, "cpCount": count}


def read_jar(path):
    out = {}
    with zipfile.ZipFile(path) as jar:
        for name in jar.namelist():
            if not name.endswith(".class") or name.startswith("META-INF/"):
                continue
            entry = parse_class(jar.read(name))
            if name != entry["name"] + ".class" or entry["name"] in out:
                raise ValueError("class identity mismatch or duplicate: " + name)
            out[entry["name"]] = entry
    return out


def plan(report, target):
    candidates = {c["name"]: c for c in report["classes"]}
    result_c = {}
    visiting = set()

    def subset(refs):
        return sorted(set(refs or []) - target.keys())

    def status_c(n):
        if n in result_c:
            return result_c[n]["status"]
        if n not in candidates:
            return "no-source-prerequisite"
        if n in visiting:
            return "cyclic-enclosing-prerequisite"
        visiting.add(n)
        c = candidates[n]
        t = target.get(n)
        old = t["signature"] if t else ""
        reason = []
        if not t:
            status = "owner-absent"
        elif t["super"] != c["super"] or t["interfaces"] != c["interfaces"]:
            status = "hierarchy-mismatch"
        elif subset(c["references"]):
            status = "reference-absent"
            reason = subset(c["references"])
        elif any(status_c(x) not in ("equal", "add") for x in c.get("enclosing") or []):
            status = "enclosing-prerequisite"
            reason = c["enclosing"]
        elif t["signatureSeen"] and old != c["signature"]:
            status = "existing-conflict"
        elif t["signatureSeen"]:
            status = "equal"
        else:
            status = "add"
        visiting.remove(n)
        result_c[n] = {**c, "status": status, "existing": old, "reason": reason}
        return status

    for n in sorted(candidates):
        status_c(n)

    result_m = []
    for m in report["methods"]:
        t = target.get(m["owner"])
        existing = t["methods"].get(m["name"]+m["descriptor"]) if t else None
        reason = []
        if not t:
            status = "owner-absent"
        elif existing is None:
            status = "descriptor-absent"
        elif subset(m["references"]):
            status = "reference-absent"
            reason = subset(m["references"])
        elif m["ownerSignature"] and status_c(m["owner"]) not in ("equal", "add"):
            status = "owner-prerequisite"
        elif any(status_c(x) not in ("equal", "add") for x in m.get("enclosing") or []):
            status = "enclosing-prerequisite"
            reason = m["enclosing"]
        elif existing["signatureSeen"] and existing["signature"] != m["signature"]:
            status = "existing-conflict"
        elif existing["signatureSeen"]:
            status = "equal"
        else:
            status = "add"
        result_m.append({**m, "status": status,
                         "existing": existing["signature"] if existing else "", "reason": reason})

    classes = [result_c[k] for k in sorted(result_c)]
    return {
        "target": {"classes": len(target),
                   "classSignatures": sum(c["signatureSeen"] for c in target.values()),
                   "methods": sum(len(c["methods"]) for c in target.values()),
                   "methodSignatures": sum(m["signatureSeen"] for c in target.values()
                                           for m in c["methods"].values())},
        "counts": {"classes": dict(collections.Counter(c["status"] for c in classes)),
                   "methods": dict(collections.Counter(m["status"] for m in result_m))},
        "classes": classes, "methods": result_m,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("candidates")
    parser.add_argument("jar")
    args = parser.parse_args()
    with open(args.candidates, encoding="utf-8") as f:
        report = json.load(f)
    target = read_jar(args.jar)
    out = plan(report, target)
    with open(args.jar, "rb") as f:
        out["target"]["sha256"] = hashlib.file_digest(f, "sha256").hexdigest()
    print(json.dumps(out, ensure_ascii=False, sort_keys=True, indent=2))


if __name__ == "__main__":
    main()
