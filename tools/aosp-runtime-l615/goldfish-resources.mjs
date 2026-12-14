// SPDX-License-Identifier: Apache-2.0
// Experimental single-config GLES2 backend. Each pipe owns its resources.
// No context is created until an authentic rcCreateContext packet arrives.
// WebGL has no cross-context sharing; reject it rather than fabricate success.
export function createGoldfishResourceSession({createCanvas, present, config=0, maxDimension=1024, maxResources=8}={}) {
  if(typeof createCanvas!=="function"||typeof present!=="function"||
     !Number.isInteger(maxDimension)||maxDimension<1||maxDimension>2048||
     !Number.isInteger(maxResources)||maxResources<1||maxResources>16) throw Error("invalid resource options");
  const contexts=new Map(), surfaces=new Map(), colors=new Map();
  let next=1, current=null, closed=false;
  const alloc=()=>{if(next>0xffffffff)throw Error("handle exhausted");return next++};
  const get=(map,id)=>{const v=map.get(id);if(!v)throw Error("unknown resource "+id);return v};
  const room=map=>map.size<maxResources;
  const dims=(w,h)=>Number.isInteger(w)&&Number.isInteger(h)&&w>0&&h>0&&w<=maxDimension&&h<=maxDimension;
  const glNow=()=>{if(closed||!current)throw Error("no current context");return current.ctx.gl};
  function releaseSurface(s){
    if(s.owner){const g=s.owner.gl;g.deleteFramebuffer(s.fb);g.deleteTexture(s.tex);s.owner=null;s.fb=null;s.tex=null;}
  }
  function attach(s,c){
    if(s.owner===c)return true;
    if(s.owner)return false;
    const g=c.gl, old=g.getParameter(g.FRAMEBUFFER_BINDING), oldTex=g.getParameter(g.TEXTURE_BINDING_2D);
    const fb=g.createFramebuffer(),tex=g.createTexture();
    try{
      if(!fb||!tex)return false;
      g.bindTexture(g.TEXTURE_2D,tex);
      g.texParameteri(g.TEXTURE_2D,g.TEXTURE_MIN_FILTER,g.NEAREST);
      g.texParameteri(g.TEXTURE_2D,g.TEXTURE_MAG_FILTER,g.NEAREST);
      g.texImage2D(g.TEXTURE_2D,0,g.RGBA8,s.w,s.h,0,g.RGBA,g.UNSIGNED_BYTE,null);
      g.bindFramebuffer(g.FRAMEBUFFER,fb);
      g.framebufferTexture2D(g.FRAMEBUFFER,g.COLOR_ATTACHMENT0,g.TEXTURE_2D,tex,0);
      if(g.checkFramebufferStatus(g.FRAMEBUFFER)!==g.FRAMEBUFFER_COMPLETE)return false;
      s.owner=c;s.fb=fb;s.tex=tex;return true;
    }finally{
      g.bindFramebuffer(g.FRAMEBUFFER,old);g.bindTexture(g.TEXTURE_2D,oldTex);
      if(!s.owner){g.deleteFramebuffer(fb);g.deleteTexture(tex)}
    }
  }
  function dropColor(id){
    const b=get(colors,id);
    if(--b.refs===0&&!Array.from(surfaces.values()).some(s=>s.color===id))colors.delete(id);
  }
  function detachColor(s){
    const id=s.color;s.color=0;
    if(id){const b=get(colors,id);if(b.refs===0&&!Array.from(surfaces.values()).some(x=>x.color===id))colors.delete(id)}
  }
  const sink={
    rcCreateContext(cfg,share,version){
      if(closed||cfg!==config||share!==0||version!==2||!room(contexts))return 0;
      const canvas=createCanvas();const gl=canvas?.getContext("webgl2",{alpha:true,depth:false,stencil:false,antialias:false,preserveDrawingBuffer:true});
      if(!gl||gl.isContextLost())return 0;
      const id=alloc();contexts.set(id,{gl});return id;
    },
    rcDestroyContext(id){
      const c=get(contexts,id);if(current?.ctx===c)throw Error("destroy current context unsupported");
      for(const s of surfaces.values())if(s.owner===c)releaseSurface(s);
      c.gl.getExtension("WEBGL_lose_context")?.loseContext();contexts.delete(id);
    },
    rcCreateWindowSurface(cfg,w,h){
      if(cfg!==config||!dims(w,h)||!room(surfaces))return 0;
      const id=alloc();surfaces.set(id,{w,h,owner:null,fb:null,tex:null,color:0});return id;
    },
    rcDestroyWindowSurface(id){
      const s=get(surfaces,id);if(current?.surface===s)throw Error("destroy current surface unsupported");
      detachColor(s);releaseSurface(s);surfaces.delete(id);
    },
    rcCreateColorBuffer(w,h,format){
      if(!dims(w,h)||format!==0x1908||!room(colors))return 0;
      const id=alloc();colors.set(id,{w,h,refs:1,pixels:new Uint8Array(w*h*4),ready:false});return id;
    },
    rcOpenColorBuffer(id){const b=get(colors,id);if(b.refs>=0xffffffff)throw Error("reference overflow");b.refs++},
    rcCloseColorBuffer(id){if(get(colors,id).refs===0)throw Error("unbalanced close");dropColor(id)},
    rcSetWindowColorBuffer(sid,bid){
      const s=get(surfaces,sid),b=get(colors,bid);
      if(b.refs===0||s.w!==b.w||s.h!==b.h)throw Error("incompatible color buffer");
      if(s.color!==bid){detachColor(s);s.color=bid}
    },
    rcMakeCurrent(cid,draw,read){
      if(cid===0&&draw===0&&read===0){if(current)current.ctx.gl.bindFramebuffer(current.ctx.gl.FRAMEBUFFER,null);current=null;return 1}
      if(!cid||!draw||draw!==read||!contexts.has(cid)||!surfaces.has(draw))return 0;
      const c=contexts.get(cid),s=surfaces.get(draw);
      if(c.gl.isContextLost()||!attach(s,c))return 0;
      c.gl.bindFramebuffer(c.gl.FRAMEBUFFER,s.fb);current={ctx:c,surface:s};return 1;
    },
    rcFlushWindowColorBuffer(id){
      const s=get(surfaces,id);
      if(current?.surface!==s||!s.color)return 0xffffffff;
      const b=get(colors,s.color),g=glNow();
      if(g.isContextLost()||g.getParameter(g.FRAMEBUFFER_BINDING)!==s.fb)return 0xffffffff;
      g.readPixels(0,0,s.w,s.h,g.RGBA,g.UNSIGNED_BYTE,b.pixels);
      if(g.getError()!==g.NO_ERROR)return 0xffffffff;
      b.ready=true;return 0;
    },
    rcFBPost(id){const b=get(colors,id);if(!b.ready)throw Error("unflushed color buffer");present({width:b.w,height:b.h,pixels:b.pixels.slice()})},
    clearColor(...a){glNow().clearColor(...a)},
    clear(...a){glNow().clear(...a)},
    viewport(...a){glNow().viewport(...a)},
    getError(){return glNow().getError()}
  };
  return {sink,close(){if(closed)return;closed=true;current=null;
    for(const s of surfaces.values())releaseSurface(s);
    for(const c of contexts.values())c.gl.getExtension("WEBGL_lose_context")?.loseContext();
    surfaces.clear();contexts.clear();colors.clear();
  }};
}
