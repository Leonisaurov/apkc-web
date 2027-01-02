#!/usr/bin/env python3
"""Prueba externa de GTK: únicamente eventos X11; la traza se usa como oráculo."""
import argparse, json, os, pathlib, subprocess as sp, time, hashlib, re
p=argparse.ArgumentParser()
for name in ('gtk','core','fixture','icon','out'):
    p.add_argument('--'+name,required=True,type=pathlib.Path)
p.add_argument('--owner',type=pathlib.Path,help='APK privada; sin ella se ejecuta sólo el fixture')
p.add_argument('--xdotool',default='xdotool')
a=p.parse_args()
a.out=a.out.resolve(); a.out.mkdir(mode=0o700,parents=True,exist_ok=False)
trace=a.out/'trace.jsonl'; data=a.out/'data'
log=open(a.out/'gtk.log','w')
proc=None
def xdo(*args):
    return sp.check_output([a.xdotool,*map(str,args)],text=True).strip()
def pause(): time.sleep(.45)
def shot(name): pause();sp.run(['import','-window','root',str(a.out/(name+'.png'))],check=True)
def records():
    if not trace.exists():return []
    # Trace JSONL is written while this gate reads it. A partial final line
    # is not yet a record; parse all committed newline-terminated records.
    data=trace.read_bytes();end=data.rfind(b'\n')
    return [json.loads(s) for s in data[:end+1].splitlines() if s.strip()] if end>=0 else []
def model():
    return [e['modelo'] for e in records() if 'modelo' in e][-1]
def assert_guest(pkg): assert model()['paquete']==pkg,model()['paquete']
def location():
    info=xdo('getwindowgeometry','--shell',win)
    return {k:int(v) for k,v in re.findall(r'^(X|Y|WIDTH|HEIGHT)=(-?\d+)$',info,re.M)}
def geom():
    return [e['gtkAsignacion'] for e in records() if 'gtkAsignacion' in e][-1]
def click_abs(x,y):
    print('CLICK',x,y,flush=True);xdo('mousemove',x,y,'click',1);pause()
def click_host(x,y):
    w=location();click_abs(w['X']+x,w['Y']+y)
def click_guest(x,y):
    g=geom()['viewport'];click_host(g['X']+x,g['Y']+y)
def walk(n):
    yield n
    for c in n.get('hijos',[]):yield from walk(c)
