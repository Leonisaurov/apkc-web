#!/usr/bin/env python3
"""Real X11 GTK exact method select, apply and undo on one live DEX guest."""
import argparse,json,os,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','apk','dex','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
os.environ['XDG_CACHE_HOME']=str(out/'cache');(out/'cache').mkdir()
data=out/'registry';trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def wait(f):
    for _ in range(150):
        try:
            v=f()
            if v:return v
        except (sp.CalledProcessError,IndexError,FileNotFoundError,json.JSONDecodeError,KeyError):pass
        time.sleep(.1)
    raise RuntimeError('expected GTK/model state not observed')
def win(title):return wait(lambda:x('search','--onlyvisible','--name',title).splitlines()[-1])
def geom(w):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
def click(w,px,py):
    g=geom(w);x('mousemove',g['X']+px,g['Y']+py,'click',1);time.sleep(.35)
def shot(name):sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def last(key):return [r[key] for r in records() if key in r][-1]
def result():
    return [c['texto'] for c in last('modelo')['ejecucion'].get('capturas',[]) if c.get('id')=='id/result'][-1]
def control(w,key,field):
    r=wait(lambda:last(key)[field]);click(w,r['X']+r['Ancho']//2,r['Y']+r['Alto']//2)
def host(w,field):
    r=wait(lambda:last('gtkAsignacion')['host'][field]);click(w,r['X']+r['Ancho']//2,r['Y']+r['Alto']//2)
def pulse(w):
    r=last('gtkAsignacion')['viewport'];click(w,r['X']+180,r['Y']+84)
def open_selection(w):
    host(w,'exactMethod')
    ch=win('DEX propio para método exacto');x('windowfocus',ch,'key','ctrl+l');time.sleep(.2)
    x('type','--clearmodifiers',str(a.dex.resolve()));x('key','Return');time.sleep(.7)
    try:
        if x('search','--onlyvisible','--name','DEX propio para método exacto'):x('key','Return')
    except sp.CalledProcessError:pass
    return win('Cambiar solo un método')
with (out/'gtk.log').open('w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--import',str(a.apk.resolve()),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        main=win('^APKC Emulator · Linux nativo GTK$');x('windowfocus','--sync',main);click(main,100,195)
        wait(lambda:result()=='Original code');shot('01-original')
        before=(data/'apps.json').read_bytes()
        d=open_selection(main)
        wait(lambda:last('metodosExactos')>0)
        shot('02-inventory');control(d,'exactMethodDialog','cancel')
        assert not any('exactSwapHost' in e for e in records())
        d=open_selection(main);control(d,'exactMethodDialog','search');x('type','--clearmodifiers','/value()')
        time.sleep(.3)
        # The sole candidate in the filtered native listing is the actual value() declaration.
        box=last('exactMethodDialog')['inventory'];click(d,box['X']+min(box['Ancho']//2,180),box['Y']+18)
        control(d,'exactMethodDialog','own');shot('03-selected')
        control(d,'exactMethodDialog','apply')
        wait(lambda:last('exactSwapHost')=='Lorg/apkc/review/swap/MainActivity;/value()Ljava/lang/String;')
        assert result()=='Original code'
        pulse(main);wait(lambda:result()=='Updated code');shot('04-updated')
        host(main,'undoExact');d=win('Deshacer método exacto');shot('05-undo')
        control(d,'exactUndoDialog','apply')
        wait(lambda:last('exactUndoHost')=='Lorg/apkc/review/swap/MainActivity;/value()Ljava/lang/String;')
        assert result()=='Updated code'
        pulse(main);wait(lambda:result()=='Original code');shot('06-restored')
        assert (data/'apps.json').read_bytes()==before
        assert not any('payload' in str(e.get('argv')) for e in records())
        print('PASS exact method inventory/search, explicit own-DEX consent, body update, undo, live callback and unchanged registry')
        x('windowfocus','--sync',main);x('key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
