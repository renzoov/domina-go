package main

import "fmt"

func main() {
	const maximo = 10
	actual := 3
	actual = actual + 1
	maximo = 20
	fmt.Println(actual, maximo)
}
