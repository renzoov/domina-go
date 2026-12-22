package main

import (
	"context"
	"fmt"
)

func main() {
	padre, cancelar := context.WithCancel(context.Background())
	hijo, soltar := context.WithCancel(padre)
	defer soltar()
	cancelar()
	<-hijo.Done()
	fmt.Println(hijo.Err())
}
