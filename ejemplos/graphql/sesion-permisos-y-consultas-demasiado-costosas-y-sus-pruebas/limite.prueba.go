package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"ejemplos/grafo"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
)

type raiz struct{}

func (raiz) Query() grafo.QueryResolver       { return consultas{} }
func (raiz) Mutation() grafo.MutationResolver { return nil }
func (raiz) Libro() grafo.LibroResolver       { return nil }

type consultas struct{}

func (consultas) Libro(context.Context, string) (*grafo.Libro, error) {
	return &grafo.Libro{ID: "1", Titulo: "Rayuela"}, nil
}
func (consultas) Libros(context.Context, *int) ([]*grafo.Libro, error) { return nil, nil }

func pedir(q string) string {
	srv := handler.New(grafo.NewExecutableSchema(grafo.Config{Resolvers: raiz{}}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.FixedComplexityLimit(5)) // cada campo cuenta 1
	r := httptest.NewRequest("POST", "/graphql", strings.NewReader(`{"query":"`+q+`"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, r)
	return w.Body.String()
}

func TestLimite(t *testing.T) {
	if got := pedir(`{libro(id:1){titulo}}`); !strings.Contains(got, "Rayuela") {
		t.Errorf("una consulta pequeña debía pasar: %s", got)
	}
	grande := `{a:libro(id:1){titulo} b:libro(id:1){titulo} c:libro(id:1){titulo}}`
	if got := pedir(grande); !strings.Contains(got, "COMPLEXITY_LIMIT_EXCEEDED") {
		t.Errorf("una consulta costosa debía rechazarse: %s", got)
	}
}
