package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("¿Dónde corro? Ejecuta y mira:")
	if runtime.GOARCH == "wasm" {
		fmt.Println("En un navegador")
	} else {
		fmt.Println("En una computadora")
	}
}
