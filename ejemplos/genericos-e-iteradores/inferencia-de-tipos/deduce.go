package main

import "fmt"

func tipo[T any](x T) string { return fmt.Sprintf("%T", x) }

func main() {
	fmt.Println(tipo(1), tipo(1.5), tipo("a"), tipo('a'))
}
