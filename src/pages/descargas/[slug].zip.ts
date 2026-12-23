// El .zip de un proyecto del PC: base/ más inicio/ y un LEEME.md, dentro de una carpeta con su nombre.
import fs from 'node:fs'; import path from 'node:path';
import type { APIRoute } from 'astro';
import { zip } from '../../lib/zip';
import { getEntry } from 'astro:content';
import { PROYECTOS } from '../../data/proyectos';
export const getStaticPaths = () => PROYECTOS.filter((p) => p.slug && !p.web).map((p) => ({ params: { slug: p.slug } }));
export const GET: APIRoute = async ({ params, site }) => {
  const p = PROYECTOS.find((x) => x.slug === params.slug)!, guia = (await getEntry('proyectos', params.slug!))!;
  const leeme = `# ${p.titulo}\n\n${guia.data.resumen}\n\nLa guía, con pistas y soluciones: ${new URL(`/proyectos/${params.slug}`, site)}\n\nNecesitas Go 1.27 o más nuevo. Haz los pasos en orden y comprueba cada uno en la terminal:\n\n${guia.data.pasos.map((x, i) => `${i + 1}. \`${x.archivo}\`: ${x.enunciado}\n\n   \`go test -run Paso${i + 1} ./...\`\n`).join('\n')}\nCon \`go test ./...\` las pasas todas.\n`;
  const todo = ['base', 'inicio'].flatMap((parte) => { const d = path.join('proyectos', params.slug!, parte); return fs.readdirSync(d, { recursive: true, withFileTypes: true }).filter((e) => e.isFile()).map((e): [string, Buffer] => { const f = path.join(e.parentPath, e.name); return [`${params.slug}/${path.relative(d, f).replace(/\\/g, '/')}`, fs.readFileSync(f)]; }); });
  todo.push([`${params.slug}/LEEME.md`, Buffer.from(leeme, 'utf8')]);
  return new Response(new Uint8Array(zip(todo.sort(([a], [b]) => (a < b ? -1 : 1)))), { headers: { 'content-type': 'application/zip' } });
};
