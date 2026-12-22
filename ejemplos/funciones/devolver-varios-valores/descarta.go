package main

import "fmt"

func repartir(dulces, ninos int) (int, int) {
	return dulces / ninos, dulces % ninos
}

func main() {
	_, sobran := repartir(17, 5)
	fmt.Println("Solo me importa lo que sobra:", sobran)
}
