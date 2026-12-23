package main

import "net/http"

// Servidor responde a tres rutas:
//
//	POST /enlaces            {"url": "https://…"}  →  201 {"codigo": "k7m2xq"}
//	GET  /enlaces/{codigo}   →  200 {"visitas": 3}
//	GET  /{codigo}           →  302 hacia la dirección larga
//
// Los errores salen como {"error": "…"}: 400 si el dato está mal, 404 si no existe, 500 si falla la base.
func Servidor(a *Almacen) http.Handler {
	rutas := http.NewServeMux()
	// Paso 4: escribe aquí
	return rutas
}
