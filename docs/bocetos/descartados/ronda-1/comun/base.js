const LISTA = [['01-pista','Pista'],['02-telar','Telar'],['03-tubos','Tubos'],['04-secuenciador','Secuenciador'],['05-puerto','Puerto'],['06-colmena','Colmena'],['07-luz-verde','Luz verde'],['08-malabares','Malabares'],['09-ventanas','Ventanas'],['10-canicas','Canicas']];
const AUTORES = [{ n:'Robert Griesemer', t:'Venía de trabajar en V8, el motor de JavaScript de Chrome.' },{ n:'Rob Pike', t:'Creó UTF-8 con Ken Thompson.' },{ n:'Ken Thompson', t:'Creó Unix con Dennis Ritchie.' }];
const LINEAS = [{ n:'El lenguaje', s:13, l:110, t:'Desde tu primer programa hasta los genéricos.' },{ n:'Go en el día a día', s:19, l:171, t:'Goroutines, servicios web, datos y pruebas.' },{ n:'Por dentro', s:4, l:36, t:'El planificador, la memoria y el compilador.' }];
const OBRAS = [{ n:'Docker', t:'Empaqueta programas en contenedores.' },{ n:'Kubernetes', t:'Reparte contenedores entre servidores.' },{ n:'Terraform', t:'Crea servidores a partir de archivos.' }];
const PROG = `package main

import "fmt"

func saludar(ch chan string) {
	ch <- "Hola"
}

func main() {
	ch := make(chan string)
	go saludar(ch)
	mensaje := <-ch
	fmt.Println(mensaje)
}`;
const PASOS = [
  { l:10, main:'corre', sal:'no', m:null, t:'main crea el canal ch. Todavía está vacío.' },
  { l:11, main:'corre', sal:'corre', m:null, t:'go pone en marcha otra goroutine: saludar. Ahora hay dos.' },
  { l:12, main:'espera', sal:'corre', m:null, t:'main quiere recibir, pero nadie ha enviado nada. Se queda esperando.' },
  { l:6, main:'espera', sal:'corre', m:'sal', t:'saludar tiene listo su mensaje: "Hola".' },
  { l:6, main:'espera', sal:'corre', m:'tubo', t:'El mensaje cruza el canal, de una goroutine a la otra.' },
  { l:12, main:'corre', sal:'fin', m:'main', t:'main lo recibe y despierta. saludar ya terminó.' },
  { l:13, main:'fin', sal:'fin', m:'main', t:'main imprime "Hola" y el programa termina.' }];
