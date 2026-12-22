package main

import "fmt"

func cambiar(p *int) {
	otro := 99
	p = &otro
}

func main() {
	n := 1
	cambiar(&n)
	fmt.Println(n)
}
