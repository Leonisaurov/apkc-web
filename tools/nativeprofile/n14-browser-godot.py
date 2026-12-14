"""Run the original APK through the actual D20 + native ARM64 Go/WASM path.
No screenshot unless a guest swap produces real RGBA pixels."""
import base64, functools, http.server, json, pathlib, re, sys, threading
from playwright.sync_api import sync_playwright
root=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True,exist_ok=True)
(root/'index.html').write_text("""<!doctype html><meta charset=utf-8><style>body{margin:0;background:#222}canvas{display:block}</style><script src="wasm_exec.js"></script><script>
globalThis.n14PublishFrame=(w,h,rgba)=>{let c=document.querySelector('canvas');if(!c){c=document.createElement('canvas');document.body.append(c)}c.width=w;c.height=h;c.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(rgba),w,h),0,0)};
globalThis.n14FrameHistory=[];
globalThis.n14CaptureFrame=(w,h,rgba,sequence,sha256)=>{if(n14FrameHistory.length>=8)return;const c=document.createElement('canvas');c.width=w;c.height=h;c.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(rgba),w,h),0,0);n14FrameHistory.push({width:w,height:h,sequence,sha256,png:c.toDataURL('image/png')})};
(async()=>{const go=new Go();go.argv=['apkc.test','-test.v','-test.run=^TestN14OriginalGodotChromium$'];go.exit=code=>{window.n14Exit=code};const bytes=async path=>{const r=await fetch(path);if(!r.ok)throw Error(path+': '+r.status);return new Uint8Array(await r.arrayBuffer())};globalThis.n14OriginalAPK=await bytes('godot.apk');globalThis.n14SystemProfile=await bytes('profile.zip');const wasm=await WebAssembly.instantiateStreaming(fetch('apkc.test.wasm'),go.importObject);await go.run(wasm.instance)})().catch(e=>{console.error(String(e));window.n14Exit=255});
</script>""")
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),functools.partial(http.server.SimpleHTTPRequestHandler,directory=root))
threading.Thread(target=server.serve_forever,daemon=True).start()
logs=[]
try:
 with sync_playwright() as p:
  b=p.chromium.launch(headless=True,args=['--no-sandbox','--use-angle=swiftshader','--enable-unsafe-swiftshader','--disable-dev-shm-usage'])
  page=b.new_page(viewport={'width':1200,'height':1000},device_scale_factor=1)
  page.on('console',lambda msg: logs.append(msg.text))
  page.on('pageerror',lambda err: logs.append('PAGE ERROR '+str(err)))
  page.goto(f'http://127.0.0.1:{server.server_port}/')
  try:
   page.wait_for_function('window.n14Exit !== undefined',timeout=480000)
   code=page.evaluate('window.n14Exit')
   report=page.evaluate('window.n14Report || null')
   model=page.evaluate('window.n14Model || null')
   if model: (out/'model.json').write_text(model)
   result=json.loads(report) if report else {'frame':False,'error':'no completed guest report'}
   result['exitCode']=code
   # A completed first-frame gate is not a successful ongoing game loop.
   steps=[m.group(1) for line in logs if (m:=re.search(r'JNI-TRACE org/godotengine/godot/GodotLib\.step\(\)Z (returned|failed)',line))]
   result['nativeStepsReturned']=steps.count('returned')
   result['nativeStepsFailed']=steps.count('failed')
   failures=[line for line in logs if line.startswith('JNI-FAIL org/godotengine/godot/GodotLib.step()Z:')]
   result['renderThreadFailure']=failures[-1] if failures else None
   result['firstFrameGateMet']=result.get('frame') is True and result.get('frameNonuniform') is True
   history=page.evaluate('window.n14FrameHistory || []')
   frames=[]
   for i,frame in enumerate(history):
    png=frame.pop('png');assert png.startswith('data:image/png;base64,')
    name=f'guest-frame-{i+1:02d}.png'
    (out/name).write_bytes(base64.b64decode(png.split(',',1)[1],validate=True))
    frame['path']=name;frames.append(frame)
   result['capturedFrames']=frames
   (out/'result.json').write_text(json.dumps(result,indent=2)+'\n')
   if result.get('frame') and page.locator('canvas').count()==1:
    page.locator('canvas').screenshot(path=str(out/'real-frame.png'))
   print(json.dumps(result),flush=True)
   assert code==0 and result.get('frame') is True, result
  finally: b.close()
finally:
 (out/'chromium.log').write_text('\n'.join(logs)+'\n')
 print('\n'.join(logs[-50:]),flush=True)
 server.shutdown()
