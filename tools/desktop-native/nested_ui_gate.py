#!/usr/bin/env python3
"""Real GTK nested guest actions: deepest listener wins, parent area remains live."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False);trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True,timeout=10).strip()
def wait(f):
    for _ in range(100):
        try:
            v=f()
            if v:return v
        except (sp.CalledProcessError,IndexError,FileNotFoundError,json.JSONDecodeError):pass
        time.sleep(.1)
    raise AssertionError('guest callback not observed')
def geo(w):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
def click(w,dx,dy):
    g=geo(w);x('mousemove',g['X']+dx,g['Y']+dy,'click',1);time.sleep(.3)
def records():return [json.loads(l) for l in trace.read_text().splitlines()]
def last(k):return [r[k] for r in records() if k in r][-1]
def walk(n):
    yield n
    for h in n.get('hijos',[]):yield from walk(h)
def node(key):return next(n for n in walk(last('modelo')['raiz']) if n.get('id')==key)
def captured(value):return any(c['texto']==value for c in last('modelo')['ejecucion']['capturas'])
def position(w,i,j):
    v=last('gtkAsignacion')['viewport'];click(w,v['X']+i,v['Y']+j)
def shot(n):sp.run(['import','-window','root',str(out/(n+'.png'))],check=True)
with (out/'gtk.log').open('w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(out/'data'),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT)
    try:
        w=wait(lambda:x('search','--onlyvisible','--name','APKC Emulator').splitlines()[-1]);x('windowfocus',w);click(w,100,195);wait(lambda:last('modelo'))
        child=node('id/child')['rect'];parent=node('id/parent')['rect']
        position(w,child['x']+child['ancho']//2,child['y']+child['alto']//2)
        wait(lambda:captured('Parent: 0; Child: 1'));shot('01-child')
        position(w,parent['x']+parent['ancho']-10,parent['y']+parent['alto']-10)
        wait(lambda:captured('Parent: 1; Child: 1'));shot('02-parent')
        position(w,child['x']+child['ancho']//2,child['y']+child['alto']//2)
        wait(lambda:captured('Parent: 1; Child: 2'));shot('03-child-again')
        print('PASS real nested GTK: child-only, parent-only, child-only DEX callbacks')
        x('key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
