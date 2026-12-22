// Compila, enlaza y ejecuta un programa de Go dentro del navegador. Lo usa src/scripts/motor.ts.
// Mensajes que recibe: {tipo:'cargar', piezas, version} y {tipo:'correr', archivos, lotes}: nombres de los paquetes que hay que añadir.
const dec = new TextDecoder(), enc = new TextEncoder(), LIMITE = 200_000;
const files = new Map(), dirs = new Set(['/', '/tmp', '/pkg', '/w']), fds = new Map();
let nfd = 10, salida = '', avisa = null, cortada = false;
const error = (c) => Object.assign(new Error(c), { code: c });
const norm = (p) => (p.startsWith('/') ? p : '/w/' + p).replace(/\/+/g, '/').replace(/(.)\/$/, '$1');
const est = (p) => { const d = dirs.has(p), f = files.get(p); return d || f ? { dev: 0, ino: 0, mode: d ? 0o40777 : 0o100666, nlink: 1, uid: 0, gid: 0, rdev: 0, size: d ? 0 : f.len, blksize: 4096, blocks: 0, atimeMs: 0, mtimeMs: 0, ctimeMs: 0, isDirectory: () => d } : null; };
const crece = (f, n) => { if (n > f.d.length) { const b = new Uint8Array(Math.max(n, f.d.length * 2)); b.set(f.d.subarray(0, f.len)); f.d = b; } if (n > f.len) f.len = n; };
const pon = (p, d) => files.set(p, { d, len: d.length }), nuevo = () => ({ d: new Uint8Array(65536), len: 0 });
const no = (...a) => a.at(-1)(error('ENOSYS')), ok = (...a) => a.at(-1)(null), corriente = new TextDecoder();
globalThis.fs = {
  constants: { O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 },
  writeSync(fd, b) { if (salida.length < LIMITE) { const t = corriente.decode(b, { stream: true }); salida += t; avisa?.(t); } else if (!cortada) { cortada = true; avisa?.('\n[Salida cortada: el programa escribió demasiado]\n'); } return b.length; },
  write(fd, b, o, l, pos, cb) { if (fd < 3) return cb(null, this.writeSync(fd, b.subarray(o, o + l))); const h = fds.get(fd); if (!h) return cb(error('EBADF')); const p = h.fin ? h.f.len : pos ?? h.pos; crece(h.f, p + l); h.f.d.set(b.subarray(o, o + l), p); if (pos == null) h.pos += l; cb(null, l); },
  read(fd, b, o, l, pos, cb) { if (fd === 0) return cb(null, 0); const h = fds.get(fd); if (!h) return cb(error('EBADF')); const p = pos ?? h.pos, n = Math.max(0, Math.min(l, h.f.len - p)); b.set(h.f.d.subarray(p, p + n), o); if (pos == null) h.pos += n; cb(null, n); },
  open(p, fl, m, cb) { p = norm(p); let f = files.get(p); if (f && fl & 64 && fl & 128) return cb(error('EEXIST')); if (dirs.has(p)) { fds.set(nfd, { p, pos: 0, f: nuevo() }); return cb(null, nfd++); } if (!f || fl & 512) { if (!f && (!(fl & 64) || !dirs.has(p.replace(/\/[^/]*$/, '') || '/'))) return cb(error('ENOENT')); f = nuevo(); files.set(p, f); } fds.set(nfd, { p, f, pos: 0, fin: !!(fl & 1024) }); cb(null, nfd++); },
  close(fd, cb) { fds.delete(fd); cb(null); },
  fstat(fd, cb) { if (fd < 3) return cb(null, { ...est('/tmp'), mode: 0o20666, isDirectory: () => false }); const h = fds.get(fd); h ? cb(null, est(h.p)) : cb(error('EBADF')); },
  stat(p, cb) { const s = est(norm(p)); s ? cb(null, s) : cb(error('ENOENT')); }, lstat(p, cb) { this.stat(p, cb); },
  mkdir(p, m, cb) { p = norm(p); if (est(p)) return cb(error('EEXIST')); if (!dirs.has(p.replace(/\/[^/]*$/, '') || '/')) return cb(error('ENOENT')); dirs.add(p); cb(null); }, unlink(p, cb) { files.delete(norm(p)) ? cb(null) : cb(error('ENOENT')); }, rmdir(p, cb) { p = norm(p); if (!dirs.has(p)) return cb(error('ENOENT')); if ([...files.keys(), ...dirs].some((k) => k.startsWith(p + '/'))) return cb(error('ENOTEMPTY')); dirs.delete(p); cb(null); },
  rename(a, b, cb) { if (!files.has(norm(a))) return cb(error('ENOENT')); files.set(norm(b), files.get(norm(a))); files.delete(norm(a)); cb(null); },
  readdir(p, cb) { p = norm(p) + '/'; cb(null, [...files.keys(), ...dirs].filter((k) => k.startsWith(p) && k !== p && !k.slice(p.length).includes('/')).map((k) => k.slice(p.length))); },
  ftruncate(fd, l, cb) { const f = fds.get(fd).f; crece(f, l); f.len = l; cb(null); }, truncate: no, chmod: ok, fchmod: ok, chown: ok, fchown: ok, lchown: ok, utimes: ok, fsync: ok, link: no, readlink: no, symlink: no,
};
// Con «argv0: node», net/http usa la red simulada de Go en vez de fetch: cliente y servidor conviven en el mismo programa
globalThis.process = { argv0: 'node', getuid: () => 0, getgid: () => 0, geteuid: () => 0, getegid: () => 0, getgroups: () => [], pid: 1, ppid: 0, umask: () => 0, cwd: () => '/w', chdir() {} };
importScripts('wasm_exec.js');

