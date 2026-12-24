import unittest
import audit_enum_java_shape as a


class EnumJavaShapeTest(unittest.TestCase):
    def classify(self,body):
        text='package example; class Outer { String t="enum Other {}"; /* enum Shape {} */ enum Shape { '+body+' } }'
        return a.classify_java(text,"example/Outer$Shape")

    def test_simple_guard_and_order(self):
        p=self.classify("FIRST, SECOND, THIRD")
        self.assertEqual(p["classification"],"simple-no-explicit-constructor")
        self.assertEqual([c["name"] for c in p["constantOrder"]],["FIRST","SECOND","THIRD"])
        self.assertEqual(p["javacExpectedPrivateDescriptor"],"(Ljava/lang/String;I)V")

    def test_argumented_shape_distinct_quarantine(self):
        p=self.classify("FIRST(0), SECOND(1); private Shape(int value) {}")
        self.assertEqual(p["classification"],"explicit-int-constructor-arguments")
        self.assertEqual(p["proposedGuard"],"quarantine-not-promoted")
        self.assertEqual(p["javacExpectedPrivateDescriptor"],"(Ljava/lang/String;II)V")

    def test_explicit_no_args_not_simple_and_bodies_not_admitted(self):
        self.assertEqual(self.classify("FIRST; Shape() {}")["classification"],"unsupported-shape")
        self.assertEqual(self.classify("FIRST { void work() {} }, SECOND")["classification"],"unsupported-shape")
        self.assertEqual(self.classify("FIRST(1,2); Shape(int value) {}")["classification"],"unsupported-shape")

    def test_wrong_package_or_nesting_fails(self):
        with self.assertRaisesRegex(ValueError,"package"):
            a.classify_java("package wrong; class Outer { enum Shape { X } }","example/Outer$Shape")
        with self.assertRaisesRegex(ValueError,"nested"):
            a.classify_java("package example; class Outer { class Inner { enum Shape { X } } }","example/Outer$Shape")
        with self.assertRaisesRegex(ValueError,"lexical"):
            a.tokens(r"package example; // \u000a class Outer { }")

    def test_guard_requires_exact_wrong_shape_and_nonargumented_source(self):
        binary={"super":"java/lang/Object","interfaces":[],"signature":"","flags":"0x4021","innerFlags":["0x4009"],
                "memberDescriptors":["<init>()V"],"constructors":[{"descriptor":"()V","flags":"0x1","signature":""}],
                "valuesFlags":None,"valueOfFlags":None}
        proof=self.classify("FIRST, SECOND")
        self.assertTrue(a.baseline_guard(binary,proof)["simpleShapeCandidateOnly"])
        self.assertFalse(a.baseline_guard(binary,self.classify("FIRST(1); Shape(int n) {}"))["simpleShapeCandidateOnly"])
        binary["valueOfFlags"]="0x9"
        self.assertFalse(a.baseline_guard(binary,proof)["simpleShapeCandidateOnly"])
