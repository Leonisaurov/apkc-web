import argparse,http.server,threading,pathlib,time
from playwright.sync_api import sync_playwright
parser=argparse.ArgumentParser(description="Real browser editor view state and history regression")
parser.add_argument("--site",required=True,type=pathlib.Path)
parser.add_argument("--browser",choices=("firefox","chromium"),default="firefox")
args=parser.parse_args(); SITE=args.site.resolve()
class Handler(http.server.SimpleHTTPRequestHandler):
 def __init__(self,*a,**kw):super().__init__(*a,directory=str(SITE),**kw)
 def log_message(self,*a):pass
server=http.server.ThreadingHTTPServer(("127.0.0.1",0),Handler);threading.Thread(target=server.serve_forever,daemon=True).start()
url=f"http://127.0.0.1:{server.server_port}"
def wait_js(page,predicate,timeout=90000):
 deadline=time.monotonic()+timeout/1000
 while time.monotonic()<deadline:
  try:
   if page.evaluate(predicate):return
  except Exception as e:
   if 'Execution context' not in str(e) and 'navigation' not in str(e).lower():raise
  time.sleep(.2)
 raise TimeoutError(predicate)
def state(page):
 return page.evaluate("""()=>{const a=document.getElementById('codigo');return {ruta:estadoPestana.ruta,inicio:a.selectionStart,fin:a.selectionEnd,direccion:a.selectionDirection,arriba:a.scrollTop,izquierda:a.scrollLeft}}""")
def setpos(page,start,end,direction,top,left):
 page.evaluate("""([s,e,d,t,l])=>{const a=document.getElementById('codigo');a.focus();a.setSelectionRange(s,e,d);a.scrollTop=t;a.scrollLeft=l;a.dispatchEvent(new Event('scroll'));a.dispatchEvent(new Event('select'));}""",[start,end,direction,top,left])
 page.wait_for_timeout(350)
def reload(page):
 page.reload(wait_until="domcontentloaded",timeout=45000)
 wait_js(page,"()=>Boolean(window.hospedador && window.EDITOR && window.PREVIA_PANEL && window.crossOriginIsolated)")
with sync_playwright() as p:
 b=getattr(p,args.browser).launch(headless=True,timeout=30000)
 try:
  page=b.new_page(viewport={"width":1300,"height":870})
  outside=[];errors=[]
  page.on("request",lambda r:outside.append(r.url) if not r.url.startswith(url) and not r.url.startswith(("data:","blob:")) else None)
  page.on("pageerror",lambda e:errors.append(str(e)))
  page.goto(url+"/index.html",wait_until="domcontentloaded",timeout=45000)
  wait_js(page,"()=>Boolean(window.hospedador && window.EDITOR && window.crossOriginIsolated)")
  page.locator("#crear-proyecto").click(timeout=15000)
  wait_js(page,"()=>Boolean(window.estadoPestana?.ruta==='/proyecto/AndroidManifest.xml' && EDITOR.estadoCarga()===0 && document.body.dataset.vista==='pestana' && document.getElementById('codigo').value.includes('<manifest'))")
  page.wait_for_timeout(600)
  # No private project content: deliberately long synthetic source for both scroll axes.
  page.evaluate(r"""async()=>{const text=Array.from({length:220},(_,i)=>'SYNTHETIC-DO-NOT-STORE-CONTENT '+i+' '+('abcdefghijklmnop'.repeat(32))).join('\n');const r=await hospedador.escribir('/proyecto/long.txt',new TextEncoder().encode(text));if(r.tipo==='error')throw Error(r.error);await abrir('/proyecto/long.txt')}""")
  wait_js(page,"()=>estadoPestana.ruta==='/proyecto/long.txt' && EDITOR.estadoCarga()===0 && document.getElementById('codigo').value.includes('SYNTHETIC-DO-NOT-STORE-CONTENT')")
  setpos(page,40,120,"backward",420,111);long=state(page);print("long before",long,flush=True)
  assert long["inicio"]==40 and long["fin"]==120 and long["direccion"]=="backward" and long["arriba"]>0
  assert page.evaluate("async()=>abrir('/proyecto/AndroidManifest.xml')")
  wait_js(page,"()=>estadoPestana.ruta==='/proyecto/AndroidManifest.xml' && EDITOR.estadoCarga()===0")
  setpos(page,12,28,"forward",0,0);manifest=state(page);print("manifest before",manifest,flush=True)
  raw=page.evaluate("()=>sessionStorage.getItem('apkc-studio:vista-editor:v1:clasico')")
  assert raw and "SYNTHETIC-DO-NOT-STORE-CONTENT" not in raw and len(raw)<=32768
  reload(page)
  wait_js(page,"()=>estadoPestana.ruta==='/proyecto/AndroidManifest.xml' && EDITOR.estadoCarga()===0 && document.getElementById('codigo').value.includes('<manifest')")
  after=state(page);print("manifest after reload",after,flush=True);assert after==manifest
  assert page.evaluate("async()=>abrir('/proyecto/long.txt')")
  wait_js(page,"()=>estadoPestana.ruta==='/proyecto/long.txt' && EDITOR.estadoCarga()===0")
  after=state(page);print("long after reload",after,flush=True)
  assert after==long
  # Actual history restoration through the editor; direction is state, not text.
  result=page.evaluate(r"""()=>{const doc=documentoActivo(),texto=EDITOR.texto(),a=Historial.agregar(doc.hist,texto+'\nA',{seleccion:[2,8],direccion:'backward',scroll:[0,0]}),b=Historial.agregar(doc.hist,texto+'\nAB',{seleccion:[1,5],direccion:'forward',scroll:[0,0]});aplicarNodoHistorial(doc.hist.nodos[b]);deshacer();const area=document.getElementById('codigo');const undo=[area.selectionStart,area.selectionEnd,area.selectionDirection];rehacer();const redo=[area.selectionStart,area.selectionEnd,area.selectionDirection];return {undo,redo}}""")
  print("history selection",result,flush=True);assert result["undo"]==[2,8,"backward"] and result["redo"]==[1,5,"forward"]
  assert page.evaluate("async()=>guardar()")
  page.evaluate("""async()=>{for(const ruta of DOCUMENTOS.lista.map(d=>d.ruta))await cerrarDocumento(ruta)}""")
  wait_js(page,"()=>DOCUMENTOS.lista.length===0 && documentoActivo()===null")
  assert page.evaluate("()=>JSON.parse(sessionStorage.getItem('apkc-studio/editor-v1')).cerradoTodo===true")
  reload(page)
  # Wait until the project tree has mounted, rather than falsely confirming an empty boot.
  wait_js(page,"async()=>Boolean(window.hospedador && (await hospedador.texto('/proyecto/AndroidManifest.xml')) && EDITOR.estadoCarga()===0)")
  page.wait_for_timeout(1000)
  closed=page.evaluate("()=>({tabs:DOCUMENTOS.lista.length,activa:DOCUMENTOS.activa,persistida:JSON.parse(sessionStorage.getItem('apkc-studio/editor-v1')).cerradoTodo})")
  print("closed after reload",closed,flush=True);assert closed=={"tabs":0,"activa":None,"persistida":True}
  # Clearing the editor for a replacement project must clear old view state.
  page.evaluate("()=>limpiarEstadoEditor()")
  assert page.evaluate("()=>sessionStorage.getItem('apkc-studio:vista-editor:v1:clasico')===null")
  print("errors",errors,"external",outside,flush=True)
  assert not outside and not errors
  print("QUALIFIED selection direction, per-file viewport, history, and explicit close across reload",flush=True)
 finally:b.close();server.shutdown()
