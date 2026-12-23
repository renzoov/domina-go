// Cuadro de un proyecto: varios archivos, un paso a la vez. Las pruebas corren en el motor junto al código de quien aprende.
import type { Editor } from './editor';
import { correrEn } from './consola';
import { detener, estaOcupado } from './motor';
import { datos, marcarEjercicio } from './progreso';
document.querySelectorAll<HTMLElement>('[data-taller]').forEach((caja) => {
  const q = <T extends HTMLElement>(s: string, d: ParentNode = caja) => [...d.querySelectorAll<T>(s)], q1 = <T extends HTMLElement>(s: string) => q<T>(s)[0];
  const d = JSON.parse(q1('[data-datos]').textContent!) as { archivos: Record<string, string>; prueba: string; abre: string[] }, slug = caja.dataset.taller!, CLAVE = `domina-go:proyecto:${slug}`, id = (i: number) => `proyecto/${slug}#${i + 1}`;
  const paneles = q('[data-paso]'), pasos = q<HTMLButtonElement>('.pr-pasos button'), hilos = [...caja.querySelectorAll('.pr-pasos svg')], fichas = q<HTMLButtonElement>('[data-f]'), sols = q('[data-sol]');
  const zona = q1('[data-editor]'), sal = q1('.ej-s'), nota = q1('.pr-n'), sig = q1<HTMLButtonElement>('.pr-sig'), probar = q1<HTMLButtonElement>('[data-probar]'), correr = q1<HTMLButtonElement>('[data-correr]'), ver = q1<HTMLButtonElement>('[data-ver]'), cero = q1<HTMLButtonElement>('[data-cero]');
  const codigo = { ...d.archivos }, hecho = paneles.map((_, i) => !!datos().ej[id(i)]), fallos = paneles.map(() => 0); let n = 0, libre = false;
  try { const g = JSON.parse(localStorage.getItem(CLAVE) ?? '{}'); for (const f in codigo) if (typeof g[f] === 'string') codigo[f] = g[f]; } catch { /* copia dañada: se empieza del código inicial */ }
  const guarda = () => { try { localStorage.setItem(CLAVE, JSON.stringify(codigo)); } catch { /* sin almacenamiento: dura lo que la página */ } };
  // Un editor por archivo: cada uno conserva su «deshacer»
  const eds = new Map<string, { caja: HTMLElement; ed: Editor }>(); let abierto = d.abre[0], modulo: Promise<typeof import('./editor')> | null = null;
  const abrir = async (f: string) => {
    abierto = f; fichas.forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.f === f)));
    try {
      const { crearEditor } = await (modulo ??= import('./editor')); if (abierto !== f) return;
      if (!eds.has(f)) { if (!eds.size) zona.replaceChildren(); const c = document.createElement('div'); zona.append(c); eds.set(f, { caja: c, ed: crearEditor(c, codigo[f], prueba, `Archivo ${f}`, (s) => { codigo[f] = s; guarda(); }) }); }
      eds.forEach((e, k) => { e.caja.hidden = k !== f; });
    } catch { modulo = null; di(false, 'No se pudo abrir el editor. Revisa tu conexión y vuelve a pulsar el archivo.'); }
  };
  fichas.forEach((b) => { b.onclick = () => abrir(b.dataset.f!); });
  const di = (bien: boolean, t: string) => { nota.className = bien ? 'pr-n' : 'pr-n no'; const b = document.createElement('b'), s = document.createElement('span'); b.textContent = bien ? 'Funciona. ' : 'Todavía no. '; s.innerHTML = t; nota.replaceChildren(b, s); };
  const tope = () => { const k = hecho.indexOf(false); return k < 0 ? hecho.length - 1 : k; }, ult = () => n === hecho.length - 1;
  const barra = () => {
    pasos.forEach((b, i) => { b.setAttribute('aria-selected', String(i === n)); b.tabIndex = i === n ? 0 : -1; b.classList.toggle('ok', hecho[i]); b.textContent = hecho[i] ? '✓' : String(i + 1); b.disabled = i > tope(); });
    hilos.forEach((h, i) => h.classList.toggle('viva', hecho[i])); q1('[data-cuenta]').textContent = `${hecho.filter(Boolean).length} de ${hecho.length}`;
    sig.disabled = !hecho[n]; sig.textContent = !hecho[n] ? 'Pasa las pruebas para continuar' : ult() ? 'Ver todos los proyectos' : 'Siguiente paso';
  };
  const marca = (i: number, casos: Map<string, string | null>) => q('[data-prueba]', paneles[i]).forEach((li) => { const m = casos.get(li.dataset.prueba!); li.className = m === undefined ? '' : m === null ? 'si' : 'no'; li.querySelector('small')?.remove(); if (m) { const s = document.createElement('small'); s.textContent = m; li.append(s); } });
  const ir = (i: number, baja = false) => { n = i; paneles.forEach((p, k) => { p.hidden = k !== i; }); sols.forEach((s) => { s.hidden = true; }); ver.hidden = fallos[i] < 2 && !hecho[i] && !libre; ver.textContent = 'Ver una solución'; sal.hidden = true; nota.replaceChildren(); barra(); abrir(d.abre[i]); if (hecho[i]) { q('[data-prueba]', paneles[i]).forEach((li) => { li.className = 'si'; }); di(true, paneles[i].dataset.bien!); } if (baja) { caja.scrollTop = 0; if (innerWidth > 1239) document.getElementById(`paso-${i + 1}`)?.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion:reduce)').matches ? 'auto' : 'smooth' }); else caja.scrollIntoView(); } };
  pasos.forEach((b, i) => { b.onclick = () => ir(i, true); b.onkeydown = (e) => { const k = i + (e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0); if (k !== i && pasos[k] && !pasos[k].disabled) { ir(k); pasos[k].focus(); } }; });
  const logra = () => { hecho[n] = true; marcarEjercicio(id(n)); di(true, paneles[n].dataset.bien!); barra(); nota.scrollIntoView({ block: 'nearest' }); };
  const falla = (t: string) => { di(false, t); if (++fallos[n] >= 2) ver.hidden = false; nota.scrollIntoView({ block: 'nearest' }); };
  const ocupa = (si: boolean) => { probar.disabled = si; correr.textContent = si ? 'Detener' : 'Ejecutar el programa'; };
  async function prueba() {
    if (probar.disabled || estaOcupado()) return; const i = n; ocupa(true); nota.replaceChildren(); marca(i, new Map());
    const { 'main.go': _, ...mios } = codigo, res = await correrEn(sal, { ...mios, 'prueba.go': d.prueba.replace(/^const hasta = \d+/m, `const hasta = ${i + 1}`) }, (t) => t.split('\n').filter((l) => !l.startsWith('§')).join('\n')); ocupa(false); if (n !== i) return;
    // Sin motor nadie se queda sin terminar: compara con la solución
    if (!res) { libre = true; ver.hidden = false; return di(false, 'El motor no arrancó aquí. Mira la solución y compárala con tu código para seguir.'); }
    if (!res.compila) return falla('Lee el mensaje de arriba y corrige esa línea.');
    if (res.corte) return falla(res.corte === 'tiempo' ? 'Algo no termina nunca. Revisa tus bucles.' : 'Lo detuviste antes de acabar.');
    const casos = res.salida.split('\n').filter((l) => l.startsWith('§')).map((l) => { const [p, r, nombre, ...m] = l.slice(1).split('|'); return { p: +p, si: r === 'si', nombre, m: m.join('|') }; }), mal = casos.filter((c) => !c.si);
    marca(i, new Map(casos.filter((c) => c.p === i + 1).map((c) => [c.nombre, c.si ? null : c.m])));
    const faltan = q('[data-prueba]', paneles[i]).length !== casos.filter((c) => c.p === i + 1).length;
    if (res.codigo || faltan) return falla('El programa se detuvo antes de acabar las pruebas. Lee el mensaje de arriba.');
    sal.hidden = !res.salida.split('\n').some((l) => l.trim() && !l.startsWith('§'));
    if (!mal.length) return logra();
    const viejo = mal.find((c) => c.p <= i);
    if (viejo) { const s = document.createElement('i'); s.textContent = `Se rompió el paso ${viejo.p}: ${viejo.nombre}. ${viejo.m}`; return falla(s.innerHTML); }
    falla(paneles[i].dataset.pista!);
  }
  probar.onclick = prueba;
  correr.onclick = async () => { if (probar.disabled) return detener(); if (estaOcupado()) return; ocupa(true); nota.replaceChildren(); await correrEn(sal, { ...codigo }); ocupa(false); };
  ver.onclick = () => { const s = sols[n]; s.hidden = !s.hidden; ver.textContent = s.hidden ? 'Ver una solución' : 'Ocultar la solución'; if (!s.hidden) s.scrollIntoView({ block: 'nearest' }); if (libre && !hecho[n]) logra(); };
  sig.onclick = () => { if (ult()) location.href = '/proyectos'; else { ir(n + 1, true); pasos[n].focus({ preventScroll: true }); } };
  // Volver al código inicial pide confirmar: borra lo escrito
  cero.onclick = () => { if (!cero.dataset.seguro) { cero.dataset.seguro = '1'; cero.textContent = 'Pulsa otra vez para borrar lo que escribiste'; setTimeout(() => { delete cero.dataset.seguro; cero.textContent = 'Volver al código inicial'; }, 5000); return; } delete cero.dataset.seguro; cero.textContent = 'Volver al código inicial'; Object.assign(codigo, d.archivos); eds.forEach((e, f) => e.ed.poner(codigo[f])); try { localStorage.removeItem(CLAVE); } catch { /* nada */ } };
  ir(tope());
});
