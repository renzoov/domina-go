package main

import (
	"net/http"

	"catalogo/juegos"
)

// Servidor responde a las preguntas de GraphQL. Una pregunta que cueste más de 200 no se ejecuta,
// y los errores internos no salen de aquí.
func Servidor(a *juegos.Almacen) http.Handler {
	// Paso 5: escribe aquí
	return http.NotFoundHandler()
}
