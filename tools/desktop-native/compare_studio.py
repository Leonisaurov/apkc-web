#!/usr/bin/env python3
"""Oráculo visual: renderer de Studio en el frontend web previo, NO ruta Linux nativa."""
import argparse, tempfile, subprocess, json, pathlib
from playwright.sync_api import sync_playwright, expect
p=argparse.ArgumentParser()
for name in ('owner','fixture','core','out','chromium'):
    p.add_argument('--'+name,required=True,type=pathlib.Path)
a=p.parse_args()
root=pathlib.Path(__file__).resolve().parents[2]
out=a.out.resolve();out.mkdir(mode=0o700,parents=True,exist_ok=False)
with tempfile.TemporaryDirectory() as data, sync_playwright() as pw:
    proc=subprocess.Popen(['node',str(root/'tools/desktop/server.mjs'),str(a.core.resolve()),data],stdout=subprocess.PIPE,text=True)
    try:
        url=proc.stdout.readline().strip();assert url
        browser=pw.chromium.launch(executable_path=str(a.chromium.resolve()),headless=True)
        page=browser.new_page(viewport={'width':1100,'height':950},device_scale_factor=1,accept_downloads=True)
        trace=[]
        def record(r):
            if r.url.endswith(('/api/event','/api/open')):
                trace.append({'request':r.request.post_data_json,'response':r.json()})
        page.on('response',record)
        page.goto(url)
        # El border de 1px del host resta 2px al canvas con box-sizing:border-box.
        # Sólo se fija el tamaño del contenedor de la prueba, sin tocar el renderer.
        page.locator('#screen').evaluate("(e)=>{e.style.boxSizing='content-box';e.style.width='360px';e.style.height='640px'}")
        for file in [a.owner.resolve(),a.fixture.resolve()]:
            page.locator('#apk').set_input_files(file);page.locator('#install').click();expect(page.locator('#status')).to_have_text('Instalación verificada')
        page.locator('[data-package="share.apps.util"]').click();expect(page.locator('#status')).to_contain_text('Ejecutando')
        c=page.locator('#guest');box=c.bounding_box();print('viewport',box,flush=True);assert box['width']==360 and box['height']==640
        page.screenshot(path=out/'01-initial.png')
        c.click(position={'x':100,'y':24});expect(page.locator('#edit')).to_be_visible();page.locator('#edit').fill('Apk');page.wait_for_timeout(500);page.locator('#edit').press('Enter')
        c.click(position={'x':305,'y':35});page.wait_for_timeout(300)
        page.screenshot(path=out/'02-search.png')
        c.click(position={'x':100,'y':92});page.wait_for_timeout(400)
        dlg=page.evaluate("document.querySelector('#guest').__dialogoPintado");print('dialog',dlg,flush=True);assert dlg
        page.screenshot(path=out/'03-dialog.png')
        c.click(position={'x':100,'y':92});page.wait_for_timeout(400);assert page.evaluate("document.querySelector('#guest').__dialogoPintado")==None
        page.screenshot(path=out/'04-outside.png')
        c.click(position={'x':100,'y':92});page.wait_for_timeout(400);page.screenshot(path=out/'05-reopen.png')
        z=page.evaluate("document.querySelector('#guest').__dialogoPintado.zonas[0]");c.click(position={'x':z['x']+z['ancho']/2,'y':z['y']+z['alto']/2});expect(page.locator('#share')).to_be_visible()
        page.screenshot(path=out/'06-share.png');page.locator('#cancel-share').click();expect(page.locator('#share')).to_be_hidden();page.screenshot(path=out/'07-cancel.png')
        (out/'trace.json').write_text(json.dumps(trace,ensure_ascii=False))
        browser.close()
    finally:
        proc.terminate();proc.wait()
