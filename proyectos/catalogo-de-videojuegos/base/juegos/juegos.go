// Package juegos guarda el catálogo. Aquí está en memoria, pero cada función cuenta como una consulta a la base.
package juegos

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
)

var ErrNoExiste = errors.New("ese juego no existe")

type Juego struct {
	ID, Titulo, Genero string
	Salida             int
	EstudioID          string
}

type Estudio struct{ ID, Nombre, Pais string }

type Opinion struct {
	Autor string
	Nota  int
	Texto string
}

type NuevaOpinion struct {
	Juego string
	Nota  int
	Texto string
}

type Almacen struct {
	mu        sync.Mutex
	juegos    []*Juego
	estudios  map[string]*Estudio
	opiniones map[string][]*Opinion
	consultas []string
	Falla     error // si no es nil, todas las consultas dan este error
}

func (a *Almacen) consulta(nombre string) (func(), error) {
	a.mu.Lock()
	a.consultas = append(a.consultas, nombre)
	return a.mu.Unlock, a.Falla
}

// Consultas da las que se han hecho y vuelve a empezar.
func (a *Almacen) Consultas() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.consultas
	a.consultas = nil
	return c
}

// Juego busca uno por su número, o da ErrNoExiste.
func (a *Almacen) Juego(_ context.Context, id string) (*Juego, error) {
	suelta, err := a.consulta("juego")
	defer suelta()
	if err != nil {
		return nil, err
	}
	for _, j := range a.juegos {
		if j.ID == id {
			return j, nil
		}
	}
	return nil, ErrNoExiste
}

// Listar da los n más nuevos. Con genero vacío, de todos los géneros.
func (a *Almacen) Listar(_ context.Context, genero string, n int) ([]*Juego, error) {
	suelta, err := a.consulta("juegos")
	defer suelta()
	if err != nil {
		return nil, err
	}
	salen := slices.DeleteFunc(slices.Clone(a.juegos), func(j *Juego) bool { return genero != "" && j.Genero != genero })
	slices.SortStableFunc(salen, func(x, y *Juego) int { return cmp.Compare(y.Salida, x.Salida) })
	return salen[:min(n, len(salen))], nil
}

// Estudios da varios de una vez. Los que no existen no están en el mapa.
func (a *Almacen) Estudios(_ context.Context, ids []string) (map[string]*Estudio, error) {
	suelta, err := a.consulta("estudios")
	defer suelta()
	if err != nil {
		return nil, err
	}
	salen := map[string]*Estudio{}
	for _, id := range ids {
		if e, ok := a.estudios[id]; ok {
			salen[id] = e
		}
	}
	return salen, nil
}

// Opiniones da las de varios juegos de una vez. Los juegos sin opiniones no están en el mapa.
func (a *Almacen) Opiniones(_ context.Context, ids []string) (map[string][]*Opinion, error) {
	suelta, err := a.consulta("opiniones")
	defer suelta()
	if err != nil {
		return nil, err
	}
	salen := map[string][]*Opinion{}
	for _, id := range ids {
		if o, ok := a.opiniones[id]; ok {
			salen[id] = slices.Clone(o)
		}
	}
	return salen, nil
}

// Opinar guarda una opinión.
func (a *Almacen) Opinar(_ context.Context, juego string, o *Opinion) error {
	suelta, err := a.consulta("opinar")
	defer suelta()
	if err != nil {
		return err
	}
	a.opiniones[juego] = append(a.opiniones[juego], o)
	return nil
}

// Nuevo da un catálogo con juegos inventados.
func Nuevo() *Almacen {
	return &Almacen{
		juegos: []*Juego{
			{"1", "Tormenta en Marte", "aventura", 2021, "a"},
			{"2", "Gopher Kart", "carreras", 2024, "b"},
			{"3", "El último faro", "aventura", 2023, "a"},
			{"4", "Ajedrez de noche", "puzle", 2019, "c"},
			{"5", "Nubes", "puzle", 2025, "b"},
			{"6", "Kilómetro cero", "carreras", 2022, "c"},
		},
		estudios:  map[string]*Estudio{"a": {"a", "Norte", "Chile"}, "b": {"b", "Dos Botones", "España"}, "c": {"c", "Marea", "México"}},
		opiniones: map[string][]*Opinion{"1": {{"Ana", 9, "Preciosa"}, {"Beto", 8, "Se hace corta"}}, "2": {{"Ana", 7, "Divertido"}}, "5": {{"Caro", 10, "No puedo parar"}}},
	}
}
