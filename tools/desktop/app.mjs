import {pintarModelo,nodosAplanados,rectsEscalados,maxDesplazamiento} from '/studio/vista-previa.js';
import {editableEnPunto,oyenteEnPunto,objetivoDialogoPintado,textoEditableDe,posicionCaretPorX} from '/studio/previa-panel.js';
import {imagenDePixeles} from '/studio/lienzo.js';
const $=id=>document.getElementById(id);
const canvas=$('guest'), edit=$('edit'), screen=$('screen');
const token=location.hash.slice(1)||sessionStorage.getItem('apkc-desktop-token')||'';
if(location.hash)sessionStorage.setItem('apkc-desktop-token',token);
history.replaceState(null,'',location.pathname); // el secreto no va en URL, Referer ni peticiones estáticas
let lease=null, modelo=null, painted=null, offset=0, editID=null, busy=false, queue=Promise.resolve();
let composing=false;
const status=s=>$('status').textContent=s;
async function api(route,data={},raw=false){
  const r=await fetch('/api/'+route,{method:'POST',headers:{Authorization:'Bearer '+token,...(raw?{}:{'Content-Type':'application/json'})},body:raw?data:JSON.stringify(data)});
  if(!r.ok)throw Error((await r.json()).error||'Error local');
  return r;
}
function schedule(fn){
  const t=queue.then(fn);queue=t.catch(e=>status(String(e.message||e)));return t;
}
function prepareEdit(){
  if(!editID||!painted)return;
  const r=rectsEscalados(painted.modelo,painted.ancho,painted.alto,null,offset).find(r=>r.idRef===editID);
  if(!r){hideEdit();return;}
  const sy=canvas.clientHeight/painted.alto,sx=canvas.clientWidth/painted.ancho;
  const scale=painted.escala||1, down=painted.decor?.arriba||0;
  Object.assign(edit.style,{left:r.x*sx+'px',top:(r.y+down)*sy+'px',width:r.ancho*sx+'px',height:r.alto*sy+'px',fontSize:(Number(r.medidaTexto?.px)||r.tamanoDp*scale||14*scale)*sy+'px',fontFamily:"Roboto, 'Noto Sans', system-ui, sans-serif",fontWeight:String(r.peso||400),backgroundColor:r.campoFondo||'#fff',color:r.colorTexto||'#30323a',caretColor:r.colorTexto||'#30323a',backgroundImage:r.fondo?'none':'linear-gradient('+(r.colorTexto||'#30323a')+','+(r.colorTexto||'#30323a')+')',backgroundPosition:'center bottom',backgroundSize:'100% '+Math.max(1,scale*sy)+'px',backgroundRepeat:'no-repeat',paddingLeft:Math.max(0,(r.relleno?.izq||0)*scale*sx)+'px',paddingRight:Math.max(0,(r.relleno?.der||0)*scale*sx)+'px',paddingTop:Math.max(0,(r.relleno?.arr||0)*scale*sy)+'px',paddingBottom:Math.max(0,(r.relleno?.aba||0)*scale*sy)+'px'});
  edit.style.setProperty('--pista',r.colorPista||r.colorTexto||'#777');
}
function paint(){
  if(!modelo){canvas.getContext('2d').clearRect(0,0,canvas.width,canvas.height);painted=null;return;}
  offset=Math.min(offset,maxDesplazamiento(modelo));
  painted=pintarModelo(canvas,modelo,{ancho:canvas.clientWidth,alto:canvas.clientHeight,desplazamiento:offset});
  $('screen-description').textContent=[modelo.paquete,modelo.ejecucion?.error,modelo.dialogo?.titulo].filter(Boolean).join(' · ');
  if(editID)prepareEdit();
  const offer=modelo.ejecucion?.archivoCompartido;
  $('share').hidden=!offer;
  if(offer)$('offer').textContent=offer.nombre+' · '+offer.bytes+' bytes';
}
function hideEdit(){edit.hidden=true;editID=null;edit.blur();}
async function event(kind,value){
  if(!lease)return;
  const current=lease;
  const r=await (await api('event',{lease:current,kind,value})).json();
  if(lease!==current)return;
  modelo=r.modelo;paint();if(r.codigo)status(modelo?.ejecucion?.error||modelo?.error||'Evento rechazado por Go');
}
function write(){
  if(!editID||composing)return;
  const id=editID,value=edit.value;
  void schedule(()=>event('escribir',id+'/'+value));
}
edit.addEventListener('compositionstart',()=>composing=true);
edit.addEventListener('compositionend',()=>{composing=false;write();});
edit.addEventListener('input',write);
edit.addEventListener('blur',()=>{if(editID)hideEdit();});
edit.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key==='Escape')hideEdit();});
function openEdit(r,x){
  const nodo=nodosAplanados(painted.modelo).find(({nodo})=>nodo.idRef===r.idRef&&nodo.tipo===r.tipo)?.nodo;
  editID=r.idRef;
  edit.value=textoEditableDe(r,nodo);
  edit.placeholder=nodo?.pista||'';
  edit.hidden=false;prepareEdit();
  edit.focus();
  const ctx=canvas.getContext('2d');ctx.font=getComputedStyle(edit).font;
  const p=posicionCaretPorX(edit.value,x-r.x-(Number(r.relleno?.izq)||0)*(painted.escala||1),t=>ctx.measureText(t).width);
  edit.setSelectionRange(p,p);
}
canvas.addEventListener('click',e=>{
  if(!painted||busy)return;
  const rect=canvas.getBoundingClientRect(),x=(e.clientX-rect.left)*painted.ancho/rect.width,y=(e.clientY-rect.top)*painted.alto/rect.height;
  const modal=objetivoDialogoPintado(canvas.__dialogoPintado,x,y);
  if(modal){hideEdit();const id=modal.zona&&!modal.zona.editable?modal.zona.id:modal.accion;if(id)void schedule(()=>event('pulsar',id));return;}
  const yy=y-(painted.decor?.arriba||0);
  if(y>painted.alto-(painted.decor?.abajo||0))return;
  const r=editableEnPunto(painted.modelo,painted.ancho,painted.alto,x,yy,offset);
  if(r){openEdit(r,x);return;}
  hideEdit();
  const hit=oyenteEnPunto(painted.modelo,painted.ancho,painted.alto,x,yy,offset);
  if(hit)void schedule(()=>event('pulsar',hit.idRef));
});
canvas.addEventListener('wheel',e=>{if(!modelo||canvas.__dialogoPintado)return;e.preventDefault();hideEdit();offset=Math.max(0,Math.min(maxDesplazamiento(modelo),offset+e.deltaY/(painted?.escala||1)));paint();},{passive:false});
new ResizeObserver(paint).observe(screen);
function renderApps(rows){
  $('apps').replaceChildren();
  for(const a of rows){
    const li=document.createElement('li'),b=document.createElement('button'),t=document.createElement('span'),sub=document.createElement('small');
    b.type='button';b.dataset.package=a.paquete;
    let icon=imagenDePixeles(a.icono?.imagen);
    if(!icon){icon=document.createElement('img');icon.src='/android-icon.png';icon.alt='';}
    t.textContent=a.nombre;sub.textContent=a.paquete;t.append(sub);b.append(icon,t);li.append(b);$('apps').append(li);
    b.onclick=()=>void schedule(()=>start(a.paquete));
  }
}
async function refresh(){renderApps(await(await api('list')).json());}
async function start(paquete){
  hideEdit();busy=true;status('Abriendo en Go nativo…');offset=0;lease=null;modelo=null;paint();$('share').hidden=true;$('close').disabled=true;
  try{const r=await(await api('open',{paquete})).json();lease=r.lease;modelo=r.modelo;paint();status('Ejecutando '+paquete);$('close').disabled=false;}
  finally{busy=false;}
}
$('import-form').onsubmit=e=>{e.preventDefault();const file=$('apk').files[0];if(!file)return;void schedule(async()=>{if(lease)throw Error('Cierra la aplicación antes de importar');status('Importando e instalando…');renderApps(await(await api('install',file,true)).json());status('Instalación verificada');});};
$('close').onclick=()=>void schedule(async()=>{if(!lease)return;await api('close',{lease});lease=null;modelo=null;hideEdit();paint();$('share').hidden=true;$('close').disabled=true;status('Aplicación cerrada; APK conservado');});
$('cancel-share').onclick=()=>void schedule(async()=>{
  const offer=modelo?.ejecucion?.archivoCompartido;if(!offer||!lease)return;
  await api('cancel-share',{lease,id:offer.id});
  modelo.ejecucion.archivoCompartido=null;paint();status('Compartir cancelado; sesión conservada');
});
$('save').onclick=()=>void schedule(async()=>{
  const offer=modelo?.ejecucion?.archivoCompartido;if(!offer||!lease)return;
  // Este botón es el consentimiento explícito; el puente no se toca antes.
  $('save').disabled=true;
  try{const r=await api('share',{lease,id:offer.id}),blob=await r.blob();const url=URL.createObjectURL(blob),a=document.createElement('a');a.href=url;a.download=offer.nombre;a.click();setTimeout(()=>URL.revokeObjectURL(url),3000);modelo.ejecucion.archivoCompartido=null;paint();status('Descarga verificada SHA-256 '+r.headers.get('X-Content-SHA256'));}
  finally{$('save').disabled=false;}
});
let tick=false;
setInterval(()=>{if(lease&&!busy&&!tick&&modelo?.ejecucion?.relojPendiente&&!editID){tick=true;void schedule(()=>event('avanzar',50)).finally(()=>tick=false).catch(()=>{});}},100);
void schedule(refresh);
