// Comprueba con el Go instalado los proyectos de proyectos/<slug>/ y guarda sus pruebas en src/data/proyectos-verificados.json.
//   npm run proyectos    solo los nuevos o cambiados; con «-- --todos», todos; con «-- mini-redis», ese
//   ... --comprobar      no usa Go: falla si un proyecto cambió sin volver a verificarse
// Del navegador: inicio/, solucion/ y prueba.go. Del PC: además base/, con lo que no cambia (go.mod, pruebas pasoN_test.go).
// En los dos, la solución pasa todo y el inicio falla en cada paso. En los del PC se avanza también paso a paso: cada uno
// debe pasar sin lo que se escribe después.
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import { createHash } from 'node:crypto'; import { execFile } from 'node:child_process';
const BASE = 'proyectos', DATOS = 'src/data/proyectos-verificados.json', lee = (f) => fs.readFileSync(f, 'utf8').replace(/\r\n/g, '\n');
const antes = fs.existsSync(DATOS) ? JSON.parse(lee(DATOS)) : {}, slugs = fs.readdirSync(BASE), args = process.argv.slice(2);
const enPC = (s) => fs.existsSync(path.join(BASE, s, 'base')), guia = (s) => `src/content/proyectos/${s}.mdx`;
const lista = (d) => fs.readdirSync(d, { recursive: true, withFileTypes: true }).filter((e) => e.isFile()).map((e) => path.relative(d, path.join(e.parentPath, e.name)).replace(/\\/g, '/')).sort();
/** Los pasos de la guía: archivo y funciones de cada uno */
const pasosDe = (s) => [...lee(guia(s)).split('\n---')[0].matchAll(/^ {2}- archivo: (\S+)([\s\S]*?)(?=^ {2}- archivo:|(?![\s\S]))/gm)].map(([, archivo, r]) => ({ archivo, funciones: (r.match(/^ +funciones: \[(.*)\]/m)?.[1] ?? '').split(',').map((x) => x.trim()).filter(Boolean) }));
const huella = (s) => { const d = path.join(BASE, s), h = createHash('sha256').update(lista(d).filter((f) => enPC(s) || f.endsWith('.go')).map((f) => f + '\n' + lee(path.join(d, f))).join('\n')); if (enPC(s) && fs.existsSync(guia(s))) h.update(JSON.stringify(pasosDe(s))); return h.digest('hex').slice(0, 16); };
if (args.includes('--comprobar')) {
  const malos = [...new Set([...slugs, ...Object.keys(antes)])].filter((s) => !slugs.includes(s) || antes[s]?.huella !== huella(s));
  if (malos.length) { console.error('Proyectos sin verificar. Ejecuta «npm run proyectos»: ' + malos.join(', ')); process.exit(1); }
  console.log(`${slugs.length} proyectos verificados`); process.exit(0);
}
const corre = (cmd, a, cwd, timeout = 180000) => new Promise((ok) => execFile(cmd, a, { cwd, timeout, encoding: 'utf8', maxBuffer: 1 << 26 }, (e, o, s) => ok({ falla: !!e, o: o.replace(/\r\n/g, '\n').trimEnd(), s })));
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'proyectos-go-'));
const copia = (de, a) => { for (const f of lista(de)) { fs.mkdirSync(path.dirname(path.join(a, f)), { recursive: true }); fs.copyFileSync(path.join(de, f), path.join(a, f)); } };

async function delNavegador(s, malos) {
  const arma = (parte, conPrueba) => { const d = path.join(tmp, `${s}-${parte}-${conPrueba}`); copia(path.join(BASE, s, parte), d); fs.writeFileSync(path.join(d, 'go.mod'), 'module proyecto\n\ngo 1.27.0\n'); if (conPrueba) { fs.rmSync(path.join(d, 'main.go')); fs.copyFileSync(path.join(BASE, s, 'prueba.go'), path.join(d, 'prueba.go')); } return d; };
  const casos = (o) => o.split('\n').filter((l) => l.startsWith('§')).map((l) => { const [p, r, n, m] = l.slice(1).split('|'); return { p: +p, si: r === 'si', n, m }; });
  const r = {}; for (const [n, p, c] of [['solución con pruebas', 'solucion', true], ['inicio con pruebas', 'inicio', true], ['solución', 'solucion', false], ['inicio', 'inicio', false]]) { r[n] = await corre('go', ['run', '.'], arma(p, c)); if (r[n].falla) malos.push(`${s}, ${n}: no termina bien\n${r[n].s}`); }
  const a = casos(r['solución con pruebas'].o), b = casos(r['inicio con pruebas'].o), pasos = [...new Set(a.map((c) => c.p))];
  a.filter((c) => !c.si).forEach((c) => malos.push(`${s}, la solución falla en «${c.n}»: ${c.m}`));
  if (a.length !== b.length) malos.push(`${s}: el inicio ejecuta ${b.length} pruebas de ${a.length}`);
  pasos.forEach((p) => { if (!b.some((c) => c.p === p && !c.si)) malos.push(`${s}: el paso ${p} ya pasa sin escribir nada`); });
  return { huella: huella(s), pasos: pasos.map((p) => a.filter((c) => c.p === p).map((c) => c.n)), salida: r['solución'].o };
}

