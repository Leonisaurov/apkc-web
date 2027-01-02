#!/usr/bin/env python3
"""Real GTK registry management: cancel, exact single and bulk deletion."""
import argparse,json,pathlib,re,subprocess as sp,time,hashlib
p=argparse.ArgumentParser()
for n in ('gtk','core','first','second','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False);data=out/'data';trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def waitwin(name):
    for _ in range(80):
        try:return x('search','--onlyvisible','--name',name).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError('missing window '+name)
def geo(w):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
def click(w,dx,dy):
    g=geo(w);x('mousemove',g['X']+dx,g['Y']+dy,'click',1);time.sleep(.55)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def rows():return json.loads((data/'apps.json').read_text())
def control(w,key):
    h=[r['gtkAsignacion']['host'] for r in records() if 'gtkAsignacion' in r][-1][key]
    click(w,h['X']+h['Ancho']//2,h['Y']+h['Alto']//2)
def real_click(w,key,field,since):
    for _ in range(100):
        for r in reversed(records()[since:]):
            h=r.get(key,{}).get(field,{})
            if h.get('Ancho',0)>1 and h.get('Alto',0)>1:
                click(w,h['X']+h['Ancho']//2,h['Y']+h['Alto']//2)
                return
        time.sleep(.05)
    raise AssertionError((key,field))
def shot(n):sp.run(['import','-window','root',str(out/(n+'.png'))],check=True)
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--import',str(a.first.resolve()),'--import',str(a.second.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        w=waitwin('APKC Emulator');x('windowfocus',w);time.sleep(.7)
        first=rows();assert len(first)==2;original=(data/'apps.json').read_bytes()
        inputs={sha(a.first.resolve()),sha(a.second.resolve())};shot('01-installed')
        start=len(records());control(w,'manage');d=waitwin('Gestionar APK instaladas');g=geo(d);shot('02-select')
        print('selection dialog',g,flush=True)
        real_click(d,'manageHost',rows()[0]['paquete'],start);confirm_start=len(records());real_click(d,'manageHost','remove',start)
        conf=waitwin('Confirmar desinstalación');shot('03-confirm');cg=geo(conf);x('windowfocus',conf,'key','Escape');time.sleep(.5)
        assert (data/'apps.json').read_bytes()==original
        start=len(records());control(w,'manage');d=waitwin('Gestionar APK instaladas');g=geo(d);real_click(d,'manageHost',rows()[0]['paquete'],start);confirm_start=len(records());real_click(d,'manageHost','remove',start)
        conf=waitwin('Confirmar desinstalación');cg=geo(conf);real_click(conf,'manageConfirmHost','confirm',confirm_start);time.sleep(.5)
        assert len(rows())==1 and len(list((data/'installed').rglob('*.apk')))==1
        assert {sha(a.first.resolve()),sha(a.second.resolve())}==inputs
        shot('04-one-left')
        start=len(records());control(w,'manage');d=waitwin('Gestionar APK instaladas');g=geo(d);real_click(d,'manageHost',rows()[0]['paquete'],start);confirm_start=len(records());real_click(d,'manageHost','remove',start)
        conf=waitwin('Confirmar desinstalación');cg=geo(conf);real_click(conf,'manageConfirmHost','confirm',confirm_start);time.sleep(.5)
        assert rows()==[] and not list((data/'installed').rglob('*.apk'))
        shot('05-empty');print('PASS actual GTK cancel, remove selected and remove remaining, original APK bytes unchanged')
        x('windowfocus',w,'key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
