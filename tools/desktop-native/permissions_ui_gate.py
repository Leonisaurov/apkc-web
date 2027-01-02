#!/usr/bin/env python3
"""Real GTK consent, permission-dependent guest DEX output, persistence, revocation."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
data=out/'registry';trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def waitwin(name):
    for _ in range(80):
        try:return x('search','--onlyvisible','--name',name).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError('missing window '+name)
def geom(win):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',win),re.M)}
def click(win,px,py):
    g=geom(win);x('mousemove',g['X']+px,g['Y']+py,'click',1);time.sleep(.55)
def shot(name):time.sleep(.25);sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def models():
    return [e['modelo'] for l in trace.read_text().splitlines() if 'modelo' in (e:=json.loads(l))]
def result():
    return [c['texto'] for c in models()[-1]['ejecucion'].get('capturas',[]) if c.get('id')=='id/result'][-1]
def awaitresult(state):
    for _ in range(50):
        try:
            if result()==state:return
        except (IndexError,FileNotFoundError,ValueError):pass
        time.sleep(.15)
    raise RuntimeError('expected '+state)
def open_dialog():
    click(main,84,637)
    return waitwin('Permisos Android virtuales')
def launch(initial):
    global trace,main
    trace=out/('trace.jsonl' if initial else 'restart.jsonl')
    args=[str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates']
    if initial:args+=['--import',str(a.fixture.resolve())]
    proc=sp.Popen(args,stdout=log,stderr=sp.STDOUT)
    main=waitwin('APKC Emulator');time.sleep(.5);x('windowfocus',main);click(main,100,195)
    return proc
def close(proc):x('windowfocus',main,'key','ctrl+q');proc.wait(timeout=5);assert proc.returncode==0
with open(out/'gtk.log','w') as log:
    proc=None
    try:
        proc=launch(True);awaitresult('DENIED');shot('01-denied')
        d=open_dialog();shot('02-declared');g=geom(d)
        click(d,24,100);click(d,g['WIDTH']-158,g['HEIGHT']-29);awaitresult('DENIED')
        assert not (data/'permissions').exists()
        d=open_dialog();click(d,24,100);g=geom(d);click(d,g['WIDTH']-58,g['HEIGHT']-29)
        awaitresult('GRANTED');shot('03-granted')
        f=list((data/'permissions').glob('*.json'));assert len(f)==1
        decision=json.loads(f[0].read_text());assert decision['Granted']==['android.permission.READ_EXTERNAL_STORAGE']
        close(proc)
        proc=launch(False);awaitresult('GRANTED');shot('04-persisted')
        d=open_dialog();click(d,24,100);g=geom(d);click(d,g['WIDTH']-58,g['HEIGHT']-29)
        awaitresult('DENIED');shot('05-revoked')
        assert json.loads(f[0].read_text())['Granted'] in ([],None)
        click(main,225,637);cw=waitwin('APKC · Consola y diagnóstico del guest');shot('06-console')
        # close host with Ctrl+Q while main focused; console not a guest.
        close(proc)
        print('PASS GTK permisos del manifiesto, cancelar, aplicar, persistir, revocar y consola real')
    finally:
        if proc and proc.poll() is None:proc.terminate();proc.wait(timeout=5)
