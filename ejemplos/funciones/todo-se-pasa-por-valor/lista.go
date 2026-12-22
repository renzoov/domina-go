package main

import "fmt"

func tachar(l []string) {
	l[0] = "X"
}

func main() {
	letras := []string{"a", "b"}
	tachar(letras)
	fmt.Println(letras)
}
