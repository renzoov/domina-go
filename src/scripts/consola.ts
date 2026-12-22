// Salida de un programa: descarga con su barra, texto en vivo, error explicado y corte por tiempo.
import { ejecutar, MotorNoDisponible, type Resultado } from './motor';
import { explicar } from '../data/errores';
const el = <K extends keyof HTMLElementTagNameMap>(t: K, c = '', x = '') => { const e = document.createElement(t); e.className = c; e.textContent = x; return e; };
/** «codigo» es un programa de un archivo o varios archivos por su nombre. «filtra» quita líneas de la salida que no son para leer. */
export async function correrEn(caja: HTMLElement, codigo: string | Record<string, string>, filtra?: (t: string) => string): Promise<Resultado | null> {
  const titulo = el('b', '', 'Preparando Go…'), pre = el('pre'); caja.hidden = false; caja.replaceChildren(titulo, pre);
  const prueba = typeof codigo === 'string' && /^func (Test|Example)\w*\(/m.test(codigo) && !/^func main\(\)/m.test(codigo);
  let barra: HTMLElement | null = null;
  try {
    const r = await ejecutar(typeof codigo === 'string' ? { [prueba ? 'main_test.go' : 'main.go']: codigo } : codigo, {
      progreso(ya, total) { if (!barra) { barra = el('div', 'carga'); barra.append(el('i')); caja.append(barra); } (barra.firstChild as HTMLElement).style.width = (ya / total) * 100 + '%'; titulo.textContent = ya < total ? `Descargando el compilador: ${(ya / 1e6).toFixed(0)} de ${(total / 1e6).toFixed(0)} MB` : 'Preparando Go…'; },
      fase(f) { barra?.remove(); titulo.textContent = f === 'compilando' ? 'Compilando…' : 'Ejecutando…'; }, texto(t) { if (!filtra) pre.append(t); },
    });
    const falla = !r.compila || !!r.codigo || !!r.corte;
    titulo.textContent = !r.compila ? 'No compila' : r.corte === 'tiempo' ? 'Detenido: pasaron 10 segundos' : r.corte ? 'Detenido' : r.codigo ? (prueba ? 'Hay pruebas que fallan' : 'El programa falló') : 'Tu salida';
    pre.textContent = (r.compila ? (filtra?.(r.salida) ?? r.salida).replace(/^\[signal .*\n/m, '').replace(/\n*goroutine \d+ \[[^\n]*\]:\nsyscall\/js\.handleEvent[\s\S]*?(?=\n\n|$)/g, '').replace(/^\S.*\n\t(?!\S*\/w\/)\S+\.(?:go|s):\d+.*\n?/gm, '').replace(/^\t\S*\/w\/(main\.go:\d+).*$/gm, '\t$1') : r.salida).trimEnd() || '(sin salida)'; pre.classList.toggle('falla', falla);
    const x = falla ? explicar(r.salida) : ''; if (x) caja.append(el('p', '', x));
    return r;
  } catch (e) { titulo.textContent = 'No se pudo ejecutar'; barra && (barra as HTMLElement).remove(); pre.textContent = e instanceof Error ? e.message : String(e); if (!(e instanceof MotorNoDisponible)) return { compila: false, salida: '' }; return null; }
}
