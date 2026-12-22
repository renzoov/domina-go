package main

import "fmt"

func alcancia() func(int) int {
	total := 0
	return func(monto int) int {
		total += monto
		return total
	}
}

func main() {
	guardar := alcancia()
	fmt.Println(guardar(50))
	fmt.Println(guardar(30))
	fmt.Println(guardar(20))
}
