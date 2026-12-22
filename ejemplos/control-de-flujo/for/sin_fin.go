package main

import "fmt"

func main() {
	intento := 0
	for {
		intento++
		if intento == 3 {
			break
		}
	}
	fmt.Println("Salí en el intento", intento)
}
