import argparse,http.server,threading,pathlib,hashlib,time
from playwright.sync_api import sync_playwright
parser = argparse.ArgumentParser(description="Exercise the synthetic 16 MiB Android share fixture on an exact local Studio site.")
parser.add_argument("--site", required=True, type=pathlib.Path)
parser.add_argument("--apk", required=True, type=pathlib.Path)
parser.add_argument("--browser", choices=("firefox","chromium"), default="firefox")
parser.add_argument("--executable")
args=parser.parse_args()
SITE=args.site.resolve()
APK=args.apk.resolve()
assert (SITE/'index.html').is_file() and APK.is_file()
class Handler(http.server.SimpleHTTPRequestHandler):
 def __init__(self,*a,**kw):super().__init__(*a,directory=str(SITE),**kw)
 def log_message(self,*a):pass
 def do_GET(self):
  if self.path=='/test-apk':
   data=APK.read_bytes();self.send_response(200);self.send_header('Content-Type','application/vnd.android.package-archive');self.send_header('Content-Length',str(len(data)));self.end_headers();self.wfile.write(data)
  else:super().do_GET()
s=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler);threading.Thread(target=s.serve_forever,daemon=True).start()
url=f'http://127.0.0.1:{s.server_port}'
def wait_js(page,predicate,timeout):
 deadline=time.monotonic()+timeout/1000
 while time.monotonic()<deadline:
  try:
   if page.evaluate('()=>Boolean('+predicate+')'):return
  except Exception as e:
   if 'Execution context' not in str(e) and 'navigation' not in str(e).lower():raise
  time.sleep(.2)
 raise TimeoutError(predicate)
expected=hashlib.sha256()
for i in range(64):
 expected.update(bytes([i+1])+bytes(256*1024-1))
expected=expected.hexdigest()
print('independent expected SHA-256',expected,flush=True)
with sync_playwright() as p:
 b=getattr(p,args.browser).launch(headless=True,timeout=30000,**({"executable_path":args.executable} if args.executable else {}))
 try:
  c=b.new_context(viewport={'width':1300,'height':870},accept_downloads=True)
  page=c.new_page()
  outside=[];errors=[];downloads=[]
  page.on('request',lambda r: outside.append(r.url) if not r.url.startswith(url) and not r.url.startswith(('data:','blob:')) else None)
  page.on('pageerror',lambda e: errors.append(str(e)))
  page.on('download',lambda d: downloads.append(d.suggested_filename))
  page.add_init_script("""(()=>{const orig=Worker.prototype.postMessage;window.__shareRequests=[];Worker.prototype.postMessage=function(m,...rest){if(m?.tipo==='share-leer'||m?.tipo==='share-retirar')window.__shareRequests.push({tipo:m.tipo,offset:m.offset});return orig.call(this,m,...rest)}})()""")
  page.goto(url+'/index.html',wait_until='domcontentloaded',timeout=45000)
  wait_js(page,'window.PREVIA_PANEL && window.LAUNCHER && window.crossOriginIsolated',90000)
  page.locator('.actividad [data-vista="vista"]').click(timeout=10000)
  page.locator('#vista-modo-emulador').click(timeout=10000)
  page.evaluate("""async()=>{const bytes=await (await fetch('/test-apk')).arrayBuffer();const dt=new DataTransfer();dt.items.add(new File([bytes],'test.apk',{type:'application/vnd.android.package-archive'}));const cv=document.getElementById('vista-previa');for(const t of ['dragenter','dragover','drop'])cv.dispatchEvent(new DragEvent(t,{bubbles:true,cancelable:true,dataTransfer:dt}));}""")
  wait_js(page,'PREVIA_PANEL.modeloCrudo()?.paquete === "org.apkc.fixture.share" && PREVIA_PANEL.modeloCrudo()?.raiz',90000)
  page.locator('.actividad [data-vista="vista"]').click(timeout=10000)
  page.locator('#vista-modo-emulador').click(timeout=10000)
  wait_js(page,"document.getElementById('vista-previa').getBoundingClientRect().width > 0",15000)
  page.wait_for_timeout(800)
  def click_id(id):
   r=page.evaluate("""async id=>{const v=await import('/vista-previa.js'),cv=document.getElementById('vista-previa'),b=cv.getBoundingClientRect(),e=cv.__espacio;const r=v.rectsEscalados(cv.__modeloPintado||PREVIA_PANEL.modeloCrudo(),e.ancho,e.alto).find(x=>x.id===id);return r?{x:b.left+(r.x+r.ancho/2)*b.width/e.ancho,y:b.top+(r.y+r.alto/2+(cv.__bajada||0))*b.height/e.alto,oyente:r.oyente}:null}""",id)
   print('click',id,r,flush=True);assert r and r['oyente']
   page.mouse.click(r['x'],r['y'])
  start=time.monotonic()
  click_id('id/size_limit')
  wait_js(page,"PREVIA_PANEL.modeloCrudo()?.ejecucion?.archivoCompartido?.bytes === 16777216",120000)
  raw=page.evaluate("()=>PREVIA_PANEL.modeloCrudo().ejecucion.archivoCompartido")
  panel=page.locator('#studio-archivo-compartido')
  panel.get_by_role('button',name='Descargar',exact=True).wait_for(timeout=15000)
  pre=page.evaluate("()=>window.__shareRequests.filter(x=>x.tipo==='share-leer').length")
  print('offer',{k:v for k,v in raw.items() if k!='id'},'reads before consent',pre,'downloads',downloads,'guest seconds',round(time.monotonic()-start,2),flush=True)
  assert raw['bytes']==16777216 and raw.get('sha256') in (None,'') and pre==0 and not downloads
  start=time.monotonic()
  panel.get_by_role('button',name='Descargar',exact=True).click(timeout=5000)
  panel.get_by_role('button',name='Guardar archivo',exact=True).wait_for(timeout=30000)
  reads=page.evaluate("()=>window.__shareRequests.filter(x=>x.tipo==='share-leer').map(x=>x.offset)")
  print('after first consent',len(reads),'reads',reads[:4],reads[-1:],'downloads',downloads,'seconds',round(time.monotonic()-start,2),flush=True)
  assert reads==list(range(0,16777216,262144)) and not downloads
  with page.expect_download(timeout=15000) as dl:panel.get_by_role('button',name='Guardar archivo',exact=True).click(timeout=5000)
  path=pathlib.Path(dl.value.path());sha=hashlib.sha256(path.read_bytes()).hexdigest()
  print('download',path.stat().st_size,'bytes SHA-256',sha,'match',sha==expected,flush=True)
  assert path.stat().st_size==16777216 and sha==expected and len(downloads)==1
  print('errors',errors,'external',outside,flush=True)
  assert not errors and not outside
  print(f'QUALIFIED local {args.browser} 16 MiB guest file consent → 64 chunks → verified download',flush=True)
 finally:b.close();s.shutdown()
