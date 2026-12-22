import datos from '../data/ejemplos.json';
import motor from '../data/motor.json';
const paquetes = new Set([...motor.comunes, ...motor.extra, ...motor.web, 'unsafe'].filter((p) => !['embed', 'os/exec', 'os/user'].includes(p)));
/** Los paquetes que importa. Solo mira los «import»: un «return "es"» no lo es. */
const importa = (codigo: string) => [...codigo.matchAll(/^import\s+(?:\(([\s\S]*?)^\)|(.+)$)/gm)].flatMap((m) => [...(m[1] ?? m[2]).matchAll(/"([\w./-]+)"/g)].map((x) => x[1]));
/** ¿Puede ejecutarlo el motor del navegador? Una librería externa, no. */
export const enNavegador = (codigo: string) => importa(codigo).every((p) => paquetes.has(p));
const fuentes = import.meta.glob<string>('../../ejemplos/**/*.go', { query: '?raw', import: 'default', eager: true });
/** Código y salida verificada de un archivo de ejemplos/. */
export function ejemplo(ruta: string) {
  const f = ruta.endsWith('.go') ? ruta : ruta + '.go', codigo = fuentes['../../ejemplos/' + f], dato = (datos.ejemplos as Record<string, { salida: string; falla?: boolean; compila?: boolean }>)[f];
  if (codigo === undefined || !dato) throw new Error(`Falta el ejemplo «${f}» o su verificación. Ejecuta «npm run ejemplos».`);
  return { codigo: codigo.replace(/\r\n/g, '\n').trimEnd(), salida: dato.salida, falla: !!dato.falla, compila: !!dato.compila };
}
export const versionGo = datos.go;
