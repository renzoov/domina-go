// Comprueba con el Go instalado cada proyecto de proyectos/<slug>/ y guarda sus pruebas y su salida en src/data/proyectos-verificados.json.
//   npm run proyectos    la solución pasa todas las pruebas; el punto de partida compila y falla en cada paso
//   ... --comprobar      no usa Go: falla si un proyecto cambió sin volver a verificarse
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import { createHash } from 'node:crypto'; import { execFile } from 'node:child_process';
const BASE = 'proyectos', DATOS = 'src/data/proyectos-verificados.json', lee = (f) => fs.readFileSync(f, 'utf8').replace(/\r\n/g, '\n');
const antes = fs.existsSync(DATOS) ? JSON.parse(lee(DATOS)) : {}, slugs = fs.readdirSync(BASE), malos = [], datos = {};
const archivos = (s) => fs.readdirSync(path.join(BASE, s), { recursive: true }).map((f) => String(f).replace(/\\/g, '/')).filter((f) => f.endsWith('.go')).sort();
const huella = (s) => createHash('sha256').update(archivos(s).map((f) => f + '\n' + lee(path.join(BASE, s, f))).join('\n')).digest('hex').slice(0, 16);
if (process.argv.includes('--comprobar')) {
  for (const s of new Set([...slugs, ...Object.keys(antes)])) if (!slugs.includes(s) || antes[s]?.huella !== huella(s)) malos.push(s);
  if (malos.length) { console.error('Proyectos sin verificar. Ejecuta «npm run proyectos»: ' + malos.join(', ')); process.exit(1); }
  console.log(`${slugs.length} proyectos verificados`); process.exit(0);
}
const corre = (cmd, args, cwd) => new Promise((ok) => execFile(cmd, args, { cwd, timeout: 50000, encoding: 'utf8' }, (e, o, s) => ok({ falla: !!e, o: o.replace(/\r\n/g, '\n').trimEnd(), s })));
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'proyectos-go-'));
const arma = (s, parte, conPrueba) => { const d = path.join(tmp, `${s}-${parte}-${conPrueba}`); fs.mkdirSync(d); fs.writeFileSync(path.join(d, 'go.mod'), 'module proyecto\n\ngo 1.27.0\n'); for (const f of fs.readdirSync(path.join(BASE, s, parte))) if (!(conPrueba && f === 'main.go')) fs.copyFileSync(path.join(BASE, s, parte, f), path.join(d, f)); if (conPrueba) fs.copyFileSync(path.join(BASE, s, 'prueba.go'), path.join(d, 'prueba.go')); return d; };
const casos = (o) => o.split('\n').filter((l) => l.startsWith('§')).map((l) => { const [p, r, n, m] = l.slice(1).split('|'); return { p: +p, si: r === 'si', n, m }; });
try {
  await Promise.all(slugs.map(async (s) => {
    const [sol, ini, main, iniMain, fmt] = await Promise.all([corre('go', ['run', '.'], arma(s, 'solucion', true)), corre('go', ['run', '.'], arma(s, 'inicio', true)), corre('go', ['run', '.'], arma(s, 'solucion', false)), corre('go', ['run', '.'], arma(s, 'inicio', false)), corre('gofmt', ['-l', path.join(BASE, s)], '.')]);
    for (const [n, r] of Object.entries({ 'solución con pruebas': sol, 'inicio con pruebas': ini, solución: main, inicio: iniMain })) if (r.falla) malos.push(`${s}, ${n}: no termina bien\n${r.s}`);
    if (fmt.o) malos.push('Falta gofmt: ' + fmt.o);
    const a = casos(sol.o), b = casos(ini.o), pasos = [...new Set(a.map((c) => c.p))];
    a.filter((c) => !c.si).forEach((c) => malos.push(`${s}, la solución falla en «${c.n}»: ${c.m}`));
    if (a.length !== b.length) malos.push(`${s}: el inicio ejecuta ${b.length} pruebas de ${a.length}`);
    pasos.forEach((p) => { if (!b.some((c) => c.p === p && !c.si)) malos.push(`${s}: el paso ${p} ya pasa sin escribir nada`); });
    datos[s] = { huella: huella(s), pasos: pasos.map((p) => a.filter((c) => c.p === p).map((c) => c.n)), salida: main.o };
  }));
} finally { fs.rmSync(tmp, { recursive: true, force: true }); }
if (malos.length) { console.error(malos.join('\n\n')); process.exit(1); }
fs.writeFileSync(DATOS, JSON.stringify(datos, null, 1) + '\n'); console.log(`${slugs.length} proyectos verificados`);
