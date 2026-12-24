"""Run the original APK through the actual D20 + native ARM64 Go/WASM path.
No screenshot unless a guest swap produces real RGBA pixels."""
import functools, http.server, json, pathlib, re, sys, threading
from frame_history import FrameHistory
from playwright.sync_api import sync_playwright, TimeoutError as PlaywrightTimeoutError
root=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True,exist_ok=True)
(root/'index.html').write_text("""<!doctype html><meta charset=utf-8><style>body{margin:0;background:#222}canvas{display:block}</style><script src="wasm_exec.js"></script><script>
globalThis.n14PublishFrame=(w,h,rgba)=>{let c=document.querySelector('canvas');if(!c){c=document.createElement('canvas');document.body.append(c)}c.width=w;c.height=h;c.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(rgba),w,h),0,0)};
globalThis.n14FrameHistory=[];
globalThis.n14CaptureFrame=(w,h,rgba,sequence,sha256)=>{if(n14FrameHistory.some(f=>f.sha256===sha256||f.sequence===sequence))return;const c=document.createElement('canvas');c.width=w;c.height=h;c.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(rgba),w,h),0,0);const f={width:w,height:h,sequence,sha256,png:c.toDataURL('image/png')};n14FrameHistory.push(f);if(n14FrameHistory.length>32)n14FrameHistory.splice(8,1);console.info('N14-FRAME '+JSON.stringify(f))};
(async()=>{const go=new Go();go.argv=['apkc.test','-test.v','-test.timeout=24m','-test.run=^TestN14OriginalGodotChromium$'];go.exit=code=>{window.n14Exit=code};const bytes=async path=>{const r=await fetch(path);if(!r.ok)throw Error(path+': '+r.status);return new Uint8Array(await r.arrayBuffer())};globalThis.n14OriginalAPK=await bytes('godot.apk');globalThis.n14SystemProfile=await bytes('profile.zip');const wasm=await WebAssembly.instantiateStreaming(fetch('apkc.test.wasm'),go.importObject);await go.run(wasm.instance)})().catch(e=>{console.error(String(e));window.n14Exit=255});
</script>""")
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),functools.partial(http.server.SimpleHTTPRequestHandler,directory=root))
threading.Thread(target=server.serve_forever,daemon=True).start()
logs=[]
history=FrameHistory(out)
frames=history.frames

def save_frame(frame):
 # Persist immediately: WASM may not return after a later guest failure.
 return history.save(frame)

def on_console(msg):
 line=msg.text
 if line.startswith('N14-FRAME '):
  try:save_frame(json.loads(line[len('N14-FRAME '):]))
  except Exception as e:logs.append('FRAME CAPTURE ERROR '+str(e))
 else:logs.append(line)

try:
 with sync_playwright() as p:
  b=p.chromium.launch(headless=True,args=['--no-sandbox','--use-angle=swiftshader','--enable-unsafe-swiftshader','--disable-dev-shm-usage'])
  page=b.new_page(viewport={'width':1200,'height':1000},device_scale_factor=1)
  page.on('console',on_console)
  page.on('pageerror',lambda err: logs.append('PAGE ERROR '+str(err)))
  page.goto(f'http://127.0.0.1:{server.server_port}/')
  try:
   timed_out=False
   try:page.wait_for_function('window.n14Exit !== undefined',timeout=1440000)
   except PlaywrightTimeoutError:timed_out=True
   code=report=model=None
   if not timed_out:
    code=page.evaluate('window.n14Exit')
    report=page.evaluate('window.n14Report || null')
    model=page.evaluate('window.n14Model || null')
    for frame in page.evaluate('window.n14FrameHistory || []'):save_frame(frame)
   if model: (out/'model.json').write_text(model)
   result=json.loads(report) if report else {'frame':bool(frames),'error':'guest did not return a completed report'}
   result['exitCode']=code
   result['guestReportComplete']=report is not None
   result['timedOut']=timed_out
   # A completed first-frame gate is not a successful ongoing game loop.
   steps=[m.group(1) for line in logs if (m:=re.search(r'JNI-TRACE org/godotengine/godot/GodotLib\.step\(\)Z (returned|failed)',line))]
   result['nativeStepsReturned']=steps.count('returned')
   result['nativeStepsFailed']=steps.count('failed')
   failures=[line for line in logs if line.startswith('JNI-FAIL org/godotengine/godot/GodotLib.step()Z:')]
   result['renderThreadFailure']=failures[-1] if failures else None
   result['firstFrameGateMet']=result.get('frame') is True and result.get('frameNonuniform') is True
   result['capturedFrames']=frames
   result['distinctCapturedFrames']=len(frames)
   result['capturePolicy']='first 8 and latest 24 distinct sampled presentations; actual sequence numbers'
   result['frameCaptureErrors']=[line for line in logs if line.startswith('FRAME CAPTURE ERROR ')]
   result['nativeStepsReturnedTrue']=sum(bool(re.search(r'JNI-TRACE org/godotengine/godot/GodotLib\.step\(\)Z returned steps=[0-9]+ boolean=true$',line)) for line in logs)
   result['continuedFrameGateMet']=bool(report is not None and code==0 and not timed_out and not failures and not result['frameCaptureErrors'] and len(frames)>=2 and result['nativeStepsReturnedTrue']>=3)
   for prefix,key in [('JNI-HEAP ','heapSummary'),('JNI-ASSET ','assetSummary'),('JNI-PROGRESS ','lastProgress')]:
    records=[line for line in logs if line.startswith(prefix)]
    result[key]=records[-1] if records else None
   (out/'result.json').write_text(json.dumps(result,indent=2)+'\n')
   if not timed_out and result.get('frame') and page.locator('canvas').count()==1:
    page.locator('canvas').screenshot(path=str(out/'real-frame.png'))
   print(json.dumps(result),flush=True)
   assert not timed_out and report is not None and code==0 and result.get('frame') is True, result
  finally: b.close()
finally:
 (out/'chromium.log').write_text('\n'.join(logs)+'\n')
 print('\n'.join(logs[-50:]),flush=True)
 server.shutdown()
