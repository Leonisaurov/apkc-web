import assert from "node:assert/strict";
import {GoldfishWireDecoder,reverseBits32} from "./goldfish-wire.mjs";
const ints=(...a)=>{const b=new Uint8Array(a.length*4),d=new DataView(b.buffer);a.forEach((x,i)=>d.setUint32(i*4,x,true));return b};
const cat=(...a)=>{const b=new Uint8Array(a.reduce((n,x)=>n+x.length,0));let p=0;for(const x of a){b.set(x,p);p+=x.length}return b};
const packed=new Uint8Array(32);const dv=new DataView(packed.buffer);[4,5,9,5,4,8,9,8].forEach((x,i)=>dv.setFloat32(i*4,x,true));
const data=(index=2,size=2,type=0x1406,norm=0,stride=16,n=32,tail=n)=>cat(ints(index,size,type),Uint8Array.of(norm),ints(stride,n),packed,ints(tail));
let checks=0;const eq=(a,b)=>{assert.deepEqual(a,b);checks++};
for(const version of [0,1]){
 let seq=0,rseq=0,invocations=[],replies=[];
 const d=new GoldfishWireDecoder({version,profile:"opengles",sink:{
    vertexAttribPointerData(...a){invocations.push(a)},
    getShaderInfoLog(id){eq(id,7);return "bad shader"},
    getProgramInfoLog(id){eq(id,8);return "link failed"},
    detachShader(...a){invocations.push(a)}
 },reply:b=>replies.push(b)});
 function send(op,p){
    const len=8+p.length,b=cat(ints(op,len+version*8),p),packet=version?cat(b,ints(reverseBits32(len),seq++)):b;
    for(let i=0;i<packet.length;i+=3)d.push(packet.subarray(i,i+3));
 }
 function reply(expected){
    eq(replies.length,1);let b=replies.shift();
    if(version){const n=b.length-8,v=new DataView(b.buffer,b.byteOffset,b.byteLength);eq(v.getUint32(n,true),reverseBits32(n));eq(v.getUint32(n+4,true),rseq++);b=b.subarray(0,n)}
    eq(b,expected)
 }
 send(2249,data());eq(invocations.shift(),[2,2,0x1406,false,packed]);
 send(2116,ints(7,4,4,4));reply(cat(ints(3),Uint8Array.of(98,97,100,0)));
 send(2113,ints(8,16,0,16));const log=new Uint8Array(16);log.set(new TextEncoder().encode("link failed"));reply(log);
 send(2085,ints(8,7));eq(invocations.shift(),[8,7]);
 eq(invocations.length,0);d.finish();
}
for(const p of [data(16),data(2,5),data(2,2,0x1403),data(2,2,0x1406,1),data(2,2,0x1406,0,256),data(2,2,0x1406,0,16,31),data(2,2,0x1406,0,16,32,31)]){
 let invoked=false;const d=new GoldfishWireDecoder({version:0,profile:"opengles",sink:{vertexAttribPointerData(){invoked=true}}});
 assert.throws(()=>d.push(cat(ints(2249,8+p.length),p)));eq(invoked,false);
}
for(const p of [ints(7,4097,0,4097),ints(7,4,1,4),ints(7,4,4,3)]){
 let invoked=false;const d=new GoldfishWireDecoder({version:0,profile:"opengles",sink:{getShaderInfoLog(){invoked=true}},reply:()=>{}});
 assert.throws(()=>d.push(cat(ints(2116,8+p.length),p)));eq(invoked,false);
}
console.log(JSON.stringify({checks,versions:[0,1],classification:"packed client vertex and actual GLSL log wire boundaries"}));
