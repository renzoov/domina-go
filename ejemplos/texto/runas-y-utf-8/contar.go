package main

import "fmt"

func main() {
	s := "mañana"
	letras := []rune(s)

	fmt.Println(len(s), "bytes,", len(letras), "letras")
	letras[2] = 'n'
	fmt.Println(string(letras))
}
