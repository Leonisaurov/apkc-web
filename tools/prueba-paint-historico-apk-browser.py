#!/usr/bin/env python3
"""Real APK -> pinned WASM -> Android model -> historical renderer pixels."""
import argparse,http.server,threading,pathlib,time,hashlib,json
from playwright.sync_api import sync_playwright
p=argparse.ArgumentParser();p.add_argument("--site",required=True,type=pathlib.Path);p.add_argument("--apk",required=True,type=pathlib.Path);p.add_argument("--browser",choices=("firefox","chromium"),default="firefox");a=p.parse_args()
class Handler(http.server.SimpleHTTPRequestHandler):
 def __init__(self,*args,**kwargs):super().__init__(*args,directory=str(a.site.resolve()),**kwargs)
 def log_message(self,*args):pass
 def do_GET(self):
  if self.path=="/test-apk":
   data=a.apk.read_bytes();self.send_response(200);self.send_header("Content-Type","application/vnd.android.package-archive");self.end_headers();self.wfile.write(data)
  else:super().do_GET()
s=http.server.ThreadingHTTPServer(("127.0.0.1",0),Handler);threading.Thread(target=s.serve_forever,daemon=True).start()
url=f"http://127.0.0.1:{s.server_port}"
def wait_js(page,pred,timeout=90000):
 deadline=time.monotonic()+timeout/1000
 while time.monotonic()<deadline:
  try:
   if page.evaluate("()=>Boolean("+pred+")"):return
  except Exception as e:
   if "Execution context" not in str(e) and "navigation" not in str(e).lower():raise
  time.sleep(.2)
 raise TimeoutError(pred)
def measure(page):
 return page.evaluate("""async()=>{
  const m=PREVIA_PANEL.modeloCrudo();const {pintarModelo}=await import('/vista-previa.js');
  let node;function scan(n){if(!n)return; if(n.dibujo?.operaciones?.length)node=n;for(const h of n.hijos||[])scan(h)}scan(m.raiz);
  if(!node)throw Error('guest does not publish drawing');
  const c=document.createElement('canvas'); const ctx0=c.getContext('2d'); const stroke=ctx0.stroke.bind(ctx0);let hairline=null;ctx0.stroke=function(...args){if(this.strokeStyle==='#22ee44')hairline=this.lineWidth*this.getTransform().a;return stroke(...args)};pintarModelo(c,m,{ancho:360,alto:640});
  const ctx=c.getContext('2d');const pixel=(x,y)=>Array.from(ctx.getImageData(x,y,1,1).data);
  const edge=[];for(let x=92;x<=98;x++)edge.push(pixel(x,40));
  return {hairline,edge,package:m.paquete,rect:node.rect,operations:node.dibujo.operaciones,fill:pixel(20,40),outside:pixel(43,40),hollow:pixel(75,40),center:pixel(135,40),inner:pixel(153,40),outer:pixel(158,40),beyond:pixel(165,40),fillAgain:pixel(190,40)};
 }""")
print("APK sha256",hashlib.sha256(a.apk.read_bytes()).hexdigest(),flush=True)
with sync_playwright() as p:
 b=getattr(p,a.browser).launch(headless=True)
 try:
  ctx=b.new_context(viewport={"width":1300,"height":870})
  pg=ctx.new_page();errors=[];outside=[]
  pg.on("pageerror",lambda e:errors.append(str(e)));pg.on("request",lambda r:outside.append(r.url) if not r.url.startswith((url,"data:","blob:")) else None)
  pg.goto(url+"/index.html",wait_until="domcontentloaded")
  wait_js(pg,"window.PREVIA_PANEL && window.LAUNCHER && window.crossOriginIsolated")
  pg.locator('.actividad [data-vista="vista"]').click();pg.locator('#vista-modo-emulador').click()
  pg.evaluate("""async()=>{const bytes=await(await fetch('/test-apk')).arrayBuffer();const dt=new DataTransfer();dt.items.add(new File([bytes],'visual-test.apk',{type:'application/vnd.android.package-archive'}));const cv=document.getElementById('vista-previa');for(const t of ['dragenter','dragover','drop'])cv.dispatchEvent(new DragEvent(t,{bubbles:true,cancelable:true,dataTransfer:dt}));}""")
  wait_js(pg,"PREVIA_PANEL.modeloCrudo()?.paquete === 'p.q' && PREVIA_PANEL.modeloCrudo()?.raiz")
  pg.locator('.actividad [data-vista="vista"]').click();pg.locator('#vista-modo-emulador').click()
  wait_js(pg,"document.getElementById('vista-previa').__modeloPintado && document.getElementById('vista-previa').getBoundingClientRect().width>0")
  first=measure(pg);print("actual paint",json.dumps(first),flush=True)
  expected=[("FILL",12),("STROKE",0),("FILL_AND_STROKE",12),("FILL",12)]
  assert [(x.get("estilo"),x.get("grosor",0)) for x in first["operations"][1:]]==expected
  bg=[16,32,48,255];blend=[40,80,136,255]
  assert first["fill"]==[204,25,51,255] and first["outside"]==first["hollow"]==first["beyond"]==bg
  assert first["center"]==first["inner"]==first["outer"]==blend
  assert first["hairline"]==1 and any(px[1]>32 for px in first["edge"])
  assert first["fillAgain"]==[170,187,17,255]
  print("errors",errors,"external",outside,flush=True);assert not errors and not outside
  print("QUALIFIED actual APK Paint.Style geometry and alpha",flush=True)
 finally:b.close()
