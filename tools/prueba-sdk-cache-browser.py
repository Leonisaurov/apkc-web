import argparse,http.server,threading,pathlib,hashlib,time
from playwright.sync_api import sync_playwright
p=argparse.ArgumentParser(description="Real browser upgrade of the exact legacy SDK cache")
p.add_argument("--site",required=True,type=pathlib.Path);p.add_argument("--legacy-jar",required=True,type=pathlib.Path)
p.add_argument("--browser",choices=("firefox","chromium"),default="firefox"); p.add_argument("--require-webcrypto",action="store_true"); p.add_argument("--samples",type=int,default=0,choices=range(0,6)); args=p.parse_args()
SITE=args.site.resolve();OLD=args.legacy_jar.resolve()
OLD_SHA="747c4824e9205e64347ba7fc137e7c9b9661adc220ec03b008eb802af85d4674"
NEW_SHA="520e51f40735aef6864404382b28b2a0e718e1b6dde1a14ee18e9819fd0c6ae1"
assert hashlib.sha256(OLD.read_bytes()).hexdigest()==OLD_SHA
assert hashlib.sha256((SITE/'android-stub-34.jar').read_bytes()).hexdigest()==NEW_SHA
class Handler(http.server.SimpleHTTPRequestHandler):
 def __init__(self,*a,**kw):super().__init__(*a,directory=str(SITE),**kw)
 def log_message(self,*a):pass
 def do_GET(self):
  if self.path=='/legacy-sdk.jar':
   data=OLD.read_bytes();self.send_response(200);self.send_header('Content-Type','application/java-archive');self.send_header('Content-Length',str(len(data)));self.end_headers();self.wfile.write(data)
  else:super().do_GET()
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler);threading.Thread(target=server.serve_forever,daemon=True).start()
url=f'http://127.0.0.1:{server.server_port}'
def wait_js(page,predicate,timeout):
 deadline=time.monotonic()+timeout/1000
 while time.monotonic()<deadline:
  try:
   if page.evaluate(predicate):return
  except Exception as e:
   if 'Execution context' not in str(e) and 'navigation' not in str(e).lower():raise
  time.sleep(.2)
 raise TimeoutError(predicate)
def identity(page):
 return page.evaluate("""async()=>{const b=await hospedador.bytes('/sdk/android.jar');const sum=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',b)),x=>x.toString(16).padStart(2,'0')).join('');const m=await hospedador.texto('/sdk/android-jar-origen.json');return {sha256:sum,bytes:b.length,meta:m?JSON.parse(m):null}}""")
