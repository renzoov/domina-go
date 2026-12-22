package main

import "fmt"

func main() {
	precio := 1999 // 19.99 en centavos
	total := precio * 3
	fmt.Printf("Total: %d.%02d\n", total/100, total%100)
}
