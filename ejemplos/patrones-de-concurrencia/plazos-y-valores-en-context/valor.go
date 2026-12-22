package main

import (
	"context"
	"fmt"
)

type clave struct{} // un tipo propio: nadie más puede chocar con ella

func registrar(ctx context.Context, texto string) {
	id, _ := ctx.Value(clave{}).(string)
	fmt.Println("["+id+"]", texto)
}

func main() {
	ctx := context.WithValue(context.Background(), clave{}, "pet-81")
	registrar(ctx, "buscando")
}
