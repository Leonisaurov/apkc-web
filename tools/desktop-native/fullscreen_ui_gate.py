#!/usr/bin/env python3
"""Real X11 window manager fullscreen, aspect ratio and retained guest state."""
import argparse, json, os, pathlib, re, subprocess as sp, time
p=argparse.ArgumentParser()
for name in ('gtk','core','fixture','icon','out'):p.add_argument('--'+name,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
p.add_argument('--wm',default='openbox')
p.add_argument('--wm-config',default='/etc/xdg/openbox/rc.xml')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
env=dict(os.environ,HOME=str(out),XDG_CONFIG_HOME=str(out/'config'),XDG_CACHE_HOME=str(out/'cache'))
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True,timeout=10).strip()
def prop(w):return sp.check_output(['xprop','-id',w,'_NET_WM_STATE','WM_CLASS'],text=True,timeout=5)
def info(w):return sp.check_output(['xwininfo','-id',w],text=True,timeout=5)
def wait(test):
    for _ in range(200):
        try:
            result=test()
            if result:return result
        except (sp.CalledProcessError,IndexError,FileNotFoundError,json.JSONDecodeError):pass
        time.sleep(.1)
    raise AssertionError('timeout waiting for actual window/model')
def rec():return [json.loads(l) for l in (out/'trace.jsonl').read_text().splitlines()]
def last(key):return [r[key] for r in rec() if key in r][-1]
def click(w,i,j):
    g={k:int(v) for k,v in re.findall(r'Absolute upper-left ([XY]):\s*(-?\d+)',info(w))}
    x('mousemove',g['X']+i,g['Y']+j,'click',1);time.sleep(.3)
def walk(n):
    yield n
    for c in n.get('hijos',[]):yield from walk(c)
def pulse(w):
    n=next(n for n in walk(last('modelo')['raiz']) if n.get('id')=='id/pulsar')['rect']
    v=last('gtkAsignacion')['viewport']
    click(w,v['X']+round((n['x']+n['ancho']/2)*v['Ancho']/360),v['Y']+round((n['y']+n['alto']/2)*v['Alto']/640))
def count(n):return any(c['texto']==f'Pulsos: {n}' for c in last('modelo')['ejecucion']['capturas'])
def size(w):return re.findall(r'^  (?:Width|Height): (\d+)',info(w),re.M)
def shot(n):sp.run(['import','-window','root',str(out/(n+'.png'))],check=True)
with (out/'wm.log').open('w') as lg:
    wm=sp.Popen([a.wm,'--config-file',a.wm_config],env=env,stdout=lg,stderr=sp.STDOUT)
    try:
        wait(lambda:'_NET_SUPPORTING_WM_CHECK(WINDOW): window id #' in sp.check_output(['xprop','-root','_NET_SUPPORTING_WM_CHECK'],text=True))
        with (out/'gtk.log').open('w') as log:
            proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(out/'data'),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--no-updates','--trace',str(out/'trace.jsonl')],env=env,stdout=log,stderr=sp.STDOUT)
            try:
                w=wait(lambda:x('search','--name','APKC Emulator · Linux nativo GTK').splitlines()[-1])
                x('windowactivate','--sync',w);wait(lambda:'Map State: IsViewable' in info(w))
                assert 'apkc-emulator' in prop(w) and 'apkc-gtk' in prop(w)
                click(w,100,195);wait(lambda:last('modelo'))
                pulse(w);wait(lambda:count(1))
                original_assignment=last('gtkAsignacion');v=original_assignment['viewport'];assert (v['Ancho'],v['Alto'])==(360,640)
                initial=size(w);assert len(initial)==2;print('original window',initial)
                x('key','F11');wait(lambda:'_NET_WM_STATE_FULLSCREEN' in prop(w));wait(lambda:last('gtkAsignacion')['viewport']['Alto']>640)
                v=last('gtkAsignacion')['viewport'];print('fullscreen viewport',v)
                assert abs(v['Ancho']/v['Alto']-360/640)<.005 and count(1)
                pulse(w);wait(lambda:count(2));shot('01-fullscreen')
                x('key','Escape');wait(lambda:'_NET_WM_STATE_FULLSCREEN' not in prop(w));wait(lambda:last('gtkAsignacion')['viewport']['Alto']==640)
                wait(lambda:size(w)==initial and last('gtkAsignacion')['viewport']==original_assignment['viewport'] and last('gtkAsignacion')['host']['menu']==original_assignment['host']['menu'])
                x('windowactivate','--sync',w);assert count(2)
                pulse(w);wait(lambda:count(3));shot('02-restored')
                x('key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
                print('PASS Openbox fullscreen, exact aspect ratio, 3 real guest pulses, original window restored')
            finally:
                if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
    finally:
        wm.terminate();wm.wait(timeout=5)
