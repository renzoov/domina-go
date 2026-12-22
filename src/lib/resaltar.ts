// Colorea código de Go. Devuelve una cadena HTML por línea.
export const escapar = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
const TROZOS = /(\/\/[^\n]*|\/\*[\s\S]*?\*\/)|("(?:[^"\\\n]|\\.)*"|`[^`]*`|'(?:[^'\\\n]|\\.)*')|\b(break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var)\b|\b(bool|byte|rune|string|error|any|u?int(?:8|16|32|64|ptr)?|float(?:32|64)|complex(?:64|128)|true|false|nil|iota)\b|\b(\d[\w.]*)|([\p{L}_][\p{L}\p{N}_]*)(?=\()/gu;
export function resaltar(codigo: string): string[] {
  let html = '', i = 0;
  for (const m of codigo.matchAll(TROZOS)) {
    html += escapar(codigo.slice(i, m.index)); i = m.index + m[0].length;
    const c = ['c', 's', 'k', 't', 'n', 'f'][m.slice(1).findIndex((x) => x !== undefined)];
    // Un comentario o un texto puede ocupar varias líneas: cada una lleva su etiqueta
    html += m[0].split('\n').map((l) => `<span class="${c}">${escapar(l)}</span>`).join('\n');
  }
  return (html + escapar(codigo.slice(i))).split('\n');
}
/** Texto corto con `código` y **negrita**. */
export const enLinea = (t: string) => escapar(t).replace(/`([^`]+)`/g, '<code>$1</code>').replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
