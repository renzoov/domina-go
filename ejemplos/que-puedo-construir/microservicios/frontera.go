package main

import (
	"context"
	"fmt"
)

type Inventario interface {
	Reservar(ctx context.Context, producto string, n int) error
}

type local map[string]int // hoy: en el mismo programa

func (l local) Reservar(_ context.Context, p string, n int) error {
	if l[p] < n {
		return fmt.Errorf("solo quedan %d de %s", l[p], p)
	}
	l[p] -= n
	return nil
}

func Comprar(ctx context.Context, inv Inventario, p string, n int) error {
	if err := inv.Reservar(ctx, p, n); err != nil {
		return fmt.Errorf("comprar: %w", err)
	}
	return nil
}

func main() {
	inv := local{"té": 3} // mañana: un cliente de gRPC
	fmt.Println(Comprar(context.Background(), inv, "té", 2))
	fmt.Println(Comprar(context.Background(), inv, "té", 2))
}
