package main

import (
	"context"
	"errors"
	"fmt"
)

type Manejador func(ctx context.Context, pregunta string) (string, error)

var ErrSinPermiso = errors.New("Unauthenticated")

type clave struct{}

func ConPermiso(sig Manejador) Manejador {
	return func(ctx context.Context, pregunta string) (string, error) {
		if ficha, _ := ctx.Value(clave{}).(string); ficha != "secreta" {
			return "", ErrSinPermiso
		}
		return sig(ctx, pregunta)
	}
}

func main() {
	buscar := ConPermiso(func(_ context.Context, p string) (string, error) {
		fmt.Println("busco", p)
		return "250", nil
	})
	fmt.Println(buscar(context.Background(), "té"))
	fmt.Println(buscar(context.WithValue(context.Background(), clave{}, "secreta"), "té"))
}
