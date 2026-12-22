// Franja de tres carriles, firma animada y descarga hacia el botón de GitHub.
// @ts-nocheck
import{I,Y,R,B,quieto,luz,sua,arco,vive}from'../lib/tormenta.js';const T=Math.PI*2;
const TX='@renzoov',F="700 38px 'Chakra Petch'",YB=40;
const carriles=(x,w,h,t)=>{for(let l=0;l<3;l++){const y=h*(.22+l*.28),c=[I,Y,R][l];x.fillStyle=c;x.globalAlpha=.22;x.fillRect(0,y-1,w,2);x.globalAlpha=1;for(let k=0;k<7;k++){const X=((t*(70+l*38+k*7)+k*w/6.3+l*90)%(w+160))-60;for(let j=0;j<12;j++)luz(x,X-j*6,y,j?9-j*.55:16,c,j?.6-j*.045:1)}}};
const firma=(()=>{let P;const pos=x=>{if(P)return P;x.font=F;const w=x.measureText(TX).width,o=(236-w)/2;return P=[...TX].map((c,i)=>{const X=o+x.measureText(TX.slice(0,i)).width;return{c,X,w:x.measureText(c).width}})};
const pon=(x,c,a=1,dx=0,dy=0)=>{x.fillStyle=c;x.globalAlpha=a;for(const l of pos(x))x.fillText(l.c,l.X+dx,YB+dy);x.globalAlpha=1},let1=(x,l,c,a,X=l.X,y=YB)=>{x.fillStyle=c;x.globalAlpha=a;x.fillText(l.c,X,y);x.globalAlpha=1},ini=x=>pos(x)[0].X,fin=x=>pos(x).at(-1).X+pos(x).at(-1).w;
const con=(x,f)=>{x.shadowBlur=14;f();x.shadowBlur=0};
return (x,t)=>{x.shadowColor=I;con(x,()=>pon(x,B));const L=pos(x),s=t*1.5,k=Math.floor(s),f=s-k,a=Math.sin(f*Math.PI);for(const o of[0,4]){const i=(k*3+o)%7,p=L[i],q=L[i+1];arco(x,p.X+p.w/2,24,q.X+q.w/2,24,o?R:Y,a,9,t*.8,k*7+o);let1(x,p,o?R:Y,a);let1(x,q,o?R:Y,a)}}})();
/* lienzo de 250×64: firma a .72 desde x=-12; botón de 40 centrado en (196,32) */
const E=.72,BX=196,BY=32,BL=20;
export function pie(el){const [fr,zo]=el.querySelectorAll('canvas'),a=el.querySelector('.pt-zona a');let on=0,k=0,ini=0;vive(fr,carriles);
document.fonts.load(F,TX).finally(()=>{const re=vive(zo,(x,w,h,t,dt)=>{x.globalCompositeOperation='source-over';x.save();x.translate(-12,BY-40*E);x.scale(E,E);x.font=F;x.textBaseline='middle';firma(x,t);x.restore();x.shadowBlur=0;
k=quieto?on:Math.max(0,Math.min(1,k+(on?dt*5:-dt*3)));if(!k)return;x.globalCompositeOperation='lighter';
/* 1: dos arcos unen la última letra con el botón y un dato los cruza */
const X0=137,X1=BX-BL,s=((t-ini)*1.15)%1,q=sua(s/.55);arco(x,X0,BY+2,X1,BY-7,I,k,7,t*.9,3);arco(x,X0,BY+2,X1,BY+9,R,k*.8,7,t*.9,40);if(s<.55)luz(x,X0+(X1-X0)*q,BY+2-3*q,11,Y,k);
/* 2: al llegar, la corriente rodea el botón por arriba y por abajo hasta encontrarse */
const u=sua((s-.4)/.5),per=4*(2*BL-20)+T*10,rec=()=>{x.beginPath();x.moveTo(BX-BL,BY);x.lineTo(BX-BL,BY-BL+10);x.arcTo(BX-BL,BY-BL,BX-BL+10,BY-BL,10);x.lineTo(BX+BL-10,BY-BL);x.arcTo(BX+BL,BY-BL,BX+BL,BY-BL+10,10);x.lineTo(BX+BL,BY+BL-10);x.arcTo(BX+BL,BY+BL,BX+BL-10,BY+BL,10);x.lineTo(BX-BL+10,BY+BL);x.arcTo(BX-BL,BY+BL,BX-BL,BY+BL-10,10);x.closePath()};
const v=quieto?1:u,ap=quieto?1:1-sua((s-.88)/.12);for(const[c,sg]of[[I,1],[R,-1]]){for(const[g,o]of[[7,.25],[2.4,1]]){rec();x.setLineDash([per*.5*v,per]);x.lineDashOffset=sg>0?0:per*.5*v;if(sg<0){x.setLineDash([per*.5*v,per-per*.5*v])}x.strokeStyle=c;x.lineWidth=g;x.globalAlpha=k*o*(v>.01?ap:0);x.stroke()}}x.setLineDash([]);x.globalAlpha=1;
/* 3: donde se encuentran salen tres arcos cortos hacia fuera */
const z=Math.max(0,Math.sin(Math.min(1,Math.max(0,(s-.78)/.22))*Math.PI))*k;if(z>0){for(let i=-1;i<2;i++)arco(x,BX+BL,BY+i*5,BX+BL+24-Math.abs(i)*6,BY+i*20,[R,Y,I][i+1],z,5,t*.8,60+i*9);luz(x,BX+BL,BY,14,B,z)}});
const p=v=>()=>{if(v&&!on)ini=performance.now()/1000;on=v;re()};a.addEventListener('pointerenter',p(1));a.addEventListener('pointerleave',p(0));a.addEventListener('focus',p(1));a.addEventListener('blur',p(0))})}
