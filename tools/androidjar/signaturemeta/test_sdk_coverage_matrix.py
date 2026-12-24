import unittest
import audit_sdk_coverage_matrix as a


class SDKCoverageMatrixTest(unittest.TestCase):
    def test_separate_fields_methods_access_and_ambiguous_flags(self):
        source=[{"Name":"example/A","Flags":1,"InnerFlags":1,"Members":[
            {"Kind":"field","Name":"f","Descriptor":"I","Flags":[9]},
            {"Kind":"method","Name":"m","Descriptor":"()V","Flags":[1]},
            {"Kind":"method","Name":"n","Descriptor":"()V","Flags":[1,9]},
            {"Kind":"method","Name":"hidden","Descriptor":"()V","Flags":[1]},
        ]},{"Name":"example/B","Flags":1,"InnerFlags":1,"Members":[
            {"Kind":"field","Name":"missing","Descriptor":"I","Flags":[1]}]}]
        target={"example/A":{"flags":1,"innerFlags":None,"hasSignature":False,"members":{
            ("field","f","I"):(1,False),("method","m","()V"):(0x1001,True),
            ("method","n","()V"):(9,False),("method","hidden","()V"):(2,False),
        }}}
        report=a.compare(source,target,details=True);c=report["counts"]
        self.assertEqual((c["field_expected"],c["field_present"],c["field_missing"]), (2,1,1))
        self.assertEqual((c["method_expected"],c["method_present"],c["method_missing"]), (3,2,1))
        self.assertEqual(c["field_flags_mismatch"],1)
        self.assertEqual(c["method_flags_equal"],1) # synthetic bit ignored
        self.assertEqual(c["method_flags_unmeasured"],1)
        self.assertEqual(c["method_inaccessible"],1)
        self.assertEqual(c["field_missing_by_class"],1)
        self.assertEqual(c["method_signature_present"],1)
        self.assertEqual(len(report["missing"]),3)

    def test_nested_flag_unmeasured_if_no_inner_classes_record(self):
        row={"Name":"example/A$Nested","Flags":1,"InnerFlags":9,"Members":[]}
        target={row["Name"]:{"flags":1,"innerFlags":None,"hasSignature":False,"members":{}}}
        self.assertEqual(a.compare([row],target)["class_flags_unmeasured"],1)
        target[row["Name"]]["innerFlags"]=9
        self.assertEqual(a.compare([row],target)["class_flags_equal"],1)

    def test_legacy_oracle_crosscheck_is_exact(self):
        counts={"class_expected":5,"class_present":3,"field_expected":7,"field_present":5,
                "method_expected":8,"method_present":6}
        oracle={"total":{"clases_oraculo":5,"clases_iguales":3,"miembros_oraculo":15,"miembros_iguales":11}}
        a.check_oracle(counts,oracle)
        oracle["total"]["miembros_iguales"]=12
        with self.assertRaisesRegex(ValueError,"descriptor audit mismatch"):
            a.check_oracle(counts,oracle)

    def test_components_resolve_descriptor_from_same_level_union(self):
        one={"Name":"android/example/A","Members":[{"Descriptor":"LString;"}]}
        two={"Name":"java/lang/String","Members":[]}
        resolved={"Name":one["Name"],"Members":[{"Descriptor":"Ljava/lang/String;"}]}
        result=a.resolved_components({"framework":[one],"libcore":[two]},[resolved,two])
        self.assertEqual(result["framework"],[resolved])
        with self.assertRaisesRegex(ValueError,"provenance"):
            a.resolved_components({"framework":[one],"libcore":[one]},[resolved])
