// SPDX-License-Identifier: Apache-2.0
// Narrow host-side Goldfish command decoder, for APKC diagnostic integration.
// Opcode values are from the captured upstream Oreo generated encoders.
// Protocol v1 checksum is reverseBits32(packet length without trailer) and
// sequence number (NOT a content integrity checksum). See AOSP
// shared/OpenglCodecCommon/ChecksumCalculator.cpp, commit e877c8a2...
// This intentionally implements only the listed commands. Unsupported commands
// fail closed. It is not a full Goldfish host renderer or a guest pipe device.
const commands = new Map([
  [0x401, ["clearColor", 16, "f"]],
  [0x42d, ["clear", 4, "u"]],
  [0x48e, ["viewport", 16, "i"]],
  [0x810, ["clearColor", 16, "f"]],
  [0x80f, ["clear", 4, "u"]],
  [0x88d, ["viewport", 16, "i"]],
  // GLES2 geometry subset, exact generated gl2_enc.cpp layout.
  [2049, ["attachShader", 8, "u"]],
  [2050, ["bindAttribLocation", -2, "raw"]],
  [2051, ["bindBuffer", 8, "u"]],
  [2060, ["bufferData", -2, "raw"]],
  [2068, ["compileShader", 4, "u"]],
  [2073, ["createProgram", 0, "q"]],
  [2074, ["createShader", 4, "q"]],
  [2076, ["deleteBuffers", -2, "raw"]],
  [2078, ["deleteProgram", 4, "u"]],
  [2080, ["deleteShader", 4, "u"]],
  [2087, ["disableVertexAttribArray", 4, "u"]],
  [2088, ["drawArrays", 12, "u"]],
  [2091, ["enableVertexAttribArray", 4, "u"]],
  [2092, ["finish",0,"u"]],
  [2093, ["flush",0,"u"]],
  [2255, ["finishRoundTrip",0,"q"]],
  [2097, ["genBuffers", 8, "raw"]],
  [2102, ["getActiveAttrib", 28, "raw"]],
  [2103, ["getActiveUniform", 28, "raw"]],
  [2105, ["getAttribLocation", -2, "raw"]],
  [2111, ["getIntegerv", 8, "raw"]],
  [2112, ["getProgramiv", 12, "raw"]],
  [2115, ["getShaderiv", 12, "raw"]],
  [2137, ["linkProgram", 4, "u"]],
  [2178, ["useProgram", 4, "u"]],
  [2249, ["vertexAttribPointerData",-2,"raw"]],
  [2250, ["vertexAttribPointerOffset", 21, "raw"]],
  [2085, ["detachShader",8,"u"]],
  [2113, ["getProgramInfoLog",16,"raw"]],
  [2116, ["getShaderInfoLog",16,"raw"]],
  [2254, ["shaderString", -2, "raw"]],
  // Source GLES2 indexed draw, texture upload and uniform subset.
  [2048, ["activeTexture",4,"u"]],
  [2054, ["bindTexture",8,"u"]],
  [2058, ["blendFunc",8,"u"]],
  [2086, ["disable",4,"u"]],
  [2090, ["enable",4,"u"]],
  [2144, ["scissor",16,"i"]],
  [2159, ["uniform1f",8,"raw"]],
  [2172, ["uniform4fv",-2,"raw"]],
  [2081, ["deleteTextures",-2,"raw"]],
  [2101, ["genTextures",8,"raw"]],
  [2124, ["getUniformLocation",-2,"raw"]],
  [2138, ["pixelStorei",8,"u"]],
  [2153, ["texImage2D",-2,"raw"]],
  [2156, ["texParameteri",12,"u"]],
  [2158, ["texSubImage2D",-2,"raw"]],
  [2161, ["uniform1i",8,"i"]],
  [2171, ["uniform4f",20,"raw"]],
  [2177, ["uniformMatrix4fv",-2,"raw"]],
  [2251, ["drawElementsOffset",16,"u"]],
  [2140, ["readPixels", 28, "pixels"]], // generated GLES2 glReadPixels
  [0x83c, ["getError", 0, "q"]], // verified OP_glGetError, upstream generated gl2_enc.cpp
  [10000, ["rcGetRendererVersion", 0, "rcu"]],
  [10001, ["rcGetEGLVersion", 8, "rcmulti"]],
  [10002, ["rcQueryEGLString", 12, "rcmulti"]],
  [10004, ["rcGetNumConfigs", 4, "rcmulti"]],
  [10005, ["rcGetConfigs", 8, "rcmulti"]],
  [10006, ["rcChooseConfig", -1, "rcmulti"]],
  [10008, ["rcCreateContext",12,"rcu"]],
  [10009, ["rcDestroyContext",4,"u"]],
  [10010, ["rcCreateWindowSurface",12,"rcu"]],
  [10011, ["rcDestroyWindowSurface",4,"u"]],
  [10012, ["rcCreateColorBuffer",12,"rcu"]],
  [10013, ["rcOpenColorBuffer",4,"u"]],
  [10014, ["rcCloseColorBuffer",4,"u"]],
  [10015, ["rcSetWindowColorBuffer",8,"u"]],
  [10016, ["rcFlushWindowColorBuffer",4,"rcu"]],
  [10017, ["rcMakeCurrent",12,"rcu"]],
  [10018, ["rcFBPost",4,"u"]],
  [10020, ["rcBindTexture",4,"u"]],
  [10022, ["rcColorBufferCacheFlush",12,"rcu"]],
  [10023, ["rcReadColorBuffer",32,"raw"]],
  [10024, ["rcUpdateColorBuffer",-2,"raw"]],
  [10025, ["rcOpenColorBuffer2",4,"rcu"]],
  [10003, ["rcGetGLString", 12, "rcstr"]],
  [10028, ["rcSelectChecksumHelper", 8, "rcselect"]],
  [10033, ["rcSetPuid", 8, "u"]], // generated uint64_t, low and high words
]);
export function reverseBits32(x) {
  x >>>= 0;
  x = ((x >>> 16) | (x << 16)) >>> 0;
  x = (((x & 0xff00ff00) >>> 8) | ((x & 0x00ff00ff) << 8)) >>> 0;
  x = (((x & 0xf0f0f0f0) >>> 4) | ((x & 0x0f0f0f0f) << 4)) >>> 0;
  x = (((x & 0xcccccccc) >>> 2) | ((x & 0x33333333) << 2)) >>> 0;
  return (((x & 0xaaaaaaaa) >>> 1) | ((x & 0x55555555) << 1)) >>> 0;
}
export class GoldfishWireDecoder {
  #buffer = new Uint8Array(32832);
  #used = 0;
  #size = 0;
  #sequence = 0;
  #replySequence = 0;
  #wireSequence = 0;
  #selected = false;
  #advertised = false;
  #reply;
  #failed = false;
  #finished = false;
  #sink;
  #version;
  #profile;
  constructor({version = 0, profile, sink, reply} = {}) {
    if (![0, 1].includes(version)) throw new Error("unsupported checksum version");
    if (!["gles1", "gles2", "renderControl", "opengles"].includes(profile)) throw new Error("explicit profile required");
    if (!sink || typeof sink !== "object") throw new Error("explicit renderer sink required");
    this.#version = version;
    this.#profile = profile;
    this.#sink = sink;
    if (reply !== undefined && typeof reply !== "function") throw new TypeError("invalid reply sink");
    this.#reply = reply;
  }
  get sequence() { return this.#sequence; }
  get version() { return this.#version; }
  #die(error) { this.#failed = true; throw error instanceof Error ? error : new Error(String(error)); }
  #header() {
    const v = new DataView(this.#buffer.buffer);
    const op = v.getUint32(0, true);
    const size = v.getUint32(4, true);
    const def = commands.get(op);
    const validProfile = this.#profile === "gles1" ? op >= 0x400 && op < 0x800 :
      this.#profile === "gles2" ? op >= 0x800 && op < 0x1000 :
      this.#profile === "opengles" ? (op >= 0x800 && op < 0x1000) || (op >= 10000 && op <= 10006) || op === 10028 || op === 10033 || (op >= 10008 && op <= 10018) || op === 10020 || (op >= 10022 && op <= 10025) : op === 0x2722;
    if (!def || !validProfile) throw new Error("unsupported opcode " + op);
    const trailer = this.#version ? 8 : 0;
    const expected = 8 + def[1] + trailer;
    if (size > this.#buffer.length || (def[1] === -1 ?
        size < 24 + trailer || size > 1056 || (size - trailer) % 4 !== 0 :
        def[1] === -2 ? size < 16 + trailer : size !== expected)) throw new Error("invalid packet length");
    this.#size = size;
  }
  #dispatch() {
    const v = new DataView(this.#buffer.buffer, 0, this.#size);
    const op = v.getUint32(0, true);
    const [wireName, fixedPayload, type] = commands.get(op);
    const name = this.#profile === "renderControl" && op === 10018 ? "postColorBuffer" : wireName;
    const checked = this.#version === 1;
    const payload = fixedPayload < 0 ? this.#size - 8 - (checked ? 8 : 0) : fixedPayload;
    if (this.#version) {
      if (v.getUint32(8 + payload, true) !== reverseBits32(8 + payload) ||
          v.getUint32(12 + payload, true) !== this.#wireSequence) throw new Error("invalid checksum or sequence");
    }
    const args = [];
    for (let i = 8; type!=="raw" && i < 8 + payload; i += 4) {
      args.push(type === "f" ? v.getFloat32(i, true) : type === "i" ? v.getInt32(i, true) : v.getUint32(i, true));
    }
    if(type==="raw"){
      if(typeof this.#sink[name]!=="function")throw Error("unimplemented host command "+name);
      const require=cond=>{if(!cond)throw Error("invalid "+name+" layout")};
      const u=off=>{require(off>=0&&off+4<=payload);return v.getUint32(8+off,true)};
      const i=off=>u(off)|0;
      const bytes=(off,n)=>{require(off>=0&&n>=0&&off+n<=payload);return new Uint8Array(v.buffer,v.byteOffset+8+off,n).slice()};
      const words=a=>{
        require(Array.isArray(a)&&a.every(x=>Number.isInteger(x)&&x>=-0x80000000&&x<=0xffffffff));
        const out=new Uint8Array(a.length*4),d=new DataView(out.buffer);
        a.forEach((x,j)=>d.setUint32(j*4,x>>>0,true));this.#sendReply(out);
      };
      const string=(off,n,terminated)=>{
        require(n>0&&n<=16384);let data=bytes(off,n);
        if(terminated)require(data.at(-1)===0);
        if(data.at(-1)===0)data=data.subarray(0,-1);
        require(!data.includes(0));
        return new TextDecoder("utf-8",{fatal:true}).decode(data);
      };
      if(op===10023||op===10024){
        const [id,x,y,w,h,format,kind,n]=Array.from({length:8},(_,j)=>u(j*4));
        require((op===10024||w>0&&h>0)&&w<=1024&&h<=1024&&format===0x1908&&kind===0x1401&&n===w*h*4&&n<=32768);
        require(payload===32+(op===10024?n:0));
        if(op===10023){
          const data=this.#sink[name](id,x|0,y|0,w,h);
          require(data instanceof Uint8Array&&data.length===n);this.#sendReply(data);
        }else words([this.#sink[name](id,x|0,y|0,w,h,bytes(32,n))]);
      }else if(op===2254){
        const n=u(4);require(n<=16384&&payload===12+n&&u(8+n)===n);
        this.#sink[name](u(0),string(8,n,false));
      }else if(op===2050||op===2105||op===2124){
        const off=op===2050?8:4,n=u(off);require(payload===off+4+n);
        const str=string(off+4,n,true);
        if(op===2050)this.#sink[name](u(0),u(4),str);else words([this.#sink[name](u(0),str)]);
      }else if(op===2060){
        require(payload>=16);const size=u(4),n=u(8);
        require(size<=32768&&payload===16+n&&(n===0||n===size));
        this.#sink[name](u(0),size,n?bytes(12,n):null,u(12+n));
      }else if([2076,2097,2081,2101].includes(op)){
        const deleting=op===2076||op===2081,n=u(0),len=u(4);require(n<=128&&len===n*4&&payload===(deleting?8+len:8));
        if(deleting)this.#sink[name](Array.from({length:n},(_,j)=>u(8+j*4)));
        else {const result=this.#sink[name](n);require(result.length===n);words(result)}
      }else if(op===2153||op===2158){
        require(payload>=36);
        const a=Array.from({length:8},(_,j)=>u(j*4)),n=u(32);
        const w=op===2153?a[3]:a[4],h=op===2153?a[4]:a[5];
        // Existing RGBA8 subset plus the single RGB565 protected
        // texture initialized by the original Oreo GLES20RenderEngine.
        const rgb565=op===2153&&a[2]===0x1907&&a[6]===0x1907&&a[7]===0x8363&&w===1&&h===1;
        require(a[0]===0x0de1&&a[1]===0&&w>0&&h>0&&w*h*4<=32768&&(rgb565||(a[6]===0x1908&&a[7]===0x1401)));
        require(payload===36+n&&((rgb565?[2,4].includes(n):n===w*h*4)||(op===2153&&n===0)));
        if(op===2153)require((rgb565||a[2]===0x1908)&&a[5]===0);
        else require(a[2]<=1024&&a[3]<=1024);
        this.#sink[name](...a,n?bytes(36,n):null);
      }else if(op===2159){
        this.#sink[name](i(0),v.getFloat32(12,true));
      }else if(op===2172){
        const count=u(4),n=u(8);require(count>=1&&count<=16&&n===16*count&&payload===12+n);
        const values=new Float32Array(count*4);
        for(let j=0;j<values.length;j++)values[j]=v.getFloat32(20+j*4,true);
        this.#sink[name](i(0),values);
      }else if(op===2171){
        this.#sink[name](i(0),...Array.from({length:4},(_,j)=>v.getFloat32(12+j*4,true)));
      }else if(op===2177){
        const count=u(4),n=u(9);require(count>=1&&count<=16&&v.getUint8(16)===0&&n===64*count&&payload===13+n);
        const values=new Float32Array(count*16);for(let j=0;j<values.length;j++)values[j]=v.getFloat32(21+j*4,true);
        this.#sink[name](i(0),values);
      }else if(op===2249){
        const index=u(0),size=i(4),type=u(8),norm=v.getUint8(20),stride=i(13),n=u(17);
        require(index<16&&size>=1&&size<=4&&type===0x1406&&norm===0&&stride>=0&&stride<=255&&n>0&&n<=32768&&n%(size*4)===0&&payload===25+n&&u(21+n)===n);
        // glUtilsPackPointerData has already removed the guest stride.
        this.#sink[name](index,size,type,false,bytes(21,n));
      }else if(op===2113||op===2116){
        const [id,cap,l,n]=Array.from({length:4},(_,j)=>u(j*4));
        require(cap<=4096&&(l===0||l===4)&&n===cap);
        const log=new TextEncoder().encode(this.#sink[name](id));
        const copied=Math.min(log.length,Math.max(0,cap-1));
        const out=new Uint8Array(l+n);
        if(l)new DataView(out.buffer).setUint32(0,copied,true);
        if(n)out.set(log.subarray(0,copied),l);
        this.#sendReply(out);
      }else if(op===2250){
        const norm=v.getUint8(20);require(norm<=1);
        this.#sink[name](u(0),i(4),u(8),Boolean(norm),i(13),u(17));
      }else if(op===2112||op===2115){
        require(u(8)===4);words([this.#sink[name](u(0),u(4))]);
      }else if(op===2111){
        const n=u(4);require(n>0&&n<=64&&n%4===0);
        const a=this.#sink[name](u(0));require(a.length===n/4);words(a);
      }else if(op===2102||op===2103){
        const [id,index,cap,l,z,t,n]=Array.from({length:7},(_,j)=>u(j*4));
        require(cap<=4096&&[l,z,t].every(x=>x===0||x===4)&&(n===0||n===cap));
        const info=this.#sink[name](id,index);if(!info)throw Error("invalid active variable index");
        const str=new TextEncoder().encode(info.name),copied=Math.min(str.length,Math.max(0,cap-1));
        const out=new Uint8Array(l+z+t+n),d=new DataView(out.buffer);let pos=0;
        for(const [size,value] of [[l,copied],[z,info.size],[t,info.type]])if(size){d.setUint32(pos,value,true);pos+=size}
        if(n)out.set(str.subarray(0,copied),pos);this.#sendReply(out);
      }else throw Error("unknown raw layout");
    } else if(type==="pixels"){
      if(!this.#reply||typeof this.#sink[name]!=="function")throw Error("unimplemented pixel readback");
      const [x,y,width,height,format,kind,n]=args;
      if(width<1||height<1||width>1024||height>1024||format!==0x1908||kind!==0x1401||n!==width*height*4||n>65528)throw Error("unsupported pixel readback layout");
      const data=this.#sink[name](x|0,y|0,width,height);
      if(!(data instanceof Uint8Array)||data.length!==n)throw Error("invalid pixel readback");
      this.#sendReply(data);
    } else if (type === "rcmulti") {
      if (!this.#reply || typeof this.#sink[name] !== "function") throw Error("unimplemented host query " + name);
      let outSize=0, result;
      if(op===10001){
        if(args[0]!==4||args[1]!==4)throw Error("invalid EGL version output sizes");
        outSize=8;result=this.#sink[name]();
      }else if(op===10004){
        if(args[0]!==4)throw Error("invalid config count output size");
        outSize=4;result=this.#sink[name]();
      }else if(op===10002){
        const [pname,n,n2]=args;
        if(n!==n2||n>4096)throw Error("invalid EGL string output size");
        const str=this.#sink[name](pname),out=new Uint8Array(n+4);
        const bytes=str===null?null:new TextEncoder().encode(str+"\0");
        if(bytes&&n>=bytes.length)out.set(bytes);
        new DataView(out.buffer).setInt32(n,bytes?(n>=bytes.length?bytes.length:-bytes.length):0,true);
        this.#sendReply(out);
      }else if(op===10005){
        const [n,n2]=args;
        if(n!==n2||n>4096||n%4)throw Error("invalid configs output size");
        outSize=n;result=this.#sink[name](n);
      }else if(op===10006){
        const n=args[0];
        if(n>1024||n%4||payload!==16+n)throw Error("invalid choose config input size");
        const i=1+n/4, n2=args[i],out=args[i+1],count=args[i+2];
        if(n!==n2||count>1024||(out!==0&&out!==count*4))throw Error("invalid choose config output size");
        outSize=out;result=this.#sink[name](args.slice(1,i),count,out);
      }
      if(op!==10002){
        if(!Array.isArray(result)||result.length!==outSize/4+1||result.some(x=>!Number.isInteger(x)||x< -0x80000000||x>0xffffffff))throw Error("invalid host query reply");
        const out=new Uint8Array(outSize+4),dv=new DataView(out.buffer);
        result.forEach((x,i)=>dv.setUint32(i*4,x>>>0,true));this.#sendReply(out);
      }
    } else if (type === "rcstr") {
      // Only the implemented transport capability is advertised. Never claim
      // GLES extensions or full EGL support that this device does not supply.
      const [pname, outputSize, bufferSize] = args;
      if (pname !== 0x1f03 || outputSize !== bufferSize || outputSize > 4096) throw new Error("unsupported RenderControl string query");
      const str = new TextEncoder().encode("ANDROID_EMU_CHECKSUM_HELPER_v1\0");
      const out = new Uint8Array(outputSize + 4);
      if (outputSize >= str.length) {
        out.set(str);
        this.#advertised = true;
      }
      new DataView(out.buffer).setInt32(outputSize, outputSize >= str.length ? str.length : -str.length, true);
      this.#sendReply(out);
    } else if (type === "rcselect") {
      if (this.#selected || !this.#advertised || this.#version !== 0 || args[1] !== 0 || ![0,1].includes(args[0])) throw new Error("invalid checksum negotiation");
      this.#selected = true;
      this.#version = args[0];
    } else {
      if (typeof this.#sink[name] !== "function") throw new Error("unimplemented host command " + name);
      if (type === "q" || type === "rcu") {
        if (!this.#reply) throw new Error("query requires explicit reply transport");
        const value = this.#sink[name](...args);
        if (!Number.isInteger(value) || value < 0 || value > 0xffffffff) throw new Error("invalid renderer query result");
        const reply = new Uint8Array(4);
        new DataView(reply.buffer).setUint32(0, value, true);
        this.#sendReply(reply);
      } else this.#sink[name](...args);
    }
    if (checked) this.#wireSequence = (this.#wireSequence + 1) >>> 0;
    this.#sequence = (this.#sequence + 1) >>> 0;
    this.#used = 0;
    this.#size = 0;
  }
  #sendReply(data) {
    if (!this.#reply) throw new Error("query requires explicit reply transport");
    const reply = new Uint8Array(data.length + (this.#version ? 8 : 0));
    reply.set(data);
    if (this.#version) {
      const v=new DataView(reply.buffer);
      v.setUint32(data.length, reverseBits32(data.length), true);
      v.setUint32(data.length+4, this.#replySequence, true);
    }
    this.#reply(reply);
    if (this.#version) this.#replySequence = (this.#replySequence + 1) >>> 0;
  }
  // A connection owns one decoder. Input may be arbitrarily fragmented or
  // coalesced. Memory stays bounded by 32832 bytes; buffer uploads are limited to 32768.
  push(bytes) {
    if (this.#failed || this.#finished) throw new Error("decoder closed");
    if (!(bytes instanceof Uint8Array)) return this.#die(new TypeError("Uint8Array required"));
    try {
      let i = 0;
      while (i < bytes.length) {
        const need = (this.#size || 8) - this.#used;
        const n = Math.min(need, bytes.length - i);
        this.#buffer.set(bytes.subarray(i, i + n), this.#used);
        i += n;
        this.#used += n;
        if (!this.#size && this.#used === 8) this.#header();
        if (this.#size && this.#used === this.#size) this.#dispatch();
      }
    } catch (error) { this.#die(error); }
  }
  finish() {
    if (this.#failed || this.#finished) throw new Error("decoder closed");
    if (this.#used !== 0) this.#die(new Error("truncated packet"));
    this.#finished = true;
    return this.#sequence;
  }
}
