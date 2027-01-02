#!/usr/bin/env python3
"""Actual GTK nested editable fields: stable z-order, caret, Unicode, guest callbacks."""
import argparse,json,pathlib,re,subprocess as sp,time
p=argparse.ArgumentParser()
for n in ('gtk','core','fixture','icon','out'): p.add_argument('--'+n,required=True,type=pathlib.Path)
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args();out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False);trace=out/'trace.jsonl'
def x(*args):return sp.check_output([a.xdotool,*map(str,args)],text=True,timeout=8).strip()
def wait(fn):
    for _ in range(150):
        try:
            result=fn()
            if result:return result
        except (ValueError,IndexError,StopIteration,FileNotFoundError,sp.CalledProcessError):pass
        time.sleep(.1)
    raise AssertionError('expected guest/model state did not arrive')
def rows():return [json.loads(line) for line in trace.read_text().splitlines()]
def last(key):return [r[key] for r in rows() if key in r][-1]
def walk(n):
    yield n
    for c in n.get('hijos',[]):yield from walk(c)
def node(key):return next(n for n in walk(last('modelo')['raiz']) if n.get('id')==key)
def val(key):return node(key).get('textoDinamico',node(key).get('texto',''))
def click(w,i,j):x('mousemove','--window',w,i,j,'click',1);time.sleep(.2)
def guestClick(w,i,j):
    v=last('gtkAsignacion')['viewport'];click(w,v['X']+i,v['Y']+j)
def hit(w,key):
    r=node(key)['rect'];guestClick(w,r['x']+10,r['y']+r['alto']//2)
def expect(key,s):wait(lambda:val(key)==s);print(key,repr(val(key)),flush=True)
def shot(name):sp.run(['import','-window','root',str(out/(name+'.png'))],check=True)
# The test-only Xvfb has a US layout. Map one physical key to eacute
# before launching GTK, avoiding xdotool's temporary mapping/unmapping race.
sp.run(['xmodmap','-e','keycode 200 = eacute'],check=True)
mapping=sp.check_output(['xmodmap','-pke'],text=True)
assert any('keycode 200' in line and 'eacute' in line for line in mapping.splitlines()), mapping
with (out/'gtk.log').open('w') as log:
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--import',str(a.fixture.resolve()),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),'--data',str(out/'data'),'--no-updates'],stdout=log,stderr=sp.STDOUT)
    try:
        w=wait(lambda:x('search','--onlyvisible','--name','^APKC Emulator · Linux nativo GTK$').splitlines()[-1]);x('windowfocus','--sync',w);click(w,100,195);wait(lambda:last('modelo'))
        assert val('id/result')=='INIT' and node('id/first')['pista']=='first hint' and node('id/second')['pista']=='second hint'
        shot('01-hints')
        hit(w,'id/first');x('type','--delay',65,'alpha/beta')
        expect('id/first','alpha/beta');assert val('id/result')=='INIT'
        x('key','Home','Right','Right','Right','shift+Right','shift+Right');x('type','X')
        expect('id/first','alpX/beta')
        hit(w,'id/second');x('type','--delay',65,'other')
        expect('id/second','other');assert val('id/first')=='alpX/beta' and val('id/result')=='INIT'
        x('key','End');x('key','eacute');expect('id/second','otheré')
        shot('02-unicode')
        x('key','ctrl+a','BackSpace');expect('id/second','')
        x('type','--delay',40,'other');expect('id/second','other')
        # Re-open the first editor after many rerenders, not just during its original focus.
        hit(w,'id/first');x('key','Home');x('type','Z');expect('id/first','ZalpX/beta')
        x('key','Home','Delete');expect('id/first','alpX/beta')
        hit(w,'id/save');expect('id/result','alpX/beta|other')
        # Empty part of parent is still a genuine guest click, not consumed by overlay.
        guestClick(w,180,170);expect('id/result','PARENT')
        shots=[r['argv'][1] for r in rows() if len(r.get('argv') or [])==2 and r['argv'][0]=='--pulsar']
        assert shots==[node('id/save')['idRef'],node('id/parent')['idRef']],shots
        shot('03-parent')
        x('windowfocus',w,'key','ctrl+q');proc.wait(timeout=6);assert proc.returncode==0
        print('PASS two nested entries, Unicode key, cursor/selection, deletion, retained state and exact parent/save callbacks')
    finally:
        if proc.poll() is None:proc.terminate();proc.wait(timeout=5)
