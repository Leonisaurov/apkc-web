import unittest
from apply_argumented_enum import argumented_shape,public_inventory_only

OWNER="example/Outer$Choice"
def src(body,header="public enum Choice"):
    return "package example; class Outer { "+header+" { "+body+" } }"

VALID="ALPHA(0), BETA(12); private Choice(int n) { this.saved = n; } final int saved;"
class ArgumentedEnumGuardTests(unittest.TestCase):
    def test_valid_generic_source(self):
        r=argumented_shape(src(VALID),OWNER)
        self.assertEqual((r["field"],r["parameter"]),("saved","n"))
        self.assertEqual([c["name"] for c in r["constants"]],["ALPHA","BETA"])
    def test_implicit_private_valid(self):
        argumented_shape(src(VALID.replace("private Choice","Choice")),OWNER)
    def test_overloaded_constructor(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID+" Choice() {}"),OWNER)
    def test_extra_body(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID.replace("this.saved = n;","this.saved = n + 1;")),OWNER)
    def test_constant_body(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID.replace("ALPHA(0)","ALPHA(0) {}")),OWNER)
    def test_interface(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID,"public enum Choice implements Runnable"),OWNER)
    def test_public_storage(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID.replace("final int","public final int")),OWNER)
    def test_explicit_private_storage_unmeasured(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID.replace("final int","private final int")),OWNER)
    def test_unknown_argument(self):
        for val in ("012","-1","2147483648","something","1+2"):
            with self.subTest(val=val),self.assertRaises(ValueError):argumented_shape(src(VALID.replace("ALPHA(0)","ALPHA("+val+")")),OWNER)
    def test_multiarg(self):
        with self.assertRaises(ValueError):argumented_shape(src("A(1,2); Choice(int x,int y){this.saved=x;} final int saved;"),OWNER)
    def test_extra_method(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID+" public void run() {}"),OWNER)
    def test_nonpublic_enum(self):
        with self.assertRaises(ValueError):argumented_shape(src(VALID,"enum Choice"),OWNER)
    def test_public_source_scope(self):
        rows=["  public enum Outer.Choice {","    enum_constant public static final example.Outer.Choice ALPHA;","  }"]
        row={"source":{"line":1},"name":OWNER}
        public_inventory_only(rows,row,["ALPHA"])
        rows.insert(2,"    method public int get();")
        with self.assertRaises(ValueError):public_inventory_only(rows,row,["ALPHA"])

if __name__=="__main__":unittest.main()
