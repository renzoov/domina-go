package main

import "net/http"

// Atender une cada WebSocket con la sala. El nombre llega en la dirección: /chat?nombre=Ana.
// Si no puede entrar, responde 409 sin abrir el WebSocket.
func Atender(s *Sala) http.Handler {
	// Paso 4: escribe aquí
	return http.NotFoundHandler()
}
