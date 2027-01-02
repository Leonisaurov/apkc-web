#!/usr/bin/env python3
"""Real GTK input against signed guest fixture; JSON trace is only the oráculo."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def records():
    if not trace.exists():return []
    rows=[]
    for s in trace.read_text().splitlines():
        try:rows.append(json.loads(s))
        except ValueError:pass
    return rows
def m():return [e['modelo'] for e in records() if 'modelo' in e][-1]
def walk(n):
    yield n
    for c in n.get('hijos',[]):yield from walk(c)
def node(id,root=None):return next(n for n in walk(root or m()['raiz']) if n.get('id')==id)
def capture(id):
    return [c['texto'] for c in m()['ejecucion'].get('capturas',[]) if c.get('id')==id][-1]
def loc():
    return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',win),re.M)}
def geom():return [e['gtkAsignacion'] for e in records() if 'gtkAsignacion' in e][-1]
def click(px,py):print('CLICK',px,py,flush=True);x('mousemove',px,py,'click',1);time.sleep(.55)
def host(px,py):
    w=loc();click(w['X']+px,w['Y']+py)
def guest(px,py):
    r=geom()['viewport'];host(r['X']+px,r['Y']+py)
def hit(id,align=.5):
    r=node(id)['rect'];guest(r['x']+int(r['ancho']*align),r['y']+r['alto']//2)
def modal(id):
    d=m()['dialogo']['contenido']['raiz'];r=node(id,d)['rect'];g=geom()['dialogo'];host(g['X']+r['x']+r['ancho']//2,g['Y']+r['y']+r['alto']//2)
def shot(name):time.sleep(.2);sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(out/'registry'),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--import',str(a.fixture.resolve()),'--no-updates'],stdout=log,stderr=sp.STDOUT)
    try:
        for _ in range(100):
            try:
                win=x('search','--onlyvisible','--name','APKC Emulator').splitlines()[-1]
                x('windowfocus',win);break
            except (sp.CalledProcessError,IndexError):
                if proc.poll() is not None:raise RuntimeError('GTK terminó al iniciar')
                time.sleep(.15)
        else:raise RuntimeError('GTK no abrió ventana')
        time.sleep(.4)
        host(100,195);assert not m()['ejecucion'].get('error'),m()['ejecucion'].get('error');shot('01-canvas-widgets')
        assert any(e.get('dibujoGTK',{}).get('operaciones')==5 for e in records())
        hit('id/clear');assert capture('id/result')==''
        hit('id/check');assert node('id/check')['marcado']==False
        hit('id/radio1');assert node('id/radio1')['marcado']==True
        hit('id/switch1',.93);assert node('id/switch1')['marcado']==False
        hit('id/toggle');assert node('id/toggle')['marcado']==False
        shot('02-marks')
        x('key','F10');time.sleep(.5);assert m()['ejecucion']['menu']['abierto'];shot('03-menu')
        guest(230,22);assert m()['ejecucion']['menu']['seleccionado']=='menu/0';assert capture('id/result')=='MENU EVENT';assert any(e.get('toastGTK')=='Menu pressed' for e in records());shot('04-toast')
        hit('id/dialog');assert m().get('dialogo');shot('05-dialog')
        modal('id/dialog_field');x('type','--delay',75,'Dialog123');time.sleep(.5)
        assert m()['dialogo']['campos'][0]['texto']=='Dialog123',m()['dialogo']['campos']
        shot('06-dialog-edit')
        modal('id/dialog_done');assert not m().get('dialogo');assert capture('id/result')=='Dialog123'
        r=geom()['viewport'];w=loc();x('mousemove',w['X']+r['X']+200,w['Y']+r['Y']+400,'click','--repeat',8,5);time.sleep(.7);shot('07-scroll')
        guest(180,615);assert capture('id/result')=='BOTTOM EVENT';shot('08-bottom')
        x('key','ctrl+q');proc.wait(timeout=5);assert proc.returncode==0
        print('PASS real GTK: draw operations, dynamic empty, marked widgets, options menu, Toast, dialog input, scroll and bottom action')
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
