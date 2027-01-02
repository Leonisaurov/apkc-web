#!/usr/bin/env python3
"""Actual X11 drag; assert the DEX ACTION_UP callback from the guest."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
data=out/'data';trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def shot(n):sp.run(['import','-window','root',str(out/(n+'.png'))],check=True)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def model():return [e['modelo'] for e in records() if 'modelo' in e][-1]
def walk(n):
    yield n
    for c in n.get('hijos',[]):yield from walk(c)
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        for _ in range(70):
            try:w=x('search','--onlyvisible','--name','APKC Emulator').splitlines()[-1];break
            except (sp.CalledProcessError,IndexError):time.sleep(.2)
        else:raise RuntimeError('missing emulator')
        x('windowfocus',w,'mousemove','--window',w,100,196,'click',1);time.sleep(.7)
        shot('before')
        target=next(n for n in walk(model()['raiz']) if n.get('tactil'))
        r=target['rect'];v=[e['gtkAsignacion']['viewport'] for e in records() if 'gtkAsignacion' in e][-1]
        g={k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
        xx=g['X']+v['X']+r['x']+r['ancho']//3;yy=g['Y']+v['Y']+r['y']+r['alto']//3
        x('mousemove',xx,yy,'mousedown',1);time.sleep(.2)
        for i in range(1,5):x('mousemove',xx+25*i,yy+15*i);time.sleep(.12)
        x('mouseup',1);time.sleep(.8);shot('after')
        assert any(c['texto']=='DRAG END' for c in model()['ejecucion'].get('capturas',[])),model()['ejecucion']
        assert any((e.get('argv') or [])[:1]==['--arrastrar'] for e in records())
        print('PASS actual GTK gesture -> Go guest MotionEvent ACTION_UP')
        x('windowfocus',w,'key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
