import unittest
from apply_instance_owner import source_header,instance_method_prerequisites

class InstanceOwnerGuardTests(unittest.TestCase):
    def test_public_top_level(self):
        rows=["package example {","  public abstract class Manager {","    method public java.util.List<java.lang.String> get();","  }","}"]
        source_header(rows,"example/Manager",{"source":{"line":3}})
    def test_generic_owner_rejected(self):
        rows=["package example {","  public abstract class Manager<T> {","    method public T get();"]
        with self.assertRaises(ValueError):source_header(rows,"example/Manager",{"source":{"line":3}})
    def test_wrong_package_rejected(self):
        rows=["package other {","  public class Manager {","    method public java.util.List<java.lang.String> get();"]
        with self.assertRaises(ValueError):source_header(rows,"example/Manager",{"source":{"line":3}})
    def test_method_outside_owner_rejected(self):
        rows=["package example {","  public class Manager {","  }","    method public java.util.List<java.lang.String> get();"]
        with self.assertRaises(ValueError):source_header(rows,"example/Manager",{"source":{"line":4}})
    def fixture(self):
        return {"name":"get","status":"add","ownerSignature":"","signature":"()Ljava/util/List<Ljava/lang/String;>;","references":["java/util/List","java/lang/String"],"enclosing":[]}
    def test_complete_instance_method(self):
        self.assertEqual(instance_method_prerequisites(self.fixture(),[1],{"java/util/List"},{"java/util/List","java/lang/String"}),{"java/util/List"})
    def test_unclosed_generic_dependency_rejected(self):
        with self.assertRaises(ValueError):instance_method_prerequisites(self.fixture(),[1],set(),{"java/util/List","java/lang/String"})
    def test_unknown_reference_rejected(self):
        with self.assertRaises(ValueError):instance_method_prerequisites(self.fixture(),[1],{"java/util/List"},{"java/util/List"})
    def test_static_or_ambiguous_rejected(self):
        for flags in ([9],[1,9],[2]):
            with self.subTest(flags=flags),self.assertRaises(ValueError):
                instance_method_prerequisites(self.fixture(),flags,{"java/util/List"},{"java/util/List","java/lang/String"})
    def test_unproven_method_formal_rejected(self):
        m=self.fixture();m["signature"]="<T:Ljava/lang/Object;>()Ljava/util/List<TT;>;"
        with self.assertRaises(ValueError):instance_method_prerequisites(m,[1],{"java/util/List"},{"java/util/List","java/lang/String"})
    def test_existing_conflict_rejected(self):
        m=self.fixture();m["status"]="existing-conflict"
        with self.assertRaises(ValueError):instance_method_prerequisites(m,[1],{"java/util/List"},{"java/util/List","java/lang/String"})

if __name__=="__main__":unittest.main()