export const patron = (x) => { const [f, tipo = ''] = x.split('.').reverse(); return new RegExp(`^func (?:\\([^)]*${tipo}(?:\\[[^\\]]*\\])?\\) )?${f}(?:\\[[^\\]]*\\])?\\([\\s\\S]*?^\\}`, 'm'); };
async function delPC(s, malos) {
  const d = path.join(tmp, s), pasos = pasosDe(s), en = (parte, f) => path.join(BASE, s, parte, f), exe = path.join(d, 'pasos.test.exe');
  // Se compila una vez por estado del código y luego se lanza cada paso por separado: un panic no tapa a los demás
  const compila = () => corre('go', ['test', '-c', '-ldflags=-s -w', '-o', exe, '.'], d), prueba = (n) => corre(exe, ['-test.timeout', '60s', '-test.run', `^TestPaso${n}$`], d, 90000);
  copia(path.join(BASE, s, 'base'), d); copia(path.join(BASE, s, 'inicio'), d);
  const vet = await corre('go', ['vet', './...'], d); if (vet.falla) { malos.push(`${s}, inicio: ${vet.s || vet.o}`); return null; }
  const c0 = await compila(); if (c0.falla) { malos.push(`${s}: el inicio no compila\n${c0.o}${c0.s}`); return null; }
  for (let n = 1; n <= pasos.length; n++) if (!(await prueba(n)).falla) malos.push(`${s}: el paso ${n} ya pasa sin escribir nada`);
  // Como quien aprende: cada archivo tiene lo escrito hasta el paso n, y lo demás sigue como al principio
  for (let n = 1; n <= pasos.length; n++) {
    for (const f of new Set(pasos.slice(0, n).map((p) => p.archivo))) {
      if (!fs.existsSync(en('solucion', f))) { malos.push(`${s}: falta solucion/${f}`); return null; }
      let t = lee(en('solucion', f));
      for (const p of pasos.slice(n)) if (p.archivo === f) for (const x of p.funciones) { const v = lee(en('inicio', f)).match(patron(x))?.[0]; if (!v || !patron(x).test(t)) { malos.push(`${s}: ${f} no tiene ${x}`); return null; } t = t.replace(patron(x), () => v); }
      fs.writeFileSync(path.join(d, f), t);
    }
    // Quita las importaciones que todavía no se usan
    for (let i = 0; i < 12; i++) { const v = await corre('go', ['build', '-gcflags=-e', './...'], d), sobra = [...(v.s + v.o).matchAll(/^(?:\.[\\/])?(\S+?\.go):(\d+):\d+: (?:"[^"]+" imported|imported and not|.*imported (?:as \S+ )?and not used)/gm)]; if (!sobra.length) break; const por = {}; for (const [, f, l] of sobra) (por[f] ??= new Set()).add(+l); for (const f in por) fs.writeFileSync(path.join(d, f), lee(path.join(d, f)).split('\n').filter((_, k) => !por[f].has(k + 1)).join('\n').replace(/\nimport \(\s*\)\n/, '\n')); }
    const c = await compila(), r = c.falla ? c : await prueba(n); if (r.falla) malos.push(`${s}: al acabar el paso ${n}, sus pruebas no pasan\n${(r.o + r.s).slice(0, 2500)}`);
  }
  copia(path.join(BASE, s, 'solucion'), d);
  const v = await corre('go', ['vet', './...'], d); if (v.falla) malos.push(`${s}, solución: ${v.s || v.o}`);
  const r = await corre('go', ['test', '-count=1', '-v', '-timeout', '120s', './...'], d); if (r.falla) malos.push(`${s}: la solución no pasa\n${(r.o + r.s).slice(-3000)}`);
  const nombres = pasos.map((_, i) => [...r.o.matchAll(new RegExp(`^ {4}--- PASS: TestPaso${i + 1}/(.+) \\(`, 'gm'))].map((m) => m[1].replace(/_/g, ' ')));
  nombres.forEach((x, i) => { if (!x.length) malos.push(`${s}: el paso ${i + 1} no tiene subpruebas`); });
  return { huella: huella(s), pasos: nombres, salida: '' };
}

const pide = args.filter((a) => !a.startsWith('--')), toca = slugs.filter((s) => pide.length ? pide.includes(s) : args.includes('--todos') || antes[s]?.huella !== huella(s)), malos = [], datos = {};
// De uno en uno: compilar varios a la vez satura el equipo
try {
  for (const s of slugs) {
    if (!toca.includes(s)) { if (antes[s]) datos[s] = antes[s]; continue; }
    const t0 = Date.now(), k = malos.length, fmt = await corre('gofmt', ['-l', path.join(BASE, s)], '.'); if (fmt.o) malos.push('Falta gofmt: ' + fmt.o);
    const r = await (enPC(s) ? delPC : delNavegador)(s, malos); if (r && malos.length === k) datos[s] = r; console.log(`${malos.length === k ? 'ok   ' : 'FALLA'} ${s} ${((Date.now() - t0) / 1000).toFixed(0)} s`);
  }
} finally { fs.rmSync(tmp, { recursive: true, force: true, maxRetries: 5, retryDelay: 300 }); }
fs.writeFileSync(DATOS, JSON.stringify(datos, null, 1) + '\n');
if (malos.length) { console.error(malos.join('\n\n')); process.exit(1); }
console.log(`${slugs.length} proyectos verificados`);
