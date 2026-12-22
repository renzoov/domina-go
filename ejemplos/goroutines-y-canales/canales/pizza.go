package main

import (
	"fmt"
	"time"
)

func cocina(canal chan string) {
	time.Sleep(time.Second)
	canal <- "pizza"
}

func main() {
	canal := make(chan string)
	go cocina(canal)
	plato := <-canal
	fmt.Println("Llegó la", plato)
}
