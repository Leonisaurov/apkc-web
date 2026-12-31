#!/usr/bin/env python3
"""Historical Android renderer pixel parity (542830d/d756d70); real browser, no fabricated pixels."""
import argparse,http.server,threading,pathlib,json
from playwright.sync_api import sync_playwright
p=argparse.ArgumentParser();p.add_argument("--source",required=True,type=pathlib.Path);p.add_argument("--browser",choices=("firefox","chromium"),default="firefox");a=p.parse_args()
class Handler(http.server.SimpleHTTPRequestHandler):
 def __init__(self,*args,**kwargs):super().__init__(*args,directory=str(a.source.resolve()),**kwargs)
 def log_message(self,*args):pass
 def do_GET(self):
  if self.path=="/":
   data=b"<canvas></canvas>";self.send_response(200);self.send_header("Content-Type","text/html");self.end_headers();self.wfile.write(data)
  else:super().do_GET()
s=http.server.ThreadingHTTPServer(("127.0.0.1",0),Handler);threading.Thread(target=s.serve_forever,daemon=True).start()
url=f"http://127.0.0.1:{s.server_port}"
FIT='async () => {\n        const { pintarModelo } = await import("/vista-previa.js");\n        const canvas = document.querySelector("canvas");\n        const root = { x: 0, y: 0, ancho: 100, alto: 100 };\n        const v = { tipo: "ImageView", id: "id/picture", rect: { x: 10, y: 10, ancho: 40, alto: 40 },\n          padding: { izq: 4, arr: 6, der: 12, aba: 10 },\n          imagen: { ancho: 8, alto: 4, densidad: 160, pixeles: Array(32).fill("#d31383ff") } };\n        function measure(ajuste) {\n          const modelo = { pantalla: root, raiz: { tipo: "FrameLayout", fondo: "#ffffff", rect: root,\n            hijos: [{ ...v, imagenAjuste: ajuste }] } };\n          const p = pintarModelo(canvas, modelo, { ancho: 100, alto: 100 });\n          if (!p?.valida) throw new Error("invalid fixture");\n          const bytes = canvas.getContext("2d").getImageData(0, 0, 100, 100).data;\n          let x0 = 100, y0 = 100, x1 = -1, y1 = -1, n = 0;\n          for (let i = 0; i < 10000; i++) {\n            const j = i * 4, x = i % 100, y = Math.floor(i / 100);\n            if (bytes[j] !== 211 || bytes[j+1] !== 19 || bytes[j+2] !== 131 || bytes[j+3] !== 255) continue;\n            x0 = Math.min(x0, x); y0 = Math.min(y0, y); x1 = Math.max(x1, x); y1 = Math.max(y1, y); ++n;\n          }\n          return [x0, y0, x1, y1, n];\n        }\n        return [measure("fitCenter"), measure(undefined), measure("centerCrop")];\n      }'
BAR='async () => {\n        const { pintarModelo } = await import("/vista-previa.js");\n        const canvas = document.querySelector("canvas");\n        const root = { x: 0, y: 0, ancho: 360, alto: 640 };\n        const header = { tipo: "Toolbar", id: "id/toolbar", rect: { ...root, alto: 44 }, hijos: [\n          { tipo: "TextView", texto: "Sample", rect: { x: 8, y: 4, ancho: 100, alto: 28 } },\n        ] };\n        function measure(color, show, hasToolbar = true) {\n          const model = { pantalla: root, barraEstado: color, decorSistema: show,\n            raiz: { tipo: "FrameLayout", fondo: "#f0e5d4", rect: root, hijos: hasToolbar ? [header] : [] } };\n          const rendered = pintarModelo(canvas, model, { ancho: 360, alto: 640 });\n          const ctx = canvas.getContext("2d");\n          const sample = y => [...ctx.getImageData(300, y, 1, 1).data].slice(0, 3);\n          return [sample(10),sample(300),sample(630),rendered.decor?.arriba || 0,rendered.decor?.abajo || 0];\n        }\n        return [measure("#d8e7f0"), measure(undefined), measure("#77d8e7f0"), measure("#d8e7f0",false), measure("#d8e7f0",undefined,false)];\n      }'
expected_fit=[[14,22,37,33,288],[22,26,29,29,32],[22,26,29,29,32]]
black=[0,0,0]; window=[240,229,212]; status=[216,231,240]
expected_status=[[status,window,black,48,24],[black,window,black,48,24],[black,window,black,48,24],[window,window,window,0,0],[window,window,window,0,0]]
bad=[]
with sync_playwright() as p:
 b=getattr(p,a.browser).launch(headless=True)
 try:
  for touch in (False,True):
   ctx=b.new_context(viewport={"width":400,"height":720},has_touch=touch,device_scale_factor=1)
   page=ctx.new_page();page.goto(url)
   for label,js,expected in (("fitCenter",FIT,expected_fit),("statusBarColor",BAR,expected_status)):
    result=page.evaluate(js);print(label,"touch",touch,"actual",json.dumps(result),"expected",json.dumps(expected),flush=True)
    if result!=expected:bad.append((label,touch))
   ctx.close()
 finally:b.close();s.shutdown()
assert not bad,bad
print("QUALIFIED real browser historical fitCenter and classic opaque status bar pixels",flush=True)
