#!/usr/bin/env python3
"""Real browser pixel witness for explicit Paint.Style and old model fallback."""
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
JS="""async()=>{
 const {pintarModelo}=await import('/vista-previa.js');const canvas=document.querySelector('canvas'),ctx=canvas.getContext('2d'),stroke=ctx.stroke.bind(ctx);let hairline=null;
 ctx.stroke=function(...a){if(this.strokeStyle==='#22ee44')hairline=this.lineWidth*this.getTransform().a;return stroke(...a)};
 const root={x:0,y:0,ancho:360,alto:640};const ops=[
  {operacion:'color',color:'#102030'},
  {operacion:'rectangulo',color:'#cc1933',estilo:'FILL',grosor:12,x1:0,y1:20,x2:40,y2:60},
  {operacion:'circulo',color:'#22ee44',estilo:'STROKE',grosor:0,x1:75,y1:40,radio:20},
  {operacion:'circulo',color:'#804080e0',estilo:'FILL_AND_STROKE',grosor:12,x1:135,y1:40,radio:20},
  {operacion:'rectangulo',color:'#aabb11',estilo:'FILL',grosor:12,x1:170,y1:20,x2:210,y2:60},
 ];
 const measure=(operations)=>{pintarModelo(canvas,{pantalla:root,raiz:{tipo:'FrameLayout',rect:root,hijos:[{tipo:'p.q.Lienzo',id:'id/lienzo',rect:root,dibujo:{operaciones:operations}}]}},{ancho:360,alto:640});const d=canvas.width/360;const pixel=(x,y)=>Array.from(ctx.getImageData(Math.floor(x*d),Math.floor(y*d),1,1).data);const edge=[];for(let x=Math.floor(95*d)-3;x<=Math.floor(95*d)+3;x++)edge.push(Array.from(ctx.getImageData(x,Math.floor(40*d),1,1).data));return {hairline,edge,fill:pixel(20,40),outside:pixel(43,40),hollow:pixel(75,40),center:pixel(135,40),inner:pixel(153,40),outer:pixel(158,40),beyond:pixel(165,40),fillAgain:pixel(190,40)}};
 const explicit=measure(ops);const legacy=measure(ops.map(({estilo,...o})=>o));return {explicit,legacy};
}"""
with sync_playwright() as p:
 b=getattr(p,a.browser).launch(headless=True)
 try:
  for dpr in (1,2):
   ctx=b.new_context(viewport={"width":400,"height":720},device_scale_factor=dpr);pg=ctx.new_page();pg.goto(url)
   data=pg.evaluate(JS);print("dpr",dpr,json.dumps(data),flush=True)
   r=data["explicit"];l=data["legacy"];bg=[16,32,48,255];blend=[40,80,136,255]
   assert r["fill"]==[204,25,51,255] and r["outside"]==r["hollow"]==r["beyond"]==bg
   assert r["hairline"]==1 and any(x[1]>32 for x in r["edge"])
   assert r["center"]==r["inner"]==r["outer"]==blend and r["fillAgain"]==[170,187,17,255]
   assert l["fill"]==bg and l["hollow"]==[34,238,68,255] # preserve the old convention for absent Style
   ctx.close()
 finally:b.close();s.shutdown()
print("QUALIFIED Paint Style and legacy pixels at DPR 1/2",flush=True)
