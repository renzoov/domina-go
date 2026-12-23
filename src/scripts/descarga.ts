// Cuadro de un proyecto del PC. Las pruebas corren en la terminal de cada cual: aquí solo se marca lo hecho.
import { datos, desmarcarEjercicio, marcarEjercicio } from './progreso';
document.querySelectorAll<HTMLElement>('[data-descarga]').forEach((caja) => {
  const q = <T extends HTMLElement>(s: string, d: ParentNode = caja) => [...d.querySelectorAll<T>(s)], id = (i: number) => `proyecto/${caja.dataset.descarga}#${i + 1}`;
  const paneles = q('[data-paso]'), pasos = q<HTMLButtonElement>('.pr-pasos button'), hilos = [...caja.querySelectorAll('.pr-pasos svg')], sig = q<HTMLButtonElement>('.pr-sig')[0], cuenta = q('[data-cuenta]')[0], hecho = paneles.map((_, i) => !!datos().ej[id(i)]); let n = Math.max(0, hecho.indexOf(false));
  const pinta = () => {
    pasos.forEach((b, i) => { b.setAttribute('aria-selected', String(i === n)); b.tabIndex = i === n ? 0 : -1; b.classList.toggle('ok', hecho[i]); b.textContent = hecho[i] ? '✓' : String(i + 1); }); hilos.forEach((h, i) => h.classList.toggle('viva', hecho[i])); cuenta.textContent = `${hecho.filter(Boolean).length} de ${hecho.length}`;
    paneles.forEach((p, i) => { p.hidden = i !== n; q('.ta-p li', p).forEach((l) => l.classList.toggle('si', hecho[i])); q('[data-bien]', p)[0].hidden = !hecho[i]; const b = q('[data-hecho]', p)[0]; b.setAttribute('aria-pressed', String(hecho[i])); b.textContent = hecho[i] ? 'Hecho: quitar la marca' : 'Mis pruebas pasan'; });
    sig.disabled = !hecho[n]; sig.textContent = !hecho[n] ? 'Marca el paso para continuar' : n === hecho.length - 1 ? 'Ver todos los proyectos' : 'Siguiente paso';
  };
  const ir = (i: number) => { n = i; pinta(); caja.scrollTop = 0; if (innerWidth > 1239) document.getElementById(`paso-${n + 1}`)?.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion:reduce)').matches ? 'auto' : 'smooth' }); };
  pasos.forEach((b, i) => { b.onclick = () => ir(i); b.onkeydown = (e) => { const k = i + (e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0); if (k !== i && pasos[k]) { ir(k); pasos[k].focus(); } }; });
  paneles.forEach((p, i) => {
    q('[data-hecho]', p)[0].onclick = () => { hecho[i] = !hecho[i]; if (hecho[i]) marcarEjercicio(id(i)); else desmarcarEjercicio(id(i)); pinta(); if (hecho[i]) sig.scrollIntoView({ block: 'nearest' }); };
    q('[data-abre]', p).forEach((b) => { b.onclick = () => { const x = q(b.dataset.abre === 'sol' ? '[data-sol]' : '[data-pista]', p)[0]; x.hidden = !x.hidden; b.setAttribute('aria-expanded', String(!x.hidden)); if (!x.hidden) x.scrollIntoView({ block: 'nearest' }); }; });
    q<HTMLButtonElement>('[data-copia]', p).forEach((b) => { b.onclick = async () => { try { await navigator.clipboard.writeText(b.dataset.copia!); b.textContent = 'Copiado'; } catch { b.textContent = 'Cópialo a mano'; } setTimeout(() => { b.textContent = 'Copiar'; }, 1800); }; });
  });
  sig.onclick = () => { if (n === hecho.length - 1) location.href = '/proyectos'; else { ir(n + 1); pasos[n].focus({ preventScroll: true }); } }; pinta();
});
