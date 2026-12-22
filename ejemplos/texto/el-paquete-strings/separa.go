package main

import (
	"fmt"
	"strings"
)

func main() {
	partes := strings.Split("rojo,verde,azul", ",")
	fmt.Println(len(partes), partes[1])
}
