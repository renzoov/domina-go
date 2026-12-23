package main

import "net/http"

// Rutas da la API. Se pone detrás de ConUsuario, así que siempre hay un usuario.
//
//	POST   /reservas        {"sala", "inicio", "fin"}  →  201 con la reserva
//	DELETE /reservas/{id}                              →  204
//
// Errores: 400 datos malos, 403 no es tuya, 404 no existe, 409 ocupada, 500 lo demás.
func Rutas(a *Almacen) http.Handler {
	rutas := http.NewServeMux()
	// Paso 4: escribe aquí
	return rutas
}
