package main

import "fmt"

func Aprueba(nota int) bool { return nota >= 11 }

func main() {
	for _, n := range []int{10, 11, 12} { // justo antes, justo ahí, justo después
		fmt.Println(n, Aprueba(n))
	}
}
