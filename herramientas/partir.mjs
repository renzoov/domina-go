// Convierte un guion de lecciones en sus .mdx y sus programas de ejemplos/. Formato: docs/escribir-lecciones.md
//   node herramientas/partir.mjs <guion.txt> <sección>
import fs from 'node:fs'; import path from 'node:path'; import { execFileSync } from 'node:child_process';
const [guion, sec] = process.argv.slice(2), L = fs.readFileSync(guion, 'utf8').replace(/\r\n/g, '\n').split('\n');
const PK = Object.fromEntries('bufio bytes cmp context errors fmt io iter maps math os reflect regexp runtime slices sort strconv strings sync testing time unicode unique weak unsafe math/bits unicode/utf8 container/heap text/tabwriter io/fs path log flag os/signal os/exec path/filepath encoding/csv encoding/hex encoding/base64 encoding/binary encoding/xml compress/gzip archive/zip log/slog net net/url net/mail net/http net/http/httptest html/template database/sql sync/atomic testing/synctest testing/fstest go/ast go/parser go/token crypto runtime/debug runtime/pprof runtime/trace hash/maphash crypto/mldsa crypto/mlkem crypto/aes crypto/cipher crypto/sha1 crypto/sha256 crypto/hmac crypto/subtle syscall uuid embed golang.org/x/sync/errgroup golang.org/x/sync/semaphore golang.org/x/sync/singleflight golang.org/x/crypto/bcrypt github.com/spf13/cobra github.com/gin-gonic/gin gorm.io/gorm github.com/xuri/excelize github.com/go-pdf/fpdf github.com/jackc/pgx/v5/pgxpool github.com/coder/websocket github.com/coder/websocket/wsjson google.golang.org/grpc google.golang.org/grpc/codes google.golang.org/grpc/test/bufconn google.golang.org/grpc/credentials/insecure google.golang.org/grpc/status google.golang.org/grpc/metadata github.com/google/go-cmp/cmp github.com/stretchr/testify/assert github.com/stretchr/testify/require'.split(' ').map((p) => [p.split('/').at(-1), p]).concat([['rand', 'math/rand/v2'], ['cmp', 'cmp'], ['json', 'encoding/json'], ['excelize', 'github.com/xuri/excelize/v2'], ['chi', 'github.com/go-chi/chi/v5'], ['tea', 'charm.land/bubbletea/v2'], ['echo', 'github.com/labstack/echo/v5'], ['fiber', 'github.com/gofiber/fiber/v3'], ['pgx', 'github.com/jackc/pgx/v5'], ['rate', 'golang.org/x/time/rate']]));
const go = new Map(), mdx = [];
// Primero la biblioteca estándar y, tras una línea en blanco, las librerías
const grupos = (u) => [u.filter((x) => !x.includes('.')), u.filter((x) => x.includes('.'))].filter((g) => g.length).map((g) => g.map((x) => (/^modulo:/.test(x) ? x : `"${x}"`)).join('\n')).join('\n\n');
function programa(cod) {
  if (/^package /m.test(cod)) return cod;
  const limpio = cod.replace(/"(?:[^"\\\n]|\\.)*"|`[^`]*`|'(?:[^'\\\n]|\\.)*'|\/\/.*/g, '""'), ya = /^import/m.test(cod);
  const usa = ya ? [] : [...new Set([...limpio.matchAll(/(?<![\w.)])([a-z0-9]+)\.[A-Z]/g)].map((m) => m[1]))].filter((x) => PK[x] && !new RegExp(`\\b${x}(, \\w+)* :=|\\w, ${x}(, \\w+)* :=|[(,] ?${x} \\*?[\\w.\\[\\]]+[,)]|\\bvar ${x} `).test(limpio)).map((x) => (x === 'rand' && /rand\.(Text\b|Read\b|Reader\b)/.test(limpio) ? 'crypto/rand' : PK[x])).sort();
  const cuerpo = /^func (main|Test\w*|Example\w*|Fuzz\w*|Benchmark\w*)\(/m.test(cod) ? cod : `func main() {\n${cod}\n}`;
  return 'package main\n\n' + (usa.length === 1 ? `import "${usa[0]}"\n\n` : usa.length ? `import (\n${grupos(usa)}\n)\n\n` : '') + cuerpo + '\n';
}
let k = 0, L_; const error = (t) => { throw new Error(`línea ${k + 1}: ${t}`); };
const bloque = () => { const b = []; for (k++; L[k] !== '~~~'; k++) { if (k >= L.length) error('bloque sin cerrar'); b.push(L[k]); } return b.join('\n'); };
const guarda = (nombre, cod, falla, compila) => { const prueba = /^func (Test|Example|Fuzz)\w*\(/m.test(cod) && !/^func main\(/m.test(cod); const r = `${sec}/${L_.slug}/${nombre.replace(/-/g, '_')}${prueba ? '.prueba' : ''}${falla ? '.falla' : ''}${compila ? '.compila' : ''}`; if (go.has(r)) error('ejemplo repetido ' + r); if (/^(con|prn|aux|nul|com\d|lpt\d)$/i.test(nombre)) error('nombre reservado en Windows: ' + nombre); go.set(r, programa(cod)); return r; };
const J = JSON.stringify, tareas = [];
for (; k < L.length; k++) {
  const l = L[k]; let m;
  if ((m = l.match(/^@@@ (\S+) \| (\d+)$/))) { L_ = { slug: m[1], min: +m[2], ej: [], au: [], cuerpo: [] }; mdx.push(L_); L_.fase = 'cab'; continue; }
  if (!L_) continue;
  if (L_.fase === 'cuerpo') {
    if ((m = l.match(/^~~~ (archivo (\S.*)|consola)$/))) L_.cuerpo.push(`<Archivo ${m[2] ? `nombre={${J(m[2])}} ` : ''}texto={${J(bloque())}} />`);
    else if ((m = l.match(/^~~~ go (\S+)( falla)?( compila)?$/))) { const r = guarda(m[1], bloque(), m[2], m[3]); L_.cuerpo.push(`<Ejemplo archivo="${r}" />`); }
    else if ((m = l.match(/^~~~ traza (\S+)( falla)?$/))) {
      const [cod, ps] = bloque().split('\n::\n'), r = guarda(m[1], cod, m[2]), i = L_.cuerpo.push('') - 1, D = L_;
      tareas.push(() => { const ls = go.get(r).split('\n'), pasos = ps.split('\n').filter(Boolean).map((p) => { const [a, t, v, s] = p.split(' | '), n = ls.findIndex((x) => x.endsWith('//' + a)); if (n < 0) throw new Error(`${r}: falta la marca ${a}`); const o = [n + 1, t]; if (v || s !== undefined) o.push(v === '-' ? {} : v ? Object.fromEntries(v.split('; ').map((x) => { const q = x.indexOf('='); return [x.slice(0, q), x.slice(q + 1)]; })) : undefined); if (s !== undefined) o.push(s.replace(/\\n/g, '\n')); return o; }); D.cuerpo[i] = `<Traza archivo="${r}" pasos={[\n${pasos.map((p) => '  [' + p.map((x) => (x === undefined ? 'undefined' : J(x))).join(', ') + '],').join('\n')}\n]} />`; });
    } else if ((m = l.match(/^~~~ carriles (\S+)( falla)? \| (.+)$/))) {
      // Pasos: «a,b | texto | corre; espera | 1>0 dato», una marca (o -) y un estado por goroutine
      const [cod, ps] = bloque().split('\n::\n'), r = guarda(m[1], cod, m[2]), i = L_.cuerpo.push('') - 1, D = L_, nombres = m[3].split(', ');
      tareas.push(() => { const ls = go.get(r).split('\n'), pasos = ps.split('\n').filter(Boolean).map((p) => { const [a, t, e, d] = p.split(' | '), x = d?.match(/^(\d)>(\d) (.+)$/); return [a.split(',').map((y) => { const n = y === '-' ? 0 : ls.findIndex((z) => z.endsWith('//#' + y)) + 1; if (y !== '-' && !n) throw new Error(`${r}: falta la marca ${y}`); return n; }), t, e.split('; '), ...(x ? [[+x[1], +x[2], x[3]]] : [])]; }); D.cuerpo[i] = `<Carriles archivo="${r}" nombres={${J(nombres)}} pasos={[\n${pasos.map((p) => '  ' + J(p) + ',').join('\n')}\n]} />`; });
    } else L_.cuerpo.push(l);
    continue;
  }
  if (l === '---') { L_.fase = 'cuerpo'; continue; }
  const E = L_.actual;
  if ((m = l.match(/^P: (.+)/))) L_.p = m[1]; else if ((m = l.match(/^R: (.+)/))) L_.r = m[1];
  else if ((m = l.match(/^A (\S+)$/))) L_.au.push((L_.actual = { repasa: m[1], opciones: [] }));
  else if ((m = l.match(/^E (\w+) (\S+)( falla)?(?: \| (.+))?$/))) { L_.actual = { tipo: m[1], id: m[2], _f: !!m[3] }; if (m[4]) L_.actual.titulo = m[4]; if (m[1] === 'opciones') L_.actual.opciones = []; L_.ej.push(L_.actual); }
  else if ((m = l.match(/^\? (.+)/))) E.enunciado = m[1]; else if ((m = l.match(/^\+ (.+)/))) E.bien = m[1]; else if ((m = l.match(/^! (.+)/))) E.mal = m[1];
  else if ((m = l.match(/^\* (.+)/))) { E.correcta = E.opciones.length; E.opciones.push(m[1]); } else if ((m = l.match(/^- (.+)/))) E.opciones.push(m[1]);
  else if ((m = l.match(/^\d+\. (.+)/))) ((E.lineas ??= []).push(m[1]), (E.titulo = 'Ordena los hechos'));
  else if ((m = l.match(/^> (.+) = (sigue|espera|termina)$/))) (E.quienes ??= []).push({ n: m[1], e: m[2] });
  else if ((m = l.match(/^= (.+) => (.+)/))) (E.exige ??= []).push({ patron: m[1], mensaje: m[2] });
  else if (l.startsWith('~~~')) {
    const cod = bloque();
    if (E.tipo === 'laboratorio') { const ini = !E.inicio; E[ini ? 'inicio' : 'solucion'] = guarda(E.id + (ini ? '_inicio' : '_solucion'), cod); }
    else { const r = guarda(E.id, cod, E._f); if (E.tipo === 'ordena') tareas.push(() => { const ls = go.get(r).split('\n'), a = ls.findIndex((x) => /\/\/\s*\[$/.test(x)), b = ls.findIndex((x) => /\/\/\s*\]$/.test(x)); if (a < 0 || b < 0) throw new Error(r + ': faltan //[ y //]'); const z = ls.slice(a + 1, b).filter((x) => x.trim()), s = Math.min(...z.map((x) => x.match(/^\t*/)[0].length)); E.lineas = z.map((x) => x.slice(s).replace(/\t/g, '    ')); go.set(r, ls.filter((_, i) => i !== a && i !== b).join('\n')); });
      else { E.ejemplo = r; if (E.tipo === 'detective') tareas.push(() => { E.linea = go.get(r).split('\n').findIndex((x) => x.endsWith('//!')) + 1; if (!E.linea) throw new Error(r + ': falta //!'); }); } }
  } else if (l.trim()) error('no entiendo: ' + l);
}
// Un solo gofmt para todos; las marcas se quitan después
const tmp = fs.mkdtempSync(path.join(process.env.TEMP ?? '/tmp', 'partir-')), lista = [...go.keys()];
lista.forEach((r, i) => fs.writeFileSync(path.join(tmp, `a${i}.go`), go.get(r)));
try { execFileSync('gofmt', ['-w', tmp], { stdio: ['ignore', 'inherit', 'pipe'], encoding: 'utf8' }); } catch (e) { console.log('gofmt no pudo con algunos (vale si el fallo es a propósito):\n' + e.stderr.replace(/\S*a(\d+)\.go/g, (_, i) => lista[i])); }
lista.forEach((r, i) => go.set(r, fs.readFileSync(path.join(tmp, `a${i}.go`), 'utf8'))); fs.rmSync(tmp, { recursive: true });
tareas.forEach((t) => t());
for (const D of mdx) fs.rmSync(path.join('ejemplos', sec, D.slug), { recursive: true, force: true });
for (const [r, c] of go) { const f = path.join('ejemplos', r + '.go'); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, c.split('\n').map((x) => x.replace(/\s*\/\/(#\w+|!)$/, '')).join('\n').trim() + '\n'); }
for (const D of mdx) {
  for (const e of D.ej) { delete e._f; if (!e.bien || !e.mal || !e.enunciado && !(e.enunciado = { predice: '¿Qué imprime este programa?', detective: 'Toca la línea que tiene el fallo.', espera: '¿Cómo queda cada goroutine?' }[e.tipo])) throw new Error(`${D.slug}/${e.id}: falta enunciado, + o !`); }
  const f = path.join('src/content/lecciones', sec, D.slug + '.mdx'); fs.mkdirSync(path.dirname(f), { recursive: true });
  fs.writeFileSync(f, `---\nminutos: ${D.min}\npregunta: ${J(D.p)}\nresumen: ${J(D.r)}\n${D.au.length ? `autoevaluacion:\n${D.au.map((a) => '  - ' + J(a)).join('\n')}\n` : ''}ejercicios:\n${D.ej.map((e) => '  - ' + J(e)).join('\n')}\n---\n${D.cuerpo.join('\n').trim()}\n`);
}
console.log(`${mdx.length} lecciones, ${go.size} programas`);
