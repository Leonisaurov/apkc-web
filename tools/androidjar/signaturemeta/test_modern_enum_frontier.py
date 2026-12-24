import unittest
from pathlib import Path
import tempfile

import audit_modern_enum_frontier as f


class ModernEnumAuditTest(unittest.TestCase):
    def record(self,name,super_name,signature,line,refs=(),interfaces=()):
        return {"name":name,"super":super_name,"interfaces":list(interfaces),"signature":signature,
                "source":{"file":"libcore-current.txt","line":line},"references":list(refs),"enclosing":[]}

    def source(self):
        lines=["public abstract class Enum<E extends Enum<E>> {","public enum A {","public class B {","public class C {"]
        classes=[
            self.record("java/lang/Enum","java/lang/Object","<E:Ljava/lang/Enum<TE;>;>Ljava/lang/Object;",1),
            self.record("A","java/lang/Enum","Ljava/lang/Enum<LA;>;",2,["java/lang/Enum"]),
            self.record("B","java/lang/Object","Ljava/lang/Object;",3,["C"]),
            self.record("C","java/lang/Object","Ljava/lang/Object;",4,["A","B"]),
        ]
        methods=[{"owner":"D","references":["A"],"enclosing":[]}]
        return {"classes":classes,"methods":methods,"issues":[]},lines

    def test_potential_closure_cycle_and_method_owner(self):
        report,lines=self.source()
        result=f.enumerate_frontier(report,lines)
        self.assertEqual(result["enumCount"],1)
        self.assertEqual(result["enums"]["A"]["directPotentialOwners"],["C","D"])
        self.assertEqual(result["enums"]["A"]["transitivePotentialOwners"],["B","C","D"])

    def test_enum_requires_explicit_source_and_no_unresolved_issue(self):
        report,lines=self.source()
        lines[1]="public class A {"
        with self.assertRaisesRegex(ValueError,"not explicit"):
            f.enumerate_frontier(report,lines)
        report["issues"]=[{"reason":"unknown"}]
        with self.assertRaisesRegex(ValueError,"unresolved"):
            f.enumerate_frontier(report,lines)

    def test_reference_discriminates_order_and_missing(self):
        report,lines=self.source()
        frontier=f.enumerate_frontier(report,lines)
        owner=frontier["enums"]["A"]
        owner["interfaces"]=["X","Y"]
        official={"java/lang/Enum":frontier["enumRoot"],"A":{**owner,"interfaces":["Y","X"]}}
        self.assertEqual(f.reference_shapes(frontier,official)["counts"],{"shape-mismatch":1})
        del official["A"]
        self.assertEqual(f.reference_shapes(frontier,official)["counts"],{"missing-reference":1})
        official["A"]=owner
        self.assertEqual(f.reference_shapes(frontier,official)["counts"],{"exact":1})

    def test_invalid_pin_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/"unverified.jar"
            p.write_bytes(b"not a pinned input")
            with self.assertRaisesRegex(ValueError,"pin mismatch"):
                f.check(p,f.OFFICIAL34)
