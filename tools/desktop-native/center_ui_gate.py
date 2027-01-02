#!/usr/bin/env python3
"""Actual centered wrap-content counter; assert ink bounds and guest callbacks."""
import argparse,json,pathlib,re,subprocess as sp,time
from PIL import Image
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
def geo(w):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',w),re.M)}
def click(w,dx,dy):
    g=geo(w);x('mousemove',g['X']+dx,g['Y']+dy,'click',1);time.sleep(.25)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def model():return [r['modelo'] for r in records() if 'modelo' in r][-1]
def geom():return [r['gtkAsignacion'] for r in records() if 'gtkAsignacion' in r][-1]
def walk(n):
    yield n
    for h in n.get('hijos',[]):yield from walk(h)
def node(key):return next(n for n in walk(model()['raiz']) if n.get('id')==key)
def wait_value(key, field):
    for _ in range(100):
        for row in reversed(records()):
            value=row.get(key,{}).get(field,{})
            if value.get('Ancho',0)>1 and value.get('Alto',0)>1:return value
        time.sleep(.05)
    raise AssertionError((key,field))
def click_rect(w,r):click(w,r['X']+r['Ancho']//2,r['Y']+r['Alto']//2)
def shot(n):f=out/(n+'.png');sp.run(['import','-window','root',str(f)],check=True);return f
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        w=waitwin('APKC Emulator');x('windowfocus',w);click(w,100,195)
        r=node('id/pulsar')['rect'];v=geom()['viewport']
        for _ in range(13):click(w,v['X']+r['x']+r['ancho']//2,v['Y']+r['y']+r['alto']//2)
        m=model();assert any(c['texto']=='Pulsos: 13' for c in m['ejecucion']['capturas'])
        f=shot('01-counter-centered');g=geo(w);v=geom()['viewport']
        # Pixel oracle: isolate the TextView's vertical band, excluding the button.
        t=node('id/total')['rect'];im=Image.open(f).convert('RGB')
        x0,y0=g['X']+v['X'],g['Y']+v['Y']+t['y']
        crop=im.crop((x0,y0,x0+v['Ancho'],y0+t['alto']))
        ink=[i for i in range(crop.width) for j in range(crop.height) if max(crop.getpixel((i,j)))<120]
        assert ink, 'no text ink'
        center=(min(ink)+max(ink))/2
        assert abs(center-v['Ancho']/2)<=3,(center,v['Ancho']/2)
        print('PASS center of real text ink',center,'viewport',v['Ancho'],'guest pulses 13')
        # Screen preset preserves guest state; no replay/restart.
        h=geom()['host']['screen'];click(w,h['X']+h['Ancho']//2,h['Y']+h['Alto']//2)
        d=waitwin('Tamaño del framebuffer Android');dg=geo(d);shot('02-screen-dialog')
        print('screen dialog geometry',dg)
        click(d,int(dg['WIDTH']*.43),dg['HEIGHT']-28);time.sleep(.6)
        g2=geom()['viewport'];assert (g2['Ancho'],g2['Alto'])==(411,823),g2
        assert model()['pantalla']['ancho']==360 and model()['pantalla']['alto']==640
        assert any(c['texto']=='Pulsos: 13' for c in model()['ejecucion']['capturas'])
        r=node('id/pulsar')['rect']
        click(w,g2['X']+round((r['x']+r['ancho']/2)*411/360),g2['Y']+round((r['y']+r['alto']/2)*823/640))
        assert any(c['texto']=='Pulsos: 14' for c in model()['ejecucion']['capturas'])
        shot('03-screen-411x823')
        print('PASS framebuffer scaling 411x823 with same live guest and hit testing')
        c=geom()['host']['console'];click(w,c['X']+c['Ancho']//2,c['Y']+c['Alto']//2)
        cw=waitwin('APKC · Consola y diagnóstico del guest');shot('04-console')
        cg=geo(cw);print('console',cg,flush=True)
        click_rect(cw,wait_value('consoleHost','Pulsar'))
        d=waitwin('APKC · Pulsar controles del guest');shot('05-action-list')
        dg=geo(d);print('actions',dg,flush=True)
        action_id=node('id/pulsar').get('idRef') or 'id/pulsar'
        click_rect(d,wait_value('guestActionHost',action_id))
        for i in range(100):
            if any(c['texto']=='Pulsos: 15' for c in model()['ejecucion']['capturas']):break
            time.sleep(.05)
        else:raise AssertionError('Pulsos: 15')
        shot('06-action-callback')
        print('PASS host actions inspector delivers 15th real pulse')
        x('windowfocus',w,'key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
