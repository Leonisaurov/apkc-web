"""Run the same AArch64 render fixture through Go/WASM and actual Chromium WebGL2."""
import functools, http.server, os, pathlib, sys, threading
from playwright.sync_api import sync_playwright
root=pathlib.Path(sys.argv[1]).resolve(); out=pathlib.Path(sys.argv[2]).resolve(); out.mkdir(parents=True,exist_ok=True)
(root/'index.html').write_text('''<!doctype html><meta charset=utf-8><script src="wasm_exec.js"></script><script>
(async()=>{const go=new Go();go.argv=['n12.test','-test.v','-test.run=^(TestN12ActualGuestRender(Program)?|TestN13ActualNativeWindowRender|TestN14ActualEGLSession|TestN15ActualGLLimits|TestN15ActualIndexedRender|TestN154ActualRenderTarget|TestN15ActualTextureTransfers|TestN15ActualPackedTextureTransfers|TestN15ActualReadback|TestN15ActualWebGLIdentitySwizzle|TestN156TextureTransferBounds|TestN156PackedTextureBounds|TestN15ActualQueryObjects|TestN15ActualUniforms|TestN15ActualWebGLUniformLifetime|TestN15ActualVertexValues|TestN15ActualSyncObjects|TestN15ActualRasterState|TestN15ActualRenderbuffers)$'];go.exit=code=>{window.n12Exit=code};globalThis.apkcN12Fixture=new Uint8Array(await (await fetch('librenderprobe.so')).arrayBuffer());const wasm=await WebAssembly.instantiateStreaming(fetch('n12.test.wasm'),go.importObject);await go.run(wasm.instance)})().catch(e=>{console.error(String(e));window.n12Exit=255});
</script>''')
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),functools.partial(http.server.SimpleHTTPRequestHandler,directory=root))
threading.Thread(target=server.serve_forever,daemon=True).start(); logs=[]
try:
 with sync_playwright() as p:
  browser=p.chromium.launch(executable_path=os.environ.get('APKC_CHROMIUM') or None,headless=True,args=['--no-sandbox','--use-angle=swiftshader','--enable-unsafe-swiftshader','--disable-dev-shm-usage'])
  page=browser.new_page();page.on('console',lambda msg:logs.append(msg.text));page.on('pageerror',lambda err:logs.append('PAGE ERROR '+str(err)))
  page.goto(f'http://127.0.0.1:{server.server_port}/');page.wait_for_function('window.n12Exit !== undefined',timeout=120000)
  code=page.evaluate('window.n12Exit');browser.close();print('\n'.join(logs));assert code==0 and any('N12 real guest frame 8x6 sequence=1 red=12 blue=36' in x for x in logs) and any('N12 programmable guest frame 8x6 sequence=1 green=24 blue=24' in x for x in logs) and any('N13 actual native window lifecycle: 48+54 exact pixels' in x for x in logs) and any('N14 real EGL lifecycle: 48 pixels' in x for x in logs) and any('N15 actual GL limits:' in x for x in logs) and any('N15 actual indexed rendering:' in x for x in logs) and any('N154 actual FBO:' in x for x in logs) and any('N156 texture transfers:' in x for x in logs) and any('N156 packed RGB10_A2:' in x for x in logs) and any('N156 real readback:' in x for x in logs) and any('N156 WebGL2 identity swizzle' in x for x in logs) and any('N156 query objects:' in x for x in logs) and any('N156 uniforms:' in x for x in logs) and any('N156 WebGL2 uniform lifetime:' in x for x in logs) and any('N156 UBO:' in x for x in logs) and any('N156 vertex values:' in x for x in logs) and any('N156 GPU sync:' in x for x in logs) and any('N156 raster:' in x for x in logs) and any('N156 renderbuffers:' in x for x in logs), (code,logs)
finally:
 (out/'n12-webgl.log').write_text('\n'.join(logs)+'\n');server.shutdown()
