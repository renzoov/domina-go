package main

import (
	"errors"
	"fmt"
)

func leer() error { return errors.New("sin datos") }

func procesar() error {
	if err := leer(); err != nil {
		return fmt.Errorf("procesar: %w", err)
	}
	return nil
}

func main() {
	if err := procesar(); err != nil {
		fmt.Println("no se pudo:", err)
	}
}
