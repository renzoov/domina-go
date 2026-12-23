import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

// «ejemplo» es la ruta de un archivo de ejemplos/. Su salida viene de herramientas/ejemplos.mjs, nunca se escribe a mano.
const comun = { id: z.string(), enunciado: z.string(), bien: z.string(), mal: z.string() };
export const ejercicio = z.discriminatedUnion('tipo', [
  z.object({ tipo: z.literal('opciones'), titulo: z.string().default('Elige'), ...comun, ejemplo: z.string().optional(), opciones: z.array(z.string()).min(3), correcta: z.number() }),
  z.object({ tipo: z.literal('predice'), ...comun, ejemplo: z.string() }),
  /** Las líneas van en el orden correcto; la página las mezcla. */
  z.object({ tipo: z.literal('ordena'), ...comun, titulo: z.string().optional(), lineas: z.array(z.string()).min(3) }),
  z.object({ tipo: z.literal('detective'), ...comun, ejemplo: z.string(), linea: z.number() }),
  /** Estado de cada goroutine en el momento que describe el enunciado. */
  z.object({ tipo: z.literal('espera'), ...comun, ejemplo: z.string(), quienes: z.array(z.object({ n: z.string(), e: z.enum(['sigue', 'espera', 'termina']) })).min(2) }),
  /** Se acierta si la salida es la de la solución y el código cumple cada «exige». */
  z.object({ tipo: z.literal('laboratorio'), ...comun, inicio: z.string(), solucion: z.string(), exige: z.array(z.object({ patron: z.string(), mensaje: z.string() })).default([]) }),
]);
export type Ejercicio = z.infer<typeof ejercicio>;

const lecciones = defineCollection({
  loader: glob({ pattern: '**/*.mdx', base: './src/content/lecciones' }),
  schema: z.object({
    minutos: z.number(),
    /** La pregunta que abre la lección */
    pregunta: z.string(),
    resumen: z.string(),
    /** Solo en los retos: cuatro preguntas con la lección que conviene repasar */
    autoevaluacion: z.array(z.object({ repasa: z.string(), enunciado: z.string(), opciones: z.array(z.string()).min(3), correcta: z.number(), bien: z.string() })).length(4).optional(),
    ejercicios: z.array(ejercicio).min(3).max(4).refine((e) => new Set(e.map((x) => x.id)).size === e.length, 'Dos ejercicios con el mismo id'),
  }),
});
/** Guía de un proyecto. En los del PC, un paso sin funciones enseña el archivo entero. Su código está en proyectos/<slug>/ y lo comprueba herramientas/proyectos.mjs. */
const proyectos = defineCollection({
  loader: glob({ pattern: '*.mdx', base: './src/content/proyectos' }),
  schema: z.object({
    n: z.number(), pregunta: z.string(), resumen: z.string(), horas: z.string(),
    pasos: z.array(z.object({ archivo: z.string(), enunciado: z.string(), /** Funciones que se escriben en este paso: su solución sale del archivo. «Tipo.Metodo» si el nombre se repite */ funciones: z.array(z.string()).default([]), importa: z.array(z.string()).default([]), pista: z.string(), bien: z.string() })).min(3),
  }),
});
export const collections = { lecciones, proyectos };
