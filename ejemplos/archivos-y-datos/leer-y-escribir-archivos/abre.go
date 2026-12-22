package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func primera(nombre string) (string, error) {
	f, err := os.Open(nombre)
	if err != nil {
		return "", fmt.Errorf("primera línea: %w", err)
	}
	defer f.Close()
	b := make([]byte, 5)
	n, err := f.Read(b)
	return string(b[:n]), err
}

func main() {
	os.WriteFile("saludo.txt", []byte("hola mundo"), 0o644)
	fmt.Println(primera("saludo.txt"))
	_, err := primera("otro.txt")
	fmt.Println(errors.Is(err, fs.ErrNotExist))
}
