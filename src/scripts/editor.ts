// Editor de Go (CodeMirror). Se descarga solo cuando alguien va a escribir código.
import { basicSetup, EditorView } from 'codemirror';
import { keymap } from '@codemirror/view';
import { Prec } from '@codemirror/state';
import { indentWithTab } from '@codemirror/commands';
import { HighlightStyle, indentUnit, syntaxHighlighting } from '@codemirror/language';
import { go } from '@codemirror/lang-go';
import { tags as t } from '@lezer/highlight';
const colores = HighlightStyle.define([
  { tag: [t.keyword, t.controlKeyword, t.definitionKeyword, t.moduleKeyword, t.operatorKeyword], color: '#ffe14d' }, { tag: [t.string, t.character, t.special(t.string)], color: '#ff7ab8' },
  { tag: [t.typeName, t.bool, t.null, t.atom, t.standard(t.name)], color: '#7fe3d0' }, { tag: t.number, color: '#ffb86b' }, { tag: t.comment, color: '#aab3cc', fontStyle: 'italic' },
  { tag: [t.function(t.variableName), t.function(t.propertyName), t.function(t.definition(t.variableName))], color: '#94a2ff' },
]);
export interface Editor { texto(): string; poner(s: string): void; enfocar(): void }
export function crearEditor(padre: HTMLElement, codigo: string, alEjecutar: () => void, etiqueta = 'Código de Go', alCambiar?: (s: string) => void): Editor {
  const v = new EditorView({ parent: padre, doc: codigo, extensions: [
    Prec.highest(keymap.of([{ key: 'Mod-Enter', run: () => { alEjecutar(); return true; } }])), basicSetup, keymap.of([indentWithTab]), go(), indentUnit.of('\t'), Prec.highest(syntaxHighlighting(colores)),
    EditorView.updateListener.of((u) => { if (u.docChanged) alCambiar?.(u.state.doc.toString()); }), EditorView.theme({}, { dark: true }), EditorView.contentAttributes.of({ 'aria-label': etiqueta + '. Escape y luego Tab para salir.' }),
  ] });
  return { texto: () => v.state.doc.toString(), poner: (s) => v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: s } }), enfocar: () => v.focus() };
}