const ESTADO = { corre:'trabaja', espera:'espera', fin:'terminó', no:'no existe' };
const quieto = matchMedia('(prefers-reduced-motion:reduce)').matches;
const esc = s => s.replace(/&/g,'&amp;').replace(/</g,'&lt;');
const pinta = s => esc(s).replace(/("[^"]*")|\b(package|import|func|go|chan|string)\b|\b(\w+)(?=\()/g,(m,a,b,c)=>a?`<span class="s">${a}</span>`:b?`<span class="k">${b}</span>`:`<span class="f">${c}</span>`);
const codigo = () => `<pre class="codigo" tabindex="0" aria-label="Código de ejemplo"><code>${PROG.split('\n').map((l,i)=>`<span class="l" data-l="${i+1}">${pinta(l)||' '}</span>`).join('')}</code></pre>`;
/* Lienzo animado: dibuja solo cuando se ve */
function lienzo(el, dibuja) {
  const c = document.createElement('canvas'); c.setAttribute('aria-hidden','true'); el.prepend(c); const x = c.getContext('2d'); let w,h,ve=false,id=0;
  const cuadro = t => { x.setTransform(c.width/w,0,0,c.height/h,0,0); x.clearRect(0,0,w,h); dibuja(x,w,h,t/1000); if (ve && !quieto) id = requestAnimationFrame(cuadro); };
  const mide = () => { w = el.clientWidth||1; h = el.clientHeight||1; const d = Math.min(devicePixelRatio,2); c.width = w*d; c.height = h*d; if (quieto) cuadro(9000); };
  new ResizeObserver(mide).observe(el); mide();
  new IntersectionObserver(([e]) => { ve = e.isIntersecting; cancelAnimationFrame(id); if (ve && !quieto) id = requestAnimationFrame(cuadro); }).observe(el);
}
function boceto(d) {
  const menu = (k, abierta) => { const L = TEMARIO[k]; return `<a class="lt" href="#">Línea ${k+1}: ${L.n}</a><p class="cu">0 de ${L.s.reduce((a,s)=>a+s.l.length,0)} lecciones leídas</p><ol class="secs">${L.s.map(s=>`<li><details${s.n===abierta?' open':''}><summary><i class="mk" aria-hidden="true"></i><span class="nu">${s.n}</span><span>${esc(s.t)}</span><span class="co">0/${s.l.length}</span></summary><ol class="les">${s.l.map((l,i)=>`<li>${[0,1,2,3,18].includes(s.n)?`<a href="#leccion"${s.n===18&&i===3&&abierta===18?' aria-current="page"':''}>${esc(l)}</a>`:`<span>${esc(l)}</span>`}</li>`).join('')}</ol></details></li>`).join('')}</ol><p class="lt pc">Para el camino</p><ul class="pca"><li><a href="#">Novedades de Go</a></li><li><a href="#">Glosario</a></li><li><a href="#">Mi progreso</a></li></ul>`; };
  const yo = LISTA.findIndex(x => location.pathname.includes(x[0])), logo = `<i class="ico" aria-hidden="true">${d.ico||'go'}</i><span>domina<b>.go</b><small>${d.lema}</small></span>`;
  document.body.insertAdjacentHTML('beforeend', `
<div class="web"><aside class="lat"><a class="logo" href="#" aria-label="domina.go: ir al inicio">${logo}</a><button class="abrir" aria-expanded="false">Temario y buscador</button><div class="in"><label class="bus"><span>Buscar un tema</span><input type="search" placeholder="Buscar un tema"></label><nav class="menu" aria-label="Temario"></nav></div></aside>
<div class="der"><header class="top"><div class="sel" role="group" aria-label="Línea">${TEMARIO.map((l,i)=>`<button data-k="${i}">${l.n}</button>`).join('')}</div></header><div id="portada">
<main>${d.hero}
<section class="sec s-aut"><h2>${d.tAut||'Un lenguaje con tres firmas'}</h2><ul class="aut">${AUTORES.map((a,i)=>`<li>${d.autor?d.autor(a,i):`<h3>${a.n}</h3><p>${a.t}</p>`}</li>`).join('')}</ul></section>
<section class="sec s-pru"><div class="prueba"><div><h2>Pruébalo aquí</h2><p>Dos goroutines y un canal. Cambia el saludo y ejecútalo: el compilador de Go corre en tu navegador.</p><div class="btns"><a class="btn" href="#leccion">Ejecutar (19 MB)</a></div></div><div>${codigo()}<div class="salida"><b>Salida</b>Hola</div></div></div></section>
<section class="sec s-cam" id="camino"><h2>${d.tCam||'Tu camino en tres líneas'}</h2><ol class="cam">${LINEAS.map((a,i)=>`<li>${d.linea?d.linea(a,i):`<h3>${a.n}</h3><p>${a.t}</p><p>${a.s} secciones, ${a.l} lecciones</p>`}</li>`).join('')}</ol><div class="btns" style="margin-top:28px"><a class="btn" href="#leccion">Empiezo de cero</a><a class="btn b2" href="#leccion">Ya sé programar</a></div></section>
<section class="sec s-obr"><h2>Hecho con Go</h2><ul class="obr">${OBRAS.map((a,i)=>`<li>${d.obra?d.obra(a,i):`<h3>${a.n}</h3><p>${a.t}</p>`}</li>`).join('')}</ul></section></main></div>
<div id="leccion" hidden>
<main class="cont"><header><h1>Canales: pasar datos</h1><p class="preg">Dos goroutines trabajan a la vez. ¿Cómo le entrega una su resultado a la otra?</p></header>
<section><h2>Míralo</h2><div class="jug"><div class="dos"><div class="dib"><svg viewBox="0 0 480 ${d.alto||300}" role="img" aria-label="Las goroutines main y saludar, unidas por el canal ch"><g class="esc"></g><g class="msg" style="opacity:0">${d.ficha}</g></svg></div>${codigo()}</div><p class="frase" aria-live="polite"></p><div class="mandos"><button data-a="-1">Anterior</button><button data-a="1">Siguiente</button><button data-a="0">Reproducir</button><output></output></div></div></section>
<section><h2>La idea</h2><p>Un canal une dos goroutines. Una envía con <code class="i">ch &lt;- valor</code> y la otra recibe con <code class="i">&lt;-ch</code>.</p><p style="margin-top:12px">Si una llega antes, <strong>espera a la otra</strong>. Por eso el canal entrega el dato y, además, pone de acuerdo a las dos.</p></section>
<section class="ojo"><h2>Ojo con esto</h2><p>Si nadie va a recibir, quien envía espera para siempre. Go lo detecta cuando todas están dormidas:</p><div class="salida">fatal error: all goroutines are asleep - deadlock!</div></section>
<section><h2>¿Quién espera a quién?</h2><p>Si <code class="i">saludar</code> tarda dos segundos en enviar, ¿qué hace <code class="i">main</code> en la línea 12?</p><div class="ops"><button>Sigue de largo con un texto vacío</button><button data-si>Espera hasta que llegue el mensaje</button><button>El programa falla</button></div><p class="dice" aria-live="polite" style="margin-top:12px"></p></section>
<section class="res"><h2>En resumen</h2><ul><li>Un canal pasa datos de una goroutine a otra.</li><li>Enviar y recibir esperan a que la otra parte esté lista.</li><li>Si nadie recibe, quien envía se queda bloqueado.</li></ul></section></main></div>
<footer class="pie"><p><b>domina.go</b>: Go de cero a fondo, en español y gratis. Tu progreso se guarda solo en este navegador.</p><p>Creado por <b>@renzoov</b>. Código verificado con Go 1.27.3.</p></footer></div></div>
<nav class="ctl" aria-label="Bocetos"><a href="index.html">Todos</a><a data-ir="${(yo+9)%10}" aria-label="Boceto anterior">‹</a><a data-ir="${(yo+1)%10}" aria-label="Boceto siguiente">›</a><a href="#" data-v="p">Portada</a><a href="#leccion" data-v="l">Lección</a><a class="n">${yo+1}. ${LISTA[yo][1]}</a></nav>`);
  const $ = q => document.querySelector(q), P = $('#portada'), L = $('#leccion');
  const linea = (k,a) => { $('.menu').innerHTML = menu(k,a); document.querySelectorAll('.sel button').forEach((b,i)=>b.setAttribute('aria-pressed',i===k)); const c = $('.menu [aria-current]'), z = $('.lat'); if (c && innerWidth > 860) z.scrollTop = c.offsetTop - 330; };
  document.querySelectorAll('.sel button').forEach(b => b.onclick = () => linea(+b.dataset.k, -1));
  $('.abrir').onclick = e => e.target.setAttribute('aria-expanded', $('.lat').classList.toggle('ab'));
  const ver = () => { const l = location.hash === '#leccion'; if (P.hidden !== l) { P.hidden = l; L.hidden = !l; scrollTo(0,0); } linea(l?1:0, l?18:-1); document.querySelectorAll('.ctl [data-ir]').forEach(a => a.href = LISTA[a.dataset.ir][0] + '.html' + (l?'#leccion':'')); document.querySelectorAll('.ctl [data-v]').forEach(a => (a.dataset.v==='l')===l ? a.setAttribute('aria-current','true') : a.removeAttribute('aria-current')); };
  addEventListener('hashchange', ver); ver();
  let i = +(new URLSearchParams(location.search).get('paso')||0), reloj = 0; const play = $('[data-a="0"]'), msg = $('.msg');
  const pon = () => { const s = PASOS[i]; $('.esc').innerHTML = d.jugador(s); if (s.m) msg.style.transform = `translate(${d.donde[s.m][0]}px,${d.donde[s.m][1]}px)`; else msg.style.transform = `translate(${d.donde.sal[0]}px,${d.donde.sal[1]}px)`; msg.style.opacity = s.m?1:0; $('.frase').textContent = s.t; $('.mandos output').textContent = `${i+1} de ${PASOS.length}`; document.querySelectorAll('.jug .l').forEach(e => e.classList.toggle('on', +e.dataset.l===s.l)); };
  const para = () => { clearInterval(reloj); reloj = 0; play.textContent = 'Reproducir'; };
  document.querySelectorAll('.mandos button').forEach(b => b.onclick = () => { const a = +b.dataset.a; if (a) { para(); i = Math.max(0,Math.min(PASOS.length-1,i+a)); return pon(); } if (reloj) return para(); if (i===PASOS.length-1) i = -1; const av = () => { i++; pon(); if (i===PASOS.length-1) para(); }; play.textContent = 'Pausar'; reloj = setInterval(av,1700); av(); });
  pon();
  document.querySelectorAll('.ops button').forEach(b => b.onclick = () => { const si = 'si' in b.dataset; document.querySelectorAll('.ops button').forEach(x => x.className = ''); b.className = si?'si':'no'; $('.dice').textContent = si ? 'Correcto. Recibir de un canal vacío deja a la goroutine en espera.' : 'Todavía no. Vuelve al paso 3 de la animación y mira qué hace main.'; });
  d.listo && d.listo($);
}
