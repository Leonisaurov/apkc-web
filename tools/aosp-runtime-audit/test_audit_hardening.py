import tempfile,unittest,subprocess
from pathlib import Path
from audit_hardening import examine
class ELF(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.root=Path(self.tmp.name)
        (self.root/'probe.c').write_text('int exported(void){return 26;}\n')
    def make(self,*opts,soname='probe.so'):
        p=self.root/'probe.so';subprocess.run(['cc','-shared','-fPIC',str(self.root/'probe.c'),'-Wl,-soname,'+soname,*opts,'-o',str(p)],check=True,capture_output=True);return examine(p)
    def test_host_never_arm64(self):self.assertFalse(self.make('-Wl,-z,relro,-z,now')['arm64_dso'])
    def test_soname(self):self.assertFalse(self.make(soname='other.so')['soname_matches'])
    def test_relro(self):self.assertFalse(self.make('-Wl,-z,norelro')['relro'])
    def test_lazy(self):self.assertFalse(self.make('-Wl,-z,lazy')['bind_now'])
    def test_stack(self):self.assertFalse(self.make('-Wl,-z,execstack')['nonexec_stack'])
    def test_rpath(self):self.assertFalse(self.make('-Wl,-rpath,/tmp/invalid')['no_rpath'])
    def test_normal(self):
        r=self.make('-Wl,-z,relro,-z,now,-z,noexecstack');self.assertTrue(all(r[k] for k in ['soname_matches','relro','bind_now','nonexec_stack','no_wx_load','no_textrel','no_rpath']))
if __name__=='__main__':unittest.main(verbosity=2)
