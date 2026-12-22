package main

import "fmt"

type Metros int
type Segundos int

func main() {
	var largo Metros = 100
	var tiempo Segundos = 12
	fmt.Println(largo + 5)
	fmt.Println(largo + tiempo)
}
