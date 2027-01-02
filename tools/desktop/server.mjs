// Escritorio Linux: servidor local de alcance mínimo, sin acceso arbitrario al FS.
import http from 'node:http';
import { spawn, execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { createHash, randomBytes } from 'node:crypto';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import readline from 'node:readline';

const here = path.dirname(fileURLToPath(import.meta.url));
const studio = path.resolve(here, '../../studio');
const [binary, data] = process.argv.slice(2).map(p => path.resolve(p));
if (!binary || !data) throw Error('uso: node server.mjs BINARIO DATOS');
const installed = path.join(data, 'installed');
await fs.mkdir(installed, {recursive:true, mode:0o700});
const index = path.join(data, 'apps.json');
const rom = path.join(data, 'rom.json');
const token = randomBytes(32).toString('hex');
const hash = b => createHash('sha256').update(b).digest('hex');
const packageOK = s => typeof s === 'string' && /^[A-Za-z_][A-Za-z_0-9]*(\.[A-Za-z_][A-Za-z_0-9]*)+$/.test(s) && s.length <= 240;
const shaOK = s => typeof s === 'string' && /^[a-f0-9]{64}$/.test(s);
const relative = a => a.paquete + '/' + a.sha256 + '.apk';
const apkPath = a => path.join(installed, relative(a));
const limit = 128 * 1024 * 1024;
let child = null, pending = null, lease = null, serial = 0, lastModel = null;
const run = promisify(execFile);
async function atomic(p, b) {
  const tmp = p + '.' + randomBytes(8).toString('hex') + '.tmp';
  try { await fs.writeFile(tmp,b,{mode:0o600,flag:'wx'}); await fs.rename(tmp,p); }
  finally { await fs.rm(tmp,{force:true}); }
}
async function apps() {
  let rows;
  try { rows = JSON.parse(await fs.readFile(index,'utf8')); }
  catch (e) { if (e.code === 'ENOENT') return []; throw e; }
  if (!Array.isArray(rows)) throw Error('registro inválido');
  const seen = new Set();
  for (const a of rows) {
    if (!packageOK(a.paquete) || !shaOK(a.sha256) || typeof a.nombre !== 'string' || !a.nombre || seen.has(a.paquete)) throw Error('registro inválido');
    seen.add(a.paquete);
    const real = await fs.readFile(apkPath(a));
    if (hash(real) !== a.sha256 || real.length !== a.bytes) throw Error('APK instalado no coincide con su registro: '+a.paquete);
  }
  return rows;
}
async function install(bytes) {
  if (child) throw Error('Cierra la aplicación antes de instalar');
  const tmp = path.join(data,'import-'+randomBytes(8).toString('hex')+'.apk');
  try {
    await fs.writeFile(tmp,bytes,{mode:0o600,flag:'wx'});
    const {stdout} = await run(binary,['preview','--sin-ejecutar',tmp],{timeout:30000,maxBuffer:32<<20});
    const m = JSON.parse(stdout);
    if (!packageOK(m.paquete) || typeof m.nombre !== 'string' || !m.nombre.trim()) throw Error('APK sin identidad de manifiesto válida');
    const a = {paquete:m.paquete,nombre:m.nombre,actividad:m.actividad,version:m.version,versionCode:m.versionCode,sha256:hash(bytes),bytes:bytes.length,icono:m.icono};
    const previous = await apps(), old = previous.find(x=>x.paquete===a.paquete);
    if (old?.sha256 === a.sha256) return previous;
    await fs.mkdir(path.dirname(apkPath(a)),{recursive:true,mode:0o700});
    await atomic(apkPath(a),bytes);
    if(hash(await fs.readFile(apkPath(a)))!==a.sha256) throw Error('falló verificación de instalación');
    const rows = [...previous.filter(x=>x.paquete!==a.paquete),a];
    await atomic(index,JSON.stringify(rows));
    if(old) await fs.rm(apkPath(old),{force:true});
    return rows;
  } finally { await fs.rm(tmp,{force:true}); }
}
function close() {
  const p = child;
  child = null; lease = null; lastModel = null;
  if (pending) { pending.reject(Error('sesión cerrada')); pending = null; }
  if (p) { p.stdin.end(); p.kill(); }
}
function order(argv) {
  if (!child || pending) throw Error('sesión no disponible');
  const id = ++serial, p = child;
  return new Promise((resolve,reject)=>{
    const timer = setTimeout(()=>{ close(); reject(Error('tiempo nativo agotado')); },30000);
    pending = {id, resolve:v=>{clearTimeout(timer);resolve(v);},reject:e=>{clearTimeout(timer);reject(e);}};
    p.stdin.write(JSON.stringify({id,argv})+'\n',e=>{if(e&&child===p)close();});
  });
}
async function open(pkg) {
  close();
  const rows = await apps(), a = rows.find(x=>x.paquete===pkg);
  if(!a) throw Error('APK no instalado');
  await atomic(rom, JSON.stringify({apps:rows.map(x=>({paquete:x.paquete,etiqueta:x.nombre,actividad:x.actividad,version:x.version,versionCode:x.versionCode,sha256:x.sha256,ruta:'/sdk/instaladas/'+relative(x)}))}));
  lease = randomBytes(16).toString('hex');
  const p = child = spawn(binary,['preview','--sesion',lease,'--rom',rom,apkPath(a)],{
    env:{...process.env,APKC_SESION_ID:lease,APKC_INSTALADAS_ROOT:installed},stdio:['pipe','pipe','pipe']
  });
  // No se propaga stderr del guest a la red ni se guardan datos privados.
  p.stderr.resume(); p.stdin.on('error',()=>{if(child===p)close();});
  p.on('error',()=>{if(child===p)close();});
  p.on('exit',()=>{if(child===p)close();});
  const lines=readline.createInterface({input:p.stdout,crlfDelay:Infinity});
  lines.on('line',line=>{
    if(child!==p)return;
    try {
      const r=JSON.parse(line);
      if(!pending || pending.id!==r.id)throw Error('respuesta fuera de orden');
      const q=pending;pending=null;q.resolve(r);
    } catch {close();}
  });
  const r=await order([]);
  if(r.codigo!==0||!r.modelo?.ejecucion){close();throw Error('arranque rechazado por Go');}
  lastModel=r.modelo;
  return {lease,modelo:lastModel};
}
const json = (res,status,v) => {res.writeHead(status,{'Content-Type':'application/json; charset=utf-8'});res.end(JSON.stringify(v));};
async function body(req,max) {
  const chunks=[];let count=0;
  for await(const chunk of req){count+=chunk.length;if(count>max)throw Error('petición demasiado grande');chunks.push(chunk);}
  return Buffer.concat(chunks);
}
async function share(id) {
  const oferta=lastModel?.ejecucion?.archivoCompartido;
  if(!oferta || oferta.id!==id || !Number.isSafeInteger(oferta.bytes) || oferta.bytes<0 || oferta.bytes>limit)throw Error('oferta caducada');
  const chunks=[];let offset=0,expected=oferta.sha256;
  do {
    const r=await order(['--leer-archivo-compartido',id,String(offset)]);
    const b=r.modelo?.archivoCompartidoBloque;
    if(r.codigo!==0 || !b || b.id!==id || b.offset!==offset)throw Error('bloque del guest inválido');
    if(offset===0){if(expected&&expected!==b.sha256)throw Error('huella distinta');expected=b.sha256;}
    const bytes=Buffer.from(b.datos||'','base64');chunks.push(bytes);offset+=bytes.length;
    if(offset>oferta.bytes || (!bytes.length&&!b.fin) || b.fin!==(offset===oferta.bytes))throw Error('longitud inválida');
    if(b.fin)break;
  }while(true);
  const result=Buffer.concat(chunks);
  if(!shaOK(expected)||hash(result)!==expected)throw Error('SHA-256 de descarga inválido');
  await order(['--retirar-archivo-compartido',id]);lastModel.ejecucion.archivoCompartido=null;
  return result;
}
const files=new Map([['/',path.join(here,'index.html')],['/app.mjs',path.join(here,'app.mjs')],['/style.css',path.join(here,'style.css')],['/android-icon.png',path.join(studio,'apkc-emulador/assets/android-default-app-icon-api34.png')]]);
for(const name of await fs.readdir(studio))if(/^[a-zA-Z0-9_-]+\.(js|mjs)$/.test(name))files.set('/studio/'+name,path.join(studio,name));
const types={'.html':'text/html; charset=utf-8','.mjs':'text/javascript; charset=utf-8','.js':'text/javascript; charset=utf-8','.css':'text/css; charset=utf-8','.png':'image/png'};
let queue=Promise.resolve();
const server=http.createServer(async(req,res)=>{
  res.setHeader('Cache-Control','no-store');
  res.setHeader('X-Content-Type-Options','nosniff');
  res.setHeader('Referrer-Policy','no-referrer');
  res.setHeader('Content-Security-Policy',"default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'");
  const host='127.0.0.1:'+server.address().port;
  if(req.headers.host!==host){json(res,403,{error:'host inválido'});return;}
  if(req.method==='GET'&&files.has(req.url)){
    try{const file=files.get(req.url);res.writeHead(200,{'Content-Type':types[path.extname(file)]});res.end(await fs.readFile(file));}
    catch{res.end();}return;
  }
  if(req.method!=='POST'||!req.url.startsWith('/api/')||req.headers.authorization!=='Bearer '+token||req.headers.origin!=='http://'+host){json(res,403,{error:'no autorizado'});return;}
  const task=async()=>{
    try{
      if(req.url==='/api/install'){json(res,200,await install(await body(req,limit)));return;}
      const input=JSON.parse((await body(req,256<<10)).toString()||'{}');
      if(req.url==='/api/list'){json(res,200,await apps());return;}
      if(req.url==='/api/open'){json(res,200,await open(input.paquete));return;}
      if(!lease||input.lease!==lease)throw Error('sesión obsoleta');
      if(req.url==='/api/close'){close();json(res,200,{ok:true});return;}
      if(req.url==='/api/cancel-share'){
        const offer=lastModel?.ejecucion?.archivoCompartido;
        if(!offer||offer.id!==input.id)throw Error('oferta caducada');
        const r=await order(['--retirar-archivo-compartido',input.id]);
        if(r.codigo!==0)throw Error('el guest rechazó la cancelación');
        lastModel.ejecucion.archivoCompartido=null;
        json(res,200,{ok:true});return;
      }
      if(req.url==='/api/share'){
        const result=await share(input.id);
        res.writeHead(200,{'Content-Type':'application/octet-stream','X-Content-SHA256':hash(result)});res.end(result);return;
      }
      if(req.url==='/api/event'){
        const {kind,value}=input;
        let argv;
        if(['pulsar','escribir','marcar','desmarcar'].includes(kind)&&typeof value==='string'&&value.length<=16384)argv=['--'+kind,value];
        else if(kind==='avanzar'&&Number.isInteger(value)&&value>=1&&value<=1000)argv=['--avanzar',String(value)];
        else throw Error('evento no permitido');
        const r=await order(argv);lastModel=r.modelo;json(res,200,{lease,codigo:r.codigo,modelo:r.modelo});return;
      }
      json(res,404,{error:'ruta no disponible'});
    }catch(e){json(res,400,{error:String(e.message||e)});}
  };
  queue=queue.then(task,task);
});
server.requestTimeout=60000;
server.listen(0,'127.0.0.1',()=>console.log('http://127.0.0.1:'+server.address().port+'/#'+token));
for(const signal of ['SIGINT','SIGTERM'])process.on(signal,()=>{close();server.close(()=>process.exit(0));});
