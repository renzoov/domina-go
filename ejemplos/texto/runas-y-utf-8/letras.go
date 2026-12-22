package main

import "fmt"

func main() {
	letra := 'ñ'
	fmt.Println(letra, string(letra))
	fmt.Printf("%c %U\n", letra, letra)
}
