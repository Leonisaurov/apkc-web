#!/usr/bin/env python3
"""Replay exact strict link commands for support DSOs with authentic Bionic CRT.
Keep libc/libdl/libm/linker special startup unchanged."""
import os,pathlib,subprocess,json,shlex,hashlib,shutil,re
T=pathlib.Path(os.environ["T"]); E=pathlib.Path(os.environ["E"]); F=T/"free-root/system/lib64"; C=E/"crt-l64"; D=E/"crt-l65"; D.mkdir(exist_ok=True)
assert json.loads((C/"results.json").read_text())[-1]["status"]=="PASS"
begin=[C/"crtbegin_so.c.o",C/"crtbrand.S.o"]; end=C/"crtend_so.S.o"
assert all(p.is_file() for p in begin+[end])
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def run(cmd,log):
    p=subprocess.run(list(map(str,cmd)),stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    log.write_text(shlex.join(list(map(str,cmd)))+"\n"+p.stdout);return p.returncode
shutil.copyfile(C/"fixed-libc++.so",F/"libc++.so")
results=[]
for r in json.loads((E/"shared-results.json").read_text()):
    n=r["name"]; assert r["link"]==0
    log=E/"shared"/(n+".link.log")
    a=shlex.split(log.read_text().splitlines()[0])
    assert a.count("-o")==1 and "-nostdlib" in a and "-Wl,--whole-archive" in a
    out=D/(n+".so"); old=F/out.name
    x={"name":n,"old_sha256":sha(old)}
    a[a.index("-Wl,--whole-archive"):a.index("-Wl,--whole-archive")]=list(map(str,begin))
    # Direct dependencies resolve exclusively from the corrected source root.
    a=[str(F/pathlib.Path(p).name) if p.endswith(".so") and "/out/shared/" in p else p for p in a]
    a=[("-Wl,-rpath-link,"+str(F)) if p.startswith("-Wl,-rpath-link,") else p for p in a]
    a.insert(a.index("-o"),str(end)); a[a.index("-o")+1]=str(out)
    x["link"]=run(a,D/(n+".link.log"))
    if x["link"]==0:
        e=subprocess.check_output(["readelf","-h","-dW","--dyn-syms","--version-info",out],text=True)
        (D/(n+".elf.txt")).write_text(e)
        x["fini_array"]="(FINI_ARRAY)" in e
        assert x["fini_array"] and "__cxa_finalize" in e
        x["sha256"]=sha(out);x["bytes"]=out.stat().st_size
        shutil.copyfile(out,old)
    results.append(x);(D/"results.json").write_text(json.dumps(results,indent=2))
    assert x["link"]==0,n
# Preserve the CRT candidate itself and prove the source root never refers to the SDK.
shutil.copyfile(F/"libc++.so",D/"libc++.so")
for p in F.glob("*.so"):
    for n in re.findall(r'\(NEEDED\).*?\[(.*?)\]',subprocess.check_output(["readelf","-dW",p],text=True)):
        assert (F/n).is_file(),(p.name,n)
print(json.dumps(results,indent=2))
