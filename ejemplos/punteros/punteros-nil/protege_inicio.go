package main

import "fmt"

func mostrar(edad *int) string {
	return fmt.Sprint(*edad, " años")
}

func main() {
	fmt.Println(mostrar(new(31)))
	fmt.Println(mostrar(nil))
}
