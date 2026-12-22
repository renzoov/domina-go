package main

import (
	"fmt"
	"os"
)

func ejecutar() int {
	defer fmt.Println("cerrando")
	fmt.Println("trabajando")
	return 0
}

func main() {
	os.Exit(ejecutar())
}
