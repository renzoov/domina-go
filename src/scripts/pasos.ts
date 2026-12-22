// Reproductor común de los gráficos por pasos. Cada cuadro ya viene en la página; aquí solo se cambia cuál se ve.
import { quieto } from '../lib/tormenta.js';
const NS = 'http://www.w3.org/2000/svg';
/** Flechas eléctricas entre celdas del cuadro visible */
function flechas(caja: HTMLElement) {
  const svg = caja.querySelector<SVGSVGElement>('.lazos'), cuadro = caja.querySelector<HTMLElement>('[data-cuadro]:not([hidden])'); if (!svg || !cuadro) return;
  const o = svg.getBoundingClientRect(); svg.setAttribute('viewBox', `0 0 ${o.width} ${o.height}`); svg.replaceChildren();
  for (const [de, a] of JSON.parse(cuadro.dataset.lazos ?? '[]') as [string, string][]) {
    const A = cuadro.querySelector(`[data-c="${de}"]`)?.getBoundingClientRect(), B = cuadro.querySelector(`[data-c="${a}"]`)?.getBoundingClientRect(); if (!A || !B) continue;
    const abajo = B.top >= A.bottom - 2, x1 = A.left + A.width / 2 - o.left, y1 = (abajo ? A.bottom : A.top) - o.top, x2 = B.left + B.width / 2 - o.left, y2 = (abajo ? B.top - 9 : B.bottom + 9) - o.top;
    const m = (y1 + y2) / 2, q = abajo ? 1 : -1, fa = +de.split('.')[0], fb = +a.split('.')[0];
    // Si salta filas, rodea por la derecha las celdas de en medio para no taparlas
    const medio = [...cuadro.querySelectorAll<HTMLElement>('[data-c]')].filter((c) => { const f = +c.dataset.c!.split('.')[0]; return f > Math.min(fa, fb) && f < Math.max(fa, fb); });
    const borde = Math.min(o.width - 6, Math.max(x1, ...medio.map((c) => c.getBoundingClientRect().right - o.left + 16)));
    const d = medio.length ? `M${x1} ${y1}L${x1} ${y1 + 9 * q}L${borde} ${y1 + 9 * q}L${borde} ${y2 - 7 * q}L${x2} ${y2 - 7 * q}L${x2} ${y2}` : `M${x1} ${y1}L${x1} ${m - 5 * q}L${(x1 + x2) / 2 + 6} ${m - 5 * q}L${(x1 + x2) / 2 - 6} ${m + 5 * q}L${x2} ${m + 5 * q}L${x2} ${y2}`;
    for (const c of ['z0', 'z1']) { const p = document.createElementNS(NS, 'path'); p.setAttribute('d', d); p.setAttribute('class', c); svg.append(p); }
    const t = document.createElementNS(NS, 'path'); t.setAttribute('d', `M${x2 - 7} ${y2}h14l-7 ${10 * q}z`); t.setAttribute('class', 'zp'); svg.append(t);
  }
}
document.querySelectorAll<HTMLElement>('[data-pasos]').forEach((caja) => {
  const cuadros = [...caja.querySelectorAll<HTMLElement>('[data-cuadro]')], frase = caja.querySelector<HTMLElement>('.fr')!, textos = JSON.parse(caja.dataset.pasos!) as string[], lineas = JSON.parse(caja.dataset.lineas ?? '[]') as (number | number[])[];
  const bts = [...caja.querySelectorAll<HTMLButtonElement>('.md button')], out = caja.querySelector('.md output')!, cod = caja.querySelector<HTMLElement>('.cod'), fin = textos.length - 1; let i = 0, reloj = 0;
  const pon = () => {
    cuadros.forEach((c, k) => { c.hidden = k !== i; }); frase.innerHTML = textos[i]; out.textContent = `${i + 1} de ${fin + 1}`; bts[0].disabled = i === 0; bts[1].disabled = i === fin;
    if (cod) { const ls = cod.querySelectorAll<HTMLElement>('.l'); ls.forEach((l, k) => { const x = lineas[i]; if (Array.isArray(x)) x.forEach((n, g) => l.classList.toggle('g' + g, n === k + 1)); else l.classList.toggle('on', k + 1 === x); }); const on = ls[[lineas[i]].flat()[0] - 1]; if (on && cod.scrollHeight > cod.clientHeight + 4) cod.scrollTop = on.offsetTop - cod.offsetTop - cod.clientHeight / 2; }
    flechas(caja);
  };
  const para = () => { clearInterval(reloj); reloj = 0; bts[2].textContent = 'Reproducir'; };
  bts.forEach((b) => { b.onclick = () => {
    const a = +b.dataset.a!; if (a) { para(); i = Math.max(0, Math.min(fin, i + a)); return pon(); } if (reloj) return para(); if (i === fin) { i = 0; pon(); }
    b.textContent = 'Pausar'; reloj = window.setInterval(() => { i++; pon(); if (i >= fin) para(); }, quieto ? 3200 : 2300);
  }; });
  new ResizeObserver(() => flechas(caja)).observe(caja); pon();
});
