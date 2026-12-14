#!/usr/bin/env python3
import pathlib as P,hashlib,json,zipfile,re,subprocess
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
root=P.Path('profile/integrated.zip');assert sha(root)=='79e97beb0b0436755ad7275842150347da3ca06dbf025273d5e92fb4fd8c8a8c'
extras={}
def add(f,digest):
    assert sha(f)==digest and f.name not in extras
    extras[f.name]=f
for name in ['composer','framework']:
    d=P.Path(name)
    for r in json.loads((d/'result.json').read_text()):
        n=r['name'];assert r['strict_link']==0
        add(d/n/(n+'.so'),r['sha256'])
q=P.Path('protobuf');r=json.loads((q/'result.json').read_text());add(q/'libprotobuf-cpp-lite.so',r['sha256'])
d=P.Path('linked');r=json.loads((d/'result.json').read_text());assert r['surfaceflinger_link']==0 and r['coverage']['covered']==592
add(d/'libsurfaceflinger/libsurfaceflinger.so',r['surfaceflinger_sha256'])
for k,n in [('fmq','libfmq'),('vulkan','libvulkan'),('displayservice','libdisplayservicehidl')]:
    assert r[k]['strict_link']==0
    add(d/n/(n+'.so'),r[k]['sha256'])
exe=P.Path('daemon/surfaceflinger');er=json.loads(P.Path('daemon/result.json').read_text());assert er['strict_link']==0 and sha(exe)==er['sha256']=='5958f24e356eb87439e1a0a058eb5fa70c612f0706a4bd1d1a24a8de1b7e1298'
with zipfile.ZipFile(root) as z:
    p=json.loads(z.read('profile.json'));assert len(p['libraries'])==60
    stable={n:z.read('lib/'+n) for n in p['libraries']}
    for n,v in stable.items():assert hashlib.sha256(v).hexdigest()==p['sha256'][n]
    for n,f in extras.items():
        assert n not in stable
        needed=re.findall(r'\(NEEDED\).*?\[(.*?)\]',subprocess.check_output(['readelf','-dW',f],text=True))
        assert set(needed)<=set(stable)|set(extras),(n,needed)
        p['libraries'].append(n);p['privateLibraries'].append(n);p['sha256'][n]=sha(f)
    assert set(er['needed'])<=set(stable)|set(extras)
    p['source']='L6.32 diagnostic trusted service profile; not stable or APK-visible'
    P.Path('evidence/profile.json').write_text(json.dumps(p,indent=2))
    with zipfile.ZipFile('evidence/candidate.zip','w',zipfile.ZIP_DEFLATED) as o:
        o.writestr('profile.json',json.dumps(p))
        for n,v in stable.items():o.writestr('lib/'+n,v)
        for n,f in extras.items():o.write(f,'lib/'+n)