def click_node(n):
    r=n['rect'];click_guest(r['x']+r['ancho']//2,r['y']+r['alto']//2)
def node(id, root=None):
    return next(n for n in walk(root or model()['raiz']) if n.get('id')==id)
def click_dialog(n):
    d=geom()['dialogo'];r=n['rect'];click_host(d['X']+r['x']+r['ancho']//2,d['Y']+r['y']+r['alto']//2)
def key(*args): print('KEY',*args,flush=True);xdo('key',*args);pause()
def type_text(value):print('TYPE',value,flush=True);xdo('type','--clearmodifiers',value);pause()
def verify_dialog():
    g=geom();v,d,dim=g['viewport'],g['dialogo'],g['dimming']
    assert v['Ancho']==360 and v['Alto']==640 and dim==v,g
    assert d['X'] >= v['X'] and d['Y']>=v['Y'] and d['X']+d['Ancho']<=v['X']+v['Ancho'] and d['Y']+d['Alto']<=v['Y']+v['Alto'],g
    try:
        top=xdo('search','--onlyvisible','--name','Diálogo Android')
    except sp.CalledProcessError:
        top=''
    assert not top, 'ventana guest top-level inesperada: '+top
    print('GTK ACTUAL',g,flush=True)
def count():
    return len([e for e in records() if 'modelo' in e and (not e['argv'] or e['argv'][0]!='--avanzar')])
def rows():
    l=node('id/apps')
    return l.get('hijos',[])
def text(n):return n.get('textoDinamico') or n.get('texto','')
def launch(extra, tracepath):
    global proc,win,trace
    trace=tracepath
    proc=sp.Popen([str(a.gtk.resolve()),'--apkc',str(a.core.resolve()),'--data',str(data),'--default-icon',str(a.icon.resolve()),'--trace',str(trace),*extra],stdout=log,stderr=sp.STDOUT,cwd=a.out)
    for i in range(40):
        time.sleep(.15)
        try:
            win=xdo('search','--onlyvisible','--name','APKC Emulator').splitlines()[-1]
            xdo('windowfocus',win);break
        except sp.CalledProcessError:pass
    else:raise RuntimeError('no GTK window')
    pause()
def close():
    key('ctrl+q');proc.wait(timeout=8);assert proc.returncode==0
def check_proc():
    child=sp.check_output(['ps','--ppid',str(proc.pid),'-o','pid='],text=True).strip().split()
    assert len(child)==1,child
    with open(a.out/'processes.txt','w') as f:
        sp.run(['ps','-o','pid,ppid,comm,args','-p',str(proc.pid)+','+child[0]],stdout=f,check=True)
        for pid in [str(proc.pid),child[0]]:
            f.write('\nFD '+pid+'\n')
            for fd in pathlib.Path('/proc',pid,'fd').iterdir():
                try:f.write(fd.name+' '+os.readlink(fd)+'\n')
                except OSError as e:f.write(str(e)+'\n')
            f.write('\nMAPS '+pid+'\n'+pathlib.Path('/proc',pid,'maps').read_text())
    return int(child[0])
try:
    if a.owner:
        launch(['--import',str(a.owner.resolve()),'--import',str(a.fixture.resolve()),'--import',str(a.owner.resolve())],trace)
        shot('01-installed')
        rec=json.loads((data/'apps.json').read_text());assert len(rec)==2 and len({r['paquete'] for r in rec})==2 and len({r['nombre'] for r in rec})==1
        assert len({r['sha256'] for r in rec})==2
        click_host(100,195);assert_guest('share.apps.util');shot('02-initial')
        child=check_proc()
        assert len(rows())==2,model()['raiz']
        edit=next(n for n in walk(model()['raiz']) if n.get('tipo')=='EditText')
        click_node(edit);type_text('not-present');search=next(n for n in walk(model()['raiz']) if n.get('tipo')=='Button');click_node(search);assert len(rows())==0;shot('03-empty-search')
        click_node(edit);key('ctrl+a');type_text('Apk');click_node(search);assert len(rows())==2;shot('04-search')
        search=next(n for n in walk(model()['raiz']) if n.get('tipo')=='Button')
        click_node(search);assert len(rows())==2
        for i,row in enumerate(rows()):
            click_node(row);d=model()['dialogo'];verify_dialog();shot('05-dialog-'+str(i))
            names=[text(n) for n in walk(d['contenido']['raiz'])]
            print('SELECTED',names,flush=True)
            assert ('share.apps.util' if i==0 else 'org.apkc.review.dialogs') in names
            # Tap sobre fila subyacente: sólo puede cancelar la modal.
            before=count(); click_guest(100,92)
            assert count()==before+1 and not model().get('dialogo')
            assert [e['argv'] for e in records() if e.get('argv') and e['argv'][0]=='--pulsar'][-1][1].startswith('dialogo/afuera-')
        shot('06-outside')
        click_node(rows()[0]);verify_dialog();shot('07-reopened');key('Escape');assert not model().get('dialogo')
        click_node(rows()[0]);d=model()['dialogo'];click_dialog(node('id/share_main_btn',d['contenido']['raiz']))
        assert model()['ejecucion']['archivoCompartido'];shot('08-offer')
        # El panel host está debajo del viewport. Se cancela mediante el botón host.
        # La posición real se comprobó en la captura; se usa la caja del viewport.
        v=geom()['viewport'];click_host(v['X']+180,v['Y']+640+103)
        shot('09-share-cancel')
        assert any(r.get('retirar') and r['aceptado'] for r in records()),'no cancelación host'
        assert not list(a.out.glob('*.apk'))
        # La APK original mantiene su diálogo después de ACTION_SEND; volver a pulsar su control.
        if not model().get('dialogo'): click_node(rows()[0])
        click_dialog(node('id/share_main_btn',model()['dialogo']['contenido']['raiz']))
        v=geom()['viewport'];click_host(v['X']+180,v['Y']+640+65)
        time.sleep(1);shot('09b-save-picker')
        key('ctrl+a');type_text('verified-export.apk');key('Return')
        for _ in range(20):
            if (a.out/'verified-export.apk').exists(): break
            time.sleep(.25)
        assert (a.out/'verified-export.apk').read_bytes()==a.owner.resolve().read_bytes()
        shot('09c-saved')
        click_host(100,119);pause();assert not pathlib.Path('/proc',str(child)).exists()
        click_host(100,246);assert_guest('org.apkc.review.dialogs');shot('10-fixture')
    else:
        launch(['--import',str(a.fixture.resolve())],trace)
        shot('01-installed');click_host(100,195);assert_guest('org.apkc.review.dialogs');shot('10-fixture')
    click_node(node('id/cancelable'));verify_dialog();shot('11-cancelable')
    xdo('windowsize',win,900,780);pause();verify_dialog();shot('11b-resized-host');xdo('windowsize',win,800,710);pause();verify_dialog()
    click_node(node('id/background'));assert not model().get('dialogo');assert text(node('id/result'))=='GUEST CANCEL'
    click_node(node('id/locked'));verify_dialog();shot('12-locked')
    before=count();click_node(node('id/background'));key('Escape');assert count()==before and model()['dialogo']['titulo']=='Locked'
    d=geom()['dialogo'];click_host(d['X']+d['Ancho']//4,d['Y']+d['Alto']-40);assert not model().get('dialogo');assert text(node('id/result')).startswith('ACCEPT')
    click_node(node('id/backonly'));before=count();click_node(node('id/background'));assert count()==before
    key('Escape');assert not model().get('dialogo');assert text(node('id/result'))=='GUEST CANCEL';shot('13-back-only')
    click_node(node('id/hostfile'));assert text(node('id/result'))=='HOST READ DENIED';shot('14-host-read-denied')
    # Cierre desde la ventana y segundo arranque con el mismo almacén aislado.
    child=check_proc();close();assert not pathlib.Path('/proc',str(child)).exists()
    launch([],a.out/'restart.jsonl');shot('15-restart');assert len(json.loads((data/'apps.json').read_text()))==(2 if a.owner else 1)
    click_host(100,195);assert_guest('share.apps.util' if a.owner else 'org.apkc.review.dialogs');shot('16-reopened-app');close()
    print('PASS ventana GTK, registro, composición, hit-test, Escape, fixture y cierre',flush=True)
finally:
    if proc and proc.poll() is None:
        proc.terminate();proc.wait(timeout=8)
    log.close()
