package main

import (
	"errors"
	"fmt"
)

var (
	ErrAgotado  = errors.New("producto agotado")
	ErrNoExiste = errors.New("producto desconocido")
)

func comprar(stock map[string]int, nombre string) error {
	n, ok := stock[nombre]
	if !ok {
		return fmt.Errorf("comprar %q: %w", nombre, ErrNoExiste)
	}
	if n == 0 {
		return fmt.Errorf("comprar %q: %w", nombre, ErrAgotado)
	}
	stock[nombre]--
	return nil
}

func main() {
	stock := map[string]int{"pan": 1, "té": 0}
	for _, p := range []string{"pan", "té", "oro"} {
		err := comprar(stock, p)
		switch {
		case err == nil:
			fmt.Println(p, "comprado")
		case errors.Is(err, ErrAgotado):
			fmt.Println(p, "vuelve mañana")
		default:
			fmt.Println(err)
		}
	}
}
