import assert from "node:assert/strict";
import {GoldfishWireDecoder,reverseBits32} from "./goldfish-wire.mjs";
import {createGoldfishResourceSession} from "./goldfish-resources.mjs";
let checks=0;
function eq(a,b){assert.deepEqual(a,b);checks++}
for(const version of [0,1]){
 const {sink,close}=createGoldfishResourceSession({createCanvas:()=>{throw Error("unexpected canvas")},present:()=>{throw Error("unexpected frame")},diagnosticEGLVersion:[1,3]});
 let seq=0,rs=0,replies=[];
 const d=new GoldfishWireDecoder({profile:"opengles",version,sink,reply:b=>replies.push(Buffer.from(b))});
 function send(op,args){const n=8+4*args.length,b=Buffer.alloc(n+(version?8:0));b.writeUInt32LE(op);b.writeUInt32LE(b.length,4);args.forEach((x,i)=>b.writeUInt32LE(x>>>0,8+4*i));if(version){b.writeUInt32LE(reverseBits32(n),n);b.writeUInt32LE(seq++,n+4)}for(const x of b)d.push(Uint8Array.of(x));const r=replies.shift();if(version){eq(r.readUInt32LE(r.length-8),reverseBits32(r.length-8));eq(r.readUInt32LE(r.length-4),rs++)}return r.subarray(0,r.length-(version?8:0))}
 const words=b=>Array.from({length:b.length/4},(_,i)=>b.readInt32LE(i*4));
 eq(words(send(10000,[])),[1]);
 eq(words(send(10001,[4,4])),[1,3,1]);
 const [n,count]=words(send(10004,[4]));eq(count,1);assert(n>20);
 eq(words(send(10005,[0,0])),[-n*8]);
 const cfg=words(send(10005,[n*8,n*8]));eq(cfg.at(-1),1);
 const a=new Map(cfg.slice(0,n).map((k,i)=>[k,cfg[n+i]]));
 eq(a.get(0x3024),8);eq(a.get(0x3033),1);eq(a.get(0x3040),4);eq(a.get(0x3042),0);
 const choose=(at,count=1,out=count*4)=>words(send(10006,[at.length*4,...at,at.length*4,out,count]));
 const ok=[0x3033,1,0x3040,4,0x3038];
 eq(choose(ok),[0,1]);eq(choose(ok,0,0),[1]);eq(choose([...ok.slice(0,-1),0x3025,24,0x3038]),[0,0]);
 eq(choose([0x3033,4,0x3040,4,0x3038]),[0,0]);
 eq(choose([0x7777,1,0x3038]),[0,-0x3004]);eq(choose([0x3033,1]),[0,-0x3004]);
 eq(words(send(10002,[0x3055,0,0])),[-1]);
 const empty=send(10002,[0x3055,1,1]);eq([...empty],[0,1,0,0,0]);
 eq(d.finish(),13);close();
}
console.log(JSON.stringify({checks,classification:"source-layout protocol queries and config matching; no graphics context allocated"}));
