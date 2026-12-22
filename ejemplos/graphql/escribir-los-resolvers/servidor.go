package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"ejemplos/grafo" // lo que generó gqlgen

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
)

type raiz struct{ libros []*grafo.Libro } // aquí irían tus almacenes

func (r *raiz) Query() grafo.QueryResolver       { return consultas{r} }
func (r *raiz) Mutation() grafo.MutationResolver { return nil } // en la próxima lección
func (r *raiz) Libro() grafo.LibroResolver       { return libro{r} }

type consultas struct{ *raiz }

func (c consultas) Libro(_ context.Context, id string) (*grafo.Libro, error) {
	for _, l := range c.libros {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, nil // no existe: null
}

func (c consultas) Libros(_ context.Context, maxPrecio *int) ([]*grafo.Libro, error) {
	return c.libros, nil
}

type libro struct{ *raiz }

func (libro) Autor(_ context.Context, l *grafo.Libro) (*grafo.Autor, error) {
	fmt.Println("  busco al autor", l.AutorID)
	return &grafo.Autor{ID: l.AutorID, Nombre: "Julio"}, nil
}

func main() {
	r := &raiz{[]*grafo.Libro{{ID: "1", Titulo: "Rayuela", Precio: 280, AutorID: "7"}}}
	srv := handler.New(grafo.NewExecutableSchema(grafo.Config{Resolvers: r}))
	srv.AddTransport(transport.POST{})

	for _, q := range []string{`{libro(id:1){titulo}}`, `{libro(id:1){titulo autor{nombre}}}`, `{libro(id:99){titulo}}`} {
		w := httptest.NewRecorder()
		p := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(fmt.Sprintf(`{"query":%q}`, q)))
		p.Header.Set("Content-Type", "application/json")
		srv.ServeHTTP(w, p)
		fmt.Println(w.Body)
	}
}
