package main

import (
	"log"
	"net/http"
	"time"

	"catalogo/juegos"

	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {
	rutas := http.NewServeMux()
	rutas.Handle("POST /graphql", Entrar(Servidor(juegos.Nuevo())))
	rutas.Handle("GET /{$}", playground.Handler("Catálogo", "/graphql"))
	s := &http.Server{Addr: "localhost:8080", Handler: rutas, ReadHeaderTimeout: 5 * time.Second}
	log.Println("Pregunta en http://localhost:8080")
	log.Fatal(s.ListenAndServe())
}
