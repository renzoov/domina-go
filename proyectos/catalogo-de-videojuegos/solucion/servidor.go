package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"catalogo/grafo"
	"catalogo/juegos"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Servidor responde a las preguntas de GraphQL. Una pregunta que cueste más de 200 no se ejecuta,
// y los errores internos no salen de aquí.
func Servidor(a *juegos.Almacen) http.Handler {
	config := grafo.Config{Resolvers: &Raiz{a}}
	// Cada campo cuesta 1. Una lista cuesta lo que cueste uno, por cuántos se piden
	config.Complexity.Query.Juegos = func(uno int, _ *string, primeros int) int { return 1 + max(primeros, 1)*uno }

	s := handler.New(grafo.NewExecutableSchema(config))
	s.AddTransport(transport.POST{})
	s.Use(extension.Introspection{}) // para que la página de pruebas conozca el esquema
	s.Use(extension.FixedComplexityLimit(200))
	s.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		e := graphql.DefaultErrorPresenter(ctx, err) // añade en qué campo ha sido
		if _, ok := errors.AsType[ErrorPublico](err); !ok {
			slog.Error("campo sin respuesta", "campo", e.Path.String(), "error", err)
			e.Message = "algo falló"
		}
		return e
	})
	return ConCargadores(a, s)
}
