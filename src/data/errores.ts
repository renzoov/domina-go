// Explicación en español de los mensajes más comunes de Go. El mensaje original siempre se muestra.
export const errores: [RegExp, string][] = [
  [/declared and not used: (\S+)/, 'Declaraste $1 y no la usas. En Go eso impide compilar: úsala o bórrala.'],
  [/"([^"]+)" imported and not used/, 'Importaste «$1» y no lo usas. Quita esa importación.'],
  [/prueba\.go:\d+/, 'Las pruebas no encajan con tu código: cambió el nombre, los datos que recibe o lo que devuelve una función. Déjalos como estaban.'],
  [/undefined: (\S+)/, 'Go no conoce $1. Revisa cómo está escrito, o si falta declararlo o importarlo.'],
  [/unexpected newline, expected type/, 'La línea terminó y falta el tipo. Una variable sin valor necesita que digas de qué tipo es.'],
  [/cannot use .+ \(.*?of type (\S+?)\) as (\S+) value/, 'Hay un valor de tipo $1 donde se espera $2. Go no convierte por su cuenta.'],
  [/cannot use .+ as (\S+) value/, 'Ese valor no es de tipo $1, y Go no convierte por su cuenta.'],
  [/no new variables on left side of :=/, 'Esa variable ya existe. Para cambiar su valor usa =, no :=.'],
  [/non-declaration statement outside function body/, 'Esa línea está fuera de una función. Fuera solo se puede declarar.'],
  [/mismatched types (\S+) and (\S+)/, 'Mezclaste $1 con $2. Convierte uno de los dos.'],
  [/missing return/, 'La función promete un resultado y hay un camino que no lo devuelve.'],
  [/stack overflow/, 'Una función se llama a sí misma sin parar nunca. Revisa a quién llama y cuándo debe terminar.'],
  [/all goroutines are asleep - deadlock/, 'Todas las goroutines esperan y ninguna puede avanzar.'],
  [/nil pointer dereference/, 'Se usó un puntero que no apunta a nada.'],
  [/index out of range \[(\d+)\] with length (\d+)/, 'Pediste la posición $1, pero solo hay $2 elementos y se cuenta desde 0.'],
  [/integer divide by zero/, 'Dividiste un entero entre cero.'],
  [/assignment to entry in nil map/, 'Ese mapa todavía no existe. Créalo con make antes de escribir en él.'],
  [/syntax error/, 'Go no pudo leer esa línea. Revisa paréntesis, llaves y comillas, ahí o en la línea de antes.'],
];
export const explicar = (texto: string) => { for (const [re, t] of errores) { const m = texto.match(re); if (m) return t.replace(/\$(\d)/g, (_, i) => m[i] ?? ''); } return ''; };
