// El temario se lee de docs/temario.md, que es la única fuente. Una lección está publicada si existe su .mdx.
import fuente from '../../docs/temario.md?raw';
import { getCollection } from 'astro:content';
import { slug } from '../lib/slug';

export interface Leccion { n: number; titulo: string; slug: string; version?: string; url: string; id: string; publicada: boolean; reto?: boolean }
export interface Seccion { n: number; titulo: string; slug: string; lecciones: Leccion[] }
export interface Linea { titulo: string; slug: string; secciones: Seccion[] }

export { slug };
const publicadas = new Set((await getCollection('lecciones')).map((e) => e.id));

// Títulos que no dan una dirección clara por sí solos
const PROPIOS: Record<string, string> = { '`var` y `:=`': 'var-y-declaracion-corta', '`&` y `*` sin miedo': 'direccion-y-contenido' };
export const lineas: Linea[] = [];
for (const l of fuente.split(/\r?\n/)) {
  let m;
  if ((m = l.match(/^## Línea \d+ · (.+)$/))) lineas.push({ titulo: m[1], slug: slug(m[1]), secciones: [] });
  else if ((m = l.match(/^### (\d+)\. (.+?) \(\d+ lecci/))) lineas.at(-1)!.secciones.push({ n: +m[1], titulo: m[2], slug: slug(m[2]), lecciones: [] });
  else if ((m = l.match(/^(\d+)\. (.+?)(?: \[(\d[\d. y]*)\])?$/)) && lineas.at(-1)?.secciones.length) {
    const li = lineas.at(-1)!, s = li.secciones.at(-1)!, corto = PROPIOS[m[2]] ?? slug(m[2].split(': ')[0]);
    // Dos lecciones con el mismo inicio usan el título completo
    const sl = s.lecciones.some((x) => x.slug === corto) ? slug(m[2]) : corto, id = `${s.slug}/${sl}`;
    s.lecciones.push({ n: +m[1], titulo: m[2].replace(/\*/g, ''), slug: sl, version: m[3], id, url: `/${li.slug}/${id}`, publicada: publicadas.has(id) });
  }
}
// Cada sección cierra con un Reto. No cuenta como lección y aparece cuando está escrito.
for (const li of lineas) for (const s of li.secciones) { const id = `${s.slug}/reto`; if (publicadas.has(id)) s.lecciones.push({ n: s.lecciones.length + 1, titulo: `Reto: ${s.titulo}`, slug: 'reto', id, url: `/${li.slug}/${id}`, publicada: true, reto: true }); }
export const todas = lineas.flatMap((li, k) => li.secciones.flatMap((s) => s.lecciones.map((l) => ({ linea: k, seccion: s, leccion: l }))));
for (const id of publicadas) if (!todas.some((t) => t.leccion.id === id)) throw new Error(`La lección «${id}» no está en docs/temario.md`);
export const totales = { secciones: lineas.flatMap((l) => l.secciones).length, lecciones: todas.filter((t) => !t.leccion.reto).length, publicadas: todas.filter((t) => t.leccion.publicada && !t.leccion.reto).length };
/** Una lección por su id («punteros/que-es-un-puntero»), con su número y su ruta. Falla si no existe. */
export function leccion(id: string) {
  const t = todas.find((x) => x.leccion.id === id); if (!t?.leccion.publicada) throw new Error(`No existe la lección «${id}»`);
  return { url: t.leccion.url, titulo: t.leccion.titulo, n: t.leccion.reto ? `Reto ${t.seccion.n}` : `${t.seccion.n}.${t.leccion.n}`, linea: t.linea };
}
