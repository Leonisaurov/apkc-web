// SPDX-License-Identifier: Apache-2.0
// Bounded virtual Goldfish device for the current GLES2 subset. No host FD,
// external socket, fallback service, fabricated GL result, or implicit context.
// A process owns a table; each opened pipe owns a separate renderer session.
// Graphics service uses zero client flags. Optional process service tracks a live registration.
// Checksum v0 is the initial wire format; the decoder implements the initial
// RenderControl capability query and a one-time v1 switch. Unknown commands
// and nonzero client flags fail closed.
import {GoldfishWireDecoder} from "./goldfish-wire.mjs";

const handshake = new TextEncoder().encode("pipe:opengles\0");
const processHandshake = new TextEncoder().encode("pipe:GLProcessPipe\0");
let nextProcessUid=1n;
const E = Object.freeze({EBADF:9, EAGAIN:11, EINVAL:22, EMFILE:24, ENOENT:2, EIO:5, ENODEV:19});
export class GoldfishPipeDevice {
  #fds = new Map();
  #factory;
  #max;
  #processEnabled;
  #processUid=0n;
  #processFd=null;
  constructor({createSession, maxSessions=8, processService=false}={}) {
    if (typeof createSession!=="function" || !Number.isInteger(maxSessions) || maxSessions<1 || maxSessions>64) throw new TypeError("invalid pipe configuration");
    this.#factory=createSession; this.#max=maxSessions; this.#processEnabled=processService===true;
  }
  // Caller allocates the guest fd, preserving ownership/alias rules in its
  // own descriptor table. The device never opens a host file.
  open(fd,path,flags) {
    if (path!=="/dev/qemu_pipe") return -E.ENOENT;
    if (!Number.isSafeInteger(fd)||fd<3||!Number.isSafeInteger(flags)||flags<0||flags>0xffffffff||
        (flags&3)!==2 || (flags&~(2|0x80000|0x800|0x8000))!==0) return -E.EINVAL;
    if (this.#fds.has(fd)) return -E.EBADF;
    if (this.#fds.size>=this.#max) return -E.EMFILE;
    this.#fds.set(fd,{phase:"service",service:0,choices:this.#processEnabled?[handshake,processHandshake]:[handshake],flags:0,confirm:0,queue:[],session:null,decoder:null,packets:0,failed:false});
    return fd;
  }
  #fail(p,reason="invalid service handshake or registration") {p.failed=true; p.error=String(reason).slice(0,512);p.queue.length=0; return -E.EIO;}
  write(fd,bytes) {
    const p=this.#fds.get(fd);
    if(!p)return -E.EBADF;
    if(p.failed||p.revoked)return -E.EIO;
    if(!(bytes instanceof Uint8Array)||bytes.length>65536)return -E.EINVAL;
    let i=0;
    try {
      while(i<bytes.length && p.phase==="service"){
        const byte=bytes[i++],offset=p.service++;
        p.choices=p.choices.filter(h=>h[offset]===byte);
        if(!p.choices.length)return this.#fail(p);
        if(p.choices.length===1&&p.service===p.choices[0].length)p.phase=p.choices[0]===handshake?"flags":"process-confirm";
      }
      while(i<bytes.length&&p.phase==="process-confirm"){
        if(bytes[i++]!==(p.confirm===0?100:0))return this.#fail(p);
        if(++p.confirm===4){
          if(this.#processFd!==null||nextProcessUid>0xffffffffffffffffn)return this.#fail(p);
          this.#processUid=nextProcessUid++;this.#processFd=fd;
          const reply=new Uint8Array(8);
          new DataView(reply.buffer).setBigUint64(0,this.#processUid,true);
          p.queue.push(...reply);p.phase="process-live";
        }
      }
      while(i<bytes.length && p.phase==="flags"){
        if(bytes[i++]!==0)return this.#fail(p);
        if(++p.flags===4){
          p.session=this.#factory(fd);
          if(!p.session||!p.session.sink||typeof p.session.close!=="function")return this.#fail(p);
          const sink=Object.create(p.session.sink);
          if(this.#processEnabled)sink.rcSetPuid=(lo,hi)=>{
            const uid=(BigInt(hi)<<32n)|BigInt(lo);
            if(!uid||uid!==this.#processUid||this.#processFd===null||p.uid!==undefined)throw Error("invalid process registration");
            p.uid=uid;
          };
          p.decoder=new GoldfishWireDecoder({version:0,profile:"opengles",sink,reply:reply=>{
            if(p.queue.length+reply.length>65536)throw Error("reply capacity exceeded");
            for(const byte of reply)p.queue.push(byte);
          }});
          p.phase="commands";
        }
      }
      if(p.uid!==undefined&&p.uid!==this.#processUid)return this.#fail(p);
      if(i<bytes.length){if(!p.decoder)return this.#fail(p);p.decoder.push(bytes.subarray(i));}
      if(p.decoder)p.packets=p.decoder.sequence;
      return bytes.length;
    }catch(e){return this.#fail(p,e?.message??e);}
  }
  read(fd,count) {
    const p=this.#fds.get(fd);
    if(!p)return {errno:E.EBADF,bytes:new Uint8Array()};
    if(p.failed||p.revoked)return {errno:E.EIO,bytes:new Uint8Array()};
    if(!Number.isSafeInteger(count)||count<0||count>65536)return {errno:E.EINVAL,bytes:new Uint8Array()};
    if(!count)return {errno:0,bytes:new Uint8Array()};
    if(!p.queue.length)return {errno:E.EAGAIN,bytes:new Uint8Array()};
    return {errno:0,bytes:Uint8Array.from(p.queue.splice(0,count))};
  }
  lastError(fd) {return this.#fds.get(fd)?.error??null;}
  state(fd) {
    const p=this.#fds.get(fd);
    return p?{phase:p.phase,packets:p.packets,pending:p.queue.length,failed:p.failed}:null;
  }
  #release(p){
    let rc=0;
    if(p.decoder){if(!p.failed){try{p.decoder.finish()}catch{rc=-E.EIO;}}p.decoder=null;}
    if(p.session){try{p.session.close()}catch{rc=-E.EIO;}p.session=null;}
    return rc;
  }
  close(fd) {
    const p=this.#fds.get(fd);
    if(!p)return -E.EBADF;
    this.#fds.delete(fd);
    let rc=p.failed?-E.EIO:0;
    if(!["commands","process-live"].includes(p.phase)||p.queue.length)rc=-E.EIO;
    if(this.#processFd===fd){
      const uid=this.#processUid;this.#processFd=null;this.#processUid=0n;
      // GLProcessPipe owns registered renderer sessions. Revocation must
      // drop pending data and dispose real resources even when a guest
      // does not explicitly close the associated graphics descriptors.
      for(const other of this.#fds.values())if(other.uid===uid){
        if(other.queue.length)this.#fail(other,"process exited with pending replies");
        other.revoked=true;
        if(!other.failed)other.error="process registration closed";
        if(this.#release(other)!==0)other.failed=true;
      }
    }
    if(this.#release(p)!==0)rc=-E.EIO;
    return rc;
  }
  dispose() {for(const fd of [...this.#fds.keys()])this.close(fd);}
}
