package main

import "fmt"

func atender(pedido int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("pedido", pedido, "falló:", r)
		}
	}()
	notas := []int{7, 8}
	fmt.Println("pedido", pedido, "nota", notas[pedido])
}

func main() {
	for i := range 4 {
		atender(i)
	}
}
