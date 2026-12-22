package main

import "fmt"

func main() {
	edad := 30
	p := &edad
	copia := edad

	*p = 31
	fmt.Println(edad, copia)
}
