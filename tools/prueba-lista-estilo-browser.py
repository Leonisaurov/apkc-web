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
LIST='async () => {\n        const { pintarModelo } = await import("/vista-previa.js");\n        const canvas = document.querySelector("canvas");\n        const root = { x: 0, y: 0, ancho: 160, alto: 120 };\n        const row = (y, color) => ({\n          tipo: "LinearLayout", rect: { x: 0, y, ancho: 160, alto: 32 }, hijos: [\n            { tipo: "ImageView", id: "id/app_icon", rect: { x: 2, y: y+4, ancho: 24, alto: 24 } },\n            { tipo: "TextView", texto: "MMMM", color, tamTexto: "20sp",\n              rect: { x: 39, y: y+3, ancho: 111, alto: 27 } },\n          ],\n        });\n        function measure(background, rowColor) {\n          const model = { pantalla: root, raiz: { tipo: "FrameLayout", fondo: "#ffffff", rect: root,\n            hijos: [{ tipo: "ListView", fondo: background, rect: { x: 0, y: 16, ancho: 160, alto: 64 },\n              hijos: [row(16, rowColor), row(48, rowColor)] }] } };\n          const rendered = pintarModelo(canvas, model, { ancho: 160, alto: 120 });\n          const ctx = canvas.getContext("2d");\n          const sample = (x,y) => [...ctx.getImageData(x,y,1,1).data].slice(0,3);\n          const data = ctx.getImageData(42,19,86,26).data;\n          let explicit = 0, legacy = 0;\n          for (let i = 0; i < data.length; i += 4) {\n            if (data[i] === 48 && data[i+1] === 50 && data[i+2] === 58) explicit++;\n            if (data[i] === 238 && data[i+1] === 238 && data[i+2] === 238) legacy++;\n          }\n          return { row: sample(150,22), separator: sample(150,47), outside: sample(150,90),\n            explicit, legacy, color: rendered.lista?.fondo };\n        }\n        return [measure("#f6e8c0", "#30323a"), measure(undefined, "#30323a"), measure(undefined,undefined)];\n      }'
bad=[]
with sync_playwright() as p:
 b=getattr(p,a.browser).launch(headless=True)
 try:
  for touch in (False,True):
   ctx=b.new_context(viewport={"width":400,"height":720},has_touch=touch,device_scale_factor=1)
   page=ctx.new_page();page.goto(url)
   r=page.evaluate(LIST);print("touch",touch,json.dumps(r),flush=True)
   valid=r[0]["row"]==[246,232,192] and r[0]["separator"]==[234,220,180] and r[0]["outside"]==[255,255,255] and r[0]["explicit"]>25 and r[0]["legacy"]==0 and r[1]["explicit"]>25 and r[1]["legacy"]<25 and r[2]["legacy"]>25 and r[2]["explicit"]==0 and r[2]["color"]=="#333333"
   if not valid:bad.append(touch)
   ctx.close()
 finally:b.close();s.shutdown()
assert not bad,bad
print("QUALIFIED historical explicit list styling",flush=True)
