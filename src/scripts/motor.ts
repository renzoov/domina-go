// El motor de Go en la página: descarga, ejecución, tope de tiempo y detención. El trabajo lo hace motor/trabajador.js.
import motor from '../data/motor.json';
export interface Resultado { compila: boolean; codigo?: number; salida: string; corte?: 'tiempo' | 'detenido' }
export interface Oyente { progreso?(ya: number, total: number): void; fase?(f: 'compilando' | 'corriendo'): void; texto?(t: string): void }
export class MotorNoDisponible extends Error {}
const BASE = `/motor/${motor.version}/`, MARCA = 'domina-go-motor', TOPE = 10_000, ESPERA = 45_000;
type Pieza = keyof typeof motor.piezas;
const BASICAS: Pieza[] = ['compilador.bin', 'enlazador.bin', 'paquetes.bin'];
const bajadas = (): string[] => { try { const [v, ...p] = (localStorage.getItem(MARCA) ?? '').split(' '); return v === motor.version ? (p.length ? p : BASICAS) : []; } catch { return []; } };
const apunta = (p: string[]) => { try { localStorage.setItem(MARCA, [motor.version, ...new Set([...bajadas(), ...p])].join(' ')); } catch { /* sin almacenamiento */ } };
/** Paquetes que este código necesita además de los básicos. */
const lotesDe = (codigo: string): Pieza[] => {
  const usa = [...codigo.matchAll(/^\s*(?:import\s+)?(?:[\w.]+\s+)?"([\w./]+)"\s*$/gm)].map((m) => m[1]), web = usa.some((p) => motor.web.includes(p));
  if (/^func (Test|Example)\w*\(/m.test(codigo)) usa.push('testing'); // el lanzador de pruebas lo necesita
  return [...(web || /LoadLocation/.test(codigo) || usa.some((p) => motor.extra.includes(p)) ? ['paquetes-extra.bin' as const] : []), ...(web ? ['paquetes-web.bin' as const] : [])];
};
/** Megas que faltan por descargar para ejecutar este código. */
export const faltanMB = (codigo: string) => { const ya = bajadas(); return Math.round([...BASICAS, ...lotesDe(codigo)].filter((p) => !ya.includes(p)).reduce((n, p) => n + motor.piezas[p].bytes, 0) / 1e6); };

let w: Worker | null = null, listo = false, ocupado = false, cortar: ((c: 'tiempo' | 'detenido') => void) | null = null;
const apagar = () => { w?.terminate(); w = null; listo = false; };
export const detener = () => cortar?.('detenido');
export const estaOcupado = () => ocupado;

/** Compila y ejecuta. Falla con MotorNoDisponible si el navegador o la conexión no dejan usar el motor. */
export async function ejecutar(archivos: Record<string, string>, o: Oyente = {}): Promise<Resultado> {
  if (ocupado) throw new Error('El motor está ocupado con otro programa.');
  const lotes = lotesDe(Object.values(archivos).join('\n'));
  if (typeof Worker === 'undefined' || typeof DecompressionStream === 'undefined' || typeof WebAssembly?.compileStreaming !== 'function') throw new MotorNoDisponible('Este navegador no puede ejecutar Go. Prueba con una versión reciente.');
  ocupado = true;
  try {
    return await new Promise<Resultado>((ok, mal) => {
      let reloj = 0, texto = '', corriendo = false;
      const espera = (ms: number, f: () => void) => { clearTimeout(reloj); reloj = window.setTimeout(f, ms); };
      const cae = (t: string) => { clearTimeout(reloj); apagar(); mal(new MotorNoDisponible(t)); };
      // Cada señal del trabajador renueva la espera: una conexión lenta no se corta mientras avance
      const vivo = () => espera(ESPERA, () => cae('El motor de Go no responde. Revisa tu conexión y vuelve a intentarlo.'));
      const correr = () => w!.postMessage({ tipo: 'correr', archivos, lotes });
      cortar = (corte) => { clearTimeout(reloj); apagar(); ok({ compila: true, salida: texto, corte }); };
      vivo();
      w ??= new Worker(BASE + 'trabajador.js');
      w.onerror = (e) => { e.preventDefault(); cae('No se pudo iniciar el motor de Go.'); };
      w.onmessage = ({ data: m }) => {
        if (m.tipo === 'progreso') { vivo(); o.progreso?.(m.ya, m.total); }
        else if (m.tipo === 'listo') { listo = true; apunta(BASICAS); vivo(); correr(); }
        else if (m.tipo === 'fase') { o.fase?.(m.fase); corriendo = m.fase === 'corriendo'; if (corriendo) { apunta(lotes); espera(TOPE, () => cortar?.('tiempo')); } else vivo(); }
        else if (m.tipo === 'texto') { texto += m.t; o.texto?.(m.t); }
        else if (m.tipo === 'fin') { clearTimeout(reloj); ok(m); }
        // Una función que se llama sin fin agota la pila del navegador antes que la de Go: es un fallo del programa, con el mensaje que daría Go
        else if (m.tipo === 'error' && corriendo && /call stack|recursion/i.test(m.mensaje)) { clearTimeout(reloj); apagar(); ok({ compila: true, codigo: 2, salida: texto + 'fatal error: stack overflow\n' }); }
        else if (m.tipo === 'error') cae(/red|descarga|fetch/i.test(m.mensaje) ? 'No se pudo descargar el motor de Go. Revisa tu conexión.' : 'El motor de Go falló: ' + m.mensaje);
      };
      if (listo) correr(); else w.postMessage({ tipo: 'cargar', version: motor.version, piezas: motor.piezas });
    });
  } finally { ocupado = false; cortar = null; }
}
