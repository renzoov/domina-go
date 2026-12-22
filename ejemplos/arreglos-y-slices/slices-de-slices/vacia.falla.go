package main

import "fmt"

func main() {
	tablero := make([][]int, 3)
	fmt.Println(len(tablero))
	tablero[0][0] = 1
	fmt.Println(tablero)
}
