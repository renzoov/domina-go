package main

import (
	"fmt"
	"strconv"
)

func leer(textos ...string) <-chan string {
	sale := make(chan string)
	go func() {
		defer close(sale)
		for _, t := range textos {
			sale <- t
		}
	}()
	return sale
}

func convertir(entra <-chan string) <-chan int {
	sale := make(chan int)
	go func() {
		defer close(sale)
		for t := range entra {
			if n, err := strconv.Atoi(t); err == nil {
				sale <- n
			}
		}
	}()
	return sale
}

func main() {
	total := 0
	for n := range convertir(leer("10", "x", "32")) {
		total += n
	}
	fmt.Println(total)
}
