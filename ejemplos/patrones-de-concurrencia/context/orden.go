package main

import (
	"context"
	"fmt"
)

type Buscador struct {
	Limite int
}

func (b Buscador) Buscar(texto string, ctx context.Context) error {
	fmt.Println("busco", texto, b.Limite)
	return ctx.Err()
}

func main() {
	b := Buscador{Limite: 10}
	fmt.Println(b.Buscar("go", context.Background()))
}
