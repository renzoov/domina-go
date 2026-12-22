package main

import "fmt"

func main() {
	saldo := 100
	semanas := 0
	for saldo > 0 {
		saldo -= 30
		semanas++
	}
	fmt.Println(semanas, "semanas, saldo", saldo)
}
