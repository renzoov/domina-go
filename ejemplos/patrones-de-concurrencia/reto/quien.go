package main

import "context"

func main() {
	ctx, cancelar := context.WithCancel(context.Background())
	go func() { <-ctx.Done() }()
	c := make(chan int)
	go func() { c <- 1 }()
	cancelar()
}
