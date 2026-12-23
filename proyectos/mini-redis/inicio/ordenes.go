package main

import "bufio"

// Responder ejecuta una orden y escribe su respuesta. No importan las mayúsculas del nombre.
//
//	PING               →  +PONG
//	SET clave valor    →  +OK        también SET clave valor EX segundos
//	GET clave          →  $4 y el texto, o $-1 si no está
//	DEL clave          →  :1 o :0
//	INCR clave         →  :8
//	lo demás           →  -ERR y el motivo
func Responder(w *bufio.Writer, a *Almacen, orden []string) {
	// Paso 4: escribe aquí
}
