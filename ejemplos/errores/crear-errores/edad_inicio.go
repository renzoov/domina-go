package main

import "fmt"

func validar(edad int) error {
	return nil
}

func main() {
	fmt.Println(validar(20))
	fmt.Println(validar(-5))
}
