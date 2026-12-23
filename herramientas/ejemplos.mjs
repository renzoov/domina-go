// Ejecuta cada ejemplo de ejemplos/ con el Go instalado y guarda su salida real en src/data/ejemplos.json.
//   npm run ejemplos            ejecuta los que cambiaron (con --todos, todos; «--todos errores mapas» repite esas secciones)
// Un «_inicio.go» es el punto de partida de un laboratorio: puede fallar o no.
//   ... --comprobar             no usa Go: falla si algún ejemplo cambió sin volver a verificarse
// Un «.prueba.go» se ejecuta con «go test -v»; un «.compila.go» solo se compila (necesita un servicio de fuera).
// Las librerías salen de ejemplos/go.mod; los paquetes propios de los ejemplos, de ejemplos/_lib.
// Un archivo terminado en .falla.go debe fallar (al compilar o al correr): se guarda su mensaje.
import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import { createHash } from 'node:crypto'; import { execFile, execFileSync } from 'node:child_process';
const BASE = 'ejemplos', DATOS = 'src/data/ejemplos.json', comprobar = process.argv.includes('--comprobar'), todos = process.argv.includes('--todos'), secciones = process.argv.slice(2).filter((a) => !a.startsWith('--'));
const lee = (f) => fs.readFileSync(f, 'utf8').replace(/\r\n/g, '\n');
const archivos = fs.readdirSync(BASE, { recursive: true }).map((f) => String(f).replace(/\\/g, '/')).filter((f) => f.endsWith('.go') && !f.startsWith('_lib')).sort();
const antes = fs.existsSync(DATOS) ? JSON.parse(lee(DATOS)) : { go: '', ejemplos: {} };
const hash = (s) => createHash('sha256').update(s).digest('hex').slice(0, 16), malos = [];
if (comprobar) {
  for (const f of archivos) if (antes.ejemplos[f]?.hash !== hash(lee(path.join(BASE, f)))) malos.push(f);
  for (const f of Object.keys(antes.ejemplos)) if (!archivos.includes(f)) malos.push(f + ' (ya no existe)');
  if (malos.length) { console.error('Ejemplos sin verificar. Ejecuta «npm run ejemplos»:\n  ' + malos.join('\n  ')); process.exit(1); }
  console.log(`${archivos.length} ejemplos verificados con Go ${antes.go}`); process.exit(0);
}
const go = execFileSync('go', ['env', 'GOVERSION'], { encoding: 'utf8' }).trim().replace(/^go/, ''), tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ejemplos-go-'));
const corre = (cmd, args, cwd) => new Promise((ok) => execFile(cmd, args, { cwd, timeout: 40000, encoding: 'utf8' }, (e, o, s) => ok({ falla: !!e, tope: !!e?.killed, o, s })));
const limpia = (t) => t.replace(/\r\n/g, '\n').replace(/^# command-line-arguments\n/m, '').replace(/(^|[\s(])\.[\\/]main\.go/gm, '$1main.go').replace(/^exit status \d+\n?/m, '').replace(/^\t\S*[\\/]main\.go:(\d+)( \+0x\w+)?$/gm, '\tmain.go:$1').replace(/^\[signal .*\n/m, '').replace(/^(?:ok|FAIL)\s+command-line-arguments[\s\S]*$/m, '').replace(/\(0\.0\ds\)/g, '(0.00s)').replace(/^exit status \d+\n?/gm, '').replace(/^\S.*\n\t\S*[\\/]src[\\/]\S+\.(?:go|s):\d+.*\n?/gm, '').trimEnd();
const ejemplos = {}, cola = [...archivos]; let hechos = 0;
async function obrero(n) {
  const dir = path.join(tmp, String(n)); fs.mkdirSync(dir); for (const x of ['go.mod', 'go.sum']) if (fs.existsSync(path.join(BASE, x))) fs.copyFileSync(path.join(BASE, x), path.join(dir, x)); if (fs.existsSync(path.join(BASE, '_lib'))) fs.cpSync(path.join(BASE, '_lib'), dir, { recursive: true });
  for (let f; (f = cola.shift());) {
    const fuente = lee(path.join(BASE, f)), h = hash(fuente), libre = /_inicio(\.prueba)?\.go$/.test(f), prueba = /\.prueba\b/.test(f), compila = f.endsWith('.compila.go'), nombre = prueba ? 'main_test.go' : 'main.go', debe = f.endsWith('.falla.go');
    if (!(todos && (!secciones.length || secciones.includes(f.split('/')[0]))) && antes.go === go && antes.ejemplos[f]?.hash === h) { ejemplos[f] = antes.ejemplos[f]; continue; }
    for (const x of ['main.go', 'main_test.go']) fs.rmSync(path.join(dir, x), { force: true });
    fs.writeFileSync(path.join(dir, nombre), fuente); const r = await corre('go', prueba ? ['test', '-v', '-count=1', nombre] : compila ? ['build', '-o', 'x.exe', nombre] : ['run', nombre], dir); hechos++;
    if ((r.falla !== debe && !libre) || r.tope) { malos.push(`${f}: ${r.tope ? 'no terminó' : debe ? 'debía fallar y no falló' : 'falló'}\n${r.s}`); continue; }
    ejemplos[f] = { hash: h, salida: limpia(r.o + r.s), ...(r.falla && { falla: true }), ...(compila && { compila: true }) };
  }
}
// Los que fallan a propósito pueden no analizarse: de ellos solo importa la lista, no los avisos
const fmt = await corre('gofmt', ['-l', BASE], '.'); for (const f of fmt.o.split('\n').filter(Boolean)) malos.push(f.trim() + ': falta gofmt');
// Dos a la vez: con más, el ordenador se queda sin aire
try { await Promise.all([1, 2].map(obrero)); } finally { fs.rmSync(tmp, { recursive: true, force: true }); }
// Lo verificado se guarda aunque otro falle: al repetir solo se ejecuta lo pendiente
fs.writeFileSync(DATOS, JSON.stringify({ go, ejemplos: Object.fromEntries(Object.entries(ejemplos).sort()) }, null, 1) + '\n'); if (malos.length) { console.error(malos.join('\n\n')); process.exit(1); }
console.log(`${hechos} ejecutados, ${archivos.length} en total, Go ${go}`);
