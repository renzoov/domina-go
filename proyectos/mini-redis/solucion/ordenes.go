package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Responder ejecuta una orden y escribe su respuesta. No importan las mayúsculas del nombre.
//
//	PING               →  +PONG
//	SET clave valor    →  +OK        también SET clave valor EX segundos
//	GET clave          →  $4 y el texto, o $-1 si no está
//	DEL clave          →  :1 o :0
//	INCR clave         →  :8
//	lo demás           →  -ERR y el motivo
func Responder(w *bufio.Writer, a *Almacen, orden []string) {
	nombre := ""
	if len(orden) > 0 {
		nombre = strings.ToUpper(orden[0])
	}
	switch {
	case nombre == "PING" && len(orden) == 1:
		w.WriteString("+PONG\r\n")
	case nombre == "SET" && len(orden) == 3:
		a.Poner(orden[1], orden[2], 0)
		w.WriteString("+OK\r\n")
	case nombre == "SET" && len(orden) == 5 && strings.EqualFold(orden[3], "EX"):
		n, err := strconv.Atoi(orden[4])
		if err != nil || n < 1 || n > 1e9 {
			w.WriteString("-ERR los segundos no valen\r\n")
			return
		}
		a.Poner(orden[1], orden[2], time.Duration(n)*time.Second)
		w.WriteString("+OK\r\n")
	case nombre == "GET" && len(orden) == 2:
		if texto, ok := a.Leer(orden[1]); ok {
			fmt.Fprintf(w, "$%d\r\n%s\r\n", len(texto), texto)
		} else {
			w.WriteString("$-1\r\n")
		}
	case nombre == "DEL" && len(orden) == 2:
		if a.Borrar(orden[1]) {
			w.WriteString(":1\r\n")
		} else {
			w.WriteString(":0\r\n")
		}
	case nombre == "INCR" && len(orden) == 2:
		if n, err := a.Sumar(orden[1]); err != nil {
			fmt.Fprintf(w, "-ERR %v\r\n", err)
		} else {
			fmt.Fprintf(w, ":%d\r\n", n)
		}
	default:
		w.WriteString("-ERR no conozco esa orden, o le falta algo\r\n")
	}
}
