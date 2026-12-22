package main

import "fmt"

func riesgo() {
	defer fmt.Println("limpieza")
	panic("algo grave")
}

func main() {
	defer func() {
		fmt.Println("atrapado:", recover())
	}()
	riesgo()
	fmt.Println("nunca")
}
