// Genera public/motor/<versión>/: el compilador y el enlazador oficiales de Go en WebAssembly y los paquetes
// de la biblioteca estándar, todo comprimido. Uso: npm run motor (solo al cambiar la versión de Go).
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import zlib from 'node:zlib';
import { execFile, execFileSync } from 'node:child_process'; import { promisify } from 'node:util';
const correr = promisify(execFile), gzip = promisify(zlib.gzip);
const env = { ...process.env, GOOS: 'js', GOARCH: 'wasm', CGO_ENABLED: '0', GOFLAGS: '' };
const goenv = (k) => execFileSync('go', ['env', k], { encoding: 'utf8' }).trim();
const version = goenv('GOVERSION').replace(/^go/, ''), raiz = goenv('GOROOT');
const COMUNES = 'bufio bytes cmp container/heap container/list container/ring context errors fmt io iter maps math math/big math/bits math/rand math/rand/v2 os regexp runtime runtime/debug slices sort strconv strings sync sync/atomic text/tabwriter time unicode unicode/utf16 unicode/utf8 unsafe reflect unique weak'.split(' ');
const EXTRA = 'encoding/json encoding/hex encoding/base64 encoding/csv log log/slog testing testing/synctest text/template hash/fnv crypto/sha256 crypto/rand embed flag io/fs path path/filepath errors time/tzdata'.split(' ');
// Solo se descargan si el programa los usa
const WEB = 'net net/http net/http/httptest net/http/cookiejar net/http/httputil net/mail net/textproto html html/template compress/gzip compress/flate compress/zlib archive/zip archive/tar encoding/xml encoding/gob encoding/pem mime mime/multipart crypto/hmac crypto/sha1 crypto/sha512 crypto/md5 crypto/aes crypto/ed25519 crypto/x509 crypto/tls crypto/pbkdf2 database/sql database/sql/driver os/signal os/exec os/user runtime/pprof runtime/metrics expvar testing/fstest testing/iotest testing/quick go/ast go/parser go/token go/format hash/crc32 hash/maphash index/suffixarray image image/color image/png log/syslog uuid'.split(' ').filter((p) => p !== 'log/syslog');
const destino = path.resolve('public/motor', version), tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'motor-go-'));
fs.mkdirSync(destino, { recursive: true });
async function paquetes(roots) {
  const { stdout } = await correr('go', ['list', '-deps', '-export', '-trimpath', '-f', '{{if .Export}}{{.ImportPath}}={{.Export}}{{end}}', ...roots], { env, maxBuffer: 1e8 });
  return new Map(stdout.split(/\r?\n/).filter(Boolean).map((l) => { const i = l.indexOf('='); return [l.slice(0, i), l.slice(i + 1)]; }));
}
const guarda = async (nombre, datos) => { const z = await gzip(datos, { level: 9 }); fs.writeFileSync(path.join(destino, nombre), z); return { bytes: z.length, total: datos.length }; };
const pack = (mapa) => {
  const arch = [...mapa].map(([k, f]) => [k, fs.readFileSync(f)]), idx = Buffer.from(JSON.stringify(arch.map(([k, b]) => [k, b.length]))), n = Buffer.alloc(4);
  n.writeUInt32LE(idx.length); return Buffer.concat([n, idx, ...arch.map((a) => a[1])]);
};
const binario = async (cmd) => { const f = path.join(tmp, cmd + '.wasm'); await correr('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', f, 'cmd/' + cmd], { env, maxBuffer: 1e8 }); return fs.readFileSync(f); };
try {
  const [comp, link, com, ext, web] = await Promise.all([binario('compile'), binario('link'), paquetes(COMUNES), paquetes(EXTRA), paquetes(WEB)]);
  for (const k of com.keys()) ext.delete(k);
  for (const k of [...com.keys(), ...ext.keys()]) web.delete(k);
  const piezas = Object.fromEntries(await Promise.all([['compilador.bin', comp], ['enlazador.bin', link], ['paquetes.bin', pack(com)], ['paquetes-extra.bin', pack(ext)], ['paquetes-web.bin', pack(web)]].map(async ([n, d]) => [n, await guarda(n, d)])));
  fs.copyFileSync(path.join(raiz, 'lib/wasm/wasm_exec.js'), path.join(destino, 'wasm_exec.js'));
  fs.copyFileSync(path.join(raiz, 'LICENSE'), path.join(destino, 'LICENSE.txt'));
  fs.copyFileSync('motor/trabajador.js', path.join(destino, 'trabajador.js'));
  const datos = { version, piezas, comunes: [...com.keys()].filter((k) => !/internal|vendor/.test(k)), extra: [...ext.keys()].filter((k) => !/internal|vendor/.test(k)), web: [...web.keys()].filter((k) => !/internal|vendor/.test(k)) };
  fs.writeFileSync('src/data/motor.json', JSON.stringify(datos, null, 1) + '\n');
  for (const [n, p] of Object.entries(piezas)) console.log(n.padEnd(20), (p.bytes / 1e6).toFixed(1), 'MB');
} finally { fs.rmSync(tmp, { recursive: true, force: true }); }
