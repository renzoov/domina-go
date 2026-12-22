package main

import (
	"fmt"
	"os"
)

func leer(carpeta, nombre string) (string, error) {
	raiz, err := os.OpenRoot(carpeta)
	if err != nil {
		return "", err
	}
	defer raiz.Close()
	b, err := raiz.ReadFile(nombre)
	return string(b), err
}

func main() {
	os.MkdirAll("web", 0o755)
	os.WriteFile("web/hola.txt", []byte("hola"), 0o644)
	os.WriteFile("clave.txt", []byte("1234"), 0o644)
	fmt.Println(leer("web", "hola.txt"))
	texto, err := leer("web", "../clave.txt")
	fmt.Printf("%q %t\n", texto, err != nil)
}
