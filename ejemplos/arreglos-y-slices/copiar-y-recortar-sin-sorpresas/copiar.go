package main

import "fmt"

func main() {
	origen := []int{1, 2, 3, 4}
	destino := make([]int, 2)
	n := copy(destino, origen)
	fmt.Println(n, destino)
}
