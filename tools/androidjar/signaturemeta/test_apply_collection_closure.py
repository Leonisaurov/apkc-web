import unittest
import struct
from apply_collection_closure import closure,groups,method_flag_guard,additions,counts,ref_deps
from project_interface_code import verifier

class CollectionClosureTests(unittest.TestCase):
    def test_scc_no_split(self):
        edges={"Root":{"A"},"A":{"B"},"B":{"A","Leaf"},"Leaf":set()}
        names=closure("Root",edges)
        self.assertEqual(names,set(edges))
        self.assertEqual({tuple(x) for x in groups(names,edges)},{("Root",),("A","B"),("Leaf",)})
    def test_missing_dependency(self):
        with self.assertRaises(ValueError):closure("Root",{"Root":{"Absent"}})
    def test_typed_dependency_even_without_reference(self):
        row={"references":[],"signature":"Ljava/util/List<Ljava/lang/String;>;","enclosing":[]}
        self.assertEqual(ref_deps(row,{}),{"java/util/List"})
    def test_additions_complete_owner(self):
        c={"A":{"status":"add","signature":"<T:Ljava/lang/Object;>Ljava/lang/Object;"}}
        m={"A":[{"status":"add","name":"get","descriptor":"()Ljava/lang/Object;","signature":"()TT;"},
                {"status":"equal","name":"set","descriptor":"(Ljava/lang/Object;)V","signature":"(TT;)V"}]}
        self.assertEqual(counts(additions({"A"},c,m)),{"changedClasses":1,"classAdds":1,"methodAdds":1})
    def test_implicit_abstract(self):
        method_flag_guard([1],0x401,0x601,"method public T get();",{})
        with self.assertRaises(ValueError):method_flag_guard([1],1,0x601,"method public T get();",{})
    def test_default_body(self):
        desc=b"()Ljava/lang/Object;"
        code=struct.pack(">HHI",1,verifier.locals_count(desc,False),2)+b"\x01\xbf\x00\x00\x00\x00"
        method_flag_guard([1],1,0x601,"method public default T get();",{"Code":code},desc)
        with self.assertRaises(ValueError):method_flag_guard([1],1,0x601,"method public default T get();",{"Code":b"\x00"},desc)
    def test_native_stub_only(self):
        method_flag_guard([17],0x111,0x31,"method public final T get();",{})
        with self.assertRaises(ValueError):method_flag_guard([1],0x1041,0x31,"method public T get();",{})
    def test_ambiguous_source(self):
        with self.assertRaises(ValueError):method_flag_guard([1,9],1,0x601,"method public T get();",{})
    def test_abstract_code_rejected(self):
        with self.assertRaises(ValueError):method_flag_guard([0x401],0x401,0x421,"method public abstract T get();",{"Code":b""})

if __name__=="__main__":unittest.main()
