package main

import (
	"fmt"
	"os"
)

func main() {
	os.MkdirAll("publico", 0o755)
	os.WriteFile("publico/hola.txt", []byte("hola"), 0o644)

	raiz, err := os.OpenRoot("publico")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer raiz.Close()

	b, err := raiz.ReadFile("hola.txt")
	fmt.Println(string(b), err)
	_, err = raiz.ReadFile("../claves.txt")
	fmt.Println(err)
}
