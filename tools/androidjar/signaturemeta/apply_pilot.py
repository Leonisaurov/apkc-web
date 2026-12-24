#!/usr/bin/env python3
"""Private opt-in metadata-only pilot for pinned API34/35 stubs."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import struct
import tempfile
import os
import subprocess
import zipfile
import audit

SOURCE = "2aed15fc068781c2b153dbd8fa98b5a7de2f9a13eb6379f1c42dae7f3c9da171"
BASE = {34: "40de4dfc3b030b790498a848a44587c954dad5a69c21f9ad7084d7424bf9d47e",
        35: "9783cc64c4d59a5778e1f79ac3c307d891e7a4cae36d4e2da13c4b33126346ed"}
SECOND_BASE = {34: "b62f47363c632de281595e2389f8f67870027211c62e7cc07065f39768709448",
               35: "43f8bbcf95b74a4413c771128f8be2649748443ae547f5ac0ee83e43dfbcd5a5"}
# Review only these families. All unlisted owners are untouched.
OWNERS = frozenset(
    ["java/lang/" + n for n in ("Iterable", "Comparable")] +
    ["java/util/" + n for n in ("AbstractCollection", "AbstractList", "ArrayList",
     "Collection", "Iterator", "List", "ListIterator", "Map", "Map$Entry",
     "Set", "SequencedCollection", "Spliterator", "Comparator")] +
    ["java/util/function/" + n for n in ("Predicate", "Consumer", "Function",
     "Supplier", "BiFunction", "BiConsumer", "UnaryOperator", "IntFunction",
     "ToDoubleFunction", "ToIntFunction", "ToLongFunction")]
)

SECOND_OWNERS = OWNERS | frozenset(
    ["java/util/" + n for n in ("AbstractMap", "AbstractMap$SimpleEntry",
      "AbstractMap$SimpleImmutableEntry", "AbstractSet", "HashMap", "HashSet",
      "LinkedHashMap", "LinkedHashSet", "Optional", "SequencedMap", "SequencedSet")] +
    ["java/util/stream/" + n for n in ("Stream", "BaseStream", "Collector", "Stream$Builder")] +
    ["java/util/function/" + n for n in ("BinaryOperator", "ToIntBiFunction")]
)


def digest(path):
    with open(path, "rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def select(report, target, owners=OWNERS):
    checked = audit.plan(report, target)
    classes = {c["name"]: c for c in checked["classes"]}
    selected = {n: classes[n] for n in owners if n in classes}
    if set(selected) != owners or any(c["status"] not in ("add", "equal")
                                      for c in selected.values()):
        raise ValueError("pilot class absent/conflicting")
    valid = {n for n, c in selected.items() if c["status"] in ("add", "equal")}
    valid.update(n for n, c in classes.items() if c["status"] == "equal")

    def prerequisites(item):
        # Parameterized reference, not merely existence, must have a type
        # declaration in this transaction or an exact existing Signature.
        refs = set(re.findall(r"L([A-Za-z0-9_$/]+)<", item["signature"]))
        return sorted((refs | set(item.get("enclosing") or [])) - valid)

    changes = {}
    for n, c in sorted(selected.items()):
        if prerequisites(c):
            raise ValueError("missing generic class prerequisite: " + n)
        if c["status"] == "add":
            changes.setdefault(n, {})[None] = c["signature"]
    skipped = []
    for m in checked["methods"]:
        n = m["owner"]
        if n not in owners:
            continue
        key = m["name"] + m["descriptor"]
        deps = prerequisites(m)
        if m["status"] == "equal":
            continue
        if m["status"] != "add" or deps:
            skipped.append({"owner": n, "method": key, "status": m["status"], "genericPrerequisites": deps})
            continue
        if m["ownerSignature"] and m["ownerSignature"] != selected[n]["signature"]:
            raise ValueError("owner signature mismatch")
        changes.setdefault(n, {})[key] = m["signature"]
    return changes, skipped


def insert_signatures(data, signatures):
    parsed = audit.parse_class(data)
    old_cp = parsed["cpCount"]
    cp = bytearray()
    indexes = {v[1]: k for k, v in parsed["cp"].items() if v[0] == 1}

    def utf8(s):
        if s not in indexes:
            b = s.encode("ascii")
            if len(b) > 65535 or old_cp + len(new_indexes) >= 65535:
                raise ValueError("constant pool limit")
            indexes[s] = old_cp + len(new_indexes)
            new_indexes.append(s)
            cp.extend(b"\x01" + struct.pack(">H", len(b)) + b)
        return indexes[s]

    new_indexes = []
    edits = []
    for key, signature in signatures.items():
        slot = parsed if key is None else parsed["methods"][key]
        if slot["signatureSeen"]:
            raise ValueError("existing Signature cannot be overwritten")
        value = struct.pack(">HIH", utf8("Signature"), 2, utf8(signature))
        edits.append((slot["countAt"], slot["end"], value))
    result = bytearray(data)
    for count_at, end, value in sorted(edits, reverse=True):
        count = audit.u2(result, count_at)
        if count == 65535:
            raise ValueError("attribute count limit")
        result[count_at:count_at+2] = struct.pack(">H", count + 1)
        result[end:end] = value
    result[parsed["cpEnd"]:parsed["cpEnd"]] = cp
    result[8:10] = struct.pack(">H", old_cp + len(new_indexes))
    updated = audit.parse_class(result)
    if (updated["name"], updated["super"], updated["interfaces"], updated["methods"].keys()) != (
            parsed["name"], parsed["super"], parsed["interfaces"], parsed["methods"].keys()):
        raise ValueError("class shape changed")
    # Reverse exactly, removing only newly inserted attributes and constant
    # pool tail; this proves every pre-existing byte has been preserved.
    reverse = bytearray(result)
    remove = []
    for key, expected in signatures.items():
        slot = updated if key is None else updated["methods"][key]
        if slot["signature"] != expected:
            raise ValueError("Signature validation failed")
        remove.append((slot["countAt"], slot["end"]))
    for start, end in sorted(remove, reverse=True):
        reverse[end-8:end] = b""
        reverse[start:start+2] = struct.pack(">H", audit.u2(reverse, start)-1)
    reverse[parsed["cpEnd"]:updated["cpEnd"]] = b""
    reverse[8:10] = struct.pack(">H", old_cp)
    if reverse != data:
        raise ValueError("original class attributes not preserved")
    return bytes(result)



def write_candidate(base, out, changes):
    out.parent.mkdir(parents=True, exist_ok=True)
    fd, tmpname = tempfile.mkstemp(prefix=".signature-pilot-", suffix=".tmp", dir=out.parent)
    os.close(fd)
    temp = Path(tmpname)
    try:
        with zipfile.ZipFile(base) as src, zipfile.ZipFile(temp, "w") as dst:
            dst.comment = src.comment
            for info in src.infolist():
                data = src.read(info)
                name = info.filename.removesuffix(".class")
                if name in changes:
                    data = insert_signatures(data, changes[name])
                dst.writestr(info, data)
        with zipfile.ZipFile(base) as src, zipfile.ZipFile(temp) as dst:
            if src.namelist() != dst.namelist():
                raise ValueError("ZIP inventory changed")
            changed = {n for n in src.namelist() if src.read(n) != dst.read(n)}
            if changed != {n + ".class" for n in changes}:
                raise ValueError("unexpected ZIP modification")
        os.link(temp, out)
    finally:
        temp.unlink(missing_ok=True)

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--batch", type=int, choices=(1,2), default=1)
    p.add_argument("api", type=int, choices=BASE)
    p.add_argument("source", type=Path)
    p.add_argument("extractor", type=Path)
    p.add_argument("base", type=Path)
    p.add_argument("out", type=Path)
    a = p.parse_args()
    if a.source.name != "libcore-current.txt" or digest(a.source) != SOURCE:
        raise ValueError("source not pinned")
    base_hash = (BASE if a.batch == 1 else SECOND_BASE)[a.api]
    if digest(a.base) != base_hash or a.out.exists():
        raise ValueError("base not pinned or output exists")
    report = json.loads(subprocess.check_output([str(a.extractor.resolve()), str(a.source)]))
    target = audit.read_jar(a.base)
    changes, skipped = select(report, target, OWNERS if a.batch == 1 else SECOND_OWNERS)
    write_candidate(a.base, a.out, changes)
    print(json.dumps({"api": a.api, "baseSHA256": base_hash, "sourceSHA256": SOURCE,
                      "outputSHA256": digest(a.out), "classSignatures": sum(None in v for v in changes.values()),
                      "methodSignatures": sum(len(v)-(None in v) for v in changes.values()),
                      "changedClasses": sorted(changes), "skipped": skipped}, indent=2))


if __name__ == "__main__":
    main()
