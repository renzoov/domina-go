package main

import "fmt"

func borrarPrimero(n ...int) {
	n[0] = 0
}

func main() {
	notas := []int{7, 9}
	borrarPrimero(notas...)
	fmt.Println(notas)
}
