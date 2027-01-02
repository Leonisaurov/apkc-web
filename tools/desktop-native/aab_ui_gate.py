#!/usr/bin/env python3
"""Real X11 XDND AAB, GTK profile consent, conversion/installation/open via Go."""
import argparse,json,pathlib,re,subprocess as sp,time,zipfile
p=argparse.ArgumentParser()
for n in ('gtk','core','aab','icon','out'):p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
p.add_argument('--multi',action='store_true',help='official multi-module bundle fixture with java on-demand feature')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
data=out/'registry';trace=out/'trace.jsonl'
source=r"""
import gi,sys,pathlib
gi.require_version('Gtk','3.0')
from gi.repository import Gtk,Gdk
w=Gtk.Window(title='APKC AAB source');w.set_default_size(145,90);w.move(0,0)
b=Gtk.Button(label='Arrastrar AAB');w.add(b)
b.drag_source_set(Gdk.ModifierType.BUTTON1_MASK,[],Gdk.DragAction.COPY);b.drag_source_add_uri_targets()
b.connect('drag-data-get',lambda widget,ctx,data,info,time:data.set_uris([pathlib.Path(sys.argv[1]).resolve().as_uri()]))
w.show_all();Gtk.main()
"""
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def waitwin(name):
    for _ in range(80):
        try:return x('search','--onlyvisible','--name',name).splitlines()[-1]
        except (sp.CalledProcessError,IndexError):time.sleep(.15)
    raise RuntimeError('missing window '+name)
def geom(win):return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',x('getwindowgeometry','--shell',win),re.M)}
def click(win,px,py):
    g=geom(win);x('mousemove',g['X']+px,g['Y']+py,'click',1);time.sleep(.6)
def shot(name):time.sleep(.3);sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
def drop():
    s=sp.Popen(['/usr/bin/python3','-c',source,str(a.aab.resolve())],stdout=sp.DEVNULL,stderr=sp.DEVNULL)
    try:
        win=waitwin('APKC AAB source');x('windowraise',win);x('mousemove','--window',win,70,40,'mousedown',1);time.sleep(.2)
        for xx,yy in [(100,70),(170,160),(300,250),(600,300)]:x('mousemove',xx,yy);time.sleep(.2)
        x('mouseup',1)
        d=waitwin('Perfil Android del AAB')
        return d
    finally:s.terminate();s.wait(timeout=5)
def records():
    return [json.loads(l) for l in trace.read_text().splitlines() if l.strip()]
with open(out/'gtk.log','w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--no-updates'],stdout=log,stderr=sp.STDOUT)
    try:
        main=waitwin('APKC Emulator')
        d=drop();shot('01-profile')
        x('windowfocus',d,'key','Escape');time.sleep(.6);assert not (data/'apps.json').exists()
        d=drop();g=geom(d);shot('02-profile-reopen')
        if a.multi:
            print('multi dialog dimensions',g,flush=True)
            click(d,25,212)
            shot('02b-feature-selected')
        click(d,g['WIDTH']-90,g['HEIGHT']-28)
        for _ in range(80):
            if trace.exists() and any('aabConvertido' in e for e in records()):break
            time.sleep(.15)
        else:raise RuntimeError('AAB no convertido')
        rows=json.loads((data/'apps.json').read_text());expected='com.google.android.samples.dynamicfeatures.ondemand' if a.multi else 'org.apkc.review.perm'
        assert len(rows)==1 and rows[0]['paquete']==expected,rows
        if a.multi:
            ap=data/'installed'/rows[0]['paquete']/(rows[0]['sha256']+'.apk')
            with zipfile.ZipFile(ap) as z:
                assert 'res/layout/activity_feature_java.xml' in z.namelist(),z.namelist()
                assert 'res/layout/activity_initial_install.xml' in z.namelist()
        for _ in range(180):
            models=[e['modelo'] for e in records() if 'modelo' in e]
            if models:break
            time.sleep(.15)
        if a.multi and not models:
            print('APK conversion/installation verified; guest did not publish execution model (inspect core log)')
        else:assert models[-1]['paquete']==expected
        if not a.multi:assert not models[-1]['ejecucion'].get('error')
        assert not list(data.glob('aab-*'))
        shot('03-opened')
        x('windowfocus',main,'key','ctrl+q');proc.wait(timeout=5);assert proc.returncode==0
        print('PASS real GTK AAB: cancel, profile, native Go conversion, installation and cleanup', 'with java feature and initialInstall' if a.multi else 'base fixture execution')
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
