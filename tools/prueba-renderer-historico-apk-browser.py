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
  const m=PREVIA_PANEL.modeloCrudo();const {pintarModelo,rectsEscalados}=await import('/vista-previa.js');
  let fields=[];function scan(n){if(!n)return; if(n.tipo==='ImageView')fields.push({id:n.id,fit:n.imagenAjuste||null,rect:n.rect,bitmap:[n.imagen?.ancho,n.imagen?.alto]});for(const h of n.hijos||[])scan(h)}scan(m.raiz);
  const c=document.createElement('canvas');const result=pintarModelo(c,m,{ancho:360,alto:640});
  const raw=c.getContext('2d').getImageData(0,0,360,640).data;
  const regions=[];let rows=[];for(let y=0;y<640;y++){let count=0;for(let x=0;x<360;x++){const i=4*(y*360+x);if(raw[i]===211&&raw[i+1]===19&&raw[i+2]===131&&raw[i+3]===255)count++;}if(count){rows.push([y,count]);}else if(rows.length){regions.push(rows);rows=[];}}if(rows.length)regions.push(rows);
  const pixel=(x,y)=>Array.from(c.getContext('2d').getImageData(x,y,1,1).data);
  return {package:m.paquete,status:m.barraEstado,fields,regions:regions.map(r=>({top:r[0][0],bottom:r.at(-1)[0],pixels:r.reduce((s,x)=>s+x[1],0)})),statusPixel:pixel(300,10),windowPixel:pixel(300,300),decor:result.decor,button:JSON.stringify(m.raiz).includes('Tapped')};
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
  wait_js(pg,"PREVIA_PANEL.modeloCrudo()?.paquete === 'org.apkc.fixture.visual' && PREVIA_PANEL.modeloCrudo()?.raiz")
  pg.locator('.actividad [data-vista="vista"]').click();pg.locator('#vista-modo-emulador').click()
  wait_js(pg,"document.getElementById('vista-previa').__modeloPintado && document.getElementById('vista-previa').getBoundingClientRect().width>0")
  first=measure(pg);print("initial",json.dumps(first),flush=True)
  assert first["status"]=="#d8e7f0" and first["fields"][0]["fit"]=="fitCenter" and first["fields"][1]["fit"] is None
  assert first["statusPixel"]==[216,231,240,255] and first["windowPixel"]==[240,229,212,255]
  assert [x["pixels"] for x in first["regions"]]==[288,288]
  point=pg.evaluate("""async()=>{const {rectsEscalados}=await import('/vista-previa.js');const cv=document.getElementById('vista-previa'),b=cv.getBoundingClientRect(),e=cv.__espacio;const r=rectsEscalados(cv.__modeloPintado||PREVIA_PANEL.modeloCrudo(),e.ancho,e.alto).find(x=>x.id==='id/tap');return r?{x:b.left+(r.x+r.ancho/2)*b.width/e.ancho,y:b.top+(r.y+r.alto/2+(cv.__bajada||0))*b.height/e.alto}:null}""")
  assert point;pg.mouse.click(point["x"],point["y"]);wait_js(pg,"JSON.stringify(PREVIA_PANEL.modeloCrudo()?.raiz).includes('Tapped')",30000)
  final=measure(pg);print("after guest click",json.dumps(final),flush=True)
  assert final["button"] and final["status"]==first["status"] and final["statusPixel"]==first["statusPixel"] and final["regions"]==first["regions"]
  print("errors",errors,"external",outside,flush=True);assert not errors and not outside
  print("QUALIFIED real APK fitCenter scale, theme status and live click",flush=True)
 finally:b.close()
