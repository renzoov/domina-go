package main

import (
	"fmt"
	"os"
)

func main() {
	os.MkdirAll("fotos/viaje", 0o755)
	os.WriteFile("fotos/playa.jpg", make([]byte, 300), 0o644)
	os.WriteFile("fotos/viaje/monte.jpg", make([]byte, 200), 0o644)

	entradas, err := os.ReadDir("fotos")
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, e := range entradas {
		fmt.Println(e.Name(), "¿carpeta?", e.IsDir())
	}
}
