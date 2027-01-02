#!/usr/bin/env python3
"""Real X11 drop of revised DEX; host prompts for signature; live DEX callback changes."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','apk','dex','resources','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
data=out/'registry';trace=out/'trace.jsonl'
source=r"""
import gi,sys,pathlib
gi.require_version('Gtk','3.0')
from gi.repository import Gtk,Gdk
w=Gtk.Window(title='APKC DEX source');w.set_default_size(145,90);w.move(0,0)
b=Gtk.Button(label='Arrastrar DEX');w.add(b);b.drag_source_set(Gdk.ModifierType.BUTTON1_MASK,[],Gdk.DragAction.COPY);b.drag_source_add_uri_targets()
b.connect('drag-data-get',lambda widget,ctx,data,info,time:data.set_uris([pathlib.Path(sys.argv[1]).resolve().as_uri()]))
w.show_all();Gtk.main()
"""
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def waitwin(name):
    for _ in range(100):
        try:return x('search','--onlyvisible','--name',name).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError('missing window '+name)
def geom(win):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',win),re.M)}
def click(win,px,py):
    g=geom(win);x('mousemove',g['X']+px,g['Y']+py,'click',1);time.sleep(.55)
def shot(name):time.sleep(.3);sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def records():return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
def m():return [e['modelo'] for e in records() if 'modelo' in e][-1]
def result():return [c['texto'] for c in m()['ejecucion'].get('capturas',[]) if c.get('id')=='id/result'][-1]
def drop():
    s=sp.Popen(['/usr/bin/python3','-c',source,str(a.dex.resolve())],stdout=sp.DEVNULL,stderr=sp.DEVNULL)
    try:
        win=waitwin('APKC DEX source');x('windowraise',win);x('mousemove','--window',win,70,40,'mousedown',1);time.sleep(.2)
        for xx,yy in [(100,70),(170,160),(300,250),(600,300)]:x('mousemove',xx,yy);time.sleep(.2)
        x('mouseup',1)
        return waitwin('Intercambio DEX del guest')
    finally:s.terminate();s.wait(timeout=5)
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--import',str(a.apk.resolve()),'--no-updates'],stdout=log,stderr=sp.STDOUT,cwd=out)
    try:
        main=waitwin('APKC Emulator');time.sleep(.5);x('windowfocus',main);click(main,100,195)
        assert result()=='Original code';shot('01-original')
        before=(data/'apps.json').read_bytes()
        d=drop();shot('02-signature');x('windowfocus',d,'key','Escape');time.sleep(.55)
        assert not any('dexSwapHost' in e for e in records())
        d=drop();g=geom(d)
        click(d,180,g['HEIGHT']-76)
        x('type','--clearmodifiers','--delay',15,'Lorg/apkc/review/swap/MainActivity;/value()Ljava/lang/String;')
        shot('03-signature-entered')
        click(d,g['WIDTH']-90,g['HEIGHT']-29)
        for _ in range(60):
            if any('dexSwapHost' in e for e in records()):break
            time.sleep(.15)
        else:raise RuntimeError('swap did not execute')
        # Click real guest Button after replacing method, not a CLI call.
        r=[e['gtkAsignacion']['viewport'] for e in records() if 'gtkAsignacion' in e][-1]
        click(main,r['X']+180,r['Y']+84)
        assert result()=='Updated code',m()['ejecucion'];assert (data/'apps.json').read_bytes()==before
        shot('04-updated-code')
        # Real native chooser, then explicit confirmation for resource swap.
        host=[e['gtkAsignacion']['host'] for e in records() if 'gtkAsignacion' in e][-1]
        control=host['resources'];click(main,control['X']+control['Ancho']//2,control['Y']+control['Alto']//2)
        ch=waitwin('APK nuevo de recursos');x('windowfocus',ch,'key','ctrl+l');time.sleep(.25)
        x('type','--clearmodifiers',str(a.resources.resolve()));x('key','Return');time.sleep(.7);shot('05a-resource-picker');
        try:
            if x('search','--onlyvisible','--name','APK nuevo de recursos'):x('key','Return');time.sleep(.5)
        except sp.CalledProcessError:pass
        d=waitwin('Intercambiar recursos');shot('05-resource-confirm')
        g=geom(d);click(d,g['WIDTH']-55,g['HEIGHT']-26);time.sleep(.7)
        shot('06-updated-resources')
        def texts(n):
            return [n.get('textoDinamico',n.get('texto',''))]+[t for child in n.get('hijos',[]) for t in texts(child)]
        assert 'Updated resources' in texts(m()['raiz']),m()['raiz']
        assert (data/'apps.json').read_bytes()==before
        print('PASS real GTK DEX and resource swap: cancel, signature, guest callback and resource updated, registry unchanged')
        x('windowfocus',main,'key','ctrl+q');proc.wait(timeout=5);assert proc.returncode==0
        assert not list(data.glob('swap-*'))
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
