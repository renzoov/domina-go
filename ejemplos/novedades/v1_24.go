package main

import (
	"fmt"
	"os"
)

func leer(nombre string) ([]byte, error) {
	//<
	raiz, err := os.OpenRoot("fotos")
	if err != nil {
		return nil, err
	}
	defer raiz.Close()
	return raiz.ReadFile(nombre) // "../clave" falla
	//>
}

func main() {
	os.Mkdir("fotos", 0o755)
	defer os.RemoveAll("fotos")
	_, err := leer("../clave")
	fmt.Println(err != nil)
}
