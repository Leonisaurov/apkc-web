#!/usr/bin/env python3
"""Gate de navegador real con APK sintéticas firmadas, nunca con APK privada."""
import argparse, hashlib, json, os, pathlib, subprocess, tempfile, urllib.request, urllib.error
from playwright.sync_api import sync_playwright, expect
parser=argparse.ArgumentParser()
parser.add_argument('--apkc',required=True)
parser.add_argument('--share-apk',required=True)
parser.add_argument('--ui-apk',required=True)
parser.add_argument('--browser',required=True)
parser.add_argument('--evidence',required=True)
a=parser.parse_args()
out=pathlib.Path(a.evidence);out.mkdir(parents=True,exist_ok=True)
server=pathlib.Path(__file__).with_name('server.mjs')
with tempfile.TemporaryDirectory() as data, sync_playwright() as pw:
    p=subprocess.Popen(['node',str(server),os.path.abspath(a.apkc),data],stdout=subprocess.PIPE,text=True)
    try:
        url=p.stdout.readline().strip()
        origin,token=url.split('/#')
        def post(route,body,authorized=True):
            headers={'Origin':origin}
            if authorized:headers['Authorization']='Bearer '+token
            return urllib.request.urlopen(urllib.request.Request(origin+'/api/'+route,data=json.dumps(body).encode(),headers=headers))
        try:
            post('list',{},False)
            raise AssertionError('sin token aceptado')
        except urllib.error.HTTPError as e:assert e.code==403
        assert json.load(post('list',{}))==[]
        print('PASS: registro inicial vacío y acceso sin token rechazado')
        b=pw.chromium.launch(executable_path=a.browser,headless=True)
        page=b.new_page(viewport={'width':1100,'height':850},accept_downloads=True)
        errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
        requests=[];page.on('request',lambda r:requests.append(r.url))
        page.goto(url)
        def install(apk,count):
            page.locator('#apk').set_input_files(apk)
            with page.expect_response(lambda r:r.url.endswith('/api/install')) as response:
                page.locator('#install').click()
            assert response.value.ok
            expect(page.locator('#status')).to_have_text('Instalación verificada')
            expect(page.locator('#apps li')).to_have_count(count)
        install(a.share_apk,1);install(a.share_apk,1);install(a.ui_apk,2)
        print('PASS: instalación real previa a ejecución, deduplicación, dos paquetes')
        c=page.locator('#guest')
        def start(pkg):
            with page.expect_response(lambda r:r.url.endswith('/api/open')) as response:
                page.locator('[data-package="'+pkg+'"]').click()
            r=response.value.json()
            assert not r['modelo']['ejecucion'].get('error'),r
            expect(page.locator('#status')).to_contain_text('Ejecutando')
            return r
        first=start('org.apkc.synthetic.alpha')
        c.click(position={'x':180,'y':45});expect(page.locator('#share')).to_be_visible()
        page.screenshot(path=out/'consentimiento.png')
        page.locator('#cancel-share').click();expect(page.locator('#share')).to_be_hidden()
        c.click(position={'x':180,'y':45});expect(page.locator('#share')).to_be_visible()
        with page.expect_download() as d:page.locator('#save').click()
        expected=pathlib.Path(a.share_apk).read_bytes()
        assert pathlib.Path(d.value.path()).read_bytes()==expected
        print('PASS: puente ACTION_SEND de guest, cancelar/reabrir, consentimiento y SHA-256 idéntico',hashlib.sha256(expected).hexdigest())
        page.locator('#close').click();expect(page.locator('#status')).to_contain_text('cerrada')
        try:
            post('event',{'lease':first['lease'],'kind':'pulsar','value':'id/share'})
            raise AssertionError('lease obsoleto aceptado')
        except urllib.error.HTTPError as e:assert e.code==400
        page.reload();expect(page.locator('#apps li')).to_have_count(2)
        m=start('org.apkc.desktop.fixture')['modelo']
        nodes=m['raiz']['hijos']
        icon=next(n for n in nodes if n.get('id')=='id/icon')
        assert icon['imagen']['pixeles']
        search=next(n for n in nodes if n.get('id')=='id/search')
        assert search['pista']=='Search installed APKs'
        print('PASS: icono nativo predeterminado y hint reales')
        page.screenshot(path=out/'instaladas.png')
        def texts(m):
            def walk(n):
                return [n.get('textoDinamico',n.get('texto',''))]+sum([walk(c) for c in n.get('hijos',[])],[])
            return walk(m['raiz'])
        assert any('COUNT=2' in t for t in texts(m)),texts(m)
        c.click(position={'x':150,'y':90});expect(page.locator('#edit')).to_be_visible()
        assert page.locator('#edit').get_attribute('placeholder')=='Search installed APKs'
        with page.expect_response(lambda r:r.url.endswith('/api/event')) as response:
            page.locator('#edit').fill('desktop')
        filtered=response.value.json()['modelo'];assert not filtered['ejecucion'].get('error')
        assert 'COUNT=1' in texts(filtered),texts(filtered)
        assert page.locator('#edit').evaluate('e=>e.selectionStart')==len('desktop')
        page.screenshot(path=out/'busqueda.png')
        page.locator('#edit').press('Enter')
        with page.expect_response(lambda r:r.url.endswith('/api/event')) as response:
            c.click(position={'x':100,'y':167})
        assert response.value.json()['modelo'].get('dialogo')
        expect(page.locator('#screen-description')).to_contain_text('Installed APK')
        page.screenshot(path=out/'dialogo.png')
        zones=page.evaluate("document.querySelector('#guest').__dialogoPintado.zonas")
        cancel=next(z for z in zones if z['id']=='dialogo/negativo')
        with page.expect_response(lambda r:r.url.endswith('/api/event')) as response:
            c.click(position={'x':cancel['x']+cancel['ancho']/2,'y':cancel['y']+cancel['alto']/2})
        cancelled=response.value.json()
        assert cancelled['codigo']==0 and not cancelled['modelo'].get('dialogo'),str(cancelled.get('modelo',{}).get('ejecucion',{}).get('error'))+' '+str(cancelled.get('modelo',{}).get('dialogo'))
        expect(page.locator('#screen-description')).not_to_contain_text('Installed APK')
        with page.expect_response(lambda r:r.url.endswith('/api/event')) as response:
            c.click(position={'x':100,'y':167})
        reopened=response.value.json()['modelo']
        assert reopened.get('dialogo'),reopened
        assert 'COUNT=1' in texts(reopened) and 'desktop' in texts(reopened), texts(reopened)
        print('PASS: detección de su APK, búsqueda EditText/caret, ListView, AlertDialog guest, cancelar y reabrir conserva filtro')
        page.locator('#close').click();expect(page.locator('#status')).to_contain_text('cerrada')
        start('org.apkc.desktop.fixture')
        print('PASS: cierre, reapertura, inventario persistente tras recarga, lease viejo rechazado')
        assert not errors,errors
        assert all(u.startswith(origin+'/') for u in requests),requests
        print('PASS: sin errores JS ni peticiones fuera del origen local')
        b.close()
    finally:
        p.terminate();p.wait()
