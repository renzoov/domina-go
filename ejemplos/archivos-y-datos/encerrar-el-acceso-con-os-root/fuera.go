package main

import (
	"fmt"
	"os"
)

func main() {
	os.MkdirAll("publico", 0o755)
	raiz, _ := os.OpenRoot("publico")
	defer raiz.Close()
	_, err := raiz.ReadFile("../secreto.txt")
	fmt.Println(err != nil)
}
