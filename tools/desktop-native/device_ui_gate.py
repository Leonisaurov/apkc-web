#!/usr/bin/env python3
"""GTK virtual locale + hardware feature configuration through Go native."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False);data=out/'data';trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def waitwin(name):
    for _ in range(100):
        try:return x('search','--onlyvisible','--name',name).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError('missing window '+name)
def geom(w):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
def click(w,dx,dy):
    g=geom(w);x('mousemove',g['X']+dx,g['Y']+dy,'click',1);time.sleep(.6)
def shot(n):sp.run(['import','-window','root',str(out/(n+'.png'))],check=True)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def model():return [r['modelo'] for r in records() if 'modelo' in r][-1]
def control(w,key):
    h=[r['gtkAsignacion']['host'] for r in records() if 'gtkAsignacion' in r][-1][key]
    click(w,h['X']+h['Ancho']//2,h['Y']+h['Alto']//2)
def capture():return [c['texto'] for c in model()['ejecucion']['capturas'] if c.get('id')=='id/result'][-1]
def texts(n):return [n.get('textoDinamico',n.get('texto',''))]+[t for h in n.get('hijos',[]) for t in texts(h)]
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        w=waitwin('APKC Emulator');x('windowfocus',w);click(w,100,195)
        assert capture()=='NO WATCH' and 'English default' in texts(model()['raiz']);shot('01-default')
        control(w,'device');d=waitwin('Dispositivo Android virtual');g=geom(d);shot('02a-dialog-empty');print('dialog size',g,flush=True)
        click(d,g['WIDTH']//2,37);x('type','--clearmodifiers','es-MX')
        x('key','Tab');x('type','--clearmodifiers','android.hardware.type.watch')
        shot('02-device-settings');click(d,g['WIDTH']-105,g['HEIGHT']-24);time.sleep(.8)
        assert capture()=='WATCH',model()['ejecucion'];assert 'Español real' in texts(model()['raiz']),model()['raiz']
        assert model()['configuracion']['locale']=='es-MX';shot('03-localized-feature')
        control(w,'pause');assert any(r.get('relojPausadoHost') is True for r in records())
        control(w,'pause');assert any(r.get('relojPausadoHost') is False for r in records())
        control(w,'restart');assert capture()=='WATCH'
        before=(data/'apps.json').read_bytes()
        click(w,100,141);control(w,'last');assert capture()=='WATCH';assert (data/'apps.json').read_bytes()==before
        shot('04-reopened')
        control(w,'export');d=waitwin('Guardar archivo ofrecido por el guest');g=geom(d)
        # Default filename is based on actual installed name.
        x('windowfocus',d,'key','ctrl+a');x('type','--clearmodifiers',str(out/'export.apk'));x('key','Return');time.sleep(.7)
        try:
            if x('search','--onlyvisible','--name','Guardar archivo ofrecido por el guest'):x('key','Return')
        except sp.CalledProcessError:pass
        for _ in range(50):
            if (out/'export.apk').exists():break
            time.sleep(.15)
        assert (out/'export.apk').read_bytes()==a.fixture.resolve().read_bytes()
        shot('05-exported');print('PASS real GTK locale, virtual feature, pause, restart, last APK, byte-identical export')
        x('windowfocus',w,'key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
