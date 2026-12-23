// Los 18 proyectos, en orden (lista aprobada el 2026-12-20). Uno se publica al ponerle su «slug».
export type Nivel = 'facil' | 'intermedio' | 'avanzado';
export const NIVELES: Record<Nivel, string> = { facil: 'Fácil', intermedio: 'Intermedio', avanzado: 'Avanzado' };
export interface Proyecto { n: number; titulo: string; resumen: string; nivel: Nivel; /** Se hace en el navegador; si no, en tu PC con un .zip */ web: boolean; temas: string[]; /** Sección que conviene haber leído */ antes: number; /** Tiene guía en src/content/proyectos/<slug>.mdx */ slug?: string }
const P = (n: number, titulo: string, resumen: string, nivel: Nivel, web: boolean, antes: number, temas: string[], slug?: string): Proyecto => ({ n, titulo, resumen, nivel, web, antes, temas, slug });
export const PROYECTOS: Proyecto[] = [
  P(1, 'Contador de palabras', '¿Qué palabra se repite más en un texto?', 'facil', true, 7, ['Mapas', 'Texto', 'Ordenar'], 'contador-de-palabras'),
  P(2, 'Inventario de una tienda', 'Entra mercancía, sale mercancía, y nunca vendes lo que no tienes.', 'facil', true, 11, ['Structs', 'Métodos', 'Errores'], 'inventario-de-una-tienda'),
  P(3, 'Calculadora de expresiones', 'Entiende 2 + 3 × 4 y respeta el orden.', 'intermedio', true, 10, ['Interfaces', 'Switch de tipos'], 'calculadora-de-expresiones'),
  P(4, 'Caché con límite', 'Recuerda lo último que usaste y olvida lo más viejo.', 'intermedio', true, 12, ['Genéricos', 'Punteros'], 'cache-con-limite'),
  P(5, 'Cajas de un supermercado', 'Abre y cierra cajas, y mira cómo crecen las colas.', 'intermedio', true, 18, ['Goroutines', 'Canales'], 'cajas-de-un-supermercado'),
  P(6, 'Tu propio lenguaje', 'Un intérprete pequeño: lee código que inventas tú y lo ejecuta.', 'avanzado', true, 25, ['Interfaces', 'Recursión', 'Pruebas'], 'tu-propio-lenguaje'),
  P(7, 'Tu propio grep', 'Busca un texto en miles de archivos a la vez.', 'intermedio', false, 18, ['Archivos', 'flag', 'Concurrencia'], 'tu-propio-grep'),
  P(8, 'Tareas en la terminal', 'Apunta, marca y borra sin tocar el ratón.', 'facil', false, 17, ['Cobra', 'Bubble Tea', 'JSON'], 'tareas-en-la-terminal'),
  P(9, 'Verificador de enlaces', 'Recorre una web y te dice qué enlaces están rotos.', 'intermedio', false, 21, ['net/http', 'Trabajadores'], 'verificador-de-enlaces'),
  P(10, 'Acortador de enlaces', 'De una dirección larguísima a una de seis letras.', 'intermedio', false, 25, ['Rutas', 'SQL', 'Pruebas'], 'acortador-de-enlaces'),
  P(11, 'API de reservas', 'Dos personas piden la misma mesa en el mismo instante. Solo una la consigue.', 'avanzado', false, 26, ['Permisos', 'Transacciones', 'Cierre ordenado'], 'api-de-reservas'),
  P(12, 'Chat en tiempo real', 'Salas, avisos y mensajes que llegan al momento.', 'avanzado', false, 28, ['WebSocket', 'Canales'], 'chat-en-tiempo-real'),
  P(13, 'Balanceador de carga', 'Reparte las visitas entre varios servidores. Si uno cae, nadie lo nota.', 'avanzado', false, 21, ['Proxy inverso', 'Atómicos', 'Context'], 'balanceador-de-carga'),
  P(14, 'Mini Redis', 'Una base de datos en memoria que responde a un cliente de Redis de verdad.', 'avanzado', false, 20, ['TCP', 'Protocolo', 'Concurrencia'], 'mini-redis'),
  P(15, 'Cazar una fuga', 'La memoria no para de subir. Encuentra al culpable.', 'avanzado', false, 34, ['pprof', 'Trazas'], 'cazar-una-fuga'),
  P(16, 'De Go 1.17 a hoy', 'Moderniza un programa viejo sin romperlo.', 'intermedio', false, 25, ['go fix', 'Genéricos', 'Pruebas'], 'de-go-1-17-a-hoy'),
  P(17, 'Catálogo de videojuegos', 'Una API en GraphQL: cada cliente pide solo los datos que quiere.', 'avanzado', false, 29, ['gqlgen', 'Resolvers', 'N+1'], 'catalogo-de-videojuegos'),
  P(18, 'Pedidos y existencias', 'Dos servicios que se hablan por gRPC y aguantan cuando el otro tarda.', 'avanzado', false, 30, ['gRPC', 'Flujos', 'Tiempos límite'], 'pedidos-y-existencias'),
];
