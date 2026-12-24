import assert from "node:assert/strict";
import {GoldfishPipeDevice} from "./goldfish-pipe.mjs";
const enc=new TextEncoder(), hello=enc.encode("pipe:GLProcessPipe\0"), graphics=enc.encode("pipe:opengles\0"), confirm=Uint8Array.of(100,0,0,0);
const mk=()=>new GoldfishPipeDevice({processService:true,createSession:()=>({sink:{},close(){}})});
function send(d,fd,b){assert.equal(d.write(fd,b),b.length)}
function register(d,fd){assert.equal(d.open(fd,"/dev/qemu_pipe",2),fd);for(const b of hello)send(d,fd,Uint8Array.of(b));assert.equal(d.read(fd,8).errno,11);for(const b of confirm)send(d,fd,Uint8Array.of(b));const r=d.read(fd,8);assert.equal(r.errno,0);assert.equal(r.bytes.length,8);return new DataView(r.bytes.buffer).getBigUint64(0,true)}
function bind(d,fd,uid){assert.equal(d.open(fd,"/dev/qemu_pipe",2),fd);send(d,fd,graphics);send(d,fd,new Uint8Array(4));const b=new Uint8Array(16),v=new DataView(b.buffer);v.setUint32(0,10033,true);v.setUint32(4,16,true);v.setBigUint64(8,uid,true);return d.write(fd,b)}
const a=mk(),b=mk();const p=register(a,64),q=register(b,64);assert.notEqual(p,q);assert.equal(bind(a,65,p),16);assert.equal(bind(b,65,p),-5);assert.equal(a.close(65),0);assert.equal(a.close(64),0);assert.equal(bind(a,66,p),-5);assert.equal(b.close(64),0);a.dispose();b.dispose();
const c=mk();assert.equal(c.open(64,"/dev/qemu_pipe",2),64);send(c,64,hello);assert.equal(c.write(64,Uint8Array.of(99)),-5);c.dispose();
console.log("PROCESS_PIPE_UNIT_PASS unique registration, fragmented handshake, foreign and stale uid rejected, bad confirmation rejected");

// Revocation is scoped to the registered process and releases each real
// renderer session exactly once, even before the graphics fd is closed.
let releases=0;
const d=new GoldfishPipeDevice({processService:true,createSession:()=>({sink:{},close(){releases++}})});
const old=register(d,64);assert.equal(bind(d,65,old),16);assert.equal(d.close(64),0);assert.equal(releases,1);
assert.equal(d.read(65,1).errno,5);assert.equal(d.write(65,new Uint8Array()),-5);assert.equal(d.lastError(65),"process registration closed");
assert.equal(d.close(65),0);assert.equal(releases,1);
const current=register(d,64);assert.notEqual(old,current);assert.equal(bind(d,66,current),16);assert.equal(d.close(66),0);assert.equal(d.close(64),0);assert.equal(releases,2);
console.log("PROCESS_REVOCATION_PASS exact-once disposal and stale descriptor read/write rejection");
