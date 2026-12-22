package main

import (
	"fmt"
	"sync"
)

func main() {
	cargar := sync.OnceValue(func() int {
		fmt.Println("cargando")
		return 7
	})
	fmt.Println(cargar() + cargar())
}
