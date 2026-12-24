import unittest
import struct
import audit
from audit_enum_java_shape import classify_java
from apply_simple_enum import emit_enum
from project_enum_pilot import inner_access_offset
from project_interface_code import verifier

OWNER="example/Holder$Kind"
SIGNATURE="Ljava/lang/Enum<L"+OWNER+";>;"

def old_stub():
    cp=[]
    def add(b):cp.append(b);return len(cp)
    def u(s):
        data=s.encode("ascii");return add(b"\x01"+struct.pack(">H",len(data))+data)
    def h(*v):return struct.pack(">"+"H"*len(v),*v)
    def c(s):return add(b"\x07"+h(u(s)))
    this=c(OWNER);obj=c("java/lang/Object");outer=c("example/Holder")
    inner=u("Kind");name=u("<init>");desc=u("()V")
    nt=add(b"\x0c"+h(name,desc));ref=add(b"\x0a"+h(obj,nt))
    code_name=u("Code");attr_name=u("InnerClasses")
    constant=u("ONE");fielddesc=u("L"+OWNER+";")
    def attr(n,v):return h(n)+struct.pack(">I",len(v))+v
    field=h(0x4019,constant,fielddesc,0)
    code=h(2,1)+struct.pack(">I",5)+b"\x2a\xb7"+h(ref)+b"\xb1"+h(0,0)
    method=h(1,name,desc,1)+attr(code_name,code)
    inner_attr=attr(attr_name,h(1,this,outer,inner,0x4009))
    return (b"\xca\xfe\xba\xbe"+h(0,52,len(cp)+1)+b"".join(cp)+
            h(0x4021,this,obj,0,1)+field+h(1)+method+h(1)+inner_attr)


class SimpleEnumProjectionTests(unittest.TestCase):
    def test_generic_shape(self):
        old=old_stub();result=emit_enum(old,OWNER,SIGNATURE)
        p=audit.parse_class(result);h,fields,methods,_=verifier.parse_class(result)
        self.assertEqual(p["super"],"java/lang/Enum")
        self.assertEqual(p["signature"],SIGNATURE)
        self.assertEqual(h[1],0x4031)
        self.assertEqual(fields,verifier.parse_class(old)[1])
        self.assertEqual(audit.u2(result,inner_access_offset(result,OWNER)),0x4019)
        self.assertEqual(p["methods"]["<init>(Ljava/lang/String;I)V"]["signature"],"()V")
        self.assertNotIn((b"<init>",b"()V"),methods)
        self.assertEqual(methods[(b"values",("()[L"+OWNER+";").encode())][0],9)
        self.assertEqual(methods[(b"valueOf",("(Ljava/lang/String;)L"+OWNER+";").encode())][0],9)
    def test_wrong_signature_rejected(self):
        with self.assertRaises(ValueError):emit_enum(old_stub(),OWNER,"Ljava/lang/Object;")
    def test_changed_constructor_code_rejected(self):
        old=bytearray(old_stub());p=audit.parse_class(old)
        start=p["methods"]["<init>()V"]["countAt"]
        old[start+16]=0
        with self.assertRaises(ValueError):emit_enum(old,OWNER,SIGNATURE)
    def test_wrong_inner_flags_rejected(self):
        old=bytearray(old_stub());offset=inner_access_offset(old,OWNER)
        old[offset:offset+2]=b"\x40\x19"
        with self.assertRaises(ValueError):emit_enum(old,OWNER,SIGNATURE)
    def test_already_repaired_rejected(self):
        with self.assertRaises(ValueError):emit_enum(emit_enum(old_stub(),OWNER,SIGNATURE),OWNER,SIGNATURE)
    def test_constructor_args_remain_quarantined(self):
        src="package example; class Holder { enum Kind { ONE(1); Kind(int n) {} } }"
        self.assertEqual(classify_java(src,OWNER)["classification"],"explicit-int-constructor-arguments")

if __name__=="__main__":unittest.main()
