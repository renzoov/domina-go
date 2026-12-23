package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"catalogo/juegos"

	"github.com/vikstrous/dataloadgen"
)

// Cargadores juntan durante un instante lo que piden muchos resolvers y hacen una sola consulta.
type Cargadores struct {
	Estudios  *dataloadgen.Loader[string, *juegos.Estudio]
	Opiniones *dataloadgen.Loader[string, []*juegos.Opinion]
}

type llaveCargadores struct{}

func CargadoresDe(ctx context.Context) *Cargadores {
	return ctx.Value(llaveCargadores{}).(*Cargadores)
}

// ConCargadores da unos nuevos a cada petición: así nadie ve datos viejos ni de otra persona.
func ConCargadores(a *juegos.Almacen, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := &Cargadores{
			Estudios:  dataloadgen.NewLoader(LeerEstudios(a), dataloadgen.WithWait(2*time.Millisecond)),
			Opiniones: dataloadgen.NewLoader(LeerOpiniones(a), dataloadgen.WithWait(2*time.Millisecond)),
		}
		siguiente.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), llaveCargadores{}, c)))
	})
}

// LeerEstudios da una función que lee muchos de una vez. El resultado va en el mismo orden que ids,
// y cada uno que falte lleva un error en su puesto.
func LeerEstudios(a *juegos.Almacen) func(ctx context.Context, ids []string) ([]*juegos.Estudio, []error) {
	return func(ctx context.Context, ids []string) ([]*juegos.Estudio, []error) {
		mapa, err := a.Estudios(ctx, ids)
		if err != nil {
			return nil, []error{err} // un solo error vale para todos
		}
		salen, errores := make([]*juegos.Estudio, len(ids)), make([]error, len(ids))
		for i, id := range ids {
			if salen[i] = mapa[id]; salen[i] == nil {
				errores[i] = fmt.Errorf("falta el estudio %q", id)
			}
		}
		return salen, errores
	}
}

// LeerOpiniones hace lo mismo con las opiniones. Un juego sin opiniones no es un error.
func LeerOpiniones(a *juegos.Almacen) func(ctx context.Context, ids []string) ([][]*juegos.Opinion, []error) {
	return func(ctx context.Context, ids []string) ([][]*juegos.Opinion, []error) {
		mapa, err := a.Opiniones(ctx, ids)
		if err != nil {
			return nil, []error{err}
		}
		salen := make([][]*juegos.Opinion, len(ids))
		for i, id := range ids {
			salen[i] = mapa[id]
		}
		return salen, nil
	}
}
