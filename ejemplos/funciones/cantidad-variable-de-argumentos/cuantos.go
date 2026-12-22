package main

import "fmt"

func contar(nombres ...string) int {
	return len(nombres)
}

func main() {
	fmt.Println(contar("Ana", "Beto"), contar())
}