def actual_builds(page):return page.evaluate("()=>window.__builds.length")
with sync_playwright() as pw:
 browser=getattr(pw,args.browser).launch(headless=True,timeout=30000)
 try:
  page=browser.new_page(viewport={'width':1300,'height':870})
  errors=[];outside=[]
  page.on('pageerror',lambda e: errors.append(str(e)))
  page.on('request',lambda r:outside.append(r.url) if not r.url.startswith(url) and not r.url.startswith(('data:','blob:')) else None)
  page.add_init_script("""(()=>{const original=Worker.prototype.postMessage;window.__builds=[];window.__keygens=0;Worker.prototype.postMessage=function(m,...rest){if(m?.tipo==='ejecutar'&&m.argv?.[0]==='build')window.__builds.push('build');if(m?.tipo==='ejecutar'&&m.argv?.[0]==='debug-keystore')window.__keygens++;return original.call(this,m,...rest)}})()""")
  page.goto(url+'/index.html',wait_until='domcontentloaded',timeout=45000)
  wait_js(page,"()=>Boolean(window.hospedador && window.compilarDebug && window.crossOriginIsolated)",90000)
  page.locator('#crear-proyecto').click(timeout=15000)
  wait_js(page,"async()=>Boolean(await hospedador.texto('/proyecto/AndroidManifest.xml'))",90000)
  # Simulate the OPFS installed by the previous Pages revision, without a sidecar.
  page.evaluate("""async()=>{const b=new Uint8Array(await (await fetch('/legacy-sdk.jar')).arrayBuffer());const r=await hospedador.escribir('/sdk/android.jar',b);if(r.tipo==='error')throw Error(r.error)}""")
  before=identity(page);print('initial installed SDK',before,flush=True);assert before['sha256']==OLD_SHA and before['meta'] is None
  # The exact historical generic-return witness; no cast to work around the old SDK.
  page.evaluate("""async()=>{const java='package com.mi.app; import java.util.List; class Elemento {} class GenericProbe { final List<Elemento> elementos; GenericProbe(List<Elemento> elementos) {this.elementos=elementos;} Elemento get(int i) { return elementos.get(i); } }';const r=await hospedador.escribir('/proyecto/src/com/mi/app/GenericProbe.java',new TextEncoder().encode(java));if(r.tipo==='error')throw Error(r.error)}""")
  result=page.evaluate("""async()=>{const r=await compilarDebug();return {codigo:r?.codigo,consola:r?.consola?.slice(-1200),resultado:document.getElementById('ultimo-codigo')?.textContent,estado:document.getElementById('estado-pestana')?.textContent,log:document.getElementById('consola-pestana')?.textContent.slice(-1800),manifest:await hospedador.texto('/proyecto/AndroidManifest.xml')}}""")
  mid=identity(page);print('after compile',mid,'build result',result,flush=True)
  assert mid['sha256']==NEW_SHA and mid['meta']['tipo']=='publicado' and result['codigo']==0
  count=actual_builds(page);assert count==1
  apk=page.evaluate("async()=>{const b=await hospedador.bytes('/proyecto/build/app.apk');return b?.length||0}")
  print('compiled generic APK',apk,'bytes',flush=True);assert apk>0
  keylog=page.evaluate("()=>document.getElementById('consola-pestana')?.textContent.split('$ apkc build')[0]")
  print('debug key generation log',keylog,flush=True)
  if args.require_webcrypto: assert "RSA 2048 generated with browser Web Crypto" in keylog
  first_key=page.evaluate("""async()=>{const b=await hospedador.bytes('/sdk/debug.keystore');return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',b)),x=>x.toString(16).padStart(2,'0')).join('')}""")
  assert page.evaluate("async()=>Boolean(await asegurarDebugKeystore())")
  second_key=page.evaluate("""async()=>{const b=await hospedador.bytes('/sdk/debug.keystore');return Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',b)),x=>x.toString(16).padStart(2,'0')).join('')}""")
  assert first_key==second_key and page.evaluate("()=>window.__keygens") == 1
  print('existing debug key preserved; generation requests',page.evaluate("()=>window.__keygens"),flush=True)
  # Deliberately select an API inconsistent with verified installed bytes.
  val=page.evaluate("""async()=>{document.getElementById('api-version').value='33';sincronizarApi(false);const r=await compilarDebug();return {r,code:document.getElementById('ultimo-codigo')?.textContent}}""")
  print('mismatched API rejected',val,'build dispatches',actual_builds(page),flush=True)
  assert val['r'] is None and actual_builds(page)==count and identity(page)['sha256']==NEW_SHA
  page.evaluate("""()=>{document.getElementById('api-version').value='34';sincronizarApi(false)}""")
  # A known managed SDK was damaged; recover it from verified same-origin metadata.
  page.evaluate("""async()=>{const b=await hospedador.bytes('/sdk/android.jar');b[100]^=1;await hospedador.escribir('/sdk/android.jar',b)}""")
  damaged=identity(page);assert damaged['sha256']!=NEW_SHA
  assert page.evaluate("async()=>asegurarJarDelProyecto()")
  print('repaired altered managed SDK',identity(page),flush=True);assert identity(page)['sha256']==NEW_SHA
  # Explicit incompatible target (synthetic project only) does not dispatch.
  page.evaluate("""async()=>{let m=await hospedador.texto('/proyecto/AndroidManifest.xml');const n=m.replace(/android:targetSdkVersion="[^"]+"/,'android:targetSdkVersion="35"');if(m===n)throw Error('fixture target missing');await hospedador.escribir('/proyecto/AndroidManifest.xml',new TextEncoder().encode(n))}""")
  val=page.evaluate("""async()=>{const r=await compilarDebug();return {r,code:document.getElementById('ultimo-codigo')?.textContent}}""")
  print('manifest target > compile SDK rejected',val,'build dispatches',actual_builds(page),flush=True)
  assert val['r'] is None and actual_builds(page)==count
  # A user explicitly choosing the known older JAR must not be overwritten.
  page.evaluate("""async()=>{const b=new Uint8Array(await (await fetch('/legacy-sdk.jar')).arrayBuffer());const dt=new DataTransfer();dt.items.add(new File([b],'legacy-android.jar',{type:'application/java-archive'}));document.getElementById('android-jar').files=dt.files;if(!await usarJarElegido())throw Error('manual choice failed')}""")
  assert page.evaluate("async()=>asegurarJarDelProyecto()")
  manual=identity(page);print('manual legacy SDK preserved',manual,flush=True)
  assert manual['sha256']==OLD_SHA and manual['meta']['tipo']=='manual'
  if args.samples:
   samples=page.evaluate("""async n=>{const r=[];for(let i=0;i<n;i++){const ruta='/sdk/debug-keygen-sample-'+i+'.keystore';const inicio=performance.now();const out=await hospedador.ejecutar(['debug-keystore','--out',ruta,'--storepass','android','--keyalias','androiddebugkey']);const ms=performance.now()-inicio;const b=await hospedador.bytes(ruta);const sha=b?Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',b)),x=>x.toString(16).padStart(2,'0')).join(''):null;r.push({codigo:out?.codigo,ms,bytes:b?.length||0,sha,backend:out?.consola?.includes('RSA 2048 generated with browser Web Crypto')||false});}return r}""",args.samples)
   print('fresh debug key generation samples', [{k:v for k,v in s.items() if k!='sha'} for s in samples],flush=True)
   assert all(s['codigo']==0 and s['bytes']>0 and s['sha'] for s in samples) and len({s['sha'] for s in samples})==args.samples
   if args.require_webcrypto:assert all(s['backend'] for s in samples)
  print('errors',errors,'external',outside,flush=True);assert not errors and not outside
  print('QUALIFIED real browser SDK legacy cache migration, generic build, corruption recovery, mismatch rejection, manual preservation',flush=True)
 finally:browser.close();server.shutdown()
