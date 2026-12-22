package main

import "fmt"

func usarSala(personas int) {
	fmt.Println("luces encendidas")
	defer fmt.Println("luces apagadas")
	if personas == 0 {
		fmt.Println("nadie")
		return
	}
	fmt.Println("reunión")
}

func main() {
	usarSala(0)
	usarSala(3)
}
