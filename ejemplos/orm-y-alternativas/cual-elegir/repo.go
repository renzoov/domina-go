package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

// El resto del programa solo conoce esta interfaz.
type Productos interface {
	BaratosHasta(ctx context.Context, precio int) ([]string, error)
}

// Una versión en memoria, para las pruebas. La real usaría sqlc, pgx o GORM.
type EnMemoria map[string]int

func (m EnMemoria) BaratosHasta(_ context.Context, precio int) ([]string, error) {
	var r []string
	for _, n := range slices.Sorted(maps.Keys(m)) {
		if m[n] <= precio {
			r = append(r, n)
		}
	}
	return r, nil
}

func main() {
	var p Productos = EnMemoria{"té": 250, "miel": 900, "sal": 90}
	fmt.Println(p.BaratosHasta(context.Background(), 300))
}
