// Mapa del sitio para los buscadores: todas las páginas menos la 404 y Mi progreso, que es de cada cual.
import type { APIRoute } from 'astro';
import { PROYECTOS } from '../data/proyectos';
import { todas } from '../data/temario';
export const GET: APIRoute = ({ site }) => {
  const rutas = ['/', ...todas.filter((t) => t.leccion.publicada).map((t) => t.leccion.url), '/proyectos', ...PROYECTOS.filter((p) => p.slug).map((p) => `/proyectos/${p.slug}`), '/novedades', '/glosario'];
  return new Response(`<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${rutas.map((r) => `<url><loc>${new URL(r, site)}</loc></url>`).join('\n')}\n</urlset>\n`, { headers: { 'content-type': 'application/xml' } });
};
