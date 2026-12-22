// Enlaza al glosario la primera aparición de cada término en el texto propio de una lección.
// Nunca dentro de títulos, enlaces, código ni componentes; nunca en la lección que ya explica el término; y como mucho TOPE por lección.
import { GLOSARIO } from '../data/glosario.ts';
import { slug } from './slug.ts';
const TOPE = 5;
// Palabras tan corrientes que enlazarlas estorba, o que también significan otra cosa
const FUERA = new Set(['Compilador', 'Ejecutable', 'Paquete', 'Módulo', 'Importar', 'Constante', 'Método', 'En línea', 'Doble', 'Mapa', 'Señal', 'Conversión', 'Traza', 'Context', 'Capacidad']);
const NO = new Set(['a', 'code', 'pre', 'h1', 'h2', 'h3', 'button', 'summary', 'svg']);
const limpia = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), sigla = (s) => (s.match(/[A-Z]/g) ?? []).length > 1;
const terminos = GLOSARIO.filter((g) => !FUERA.has(g.t) && (/^\p{Lu}/u.test(g.t) || ['gofmt', 'pprof', 'cgo', 'gRPC'].includes(g.t))).sort((a, b) => b.t.length - a.t.length);
const forma = (t) => (sigla(t) || /^[a-z]/.test(t) ? limpia(t) : `[${t[0]}${t[0].toLowerCase()}]${limpia(t.slice(1))}`);
const RE = new RegExp(`(?<![\\p{L}\\p{N}_/#.-])(?:${terminos.map((g) => `(${forma(g.t)}(?:es|s)?)`).join('|')})(?![\\p{L}\\p{N}_])`, 'gu');
export const enlacesGlosario = {
  name: 'enlaces-glosario',
  text(nodo, ctx) {
    const m = (ctx.fileURL ? decodeURIComponent(ctx.fileURL.pathname) : '').match(/\/content\/lecciones\/(.+)\.mdx$/);
    if (!m || !nodo.value.trim()) return;
    for (let p = ctx.parent(nodo); p; p = ctx.parent(p)) if (p.type.startsWith('mdxJsx') || (p.type === 'element' && NO.has(p.tagName))) return;
    const usados = (ctx.data.glosados ??= new Set()), piezas = []; let i = 0;
    for (const r of nodo.value.matchAll(RE)) {
      const g = terminos[r.slice(1).findIndex((x) => x !== undefined)];
      if (usados.size >= TOPE || usados.has(g.t) || g.r === m[1]) continue;
      usados.add(g.t); if (r.index > i) piezas.push({ type: 'text', value: nodo.value.slice(i, r.index) });
      piezas.push({ type: 'element', tagName: 'a', properties: { href: `/glosario#${slug(g.t)}`, className: ['glosa'], title: g.def.replace(/`/g, '') }, children: [{ type: 'text', value: r[0] }] });
      i = r.index + r[0].length;
    }
    if (!piezas.length) return;
    if (i < nodo.value.length) piezas.push({ type: 'text', value: nodo.value.slice(i) });
    ctx.replaceNode(nodo, piezas);
  },
};
