#!/usr/bin/env python3
"""Real GTK virtual permission decisions, declared-only bulk actions, restarts and persistence."""
import argparse,hashlib,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
data=out/'registry';trace=out/'trace.jsonl'
m=json.loads(sp.check_output([str(a.core.resolve()),'preview','--sin-ejecutar',str(a.fixture.resolve())],text=True))
declared=sorted(set(m['permisosDeclarados']))
permission='android.permission.READ_EXTERNAL_STORAGE'
assert permission in declared
identity=m['paquete'];sha=hashlib.sha256(a.fixture.read_bytes()).hexdigest()
decision_path=data/'permissions'/(sha+'.json')
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True,timeout=10).strip()
def wait(fn,message,attempts=120):
    for _ in range(attempts):
        try:
            result=fn()
            if result:return result
        except (IndexError,FileNotFoundError,ValueError,sp.CalledProcessError):pass
        time.sleep(.1)
    raise AssertionError(message)
def waitwin(name):return wait(lambda:x('search','--onlyvisible','--name',name).splitlines()[-1],'missing window '+name)
def records():
    if not trace.exists():return []
    result=[]
    for line in trace.read_text().splitlines():
        try:result.append(json.loads(line))
        except json.JSONDecodeError:pass
    return result
def geom(win):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',win),re.M)}
def click(win,px,py):
    g=geom(win);x('mousemove',g['X']+px,g['Y']+py,'click',1);time.sleep(.25)
def clickrect(win,rect):click(win,rect['X']+rect['Ancho']//2,rect['Y']+rect['Alto']//2)
def controls(key,since):
    return next((r[key] for r in reversed(records()[since:]) if key in r),{})
def validrect(rect):return rect and rect.get('Ancho',0)>1 and rect.get('Alto',0)>1
def control(win,key):
    r=wait(lambda:[v['gtkAsignacion']['host'][key] for v in records() if key in v.get('gtkAsignacion',{}).get('host',{})][-1],'missing host control '+key)
    assert validrect(r),r
    clickrect(win,r)
def dialog_click(win,key,since):
    r=wait(lambda:controls('permisosDialogHost',since).get(key),'missing dialog geometry '+key)
    assert validrect(r),r
    clickrect(win,r)
def shot(name):sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def result():
    modello=[r['modelo'] for r in records() if 'modelo' in r][-1]
    assert modello['paquete']==identity
    return [c['texto'] for c in modello['ejecucion'].get('capturas',[]) if c.get('id')=='id/result'][-1]
def awaitresult(state):wait(lambda:result()==state,'expected guest state '+state)
def decision(granted):
    files=list((data/'permissions').glob('*.json'))
    assert files==[decision_path],files
    record=json.loads(decision_path.read_text())
    assert record['Package']==identity and record['SHA256']==sha,record
    assert (record['Granted'] or [])==sorted(granted),record
def open_dialog():
    start=len(records());control(main,'permissions')
    d=waitwin('^Permisos Android virtuales$')
    coords=wait(lambda:controls('permisosDialogHost',start),'missing fresh permissions dialog allocation')
    assert set(coords)==set(declared)|{'cancel','apply','grantAll','denyAll'},coords
    return d,start
def action(d,start,key,state,granted):
    before=len(records());dialog_click(d,key,start)
    awaitresult(state)
    e=wait(lambda:next((r['permisosHost'] for r in reversed(records()[before:]) if 'permisosHost' in r),None),'guest decision not committed')
    assert e=={'paquete':identity,'concedidos':sorted(granted)},e
    decision(granted)
def launch(initial,tag):
    global trace,main
    trace=out/(tag+'.jsonl')
    args=[str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates']
    if initial:args+=['--import',str(a.fixture.resolve())]
    proc=sp.Popen(args,stdout=log,stderr=sp.STDOUT)
    main=waitwin('^APKC Emulator · Linux nativo GTK$')
    x('windowfocus','--sync',main)
    # One installed fixture card in the inventory; the rest of the gate uses
    # measured GTK allocations from the real toolbar and permission dialog.
    time.sleep(.5);click(main,100,195)
    return proc
def close(proc):x('windowfocus','--sync',main);x('key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
with (out/'gtk.log').open('w') as log:
    proc=None
    try:
        proc=launch(True,'trace');awaitresult('DENIED');shot('01-denied')
        d,start=open_dialog();shot('02-declared')
        dialog_click(d,permission,start)
        awaitresult('DENIED')
        assert not decision_path.exists()
        dialog_click(d,'cancel',start);awaitresult('DENIED')
        assert not decision_path.exists() and not any('permisosHost' in r for r in records())
        d,start=open_dialog();dialog_click(d,permission,start)
        assert not decision_path.exists() and result()=='DENIED'
        action(d,start,'apply','GRANTED',[permission]);shot('03-individual')
        close(proc)
        proc=launch(False,'restart-individual');awaitresult('GRANTED');decision([permission]);shot('04-persisted-individual')
        d,start=open_dialog();action(d,start,'denyAll','DENIED',[]);shot('05-all-denied')
        d,start=open_dialog();action(d,start,'grantAll','GRANTED',declared);shot('06-all-granted')
        close(proc)
        proc=launch(False,'restart-all');awaitresult('GRANTED');decision(declared);shot('07-persisted-all')
        d,start=open_dialog();action(d,start,'denyAll','DENIED',[]);shot('08-all-revoked')
        close(proc)
        proc=launch(False,'restart-denied');awaitresult('DENIED');decision([]);shot('09-persisted-denied')
        control(main,'console');waitwin('^APKC · Consola y diagnóstico del guest$');shot('10-console')
        close(proc)
        print('PASS actual GTK: cancel and uncommitted check, individual grant, bulk grant/deny of exactly declared permissions, SHA identity, three persistence restarts and console')
    finally:
        if proc and proc.poll() is None:proc.terminate();proc.wait(timeout=5)
