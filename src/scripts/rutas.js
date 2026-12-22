// Barra de rutas: rayos entre segmentos, corriente bajo la activa y descarga al cambiar.
// @ts-nocheck
import{I,Y,R,luz,sua,arco,vive}from'../lib/tormenta.js';
export function barraRutas(){const C=[I,Y,R],top=document.querySelector('.top'),bs=[...top.querySelectorAll('button')],c=document.createElement('canvas');c.setAttribute('aria-hidden','true');top.append(c);
let ac=0,de=0,t0=-9,hov=-1;const lee=()=>{const n=bs.findIndex(b=>b.getAttribute('aria-pressed')==='true');if(n>=0&&n!==ac){de=ac;ac=n;t0=performance.now()/1000}document.body.dataset.ruta=ac};lee();t0=-9;new MutationObserver(lee).observe(top,{attributes:true,subtree:true,attributeFilter:['aria-pressed']});
bs.forEach((b,i)=>{b.addEventListener('pointerenter',()=>hov=i);b.addEventListener('pointerleave',()=>hov=-1)});
vive(c,(x,w,h,t)=>{const r=bs.map(b=>({x:b.offsetLeft,y:b.offsetTop,w:b.offsetWidth,h:b.offsetHeight})),d=t-t0;x.globalCompositeOperation='lighter';x.lineJoin='round';
/* rayos que separan las rutas */
for(let i=1;i<3;i++){const a=r[i],X=a.x-3,viva=ac===i||ac===i-1||hov===i||hov===i-1,k=viva?.75+.25*Math.sin(t*2.2+i*2):.4,col=ac===i||hov===i?C[i]:ac===i-1||hov===i-1?C[i-1]:'#7a8bff';for(const[g,o,q]of[[8,.22,col],[2.6,1,viva?'#ffffff':col]]){x.beginPath();x.moveTo(X+15+3,a.y-5);x.lineTo(X+4,a.y+a.h*.58);x.lineTo(X+11,a.y+a.h*.42);x.lineTo(X-3,a.y+a.h+5);x.strokeStyle=q;x.globalAlpha=k*o;x.lineWidth=g;x.stroke()}x.globalAlpha=1}
/* la corriente avanza por debajo de la ruta activa */
const a=r[ac],y=a.y+a.h+6;x.fillStyle=C[ac];x.globalAlpha=.45;x.fillRect(a.x+4,y-1,a.w-22,2);x.globalAlpha=1;for(let k=0;k<2;k++){const u=(t*.38+k*.5)%1,X=a.x+4+u*(a.w-22);for(let j=0;j<7;j++)luz(x,Math.max(a.x+4,X-j*5),y,j?6-j*.5:11,C[ac],(j?.5-j*.06:1)*Math.min(1,Math.sin(u*Math.PI)*3))}
/* al cambiar, una descarga salta por encima de la barra */
if(d>=0&&d<.9){const p=r[de],q=r[ac],A=p.x+p.w/2,B=q.x+q.w/2,s=sua(d/.38),f=1-sua((d-.45)/.45),Z=A+(B-A)*s;arco(x,A,p.y-4,Z,q.y-4,C[ac],f,11,t,ac*19);arco(x,A,p.y-2,Z,q.y-2,'#ffffff',f*.6,8,t,ac*37);luz(x,Z,q.y-4,26,C[ac],f);for(const X of[q.x+8,q.x+q.w-10])if(s===1)arco(x,B,q.y-3,X,q.y+q.h/2,C[ac],f*.8,6,t,X)}})}
