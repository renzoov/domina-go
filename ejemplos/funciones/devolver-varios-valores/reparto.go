package main

import "fmt"

func repartir(dulces, ninos int) (int, int) {
	return dulces / ninos, dulces % ninos
}

func main() {
	cadaUno, sobran := repartir(17, 5)
	fmt.Println("Cada uno:", cadaUno)
	fmt.Println("Sobran:", sobran)
}
