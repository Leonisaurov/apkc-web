from unittest.mock import patch
import tempfile
from pathlib import Path
import contextlib
import io
import unittest
import apply_legacy_graph as legacy


class LegacyQuarantineTest(unittest.TestCase):
    def setup_case(self):
        owner=legacy.QUARANTINE_OWNER
        line=legacy.QUARANTINE_LINE[29]
        source=[""]*line
        source[-1]=legacy.QUARANTINE_DECL
        report={"issues":[{"owner":owner,"source":{"file":"current.txt","line":line},"reason":"unresolved type T"}],
                "classes":[{"name":"A","references":["B"]},{"name":"B","references":[]},{"name":"C","references":[]}],
                "methods":[{"owner":"B","references":[owner]},{"owner":owner,"references":[]}]}
        return source,report

    def test_transitive_owner_exclusion(self):
        source,report=self.setup_case()
        filtered,evidence=legacy.isolate_legacy_issue(29,report,source)
        self.assertEqual([r["name"] for r in filtered["classes"]],["C"])
        self.assertEqual(filtered["methods"],[])
        self.assertEqual(evidence["originalIssues"],report["issues"])
        self.assertEqual(evidence["excludedMethods"],2)

    def test_unknown_issues_fail_closed(self):
        source,report=self.setup_case()
        report["issues"].append({"owner":"C","reason":"parse error"})
        with self.assertRaises(ValueError):legacy.isolate_legacy_issue(29,report,source)

    def test_changed_declaration_fails_closed(self):
        source,report=self.setup_case()
        source[-1]="something else"
        with self.assertRaises(ValueError):legacy.isolate_legacy_issue(29,report,source)

class Legacy29Round2Test(unittest.TestCase):
    def test_round2_exact_parent_digests(self):
        self.assertEqual(legacy.ROUND2_BASE[29], "73dfd1af5f32f6d4ea4524c8267110230484f066a62cbeb6b3f1e736000aad0d")
        self.assertEqual(legacy.ROUND2_BASE[30], "0b74ccef0bdbc7a0d9c93729eee87b5b82be8e3dd785990ee7074d16ba192fda")
        self.assertNotEqual(legacy.ROUND2_BASE[29], legacy.BASE[29])
        self.assertNotEqual(legacy.ROUND2_BASE[30], legacy.BASE[30])

    def test_wrong_inputs_do_not_call_extractor_or_create_output(self):
        for api in (29,30):
            with self.subTest(api=api), tempfile.TemporaryDirectory() as temp:
                d=Path(temp)
                source,base,out=d/"current.txt",d/"base.jar",d/"out.jar"
                source.write_text("not pinned")
                base.write_bytes(b"not pinned")
                args=["apply_legacy_graph.py","--round","2",str(api),str(source),str(d/"extractor"),str(base),"--out",str(out),"--verified-plan-sha","0"*64]
                with patch("sys.argv",args), patch.object(legacy.subprocess,"check_output") as extract:
                    with self.assertRaisesRegex(ValueError,"source/base not pinned"):
                        legacy.main()
                    extract.assert_not_called()
                    self.assertFalse(out.exists())

    def test_dry_run_uses_bounded_graph_and_legacy_quarantine(self):
        for api in (29,30):
            with self.subTest(api=api), tempfile.TemporaryDirectory() as temp:
                d=Path(temp)
                source,base=d/"current.txt",d/"base.jar"
                source.write_text("\n"*(legacy.QUARANTINE_LINE[api]-1)+legacy.QUARANTINE_DECL+"\n")
                report={"issues":[{"owner":legacy.QUARANTINE_OWNER,"source":{"file":"current.txt","line":legacy.QUARANTINE_LINE[api]},"reason":"unresolved type T"}],"classes":[],"methods":[]}
                args=["apply_legacy_graph.py","--round","2",str(api),str(source),str(d/"extractor"),str(base)]
                with patch("sys.argv",args), patch.object(legacy,"digest",side_effect=[legacy.SOURCE[api],legacy.ROUND2_BASE[api]]), patch.object(legacy.subprocess,"check_output",return_value=legacy.json.dumps(report)), patch.object(legacy.audit,"read_jar",return_value={}), patch.object(legacy.apply_graph,"graph_plan",return_value=({},{})) as graph, patch.object(legacy,"write_candidate") as write, contextlib.redirect_stdout(io.StringIO()) as stdout:
                    legacy.main()
                graph.assert_called_once_with({"issues":[],"classes":[],"methods":[]},{},max_classes=16,max_methods=120,multiple=True)
                write.assert_not_called()
                plan=legacy.json.loads(stdout.getvalue())
                self.assertEqual(plan["sourceQuarantine"]["originalIssues"],report["issues"])
                self.assertEqual(plan["baseSHA256"],legacy.ROUND2_BASE[api])


class CompilerBoundQuarantineTest(unittest.TestCase):
    def test_bound_policy_accepts_only_object_formals(self):
        safe = [
            "()Ljava/lang/String;",
            "<T:Ljava/lang/Object;>Ljava/lang/Object;",
            "<K:Ljava/lang/Object;V:Ljava/lang/Object;>(TK;TV;)TV;",
            "()Ljava/util/List<+Ljava/lang/String;>;",
        ]
        pending = [
            "<T:Ljava/lang/Number;>Ljava/lang/Object;",
            "<T::Ljava/lang/Comparable<TT;>;>Ljava/lang/Object;",
            "<T:Ljava/lang/Object;:Ljava/lang/Runnable;>(TT;)V",
            "<T:TT;>(TT;)V",
            "<T:[Ljava/lang/Object;>()V",
            "<T:Ljava/lang/Object;U:Ljava/lang/Number;>(TU;)V",
            "<T:Ljava/lang/Object;",
        ]
        for signature in safe:
            with self.subTest(signature=signature):
                self.assertFalse(legacy.has_nontrivial_formals(signature))
        for signature in pending:
            with self.subTest(signature=signature):
                self.assertTrue(legacy.has_nontrivial_formals(signature))

    def test_only_new_method_bounds_and_all_class_bounds_block_owner(self):
        report = {"classes":[
            {"name":"A","signature":"<T:Ljava/lang/Number;>Ljava/lang/Object;","status":"equal"},
            {"name":"B","signature":"<T:Ljava/lang/Object;>Ljava/lang/Object;","status":"add"},
            {"name":"C","signature":"<T:Ljava/lang/Object;>Ljava/lang/Object;","status":"equal"},
        ],"methods":[
            {"owner":"B","name":"m","descriptor":"()Ljava/lang/Object;","signature":"<T:Ljava/lang/Number;>()TT;","status":"add"},
            {"owner":"C","name":"m","descriptor":"()Ljava/lang/Object;","signature":"<T:Ljava/lang/Number;>()TT;","status":"equal"},
        ]}
        with patch.object(legacy.audit,"plan",return_value=report):
            self.assertEqual(legacy.pending_bound_owners({},{}),{
                "A":["compiler-bound-class"],
                "B":["compiler-bound-method:m()Ljava/lang/Object;"],
            })
