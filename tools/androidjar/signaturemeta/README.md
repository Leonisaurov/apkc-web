# Signature metadata laboratory

Pure standalone extractor for the Java type syntax present in pinned Metalava 2.0 API text. No integration into main.go, api.go or the SDK classfile writer. The output lists **candidates**, not validated platform replacements.

From tools/androidjar:

    go test ./signaturemeta
    SIGNATUREMETA_JAVAC=/path/to/jdk17/bin/javac go test -v ./signaturemeta
    go run ./cmd/signaturemeta <verified-libcore-current.txt> <verified-current.txt> ... > candidates.json
    python3 signaturemeta/audit.py candidates.json target.jar > audit.json

The caller must verify the source manifests before invoking the extractor. Its deterministic records carry source line, exact erased descriptor, class hierarchy, referenced binary class names, owner Signature and enclosing generic scope prerequisites. Unknown/bad/duplicate declarations are not guessed; issues are explicit.

The read-only audit validates candidates against existing class identities, exact ordered raw hierarchy, exact declared member descriptor, referenced class presence and class/enclosing Signature prerequisites. Existing Signature conflicts are **not** rewritten; add means candidate metadata addition only. Apply selected reviewed records in a separate transaction, preserve all other attributes, verify inventory unchanged, and exercise javac with the target as its bootclasspath plus the APKC WASM compiler. Source supertype ordering is significant for classfile Signature. Source inventory alone does not prove an API exists on an older Android version.

Measured grammar: ordered formal parameters, class/interface first bound distinction, intersections, recursive bounds and erasure, class/method lexical shadowing, parameterized and nested owner types, arrays and varargs, wildcards, generic throws, implicit enum/annotation parents. Annotation payload/field Signature, hidden synthetic constructor parameters, unresolved module types and unsupported declaration syntax are outside this tool. It does not validate all Java inheritance or generic assignment semantics, repair hierarchies, or implement SDK/runtime behavior. AOSP API files can be newer than the target inventory; selection/audit is mandatory.

## Private application pilot

`apply_pilot.py API libcore-current.txt /path/to/signaturemeta
/path/to/pinned-base.jar /path/to/new.jar` accepts only the exact verified
API34/35 sources and candidate bases listed in the script. It adds a
reviewed allowlist, checks exact declared descriptor, owner, ordered
hierarchy, referenced classes and generic prerequisites, rejects existing
Signature conflicts, and proves byte-for-byte recovery of each changed
class by inverse edits. Only missing Signature attributes and UTF8 pool
entries are appended. The JAR inventory is checked and output is written
without replacing an existing file. The JSON report enumerates changes and
skips. No active catalogue or published SDK changes.

Compilation fixtures under fixtures/pilot are intentionally compile-only.
The positive and negative comparison, including remaining compiler gaps,
is documented in §665.

Second pilot: pass `--batch 2` and the exact first-pilot candidate JAR
listed in SECOND_BASE. Adds bounded related collection implementation,
Optional, and stream family declarations, including Collection.stream
and parallelStream previously deferred. Evidence and regression tests
are in §666 and fixtures/pilot2. Batch 1 output remains pinned and
unchanged; batch 2 is not selected by default or published.

## Graph-based opt-in admission

`python apply_graph.py API SOURCE EXTRACTOR BATCH2.jar > plan.json`
runs a read-only simulation. Unlike the initial two manual pilots, it
uses an exact-source dependency graph, propagates rejections,
conservatively joins dependencies for every candidate member of an
owner, and ranks complete closures deterministically. Unknown owner
hierarchies, conflicting descriptors/signatures, missing references
and unresolved source declarations are excluded. Budget: eight changed
classes and 60 newly added method signatures per transaction.
No arbitrary candidate JSON is accepted, and source/base are pinned.
After reviewing the detailed plan, use
`--verified-plan-sha "$(sha256sum plan.json | cut -d' ' -f1)" --out NEW.jar`
to recompute the plan and apply the same inverse-byte-verified writer.
Only the exact digest can authorize the local metadata transformation;
no existing output is overwritten. See §667 and `python -m unittest -v
test_graph`. This is not automatic SDK publication.

`apply_graph.py --round 2 API SOURCE EXTRACTOR ROUND1.jar` extends
the same graph with aggregate budget 40 changed classes and 200
methods; ranks each marginal closure after overlaps, never truncates
a closure, and still requires reviewed dry-run digest for --out.
The round-1 mode and its dry-run digests are unchanged. See §668.

`--round 3` uses exact ROUND3_BASE (round-2 output) and the same
aggregate ranking and bounds. No new selector exceptions. Evidence
§669, fixtures/graph3.

`--round 4` starts from exact ROUND4_BASE and closes the four remaining
eligible roots. `explain_graph.py API SOURCE EXTRACTOR ROUND4.jar`
recomputes the residual exclusion graph, optionally accepts the pinned
local reference with `--official34 FILE` for read-only API34 hierarchy
comparison. No eligible root remains under this strict graph. This does
not mean every generic declaration is present. See §670.

`--round 5` uses exact enum-extra outputs from §672 as its base.
Same aggregate budget and admission rule, now with previously blocked
Collector.Characteristics dependency proven. See §673.

`--round 6` uses exact round-5 outputs and the same bounded closure
rule. No unresolved hierarchy or owner admitted. See §674.

`--round 7` uses exact round-6 output, same budget and closure
rule. `audit_legacy_route.py LOCAL_LEGACY_DATA_ROOT EXTRACTOR`
is a read-only assessment of existing API27–33 declarations and
historical JARs (pinned locally); not a candidate generator. See §675.

`apply_legacy_graph.py API SOURCE EXTRACTOR BASE.jar` is the small
API31/32 pilot using their own pinned libcore source and historical
base SHA per API. It uses the original single-closure budget (8
classes/60 methods), dry-run digest and inverse-byte writer. No
catalogue changes. See §676 and fixtures/legacy31.

API31/32 default/static interface forms: rebuild existing full
historical profile using already verified sources with the generator
option `-preserve-interface-code`. Validate its baseline/fixed pair
with `verifica-interface-code.py`. Then
`project_interface_code.py API BEFORE AFTER GENERIC_PILOT.jar OUT.jar`
applies only proven Code/flags using exact inverse byte verification,
keeping all Signature metadata from §676. See §677.
