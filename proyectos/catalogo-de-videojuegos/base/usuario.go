package main

import (
	"context"
	"net/http"
)

// ErrorPublico es un error que se le puede enseñar a cualquiera.
type ErrorPublico string

func (e ErrorPublico) Error() string { return string(e) }

type llave struct{}

// ConUsuario guarda en el contexto quién pregunta.
func ConUsuario(ctx context.Context, nombre string) context.Context {
	return context.WithValue(ctx, llave{}, nombre)
}

// Quien da el nombre de quien pregunta, o un texto vacío si no ha entrado.
func Quien(ctx context.Context) string {
	nombre, _ := ctx.Value(llave{}).(string)
	return nombre
}

// Entrar cambia la clave de la cabecera Authorization por su usuario. Las claves son solo para probar en tu PC.
func Entrar(siguiente http.Handler) http.Handler {
	claves := map[string]string{"Bearer clave-de-ana": "Ana", "Bearer clave-de-beto": "Beto"}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if nombre, ok := claves[r.Header.Get("Authorization")]; ok {
			r = r.WithContext(ConUsuario(r.Context(), nombre))
		}
		siguiente.ServeHTTP(w, r)
	})
}
