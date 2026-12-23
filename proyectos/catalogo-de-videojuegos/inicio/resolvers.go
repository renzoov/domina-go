package main

import (
	"context"

	"catalogo/grafo"
	"catalogo/juegos"
)

// Raiz le dice a gqlgen quién responde a cada parte del esquema.
type Raiz struct{ Almacen *juegos.Almacen }

func (r *Raiz) Query() grafo.QueryResolver       { return consultas{r.Almacen} }
func (r *Raiz) Juego() grafo.JuegoResolver       { return deJuego{} }
func (r *Raiz) Mutation() grafo.MutationResolver { return cambios{r.Almacen} }

type (
	consultas struct{ almacen *juegos.Almacen }
	cambios   struct{ almacen *juegos.Almacen }
	deJuego   struct{}
)

// Juego busca uno. Si no existe da nil, que en GraphQL es null, y no es un error.
func (c consultas) Juego(ctx context.Context, id string) (*juegos.Juego, error) {
	// Paso 1: escribe aquí
	return nil, nil
}

// Juegos da los más nuevos. Se pueden pedir de 1 a 50.
func (c consultas) Juegos(ctx context.Context, genero *string, primeros int) ([]*juegos.Juego, error) {
	// Paso 1: escribe aquí
	return nil, nil
}

// Estudio da el de un juego. Lo pide al cargador, que junta las peticiones de todos.
func (deJuego) Estudio(ctx context.Context, j *juegos.Juego) (*juegos.Estudio, error) {
	// Paso 3: escribe aquí
	return &juegos.Estudio{}, nil
}

// Opiniones da las de un juego.
func (deJuego) Opiniones(ctx context.Context, j *juegos.Juego) ([]*juegos.Opinion, error) {
	// Paso 3: escribe aquí
	return nil, nil
}

// Nota da la media de las opiniones, o nil si no hay ninguna.
func (deJuego) Nota(ctx context.Context, j *juegos.Juego) (*float64, error) {
	// Paso 3: escribe aquí
	return nil, nil
}

// Opinar guarda una opinión a nombre de quien pregunta. La nota va de 1 a 10.
func (c cambios) Opinar(ctx context.Context, entrada juegos.NuevaOpinion) (*juegos.Opinion, error) {
	// Paso 4: escribe aquí
	return &juegos.Opinion{}, nil
}
