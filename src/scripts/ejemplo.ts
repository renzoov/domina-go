import type { Editor } from './editor';
import { correrEn } from './consola';
import { detener, estaOcupado, faltanMB } from './motor';
document.querySelectorAll<HTMLElement>('[data-ejemplo]').forEach((caja) => {
  const copia = caja.querySelector<HTMLButtonElement>('[data-copiar]');
  if (copia) { copia.onclick = async () => { try { await navigator.clipboard.writeText(caja.dataset.ejemplo!); copia.textContent = 'Copiado'; } catch { copia.textContent = 'No se pudo copiar'; } setTimeout(() => { copia.textContent = 'Copiar'; }, 1600); }; return; }
  const q = <T extends HTMLElement>(s: string) => caja.querySelector<T>(s)!, pre = q<HTMLElement>('.cod'), correr = q<HTMLButtonElement>('[data-correr]'), editar = q<HTMLButtonElement>('[data-editar]'), peso = q('[data-peso]'), mia = q('[data-mia]');
  const original = caja.dataset.ejemplo!; let ed: Editor | null = null;
  const pinta = () => { const mb = faltanMB(original); peso.textContent = mb ? `${mb} MB la primera vez` : ''; }; pinta();
  const lanza = async () => {
    if (correr.dataset.corre) return detener(); if (estaOcupado()) return;
    correr.dataset.corre = '1'; correr.textContent = 'Detener'; await correrEn(mia, ed?.texto() ?? original); delete correr.dataset.corre; correr.textContent = 'Ejecutar'; pinta();
  };
  correr.onclick = lanza;
  editar.onclick = async () => {
    if (ed) { ed.poner(original); mia.hidden = true; return ed.enfocar(); }
    editar.disabled = true;
    try { const { crearEditor } = await import('./editor'); const d = document.createElement('div'); pre.replaceWith(d); ed = crearEditor(d, original, lanza); ed.enfocar(); editar.textContent = 'Volver al original'; } finally { editar.disabled = false; }
  };
});
