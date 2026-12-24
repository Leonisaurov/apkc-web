// SPDX-License-Identifier: Apache-2.0
// Experimental single-config GLES2 backend. Each pipe owns its resources.
// No context is created until an authentic rcCreateContext packet arrives.
// WebGL has no cross-context sharing; reject it rather than fabricate success.
export function createGoldfishResourceSession({createCanvas, present, config=0, maxDimension=1024, maxResources=8, diagnosticEGLVersion=null, diagnosticWindow=false, diagnosticNativeImage=false}={}) {
  if(typeof createCanvas!=="function"||typeof present!=="function"||
     !Number.isInteger(maxDimension)||maxDimension<1||maxDimension>2048||
     !Number.isInteger(maxResources)||maxResources<1||maxResources>16) throw Error("invalid resource options");
  // These values describe the only implemented FBO format, not the SDK's
  // advertised configurations. No native window, depth, stencil, sharing,
  // multisampling, texture binding, or EGL conformance is claimed.
  if(config!==0 || (diagnosticEGLVersion!==null && (diagnosticEGLVersion[0]!==1||diagnosticEGLVersion[1]!==3)))throw Error("unsupported diagnostic profile");
  const attrs=new Map([
    [0x3020,32],[0x3021,8],[0x3022,8],[0x3023,8],[0x3024,8],
    [0x3025,0],[0x3026,0],[0x3027,0x3051],[0x3028,1],[0x3029,0],
    [0x302a,maxDimension],[0x302b,maxDimension*maxDimension],[0x302c,maxDimension],
    [0x302d,0],[0x302e,1],[0x302f,0x3038],[0x3031,0],[0x3032,0],
    [0x3033,diagnosticWindow===true?5:1],[0x3034,0x3038],[0x3035,0],[0x3036,0],[0x3037,0],
    [0x3039,0],[0x303a,0],[0x303b,0],[0x303c,0],[0x303d,0],
    [0x303e,0],[0x303f,0x308e],[0x3040,4],[0x3042,0]
  ]);
  const minimum=new Set([0x3020,0x3021,0x3022,0x3023,0x3024,0x3025,0x3026,0x3029,0x3031,0x3032,0x303d]);
  const masks=new Set([0x3033,0x3040,0x3042]);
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
  function collectColor(id){
    const b=get(colors,id);
    if(b.refs===0&&b.imageRefs===0&&!Array.from(surfaces.values()).some(s=>s.color===id))colors.delete(id);
  }
  function dropColor(id){const b=get(colors,id);--b.refs;collectColor(id)}
  function detachImage(c,tex){
    const image=c.images.get(tex);if(!image)return;
    c.images.delete(tex);const b=get(colors,image.id);
    if(b.imageRefs<1)throw Error("unbalanced image reference");
    --b.imageRefs;collectColor(image.id);
  }
  function syncImage(c,tex,image){
    const b=get(colors,image.id),g=c.gl;
    if(!b.ready)throw Error("uninitialized native image");
    if(image.generation===b.generation)return;
    const prior=g.getParameter(g.TEXTURE_BINDING_2D),align=g.getParameter(g.UNPACK_ALIGNMENT);
    try{
      g.bindTexture(g.TEXTURE_2D,tex);g.pixelStorei(g.UNPACK_ALIGNMENT,4);
      if(image.generation<0)g.texImage2D(g.TEXTURE_2D,0,g.RGBA8,b.w,b.h,0,g.RGBA,g.UNSIGNED_BYTE,b.pixels);
      else g.texSubImage2D(g.TEXTURE_2D,0,0,0,b.w,b.h,g.RGBA,g.UNSIGNED_BYTE,b.pixels);
      image.generation=b.generation;
    }finally{g.pixelStorei(g.UNPACK_ALIGNMENT,align);g.bindTexture(g.TEXTURE_2D,prior)}
  }
  function refreshImages(){
    const c=current.ctx;
    for(const [tex,image] of c.images){
      if(current.surface.color===image.id)throw Error("native image aliases draw surface");
      syncImage(c,tex,image);
    }
  }
  function assertWritableTexture(){
    const g=glNow();
    if(current.ctx.images.has(g.getParameter(g.TEXTURE_BINDING_2D)))throw Error("native image writes not supported");
  }
  function detachColor(s){
    const id=s.color;s.color=0;
    if(id)collectColor(id)
  }
  const obj=(kind,id)=>{glNow();return get(current.ctx[kind],id)};
  function createObj(kind,create,...a){
    const g=glNow(),m=current.ctx[kind];if(m.size>=128)throw Error("object limit");
    const o=g[create](...a);if(!o)return 0;const id=alloc();m.set(id,o);return id;
  }
  function dropObj(kind,del,id){
    const g=glNow(),m=current.ctx[kind];if(m.has(id)){g[del](m.get(id));m.delete(id)}
  }
  function parameter(value){if(typeof value==="boolean")return +value;if(Number.isInteger(value))return value;throw Error("unsupported parameter result")}
  function uniform(id){
    const g=glNow();if(id===-1)return null;
    const r=get(current.ctx.uniforms,id);
    if(r.program!==g.getParameter(g.CURRENT_PROGRAM))throw Error("uniform belongs to another program");
    return r.location;
  }
  function colorRect(id,x,y,w,h){
    if(closed)throw Error("closed resource session");
    const b=get(colors,id);
    if(b.refs===0||x<0||y<0||w<1||h<1||x+w>b.w||y+h>b.h)throw Error("invalid color buffer region");
    return b;
  }
  const sink={
    rcGetRendererVersion(){return 1},
    // This is an explicit lab negotiation target, never enabled by default.
    rcGetEGLVersion(){return diagnosticEGLVersion?[1,3,1]:[0,0,0]},
    rcQueryEGLString(name){
      if(name===0x3053)return "APKC experimental WebGL2";
      if(name===0x3055)return "";
      if(name===0x3054)return diagnosticEGLVersion?"1.3 APKC experimental":null;
      return null;
    },
    rcGetNumConfigs(){return [attrs.size,1]},
    rcGetConfigs(n){
      const packed=[...attrs.keys(),...attrs.values()],out=new Array(n/4).fill(0);
      if(n<packed.length*4)return [...out,-packed.length*4];
      out.splice(0,packed.length,...packed);return [...out,1];
    },
    rcChooseConfig(words,count,outBytes){
      const out=new Array(outBytes/4).fill(0),fail=()=>[...out,-0x3004];
      const wanted=new Map([[0x3033,4],[0x3040,1],[0x303f,0x308e]]);
      if(words.length){
        if(words.length%2!==1||words.at(-1)!==0x3038)return fail();
        for(let i=0;i<words.length-1;i+=2){
          if(!attrs.has(words[i])||words[i]===0x3038)return fail();
          wanted.set(words[i],words[i+1]);
        }
      }
      for(const [key,v] of wanted){
        if(v===0xffffffff)continue;
        const actual=attrs.get(key);
        if(minimum.has(key)?actual<v:masks.has(key)?(actual&v)!==v:actual!==v)return [...out,0];
      }
      // The serialized EGLConfig is the zero-based row index, not EGL_CONFIG_ID.
      // Count-only query does not return a handle.
      if(out.length&&count>0)out[0]=config;
      return [...out,out.length&&count===0?0:1];
    },
    rcCreateContext(cfg,share,version){
      if(closed||cfg!==config||share!==0||version!==2||!room(contexts))return 0;
      const canvas=createCanvas();const gl=canvas?.getContext("webgl2",{alpha:true,depth:false,stencil:false,antialias:false,preserveDrawingBuffer:true});
      if(!gl||gl.isContextLost())return 0;
      const id=alloc();contexts.set(id,{gl,shaders:new Map(),programs:new Map(),buffers:new Map(),textures:new Map(),uniforms:new Map(),clientArrays:new Map(),images:new Map()});return id;
    },
    rcDestroyContext(id){
      const c=get(contexts,id);if(current?.ctx===c)throw Error("destroy current context unsupported");
      for(const s of surfaces.values())if(s.owner===c)releaseSurface(s);
      for(const tex of c.images.keys())detachImage(c,tex);
      for(const buffer of c.clientArrays.values())c.gl.deleteBuffer(buffer);
      c.clientArrays.clear();c.gl.getExtension("WEBGL_lose_context")?.loseContext();contexts.delete(id);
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
      const id=alloc();colors.set(id,{w,h,refs:1,imageRefs:0,generation:0,pixels:new Uint8Array(w*h*4),ready:false});return id;
    },
    rcOpenColorBuffer(id){const b=get(colors,id);if(b.refs>=0xffffffff)throw Error("reference overflow");b.refs++},
    rcOpenColorBuffer2(id){sink.rcOpenColorBuffer(id);return 0},
    rcColorBufferCacheFlush(id,postCount,forRead){
      const b=get(colors,id);if(!b.refs||forRead>1)return 0xffffffff;
      // CPU and GPU writes are synchronous in this single-session backend.
      // No asynchronous producer or cross-process cache semantics claimed.
      return 0;
    },
    rcReadColorBuffer(id,x,y,w,h){
      const b=colorRect(id,x,y,w,h),out=new Uint8Array(w*h*4);
      for(let j=0;j<h;j++)out.set(b.pixels.subarray(((y+j)*b.w+x)*4,((y+j)*b.w+x+w)*4),j*w*4);
      return out;
    },
    rcUpdateColorBuffer(id,x,y,w,h,data){
      if(!(data instanceof Uint8Array)||data.length!==w*h*4)throw Error("invalid color buffer bytes");
      // Oreo gralloc_unlock emits a zero-area update after a read-only lock.
      if(w===0||h===0){
        if(closed)throw Error("closed resource session");
        const b=get(colors,id);
        if(!b.refs||x<0||y<0||w<0||h<0||x+w>b.w||y+h>b.h)throw Error("invalid empty color buffer region");
        return 0;
      }
      const b=colorRect(id,x,y,w,h);
      for(let j=0;j<h;j++)b.pixels.set(data.subarray(j*w*4,(j+1)*w*4),((y+j)*b.w+x)*4);
      b.ready=true;++b.generation;return 0;
    },
    rcCloseColorBuffer(id){if(get(colors,id).refs===0)throw Error("unbalanced close");dropColor(id)},
    rcSetWindowColorBuffer(sid,bid){
      const s=get(surfaces,sid),b=get(colors,bid);
      if(b.refs===0)throw Error("incompatible color buffer");
      if(s.w!==b.w||s.h!==b.h){
        if(!diagnosticWindow)throw Error("incompatible color buffer");
        // Allocate replacement storage first; preserve context state and
        // the old surface if attachment fails. New dimensions are taken
        // from the source driver's newly dequeued color buffer.
        const replacement={w:b.w,h:b.h,owner:null,fb:null,tex:null};
        if(s.owner){
          if(!attach(replacement,s.owner))throw Error("window resize framebuffer allocation failed");
          if(current?.surface===s)s.owner.gl.bindFramebuffer(s.owner.gl.FRAMEBUFFER,replacement.fb);
          releaseSurface(s);
          s.owner=replacement.owner;s.fb=replacement.fb;s.tex=replacement.tex;
        }
        s.w=b.w;s.h=b.h;
      }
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
      b.ready=true;++b.generation;return 0;
    },
    // rcBindTexture is the source Goldfish native EGLImage import path.
    // WebGL cannot alias external guest storage: this bounded diagnostic
    // backend keeps a reference and refreshes synchronized CPU copies at draw.
    // No cross-process, async fence, GPU zero-copy or write-back claim.
    rcBindTexture(id){
      if(!diagnosticNativeImage)throw Error("native image capability disabled");
      const g=glNow(),c=current.ctx,b=get(colors,id),tex=g.getParameter(g.TEXTURE_BINDING_2D);
      if(!tex||!Array.from(c.textures.values()).includes(tex)||!b.refs||!b.ready||current.surface.color===id)throw Error("invalid native image bind");
      const old=c.images.get(tex);
      if(old?.id===id){syncImage(c,tex,old);return}
      const image={id,generation:-1};
      syncImage(c,tex,image);
      ++b.imageRefs;detachImage(c,tex);c.images.set(tex,image);
    },
    rcFBPost(id){const b=get(colors,id);if(!b.ready)throw Error("unflushed color buffer");present({width:b.w,height:b.h,pixels:b.pixels.slice()})},
    createShader(type){return createObj("shaders","createShader",type)},
    shaderString(id,source){glNow().shaderSource(obj("shaders",id),source)},
    compileShader(id){glNow().compileShader(obj("shaders",id))},
    getShaderiv(id,pname){
      const g=glNow(),o=obj("shaders",id);
      if(pname===0x8b84)return new TextEncoder().encode(g.getShaderInfoLog(o)||"").length+1;
      if(pname===0x8b88)return new TextEncoder().encode(g.getShaderSource(o)||"").length+1;
      return parameter(g.getShaderParameter(o,pname));
    },
    createProgram(){return createObj("programs","createProgram")},
    attachShader(p,s){
      // A failed original shader is returned as name 0 by Program::buildShader.
      // WebGL reports the invalid attachment through its actual GL error state.
      glNow().attachShader(obj("programs",p),s?obj("shaders",s):null);
    },
    detachShader(p,s){glNow().detachShader(obj("programs",p),s?obj("shaders",s):null)},
    getProgramInfoLog(p){return glNow().getProgramInfoLog(obj("programs",p))||""},
    getShaderInfoLog(s){return glNow().getShaderInfoLog(obj("shaders",s))||""},
    bindAttribLocation(p,i,n){glNow().bindAttribLocation(obj("programs",p),i,n)},
    linkProgram(p){
      const g=glNow(),program=obj("programs",p);
      for(const [id,r] of current.ctx.uniforms)if(r.program===program)current.ctx.uniforms.delete(id);
      g.linkProgram(program);
    },
    getProgramiv(p,n){
      const g=glNow(),o=obj("programs",p);
      if(n===0x8b84)return new TextEncoder().encode(g.getProgramInfoLog(o)||"").length+1;
      if(n===0x8b87||n===0x8b8a){
        const uniform=n===0x8b87,count=g.getProgramParameter(o,uniform?g.ACTIVE_UNIFORMS:g.ACTIVE_ATTRIBUTES);let max=0;
        for(let i=0;i<count;i++){const a=uniform?g.getActiveUniform(o,i):g.getActiveAttrib(o,i);max=Math.max(max,new TextEncoder().encode(a.name).length+1)}
        return max;
      }
      return parameter(g.getProgramParameter(o,n));
    },
    getActiveAttrib(p,i){return glNow().getActiveAttrib(obj("programs",p),i)},
    getActiveUniform(p,i){return glNow().getActiveUniform(obj("programs",p),i)},
    getAttribLocation(p,n){return glNow().getAttribLocation(obj("programs",p),n)},
    useProgram(p){glNow().useProgram(p?obj("programs",p):null)},
    deleteProgram(p){
      glNow();const program=current.ctx.programs.get(p);
      if(program)for(const [id,r] of current.ctx.uniforms)if(r.program===program)current.ctx.uniforms.delete(id);
      dropObj("programs","deleteProgram",p);
    },
    deleteShader(s){dropObj("shaders","deleteShader",s)},
    genBuffers(n){
      glNow();if(current.ctx.buffers.size+n>128)throw Error("buffer object limit");
      return Array.from({length:n},()=>createObj("buffers","createBuffer"));
    },
    bindBuffer(t,b){glNow().bindBuffer(t,b?obj("buffers",b):null)},
    bufferData(t,size,data,usage){glNow().bufferData(t,data??size,usage)},
    deleteBuffers(ids){for(const id of ids)dropObj("buffers","deleteBuffer",id)},
    vertexAttribPointerData(i,n,t,norm,data){
      const g=glNow(),m=current.ctx.clientArrays;
      if(i>=Math.min(16,g.getParameter(g.MAX_VERTEX_ATTRIBS)))throw Error("client array index");
      let buffer=m.get(i);
      if(!buffer){buffer=g.createBuffer();if(!buffer)throw Error("client array allocation");m.set(i,buffer)}
      const prior=g.getParameter(g.ARRAY_BUFFER_BINDING);
      try{
        g.bindBuffer(g.ARRAY_BUFFER,buffer);
        g.bufferData(g.ARRAY_BUFFER,data,g.STREAM_DRAW);
        g.vertexAttribPointer(i,n,t,norm,0,0);
      }finally{g.bindBuffer(g.ARRAY_BUFFER,prior)}
    },
    vertexAttribPointerOffset(i,n,t,norm,stride,off){glNow().vertexAttribPointer(i,n,t,norm,stride,off)},
    enableVertexAttribArray(i){glNow().enableVertexAttribArray(i)},
    disableVertexAttribArray(i){glNow().disableVertexAttribArray(i)},
    drawArrays(m,f,n){glNow();refreshImages();glNow().drawArrays(m,f|0,n|0)},
    getIntegerv(p){const g=glNow(),a=g.getParameter(p);return ArrayBuffer.isView(a)||Array.isArray(a)?Array.from(a,parameter):[parameter(a)]},
    activeTexture(unit){glNow().activeTexture(unit)},
    genTextures(n){
      glNow();if(current.ctx.textures.size+n>128)throw Error("texture object limit");
      return Array.from({length:n},()=>createObj("textures","createTexture"));
    },
    deleteTextures(ids){for(const id of ids){glNow();const tex=current.ctx.textures.get(id);if(tex)detachImage(current.ctx,tex);dropObj("textures","deleteTexture",id)}},
    bindTexture(t,id){if(t!==0x0de1)throw Error("unsupported texture target");glNow().bindTexture(t,id?obj("textures",id):null)},
    texParameteri(t,p,v){if(t!==0x0de1)throw Error("unsupported texture target");glNow().texParameteri(t,p,v|0)},
    pixelStorei(p,v){
      if(![0x0cf5,0x0d05].includes(p)||![1,2,4].includes(v))throw Error("unsupported pixel store alignment");
      glNow().pixelStorei(p,v);
    },
    texImage2D(...args){
      assertWritableTexture();
      const [target,level,internal,w,h,border,format,type,bytes]=args;
      if(type===0x8363){
        const g=glNow(),alignment=g.getParameter(g.UNPACK_ALIGNMENT);
        const padded=Math.ceil(2/alignment)*alignment;
        if(internal!==0x1907||format!==0x1907||w!==1||h!==1||bytes&&bytes.length!==padded)throw Error("unsupported packed RGB texture");
        // Source encoder sends the entire aligned row including padding.
        // The padding is not a texel; only consume the two actual data bytes.
        const packed=bytes?new Uint16Array([new DataView(bytes.buffer,bytes.byteOffset,2).getUint16(0,true)]):null;
        g.texImage2D(target,level,internal,w,h,border,format,type,packed);
      }else glNow().texImage2D(...args);
    },
    enable(cap){if(cap!==0x0be2&&cap!==0x0c11)throw Error("unsupported capability");glNow().enable(cap)},
    disable(cap){if(cap!==0x0be2&&cap!==0x0c11)throw Error("unsupported capability");glNow().disable(cap)},
    blendFunc(src,dst){glNow().blendFunc(src,dst)},
    scissor(x,y,w,h){glNow().scissor(x,y,w,h)},
    uniform1f(id,x){glNow().uniform1f(uniform(id),x)},
    uniform4fv(id,v){glNow().uniform4fv(uniform(id),v)},
    texSubImage2D(...args){assertWritableTexture();glNow().texSubImage2D(...args)},
    getUniformLocation(p,name){
      const g=glNow(),program=obj("programs",p),m=current.ctx.uniforms;
      for(const [id,r] of m)if(r.program===program&&r.name===name)return id;
      const location=g.getUniformLocation(program,name);if(location===null)return -1;
      if(m.size>=256)throw Error("uniform location limit");const id=alloc();m.set(id,{program,name,location});return id;
    },
    uniform1i(id,v){glNow().uniform1i(uniform(id),v)},
    uniform4f(id,...v){glNow().uniform4f(uniform(id),...v)},
    uniformMatrix4fv(id,v){glNow().uniformMatrix4fv(uniform(id),false,v)},
    drawElementsOffset(m,n,t,o){
      if(n>65536||![0x1401,0x1403].includes(t)||o>32768)throw Error("unsupported indexed draw");
      glNow();refreshImages();glNow().drawElements(m,n,t,o);
    },
    finish(){glNow().finish()},
    flush(){glNow().flush()},
    finishRoundTrip(){glNow().finish();return 0},
    clearColor(...a){glNow().clearColor(...a)},
    clear(...a){glNow().clear(...a)},
    viewport(...a){glNow().viewport(...a)},
    getError(){return glNow().getError()},
    readPixels(x,y,w,h){const g=glNow(),s=current.surface;if(x<0||y<0||x+w>s.w||y+h>s.h)throw Error("pixel read outside surface");const data=new Uint8Array(w*h*4);g.readPixels(x,y,w,h,g.RGBA,g.UNSIGNED_BYTE,data);return data;}
  };
  return {sink,close(){if(closed)return;closed=true;current=null;
    for(const s of surfaces.values())releaseSurface(s);
    for(const c of contexts.values())c.gl.getExtension("WEBGL_lose_context")?.loseContext();
    surfaces.clear();contexts.clear();colors.clear();
  }};
}
