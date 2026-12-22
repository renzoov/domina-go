package main

import (
	"errors"
	"fmt"
)

func leer() error { return errors.New("sin datos") }

func procesar() error {
	err := leer()
	if err != nil {
		fmt.Println("ERROR:", err)
		return err
	}
	return nil
}

func main() {
	if err := procesar(); err != nil {
		fmt.Println("no se pudo:", err)
	}
}
