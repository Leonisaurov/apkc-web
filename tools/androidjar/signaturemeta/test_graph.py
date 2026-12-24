import unittest
from unittest.mock import patch
import apply_graph


def cls(name, deps=(), status="add"):
    return {"name": name, "signature": "<T:Ljava/lang/Object;>Ljava/lang/Object;",
            "status": status, "references": list(deps), "enclosing": [],
            "source": {"file": "test.txt", "line": 1}, "super": "java/lang/Object", "interfaces": []}


def method(owner, name, deps=(), status="add"):
    return {"owner": owner, "name": name, "descriptor": "()Ljava/lang/Object;",
            "signature": "()TT;", "status": status, "references": list(deps),
            "ownerSignature": "<T:Ljava/lang/Object;>Ljava/lang/Object;", "enclosing": [],
            "source": {"file": "test.txt", "line": 1}}


def plan(classes, methods, issues=(), **kwargs):
    checked = {"classes": classes, "methods": methods, "counts": {}}
    with patch.object(apply_graph.audit, "plan", return_value=checked):
        return apply_graph.graph_plan({"issues": list(issues)}, {}, **kwargs)


class GraphTest(unittest.TestCase):
    def test_cycle_closed_and_unproven_owner_excluded(self):
        p, changes = plan([cls("A", ["B"]), cls("B", ["A"])],
                          [method("A", "m"), method("C", "unproven")])
        self.assertEqual(set(changes), {"A", "B"})
        self.assertEqual(p["selected"]["closure"], ["A", "B"])
        self.assertEqual(p["unprovenMethodOwners"], ["C"])

    def test_owner_conflict_propagates(self):
        p, changes = plan([cls("A", ["B"]), cls("B"), cls("C")],
                          [method("B", "m", status="existing-conflict"), method("C", "ok")])
        self.assertEqual(set(changes), {"C"})
        self.assertIn("rejected-dependency:B", p["rejected"]["A"])

    def test_method_reference_closure_and_hierarchy_rejection(self):
        p, changes = plan([cls("A"), cls("B", status="hierarchy-mismatch")],
                          [method("A", "m", ["B"])])
        self.assertFalse(changes)
        self.assertIn("rejected-dependency:B", p["rejected"]["A"])

    def test_explicit_blocked_owner_propagates_through_method_dependency(self):
        p, changes = plan([cls("A"), cls("B"), cls("C"), cls("D",[ "A" ])],
                          [method("A", "m", ["B"])],
                          blocked_owners={"B":["compiler-bound-class"]})
        self.assertEqual(set(changes), {"C"})
        self.assertEqual(p["rejected"]["B"], ["compiler-bound-class"])
        self.assertEqual(p["rejected"]["A"], ["rejected-dependency:B"])
        self.assertEqual(p["rejected"]["D"], ["rejected-dependency:A"])

    def test_unassignable_source_issue_blocks_all(self):
        p, changes = plan([cls("A")], [], [{"owner": "", "reason": "parse error"}])
        self.assertFalse(changes)
        self.assertIsNone(p["selected"])
        self.assertTrue(p["unassignedSourceIssues"])

    def test_duplicate_source_rejected_before_audit(self):
        with self.assertRaisesRegex(ValueError, "duplicate source"):
            apply_graph.graph_plan({"classes": [cls("A"), cls("A")], "issues": []}, {})

    def test_multi_root_budget_with_shared_dependency(self):
        classes = [cls("A", ["D"]), cls("B", ["D"]), cls("C"), cls("D")]
        p, changes = plan(classes, [method("A", "m"), method("B", "m")],
                          max_classes=3, max_methods=2, multiple=True)
        self.assertEqual(set(changes), {"A", "B", "D"})
        self.assertEqual(p["selected"]["roots"], ["A", "B"])
        self.assertEqual(p["selected"]["methodAdds"], 2)

    def test_multi_root_method_budget(self):
        p, changes = plan([cls("A"), cls("B")], [method("A", "m"), method("B", "m")],
                          max_classes=2, max_methods=1, multiple=True)
        self.assertEqual(set(changes), {"A"})
        self.assertEqual(p["selected"]["roots"], ["A"])

    def test_budget_cannot_split_closure(self):
        classes = [cls(str(i), [str((i+1)%9)]) for i in range(9)]
        p, changes = plan(classes, [])
        self.assertFalse(changes)
        self.assertTrue(all(not r["withinBudget"] for r in p["roots"]))


if __name__ == "__main__":
    unittest.main()
