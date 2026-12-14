import assert from "node:assert/strict";
import {GoldfishWireDecoder,reverseBits32} from "./goldfish-wire.mjs";
import {createGoldfishResourceSession} from "./goldfish-resources.mjs";
const ints=(...a)=>{const b=new Uint8Array(a.length*4),d=new DataView(b.buffer);a.forEach((x,i)=>d.setUint32(i*4,x,true));return b};
const concat=(...a)=>{const b=new Uint8Array(a.reduce((n,x)=>n+x.length,0));let pos=0;for(const x of a){b.set(x,pos);pos+=x.length}return b};
let checks=0;const eq=(a,b)=>{assert.deepEqual(a,b);checks++};
for(const version of [0,1]){
 const s=createGoldfishResourceSession({createCanvas:()=>{throw Error("unexpected GL context")},present:f=>frames.push(f)});
 const frames=[],replies=[];let seq=0,rseq=0;
 const d=new GoldfishWireDecoder({version,profile:"opengles",sink:s.sink,reply:b=>replies.push(b)});
 const send=(op,p=new Uint8Array(),reply=false)=>{
  const len=8+p.length,b=concat(ints(op,len+version*8),p),packet=version?concat(b,ints(reverseBits32(len),seq++)):b;
  for(let i=0;i<packet.length;){const n=Math.min(1+i%7,packet.length-i);d.push(packet.subarray(i,i+n));i+=n}
  if(!reply){eq(replies.length,0);return}
  eq(replies.length,1);const r=replies.shift(),n=r.length-8*version;
  if(version){eq(new DataView(r.buffer).getUint32(n,true),reverseBits32(n));eq(new DataView(r.buffer).getUint32(n+4,true),rseq++)}
  return r.subarray(0,n);
 };
 const q=(op,...a)=>new DataView(send(op,ints(...a),true).buffer).getUint32(0,true);
 const id=q(10012,4,3,0x1908);eq(q(10025,id),0);
 eq(q(10022,id,0,0),0);
 const data=Uint8Array.from({length:48},(_,i)=>i*5%256);
 const upload=(x,y,w,h,b)=>new DataView(send(10024,concat(ints(id,x,y,w,h,0x1908,0x1401,b.length),b),true).buffer).getUint32(0,true);
 eq(upload(0,0,4,3,data),0);
 const patch=Uint8Array.of(9,8,7,6,5,4,3,2);
 eq(upload(1,1,2,1,patch),0);data.set(patch,20);
 eq(upload(0,0,0,0,new Uint8Array()),0);
 eq(upload(4,0,0,3,new Uint8Array()),0);
 eq(upload(0,3,4,0,new Uint8Array()),0);
 eq(q(10022,id,0,1),0);
 eq(send(10023,ints(id,0,0,4,3,0x1908,0x1401,48),true),data);
 eq(send(10023,ints(id,1,1,2,1,0x1908,0x1401,8),true),patch);
 send(10018,ints(id));eq(frames.length,1);eq(frames[0].pixels,data);
 send(10014,ints(id));send(10014,ints(id));d.finish();s.close();
}
// Empty updates must not make uninitialized buffers presentable.
const empty=createGoldfishResourceSession({createCanvas:()=>{throw Error('unexpected canvas')},present:()=>{throw Error('unexpected post')}});
const emptyId=empty.sink.rcCreateColorBuffer(4,3,0x1908);
eq(empty.sink.rcUpdateColorBuffer(emptyId,0,0,0,0,new Uint8Array()),0);
assert.throws(()=>empty.sink.rcFBPost(emptyId),/unflushed/);checks++;
assert.throws(()=>empty.sink.rcUpdateColorBuffer(emptyId,5,0,0,0,new Uint8Array()),/region/);checks++;
empty.sink.rcCloseColorBuffer(emptyId);empty.close();
// Reject oversized, wrong format/length and out-of-bounds updates.
for(const [op,p] of [[10023,ints(1,0,0,4,4,0x1908,0x1401,63)],[10024,concat(ints(1,0,0,1,1,0x1907,0x1401,4),new Uint8Array(4))],[10024,ints(1,0,0,1024,1024,0x1908,0x1401,0)]]){
 let invoked=false;const d=new GoldfishWireDecoder({version:0,profile:"opengles",sink:new Proxy({},{get:()=>()=>{invoked=true}}),reply:()=>{invoked=true}});
 assert.throws(()=>d.push(concat(ints(op,8+p.length),p)));eq(invoked,false);
}
console.log(JSON.stringify({checks,versions:[0,1],classification:"bounded RGBA color-buffer protocol, exact partial upload/readback and post; CPU storage only"}));
