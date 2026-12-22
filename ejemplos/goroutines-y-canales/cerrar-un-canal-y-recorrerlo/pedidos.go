package main

import "fmt"

func tienda(pedidos chan<- string) {
	pedidos <- "pan"
	pedidos <- "té"
	close(pedidos)
}

func main() {
	pedidos := make(chan string)
	go tienda(pedidos)
	for p := range pedidos {
		fmt.Println(p)
	}
	fmt.Println("cerrado")
}
