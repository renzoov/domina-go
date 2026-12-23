# domina.go

Web para aprender Go desde cero y en español. El compilador oficial de Go corre en el navegador.

- `npm run dev`: servidor de desarrollo.
- `npm run ejemplos`: ejecuta con Go los ejemplos nuevos o cambiados y guarda su salida real. Con `-- --todos errores mapas` repite esas secciones; con `-- --todos`, los casi 1300 (varios minutos).
- `npm run proyectos`: comprueba con Go los proyectos de `proyectos/`: la solución pasa sus pruebas y el punto de partida falla en cada paso. Los que se hacen en el PC se descargan en un .zip que se genera al construir la web.
- `npm run build`: comprueba ejemplos, proyectos y tipos, y genera la web. No necesita Go.
- `npm run motor`: regenera el compilador en `public/motor/` al cambiar de versión de Go.

Una lección es un `.mdx` en `src/content/lecciones/<sección>/<lección>.mdx`, con el nombre que da su título en `docs/temario.md`. Las decisiones están en `docs/decisiones.md`.

## Licencia

El código, bajo licencia [MIT](LICENSE); el contenido, bajo [CC BY 4.0](LICENSE-CONTENIDO.md). `public/motor/` incluye el compilador y la biblioteca estándar de Go, con su licencia BSD en `LICENSE.txt`.
