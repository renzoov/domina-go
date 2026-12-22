package main

import (
	"context"
	"fmt"
)

func vigilar(ctx context.Context, nombre string, fin chan<- string) {
	<-ctx.Done()
	fin <- nombre + ": " + ctx.Err().Error()
}

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	fin := make(chan string)
	go vigilar(ctx, "correo", fin)

	fmt.Println("cancelo")
	cancelar()
	fmt.Println(<-fin)
}
