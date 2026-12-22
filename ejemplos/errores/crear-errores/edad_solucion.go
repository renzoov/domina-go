package main

import "fmt"

func validar(edad int) error {
	if edad < 0 {
		return fmt.Errorf("edad negativa: %d", edad)
	}
	return nil
}

func main() {
	fmt.Println(validar(20))
	fmt.Println(validar(-5))
}
