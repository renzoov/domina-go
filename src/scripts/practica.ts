// Cuadro «¡A practicar!»: un ejercicio a la vez. Al acertar, la corriente salta al siguiente.
import type { Editor } from './editor';
import { correrEn } from './consola';
import { estaOcupado } from './motor';
import { datos, marcarEjercicio, marcarLeida } from './progreso';
document.querySelectorAll<HTMLElement>('[data-practica]').forEach((caja) => {
  const leccion = caja.dataset.practica!, retos = [...caja.querySelectorAll<HTMLElement>('[data-ej]')], pasos = [...caja.querySelectorAll<HTMLButtonElement>('.pr-pasos button')], hilos = [...caja.querySelectorAll('.pr-pasos svg')], cuenta = caja.querySelector('[data-cuenta]')!;
  const idDe = (i: number) => `${leccion}#${retos[i].dataset.ej}`, hecho = retos.map((_, i) => !!datos().ej[idDe(i)]); let n = 0;
  const tope = () => { const k = hecho.indexOf(false); return k < 0 ? retos.length - 1 : k; };
  const barra = () => {
    pasos.forEach((b, i) => { b.setAttribute('aria-selected', String(i === n)); b.tabIndex = i === n ? 0 : -1; b.classList.toggle('ok', hecho[i]); b.textContent = hecho[i] ? '✓' : String(i + 1); b.disabled = i > tope(); });
    hilos.forEach((h, i) => h.classList.toggle('viva', hecho[i])); cuenta.textContent = `${hecho.filter(Boolean).length} de ${retos.length}`;
  };
  const ver = (i: number) => { n = i; retos.forEach((r, k) => { r.hidden = k !== i; }); barra(); };
  pasos.forEach((b, i) => { b.onclick = () => ver(i); b.onkeydown = (e) => { const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0; const k = i + d; if (d && pasos[k] && !pasos[k].disabled) { ver(k); pasos[k].focus(); } }; });
  retos.forEach((r, i) => {
    const q = <T extends HTMLElement>(s: string) => [...r.querySelectorAll<T>(s)], nota = q('.pr-n')[0], sig = q<HTMLButtonElement>('.pr-sig')[0], ult = i === retos.length - 1, reinicia: (() => void)[] = [], cierra: (() => void)[] = [];
    const pinSig = () => { sig.disabled = !hecho[i]; sig.textContent = !hecho[i] ? 'Acierta para continuar' : ult ? 'Practicar otra vez' : 'Siguiente ejercicio'; };
    const di = (bien: boolean, t: string) => { nota.className = bien ? 'pr-n' : 'pr-n no'; const b = document.createElement('b'), s = document.createElement('span'); b.textContent = bien ? 'Correcto. ' : 'Todavía no. '; s.innerHTML = t; nota.replaceChildren(b, s); };
    const bien = (nuevo = true) => { hecho[i] = true; di(true, r.dataset.bien!); cierra.forEach((f) => f()); if (nuevo) { marcarEjercicio(idDe(i)); if (hecho.every(Boolean)) marcarLeida(leccion, true); } barra(); pinSig(); };
    const mal = (t = r.dataset.mal!) => di(false, t);
    // Elegir una opción
    const ops = q<HTMLButtonElement>('.pr-ops button');
    if (ops.length) { const ok = ops.find((b) => b.dataset.k === r.dataset.correcta)!; ops.forEach((b) => { b.onclick = () => { if (b === ok) bien(); else { b.className = 'mal'; b.disabled = true; mal(); } }; }); cierra.push(() => { ok.className = 'bien'; ops.forEach((b) => { b.disabled = true; }); }); reinicia.push(() => ops.forEach((b) => { b.disabled = false; b.className = ''; })); }
    // Escribir la salida
    const form = q<HTMLFormElement>('.pr-esc')[0];
    if (form) { const c = form.querySelector<HTMLInputElement | HTMLTextAreaElement>('input,textarea')!, lim = (s: string) => s.trim().split('\n').map((l) => l.trim().replace(/\s+/g, ' ')).join('\n'), bt = form.querySelector('button')!;
      form.onsubmit = (e) => { e.preventDefault(); if (!c.value.trim()) return c.focus(); if (lim(c.value) === lim(r.dataset.salida!)) bien(); else { c.className = 'mal'; mal(); } };
      cierra.push(() => { c.value = r.dataset.salida!; c.className = 'bien'; c.disabled = bt.disabled = true; }); reinicia.push(() => { c.value = ''; c.className = ''; c.disabled = bt.disabled = false; }); }
    // ¿Quién espera a quién?: un estado por goroutine
    const qe = q<HTMLFormElement>('.pr-qe')[0];
    if (qe) { const fs = [...qe.querySelectorAll<HTMLFieldSetElement>('fieldset')], bt = qe.querySelector('button')!, puesto = (f: HTMLElement) => f.querySelector<HTMLInputElement>('input:checked')?.value;
      qe.onchange = () => { bt.disabled = !fs.every(puesto); fs.forEach((f) => f.classList.remove('mal')); nota.replaceChildren(); };
      qe.onsubmit = (e) => { e.preventDefault(); const no = fs.filter((f) => puesto(f) !== f.dataset.e); if (!no.length) return bien(); no.forEach((f) => f.classList.add('mal')); mal(); };
      cierra.push(() => { fs.forEach((f) => { f.classList.remove('mal'); f.classList.add('bien'); f.querySelector<HTMLInputElement>(`input[value=${f.dataset.e}]`)!.checked = true; f.disabled = true; }); bt.disabled = true; }); reinicia.push(() => { fs.forEach((f) => { f.classList.remove('bien'); f.disabled = false; }); qe.reset(); bt.disabled = true; }); }
    // Ordenar líneas
    const lin = q<HTMLButtonElement>('.pr-lin button');
    if (lin.length) { let p: number[] = []; const num = () => lin.forEach((b, k) => { const x = p.indexOf(k); b.classList.toggle('puesta', x >= 0); b.querySelector('i')!.textContent = x < 0 ? '' : String(x + 1); }), sol = lin.map((_, k) => k).sort((a, b) => +lin[a].dataset.k! - +lin[b].dataset.k!);
      lin.forEach((b, k) => { b.onclick = () => { p = p.includes(k) ? p.filter((v) => v !== k) : [...p, k]; nota.replaceChildren(); num(); if (p.length === lin.length) { if (p.every((v, j) => lin[v].textContent!.replace(/^\d+/, '') === lin[sol[j]].textContent!.replace(/^\d+/, ''))) bien(); else { mal(); p = []; num(); } } }; });
      cierra.push(() => { p = [...sol]; num(); lin.forEach((b) => { b.disabled = true; b.classList.add('bien'); }); }); reinicia.push(() => { p = []; lin.forEach((b) => { b.disabled = false; b.classList.remove('bien'); }); num(); }); }
    // Hallar la línea del fallo
    const ls = q('[data-l]');
    if (ls.length) { const ok = ls.find((l) => l.dataset.l === r.dataset.linea)!; ls.forEach((l) => { const f = () => { if (hecho[i]) return; ls.forEach((x) => x.classList.remove('mal')); if (l === ok) bien(); else { l.classList.add('mal'); mal(); } }; l.onclick = f; l.onkeydown = (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); f(); } }; }); cierra.push(() => { ls.forEach((x) => x.classList.remove('mal')); ok.classList.add('bien'); }); reinicia.push(() => ok.classList.remove('bien')); }
    // Escribir código y comprobarlo con el compilador real
    const lab = q('[data-lab]')[0];
    if (lab) {
      const d = JSON.parse(lab.dataset.lab!) as { inicio: string; solucion: string; salida: string; exige: { patron: string; mensaje: string }[] }, zona = q('[data-editor]')[0], sal = q('.ej-s')[0], go = q<HTMLButtonElement>('[data-comprobar]')[0], ver = q<HTMLButtonElement>('[data-solucion]')[0]; let ed: Editor | null = null, fallos = 0, abre: Promise<void> | null = null;
      const abrir = () => (abre ??= import('./editor').then(({ crearEditor }) => { zona.replaceChildren(); ed = crearEditor(zona, d.inicio, prueba, 'Tu código'); }).catch(() => { abre = null; mal('No se pudo abrir el editor. Revisa tu conexión y pulsa Comprobar otra vez.'); }));
      const prueba = async () => {
        if (go.disabled || estaOcupado()) return; go.disabled = true; await abrir(); if (!ed) { go.disabled = false; return; }
        const t = ed.texto(), res = await correrEn(sal, t); go.disabled = false;
        // Sin motor nadie se queda sin terminar: puede comparar con la solución
        if (!res) { ver.hidden = false; ver.textContent = 'Comparar con la solución'; ver.dataset.libre = '1'; return mal('El motor no arrancó aquí. Compara tu código con la solución para seguir.'); }
        const sin = t.replace(/\/\/.*|\/\*[\s\S]*?\*\//g, ''), falta = d.exige.find((x) => !new RegExp(x.patron, 'm').test(sin));
        if (!res.compila || res.codigo || res.corte) mal('Lee el mensaje de arriba y corrige esa línea.'); else if (res.salida.replace(/\(0\.\d\ds\)/g, '(0.00s)').trimEnd() !== d.salida) mal('El programa corre, pero la salida no es la que se pide.'); else if (falta) mal(falta.mensaje); else return bien();
        if (++fallos >= 2) ver.hidden = false;
      };
      go.onclick = prueba; ver.onclick = async () => { await abrir(); ed?.poner(d.solucion); if (ver.dataset.libre && !hecho[i]) bien(); };
      new IntersectionObserver(([e], o) => { if (e.isIntersecting) { o.disconnect(); abrir(); } }).observe(zona); reinicia.push(() => { ed?.poner(d.inicio); sal.hidden = true; });
    }
    sig.onclick = () => { if (ult) { retos.forEach((x, k) => { hecho[k] = false; x.dispatchEvent(new Event('reinicia')); }); ver(0); } else ver(i + 1); pasos[n].focus({ preventScroll: true }); };
    r.addEventListener('reinicia', () => { reinicia.forEach((f) => f()); nota.replaceChildren(); pinSig(); });
    if (hecho[i]) bien(false); pinSig();
  });
  ver(hecho.every(Boolean) ? 0 : tope());
});
