const h = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;'), enc = new TextEncoder();
const JUEGOS: Record<string, (c: HTMLElement, valor: string) => void> = {
  // int8 y uint8 dan la vuelta al pasar su límite
  desborde(c) {
    let v = 126, u = 254; c.innerHTML = `<div class="jg-d"><div><b>int8</b><small>de -128 a 127</small><output></output><i class="ani"></i></div><div><b>uint8</b><small>de 0 a 255</small><output></output><i class="ani"></i></div></div><footer><p aria-live="polite"></p><button type="button" class="bt d" data-n="-1">Restar 1</button><button type="button" class="bt" data-n="1">Sumar 1</button></footer>`;
    const o = c.querySelectorAll('output'), a = c.querySelectorAll<HTMLElement>('.ani'), p = c.querySelector('p')!;
    const ve = (d = 0) => { const x = v + d, y = u + d; v = ((x + 128) & 255) - 128; u = y & 255; o[0].textContent = String(v); o[1].textContent = String(u); a[0].style.setProperty('--g', ((v + 128) / 255) * 100 + '%'); a[1].style.setProperty('--g', (u / 255) * 100 + '%'); const s = [x !== v && 'int8', y !== u && 'uint8'].filter(Boolean); o[0].classList.toggle('salta', x !== v); o[1].classList.toggle('salta', y !== u); p.textContent = s.length ? `${s.join(' y ')} pasó su límite y dio la vuelta.` : d ? 'Todavía cabe.' : 'Los dos están cerca de su límite.'; };
    c.querySelectorAll<HTMLButtonElement>('button').forEach((b) => { b.onclick = () => ve(+b.dataset.n!); }); ve();
  },
  // Al convertir a un tipo menor solo quedan los bits que caben
  convierte(c) {
    c.innerHTML = `<label class="jg-l">Un número <code>int</code><input type="range" min="-300" max="600" value="300"><output></output></label><div class="jg-t"></div><footer><p aria-live="polite"></p></footer>`; const r = c.querySelector('input')!, t = c.querySelector('.jg-t')!;
    const ve = () => { const n = +r.value, i8 = ((n + 128) & 255) - 128, u8 = n & 255; c.querySelector('output')!.textContent = String(n); t.innerHTML = [['float64(n)', n, 1], ['int8(n)', i8, +(i8 === n)], ['uint8(n)', u8, +(u8 === n)]].map(([a, b, ok]) => `<div class="${ok ? '' : 'mal'}"><code>${a}</code><b>${b}</b><small>${ok ? 'Igual' : 'Cambió'}</small></div>`).join(''); c.querySelector('p')!.textContent = i8 === n && u8 === n ? 'Cabe en todos los tipos.' : 'No cabe en alguno: Go corta los bits que sobran y no avisa.'; }; r.oninput = ve; ve();
  },
  // Un texto visto como letras, runas y bytes
  texto(c, valor) {
    c.innerHTML = `<label class="jg-l">Escribe algo<input type="text" maxlength="14" spellcheck="false"></label><div class="jg-r"></div><footer><p aria-live="polite"></p></footer>`; const e = c.querySelector('input')!, r = c.querySelector('.jg-r')!; e.value = valor || 'año 🚀';
    const ve = () => { const rs = [...e.value]; r.innerHTML = rs.map((x, i) => { const b = [...enc.encode(x)]; return `<div style="--c:var(--a${(i % 3) + 1})"><b>${x === ' ' ? '␣' : h(x)}</b><code>U+${x.codePointAt(0)!.toString(16).toUpperCase().padStart(4, '0')}</code><span>${b.map((y) => `<i>${y.toString(16).padStart(2, '0')}</i>`).join('')}</span></div>`; }).join(''); const n = enc.encode(e.value).length; c.querySelector('p')!.textContent = `${rs.length} ${rs.length === 1 ? 'runa' : 'runas'} y ${n} ${n === 1 ? 'byte' : 'bytes'}.`; }; e.oninput = ve; ve();
  },
  // a[i:j] como ventana sobre un arreglo
  ventana(c) {
    const A = [10, 20, 30, 40, 50, 60]; c.innerHTML = `<div class="jg-v">${A.map((x, i) => `<span><b>${x}</b><small>${i}</small></span>`).join('')}</div><label class="jg-l">Desde<input type="range" min="0" max="6" value="1"></label><label class="jg-l">Hasta<input type="range" min="0" max="6" value="4"></label><footer><p aria-live="polite"></p></footer>`; const [a, b] = c.querySelectorAll('input'), s = c.querySelectorAll('.jg-v span');
    const ve = (m: number) => { if (+a.value > +b.value) { if (m) a.value = b.value; else b.value = a.value; } const i = +a.value, j = +b.value; s.forEach((x, k) => { x.className = k >= i && k < j ? 'en' : k >= j ? 'cap' : ''; }); c.querySelector('p')!.innerHTML = `<code>s := a[${i}:${j}]</code> &nbsp; <code>len(s)</code> es ${j - i} y <code>cap(s)</code> es ${6 - i}`; }; a.oninput = () => ve(0); b.oninput = () => ve(1); ve(0);
  },
  // El orden de un mapa cambia en cada recorrido
  baraja(c) {
    const K = [['ana', 31], ['beto', 27], ['caro', 45], ['dani', 19]]; let n = 0; c.innerHTML = `<div class="jg-b"></div><footer><p aria-live="polite"></p><button type="button" class="bt">Recorrer otra vez</button></footer>`; const z = c.querySelector('.jg-b')!;
    const ve = () => { n++; const i = Math.floor(Math.random() * 4), o = K.map((_, k) => K[(k + i) % 4]); if (Math.random() < 0.5) o.reverse(); z.insertAdjacentHTML('afterbegin', `<ol><li class="nn">Vuelta ${n}</li>${o.map((x) => `<li style="--c:var(--a${(K.indexOf(x) % 3) + 1})">${x[0]}: ${x[1]}</li>`).join('')}</ol>`); while (z.children.length > 4) z.lastElementChild!.remove(); c.querySelector('p')!.textContent = 'Mismo mapa, otro orden. A veces se repite por azar.'; }; c.querySelector('button')!.onclick = ve; ve(); ve();
  },
  // append duplica la capacidad mientras el slice es pequeño
  crece(c) {
    let n = 0, k = 2, m = 0; c.innerHTML = `<div class="jg-v"></div><footer><p aria-live="polite"></p><button type="button" class="bt d">Vaciar</button><button type="button" class="bt">append</button></footer>`; const [v, b] = c.querySelectorAll('button'), z = c.querySelector('.jg-v')!, p = c.querySelector('p')!;
    const ve = (muda: boolean) => { z.innerHTML = Array.from({ length: k }, (_, i) => `<span class="${i < n ? 'en' : 'cap'} ${muda ? 'muda' : ''}"><b>${i < n ? i + 1 : '·'}</b></span>`).join(''); p.innerHTML = `<code>len</code> ${n}, <code>cap</code> ${k}. ${muda ? 'No cabía: arreglo nuevo y copia.' : n ? 'Había sitio.' : 'Pulsa append.'} Mudanzas: ${m}.`; };
    b.onclick = () => { let q = false; if (n === 16) { n = m = 0; k = 2; return ve(false); } if (n === k) { k *= 2; m++; q = true; } n++; ve(q); }; v.onclick = () => { n = m = 0; k = 2; ve(false); }; ve(false);
  },
  // La suma de decimales guarda un error diminuto
  decimal(c) {
    let n = 0, s = 0; c.innerHTML = `<div class="jg-d"><div><b>float64</b><small>sumando 0.1</small><output></output></div><div><b>int, en centavos</b><small>sumando 10</small><output></output></div></div><footer><p aria-live="polite"></p><button type="button" class="bt">Sumar otra vez</button></footer>`; const o = c.querySelectorAll('output');
    const ve = () => { n = n === 12 ? 1 : n + 1; s = n === 1 ? 0.1 : s + 0.1; o[0].textContent = String(s); o[1].textContent = String(n * 10); const mal = String(s).length > 4; o[0].classList.toggle('salta', mal); c.querySelector('p')!.textContent = `${n} ${n === 1 ? 'suma' : 'sumas'}. ${mal ? 'El decimal ya no es exacto.' : 'Los dos dicen lo mismo.'}`; }; c.querySelector('button')!.onclick = ve; ve(); ve(); ve();
  },
};
document.querySelectorAll<HTMLElement>('[data-juega]').forEach((c) => JUEGOS[c.dataset.juega!](c, c.dataset.valor!));
