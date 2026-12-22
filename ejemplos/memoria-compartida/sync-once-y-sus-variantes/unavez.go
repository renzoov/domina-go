package main

import (
	"fmt"
	"sync"
)

func main() {
	cargar := sync.OnceValue(func() string {
		fmt.Println("abro el archivo")
		return "listo"
	})
	hecho := make(chan string)
	go func() { hecho <- cargar() }()
	fmt.Println(cargar())
	fmt.Println(<-hecho)
}
