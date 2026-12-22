package main

import (
	"context"
	"fmt"
)

func trabajo(ctx context.Context, listo chan<- bool) {
	<-ctx.Done()
	fmt.Println("guardo lo que falta")
	listo <- true
}

func main() {
	ctx, avisar := context.WithCancel(context.Background())
	listo := make(chan bool)
	go trabajo(ctx, listo)
	avisar()
	<-listo
	fmt.Println("adiós")
}
