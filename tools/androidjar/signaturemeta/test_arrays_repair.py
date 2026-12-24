import struct
import unittest
import audit
import repair_arrays as r


def u2(*n):return struct.pack('>'+('H'*len(n)),*n)
def u4(n):return struct.pack('>I',n)
def utf(s):
    b=s.encode();return b'\x01'+u2(len(b))+b


def fixture():
    old='<T:Ljava/lang/Object;>(TT;)TT;'
    # Minimal inert native method, one genuine Signature attribute, no Code.
    cp=utf('Example')+b'\x07'+u2(1)+utf('java/lang/Object')+b'\x07'+u2(3)+utf('id')+utf('(Ljava/lang/Object;)Ljava/lang/Object;')+utf('Signature')+utf(old)
    data=b'\xca\xfe\xba\xbe'+u2(0,52,9)+cp+u2(0x21,2,4,0,0,1,0x109,5,6,1,7)+u4(2)+u2(8,0)
    return data,old


class ArraysRepairTest(unittest.TestCase):
    def test_reversible_signature_only_replacement(self):
        data,old=fixture();key='id(Ljava/lang/Object;)Ljava/lang/Object;'
        new='<U:Ljava/lang/Object;>(TU;)TU;'
        fixed=r.replace_signatures(data,{key:(old,new)})
        self.assertEqual(audit.parse_class(fixed)['methods'][key]['signature'],new)
        r.verify_only_signatures(data,fixed,{key:(old,new)})

    def test_wrong_old_value_is_rejected(self):
        data,_=fixture();key='id(Ljava/lang/Object;)Ljava/lang/Object;'
        with self.assertRaises(ValueError):r.replace_signatures(data,{key:('wrong','new')})

    def test_non_signature_flags_change_is_rejected(self):
        data,old=fixture();key='id(Ljava/lang/Object;)Ljava/lang/Object;';new='<U:Ljava/lang/Object;>(TU;)TU;'
        fixed=bytearray(r.replace_signatures(data,{key:(old,new)})); pos=audit.parse_class(fixed)['methods'][key]['countAt']-6
        fixed[pos:pos+2]=u2(0x101)
        with self.assertRaises(ValueError):r.verify_only_signatures(data,bytes(fixed),{key:(old,new)})