async function correr(mod, argv) {
  const go = new Go(); let code = 0; go.argv = argv; go.env = { TMPDIR: '/tmp', HOME: '/tmp', TZ: 'UTC' }; go.exit = (c) => { code = c; };
  const fin = go.run(await WebAssembly.instantiate(mod, go.importObject));
  // Sin temporizadores pendientes y sin terminar: todas las goroutines están dormidas. Go imprime su propio mensaje.
  const vigia = setInterval(() => { if (!go.exited && go._scheduledTimeouts.size === 0) { go._pendingEvent = { id: 0 }; go._resume(); } }, 50);
  await fin; clearInterval(vigia);
  // Las goroutines que seguían dormidas mueren con el programa: si su reloj sonara después, tumbaría el motor
  for (const t of go._scheduledTimeouts.values()) clearTimeout(t); go._scheduledTimeouts.clear(); return code;
}
let version, piezas, comp, link, cfg = ''; const lotes = new Set();
// Descarga una pieza (o la toma de la caché) y la entrega descomprimida.
async function pieza(nombre, suma) {
  let cache = null; try { cache = await caches.open('domina-go-motor-' + version); } catch { /* sin caché: se descarga siempre */ }
  const url = new URL(nombre, location.href).href; let r = await cache?.match(url);
  if (!r) {
    const red = await fetch(url); if (!red.ok) throw new Error('red ' + red.status);
    const partes = [], lector = red.body.getReader(); for (;;) { const { done, value } = await lector.read(); if (done) break; partes.push(value); suma(value.length); }
    const blob = new Blob(partes); if (blob.size !== piezas[nombre].bytes) throw new Error('descarga incompleta: ' + nombre);
    try { await cache?.put(url, new Response(blob)); } catch { /* sin espacio: se usa sin guardar */ } r = new Response(blob);
  } else suma(piezas[nombre].bytes);
  return new Response(r.body.pipeThrough(new DecompressionStream('gzip')), { headers: { 'content-type': 'application/wasm' } });
}
function abre(b) {
  const n = new DataView(b).getUint32(0, true); let o = 4 + n;
  for (const [k, l] of JSON.parse(dec.decode(new Uint8Array(b, 4, n)))) { const f = '/pkg/' + k + '.a'; files.set(f, { d: new Uint8Array(b, o, l), len: l }); o += l; cfg += `packagefile ${k}=${f}\n`; }
}
async function descarga(nombres) {
  const total = nombres.reduce((a, n) => a + piezas[n].bytes, 0); let ya = 0, ult = 0;
  const suma = (n) => { ya += n; const t = performance.now(); if (t - ult > 60 || ya >= total) { ult = t; postMessage({ tipo: 'progreso', ya, total }); } };
  return Promise.all(nombres.map((n) => pieza(n, suma)));
}
// Un archivo de pruebas no tiene main: se escribe uno que las lanza, como hace «go test -v»
const esPrueba = (s) => /^func (Test|Example)\w*\(/m.test(s) && !/^func main\(\)/m.test(s);
function arranque(s) {
  const t = [...s.matchAll(/^func (Test[^a-z]\w*)\(\w+ \*testing\.T\)/gm)].map((x) => `{Name: "${x[1]}", F: ${x[1]}}`);
  const e = [...s.matchAll(/^func (Example\w*)\(\) \{([\s\S]*?)^\}/gm)].flatMap(([, n, c]) => { const o = c.match(/^\s*\/\/ (Unordered o|O)utput:([\s\S]*)$/m); return o ? [`{Name: "${n}", F: ${n}, Unordered: ${o[1] !== 'O'}, Output: ${JSON.stringify(o[2].split('\n').map((l) => l.replace(/^\s*\/\/ ?/, '')).join('\n').trim() + '\n')}}`] : []; });
  return `package main\n\nimport "testing"\n\nfunc main() {\n\ttesting.Main(func(p, s string) (bool, error) { return true, nil }, []testing.InternalTest{${t}}, nil, []testing.InternalExample{${e}})\n}\n`;
}
onmessage = async ({ data: m }) => {
  try {
    if (m.tipo === 'cargar') {
      ({ version, piezas } = m); const [a, b, p] = await descarga(['compilador.bin', 'enlazador.bin', 'paquetes.bin']);
      const [x, y, z] = await Promise.all([WebAssembly.compileStreaming(a), WebAssembly.compileStreaming(b), p.arrayBuffer()]);
      comp = x; link = y; abre(z); return postMessage({ tipo: 'listo' });
    }
    const faltan = m.lotes.filter((l) => !lotes.has(l)); if (faltan.length) { for (const p of await descarga(faltan)) abre(await p.arrayBuffer()); faltan.forEach((l) => lotes.add(l)); }
    salida = ''; cortada = false; avisa = null; postMessage({ tipo: 'fase', fase: 'compilando' });
    // Cada programa empieza sin los archivos que dejó el anterior
    for (const k of files.keys()) if (/^\/(w|tmp)\//.test(k)) files.delete(k); for (const k of dirs) if (/^\/(w|tmp)\//.test(k)) dirs.delete(k);
    const nombres = []; for (const [k, s] of Object.entries(m.archivos)) { pon('/w/' + k, enc.encode(s)); nombres.push(k); }
    // El navegador no tiene las zonas horarias del sistema: van dentro del programa.
    // Sin «os» enlazado, un bloqueo mutuo saldría como un panic falso
    const todo = Object.values(m.archivos).join('\n'), prueba = esPrueba(todo);
    pon('/w/z_oculto.go', enc.encode((prueba ? arranque(todo) : 'package main\n\nimport _ "os"\n').replace('import ', /LoadLocation/.test(todo) ? 'import _ "time/tzdata"\nimport ' : 'import '))); pon('/cfg', enc.encode(cfg));
    let c = await correr(comp, ['compile', '-o', '/w/m.a', '-p', 'main', '-complete', '-pack', '-lang=go' + version.split('.').slice(0, 2).join('.'), '-importcfg', '/cfg', ...nombres, 'z_oculto.go']);
    if (c) return postMessage({ tipo: 'fin', compila: false, salida });
    pon('/lcfg', enc.encode('packagefile main=/w/m.a\n' + cfg));
    c = await correr(link, ['link', '-o', '/w/m.wasm', '-importcfg', '/lcfg', '-s', '-w', '-buildmode=exe', '/w/m.a']);
    if (c) return postMessage({ tipo: 'fin', compila: false, salida });
    const f = files.get('/w/m.wasm'), mod = await WebAssembly.compile(f.d.slice(0, f.len));
    for (const k of ['m.wasm', 'm.a', 'z_oculto.go']) files.delete('/w/' + k);
    salida = ''; postMessage({ tipo: 'fase', fase: 'corriendo' }); avisa = (t) => postMessage({ tipo: 'texto', t });
    const codigo = await correr(mod, prueba ? ['programa', '-test.v'] : ['programa']); postMessage({ tipo: 'fin', compila: true, codigo, salida });
  } catch (x) { postMessage({ tipo: 'error', mensaje: String(x?.message || x) }); }
};
