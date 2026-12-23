// Comprueba los archivos sueltos de las lecciones (<Archivo nombre=…>): lo que se enseña pero no se ejecuta.
//   npm run sueltos              comprueba los nuevos o cambiados (con «-- --todos», todos)
//   ... --comprobar              no usa Go: falla si un archivo cambió sin volver a comprobarse
// El Go se completa con lo mínimo que le falta (CONTEXTO) y pasa por «go vet», que lo compila. El SQL se ejecuta en SQLite;
// los JSON, go.mod, go.work, .proto y GraphQL se analizan. Lo que necesita un programa de fuera está en REVISADOS, con el
// programa que lo comprobó: si el archivo cambia, hay que volver a pasarlo y poner al día su huella.
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import { createHash } from 'node:crypto'; import { execFile } from 'node:child_process';
import { CONTEXTO, REVISADOS } from './sueltos-contexto.mjs';
const BASE = 'src/content/lecciones', DATOS = 'src/data/sueltos.json', args = process.argv.slice(2);
const lee = (f) => fs.readFileSync(f, 'utf8').replace(/\r\n/g, '\n'), hash = (s) => createHash('sha256').update(s).digest('hex').slice(0, 16);
const sueltos = {};
for (const f of fs.readdirSync(BASE, { recursive: true }).map((f) => String(f).replace(/\\/g, '/')).filter((f) => f.endsWith('.mdx')).sort()) for (const [, x] of lee(path.join(BASE, f)).matchAll(/<Archivo\s([^]*?)\/>/g)) {
  const p = Object.fromEntries([...x.matchAll(/(\w+)=\{("(?:[^"\\]|\\.)*")\}/g)].map((m) => [m[1], JSON.parse(m[2])])); if (!p.nombre) continue; // sin nombre es una terminal
  let k = `${f.slice(0, -4)}#${p.nombre}`; if (sueltos[k]) k += '#2'; sueltos[k] = { nombre: p.nombre, texto: p.texto };
}
const claves = Object.keys(sueltos), antes = fs.existsSync(DATOS) ? JSON.parse(lee(DATOS)) : {}, huella = (k) => hash(sueltos[k].texto + JSON.stringify(CONTEXTO[k] ?? ''));
if (args.includes('--comprobar')) {
  const malos = [...new Set([...claves, ...Object.keys(antes)])].filter((k) => !sueltos[k] || antes[k] !== huella(k));
  if (malos.length) { console.error('Archivos sueltos sin comprobar. Ejecuta «npm run sueltos»:\n  ' + malos.join('\n  ')); process.exit(1); }
  console.log(`${claves.length} archivos sueltos comprobados`); process.exit(0);
}
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'sueltos-go-')), malos = [], bien = new Set(), error = (k, t) => malos.push(`${k}\n${String(t).trim().replace(/^/gm, '    ')}`);
const corre = (cmd, a, env = {}, cwd = tmp) => new Promise((ok) => execFile(cmd, a, { cwd, timeout: 600000, encoding: 'utf8', maxBuffer: 1 << 26, env: { ...process.env, ...env } }, (e, o, s) => ok({ falla: !!e, o, s: s || (e && !o ? e.message : '') })));
const PAQUETES = Object.fromEntries('bytes context database/sql embed errors flag fmt io log log/slog net/http os os/exec os/signal path/filepath strings sync sync/atomic syscall testing time unicode/utf8 encoding/json crypto/tls crypto/x509 unsafe html/template runtime/trace'.split(' ').map((p) => [p.split('/').at(-1), p]));
Object.assign(PAQUETES, { gqlerror: 'github.com/vektah/gqlparser/v2/gqlerror', graphql: 'github.com/99designs/gqlgen/graphql', handler: 'github.com/99designs/gqlgen/graphql/handler', grafo: 'ejemplos/grafo', datos: 'ejemplos/datos', dataloadgen: 'github.com/vikstrous/dataloadgen', grpc: 'google.golang.org/grpc', credentials: 'google.golang.org/grpc/credentials', insecure: 'google.golang.org/grpc/credentials/insecure', pb: 'ejemplos/inventario', ent: 'entgo.io/ent', field: 'entgo.io/ent/schema/field', edge: 'entgo.io/ent/schema/edge', cmp: 'github.com/google/go-cmp/cmp', testcontainers: 'github.com/testcontainers/testcontainers-go', postgres: 'github.com/testcontainers/testcontainers-go/modules/postgres', tea: 'charm.land/bubbletea/v2', websocket: 'github.com/coder/websocket', wsjson: 'github.com/coder/websocket/wsjson', redis: 'github.com/redis/go-redis/v9', otelhttp: 'go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp' });
/** Un trozo de Go convertido en un archivo completo */
function completa(texto, c, d, nombre) {
  let t = texto; for (const [a, b] of c.cambia ?? []) { if (!t.includes(a)) throw new Error(`CONTEXTO: no encuentro «${a}»`); t = t.replace(a, () => b.replace('@', d)); }
  if (c.cuerpo) t = t.replace(/^func .*[^{}\n]$/gm, (l) => l + ' { panic("") }');
  t = t.replace(/^([ \t]*)…$/gm, '').replace(/\{ … \}/g, '{ }');
  if (c.dentro) t = `func _() {\n${c.usa ?? ''}\n${t}\n${c.despues ?? ''}\n}`;
  t += '\n' + (c.junto ?? ''); const limpio = t.replace(/`[^`]*`|"(?:[^"\\\n]|\\.)*"/g, (s) => (/^"[\w./-]+"$/.test(s) ? s : '""')).replace(/\/\/.*|\/\*[^]*?\*\//g, '');
  if (/^package \w+/m.test(limpio)) return t;
  const ya = new Set([...limpio.matchAll(/^\s*(?:import\s+)?(?:[\w.]+\s+)?"([\w./-]+)"\s*$/gm)].map((m) => m[1]));
  const imp = Object.entries(PAQUETES).filter(([n, r]) => !ya.has(r) && new RegExp(`(?<![\\w.])${n}\\.[A-Z]`).test(limpio)).map(([n, r]) => (c.importa?.[n] ? null : `import ${n} "${r}"`)).filter(Boolean).concat(Object.entries(c.importa ?? {}).map(([n, r]) => `import ${n} "${r}"`));
  const guia = t.match(/^\/\/go:build.*\n/)?.[0] ?? ''; return `${guia}package main\n\n${imp.join('\n')}\n\n${t.slice(guia.length)}\n${/^func main\(/m.test(limpio) || nombre.endsWith('_test.go') ? '' : 'func main() {}\n'}`;
}
const toca = claves.filter((k) => { if (!args.includes('--todos') && antes[k] === huella(k)) { bien.add(k); return false; } return true; }), grupos = {};
try {
  fs.cpSync('ejemplos/_lib', tmp, { recursive: true }); for (const x of ['mod', 'sum']) fs.copyFileSync('herramientas/sueltos.' + x, path.join(tmp, 'go.' + x));
  for (const [i, k] of toca.entries()) {
    const { nombre, texto } = sueltos[k], c = CONTEXTO[k] ?? {}, ext = path.extname(nombre).slice(1) || nombre, d = 's' + i;
    try {
      if (REVISADOS[k]) { if (REVISADOS[k].huella !== hash(texto)) error(k, `cambió desde que lo comprobó ${REVISADOS[k].con}. Huella nueva: ${hash(texto)}`); else bien.add(k); }
      else if (ext === 'json') { JSON.parse(texto); bien.add(k); }
      else if (ext === 'sql') {
        const { DatabaseSync } = await import('node:sqlite'), db = new DatabaseSync(':memory:'); if (c.esquema) db.exec(c.esquema);
        for (const s of texto.split(';').map((s) => s.trim()).filter(Boolean)) db.prepare(s.replace(/^--.*$/gm, '')).columns(); db.close(); bien.add(k);
      } else if (ext === 'mod' || ext === 'work' || nombre === 'go.sum') {
        fs.mkdirSync(path.join(tmp, d)); fs.writeFileSync(path.join(tmp, d, nombre), texto + '\n');
        if (nombre === 'go.sum') { if (!texto.split('\n').every((l) => /^\S+ v[\w.+/-]+ h1:[\w+/]{43}=$/.test(l))) throw new Error('línea mal formada'); }
        else { const r = await corre('go', [ext === 'mod' ? 'mod' : 'work', 'edit', '-json', path.join(tmp, d, nombre)]); if (r.falla) throw new Error(r.s); }
        fs.rmSync(path.join(tmp, d), { recursive: true }); bien.add(k);
      } else if (ext === 'go' || nombre === 'net/http') {
        fs.mkdirSync(path.join(tmp, d)); const g = JSON.stringify(c.env ?? {}); (grupos[g] ??= []).push([k, d]);
        fs.writeFileSync(path.join(tmp, d, nombre.endsWith('_test.go') ? 'x_test.go' : 'x.go'), completa(texto, c, d, nombre)); for (const [f, t] of Object.entries(c.archivos ?? {})) { fs.mkdirSync(path.dirname(path.join(tmp, d, f)), { recursive: true }); fs.writeFileSync(path.join(tmp, d, f), t.startsWith('#') ? sueltos[t.slice(1)].texto : t); }
      } else throw new Error('no sé comprobar este tipo de archivo: añádelo a REVISADOS');
    } catch (e) { error(k, e.message); }
  }
  // Un «go vet» por entorno: comparte lo compilado. Se leen los avisos por carpeta
  // «testigo» tiene un error a propósito: si no sale, «go vet» se paró antes de mirar y nada cuenta como comprobado
  fs.mkdirSync(path.join(tmp, 'testigo')); fs.writeFileSync(path.join(tmp, 'testigo/x.go'), 'package testigo\n\nvar X int = "no compila"\n');
  for (const [g, xs] of Object.entries(grupos)) {
    const r = await corre('go', ['vet', './testigo', ...xs.map(([, d]) => './' + d)], JSON.parse(g)), t = (r.s + r.o).replace(/\\/g, '/');
    if (!/testigo\/x\.go:3/.test(t)) { error('go vet ' + g, t.slice(0, 1500)); continue; }
    for (const [k, d] of xs) { const suyo = t.split('\n').filter((l) => new RegExp(`(^|[/ ])${d}/`).test(l)), espera = CONTEXTO[k]?.avisos;
      if (espera) { const faltan = espera.filter((a) => !suyo.some((l) => l.includes(a))); if (faltan.length || suyo.filter((l) => /\.go:\d/.test(l)).length !== espera.length) error(k, `se esperaban estos avisos: ${espera.join(' | ')}\n${suyo.join('\n')}`); else bien.add(k); }
      else if (suyo.length) error(k, suyo.join('\n')); else bien.add(k); }
  }
} finally { if (!args.includes('--deja')) fs.rmSync(tmp, { recursive: true, force: true, maxRetries: 5, retryDelay: 300 }); else console.log(tmp); }
fs.writeFileSync(DATOS, JSON.stringify(Object.fromEntries(claves.filter((k) => bien.has(k)).map((k) => [k, huella(k)])), null, 1) + '\n');
if (malos.length) { console.error(malos.join('\n\n')); console.error(`\n${malos.length} con fallo, ${bien.size} bien`); process.exit(1); }
console.log(`${toca.length} comprobados, ${claves.length} en total`);
