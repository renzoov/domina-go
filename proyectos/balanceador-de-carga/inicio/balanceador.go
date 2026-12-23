package main

import "net/http"

// Balanceador recibe las peticiones de fuera y las pasa al grupo con un proxy inverso.
// Si no queda nadie vivo responde 503; si un servidor falla, 502.
func Balanceador(g *Grupo) http.Handler {
	// Paso 3: escribe aquí
	return http.NotFoundHandler()
}
