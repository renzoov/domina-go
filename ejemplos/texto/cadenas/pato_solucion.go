package main

import "fmt"

func main() {
	palabra := "gato"
	palabra = "p" + palabra[1:]

	fmt.Println(palabra)
}
