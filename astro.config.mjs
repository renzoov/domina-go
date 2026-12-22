// @ts-check
import { defineConfig } from 'astro/config';
import mdx from '@astrojs/mdx';
import { satteri } from '@astrojs/markdown-satteri';
import { enlacesGlosario } from './src/lib/enlaces-glosario.mjs';

export default defineConfig({
  site: 'https://domina-go.pages.dev',
  integrations: [mdx()],
  devToolbar: { enabled: false },
  // El código de las lecciones lo colorea src/lib/resaltar.ts, igual en la página y en los ejercicios
  markdown: { syntaxHighlight: false, processor: satteri({ hastPlugins: [enlacesGlosario] }) },
  // Un archivo por página: Cloudflare Pages lo sirve sin redirigir antes a la versión con barra final
  build: { format: 'file' },
  trailingSlash: 'never',
  prefetch: { prefetchAll: true, defaultStrategy: 'hover' },
  vite: { server: { watch: { ignored: ['**/public/motor/**', '**/docs/bocetos/**'] } } },
});
