package main

import (
	"fmt"
	"time"
)

func medir(nombre string, inicio time.Time) {
	tardo := time.Since(inicio) < time.Second
	fmt.Println(nombre, "tardó menos de un segundo:", tardo)
}

func main() {
	defer medir("main", time.Now())
	fmt.Println("trabajando")
}
