// Muestra las salidas verificadas de una sección, para revisarlas al escribir: node herramientas/salidas.mjs <sección>
import fs from 'node:fs';
const d = JSON.parse(fs.readFileSync('src/data/ejemplos.json', 'utf8')).ejemplos, s = process.argv[2] + '/';
for (const k in d) if (k.startsWith(s)) console.log(k.slice(s.length), '=>', JSON.stringify(d[k].salida));
