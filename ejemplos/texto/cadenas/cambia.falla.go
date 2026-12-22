package main

import "fmt"

func main() {
	palabra := "gato"
	fmt.Println(palabra[0])
	palabra[0] = 'p'
	fmt.Println(palabra)
}
