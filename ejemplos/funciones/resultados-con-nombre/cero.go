package main

import "fmt"

func estado() (codigo int, activo bool) {
	codigo = 7
	return
}

func main() {
	fmt.Println(estado())
}
