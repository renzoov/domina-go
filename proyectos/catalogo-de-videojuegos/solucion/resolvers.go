package main

import (
	"context"
	"errors"
	"strings"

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
	j, err := c.almacen.Juego(ctx, id)
	if errors.Is(err, juegos.ErrNoExiste) {
		return nil, nil
	}
	return j, err
}

// Juegos da los más nuevos. Se pueden pedir de 1 a 50.
func (c consultas) Juegos(ctx context.Context, genero *string, primeros int) ([]*juegos.Juego, error) {
	if primeros < 1 || primeros > 50 {
		return nil, ErrorPublico("primeros va de 1 a 50")
	}
	buscado := ""
	if genero != nil {
		buscado = *genero
	}
	return c.almacen.Listar(ctx, buscado, primeros)
}

// Estudio da el de un juego. Lo pide al cargador, que junta las peticiones de todos.
func (deJuego) Estudio(ctx context.Context, j *juegos.Juego) (*juegos.Estudio, error) {
	return CargadoresDe(ctx).Estudios.Load(ctx, j.EstudioID)
}

// Opiniones da las de un juego.
func (deJuego) Opiniones(ctx context.Context, j *juegos.Juego) ([]*juegos.Opinion, error) {
	return CargadoresDe(ctx).Opiniones.Load(ctx, j.ID)
}

// Nota da la media de las opiniones, o nil si no hay ninguna.
func (deJuego) Nota(ctx context.Context, j *juegos.Juego) (*float64, error) {
	opiniones, err := CargadoresDe(ctx).Opiniones.Load(ctx, j.ID) // si ya se leyeron, no hay otra consulta
	if err != nil || len(opiniones) == 0 {
		return nil, err
	}
	suma := 0
	for _, o := range opiniones {
		suma += o.Nota
	}
	return new(float64(suma) / float64(len(opiniones))), nil
}

// Opinar guarda una opinión a nombre de quien pregunta. La nota va de 1 a 10.
func (c cambios) Opinar(ctx context.Context, entrada juegos.NuevaOpinion) (*juegos.Opinion, error) {
	autor := Quien(ctx)
	if autor == "" {
		return nil, ErrorPublico("entra antes de opinar")
	}
	texto := strings.TrimSpace(entrada.Texto)
	if entrada.Nota < 1 || entrada.Nota > 10 || texto == "" {
		return nil, ErrorPublico("la nota va de 1 a 10 y el texto no puede estar vacío")
	}
	if _, err := c.almacen.Juego(ctx, entrada.Juego); errors.Is(err, juegos.ErrNoExiste) {
		return nil, ErrorPublico("ese juego no existe")
	} else if err != nil {
		return nil, err
	}
	o := &juegos.Opinion{Autor: autor, Nota: entrada.Nota, Texto: texto}
	if err := c.almacen.Opinar(ctx, entrada.Juego, o); err != nil {
		return nil, err
	}
	return o, nil
}
