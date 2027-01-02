#!/usr/bin/env python3
"""Real GTK XDND producer, not an internal call to the native installer."""
import argparse, json, os, pathlib, subprocess as sp, time
p=argparse.ArgumentParser()
for n in ('gtk','core','apk','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--second',type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args()
out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
os.environ['XDG_CACHE_HOME']=str(out/'cache')
# System PyGObject Gtk drag source in its own process, sends normal URI selection.
source=r"""
import gi,sys,pathlib
gi.require_version('Gtk','3.0')
from gi.repository import Gtk,Gdk
w=Gtk.Window(title='APKC XDND source')
w.set_default_size(145,90);w.move(0,0)
b=Gtk.Button(label='Arrastrar APK')
w.add(b)
b.drag_source_set(Gdk.ModifierType.BUTTON1_MASK,[],Gdk.DragAction.COPY)
b.drag_source_add_uri_targets()
b.connect('drag-data-get',lambda widget,ctx,data,info,time: data.set_uris([pathlib.Path(sys.argv[1]).resolve().as_uri()]))
b.connect('drag-end',lambda *_: print('drag-end',flush=True))
w.show_all()
Gtk.main()
"""
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def wait_window(title):
    for _ in range(120):
        try:return x('search','--onlyvisible','--name',title).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError("no visible window "+title)
def wait_model(pkg,since=0):
    for _ in range(80):
        if trace.exists():
            try:
                rows=[json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
                m=[r['modelo'] for r in rows if 'modelo' in r]
                if m and m[-1]['paquete']==pkg and sum(r.get('dropAPK',{}).get('paquete')==pkg for r in rows)>since:
                    return
            except (ValueError,KeyError):pass
        time.sleep(.1)
    raise RuntimeError('no se observó ejecución del APK '+pkg)
def drop(path,tag):
    with open(out/(tag+'.source.log'),'w') as log:
        s=sp.Popen(['/usr/bin/python3','-c',source,str(path.resolve())],stdout=log,stderr=sp.STDOUT)
        try:
            win=wait_window('^APKC XDND source$')
            x('windowraise',win);x('mousemove','--window',win,70,40,'mousedown',1);time.sleep(.2)
            for xx,yy in [(100,70),(170,160),(300,250),(600,300)]:
                x('mousemove',xx,yy);time.sleep(.2)
            sp.run(['import','-window','root',str(out/(tag+'-drag.png'))],check=True)
            x('mouseup',1)
            for _ in range(100):
                if 'drag-end' in (out/(tag+'.source.log')).read_text():break
                time.sleep(.1)
            else:raise RuntimeError('XDND source did not finish '+tag)
            time.sleep(.3)
            sp.run(['import','-window','root',str(out/(tag+'-dropped.png'))],check=True)
        finally:s.terminate();s.wait(timeout=5)
def package(path):
    return json.loads(sp.check_output([str(a.core.resolve()),'preview','--sin-ejecutar',str(path.resolve())]))['paquete']
trace=out/'trace.jsonl'; data=out/'registry'
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace)],stdout=log,stderr=sp.STDOUT)
    try:
        wait_window('^APKC Emulator · Linux nativo GTK$')
        pkg=package(a.apk);drop(a.apk,'01');wait_model(pkg)
        rows=json.loads((data/'apps.json').read_text());assert len(rows)==1 and rows[0]['paquete']==pkg
        drop(a.apk,'02-duplicate');wait_model(pkg,since=1);assert len(json.loads((data/'apps.json').read_text()))==1
        if a.second:
            second=package(a.second);assert second!=pkg
            drop(a.second,'03-second');wait_model(second);assert len(json.loads((data/'apps.json').read_text()))==2
        # El falso APK no ejecuta ni reemplaza sesión/registro.
        bad=out/'invalid.apk';bad.write_bytes(b'not an apk')
        before=(data/'apps.json').read_bytes();drop(bad,'04-invalid');assert (data/'apps.json').read_bytes()==before
        assert 'Error:' in (out/'gtk.log').read_text()
        win=x('search','--onlyvisible','--name','^APKC Emulator · Linux nativo GTK$').splitlines()[-1];x('windowfocus','--sync',win);assert x('getwindowfocus')==win; x('key','ctrl+q')
        proc.wait(timeout=5);assert proc.returncode==0
        print('PASS real GTK XDND: install-before-open, duplicate, invalid drop, session closure')
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
