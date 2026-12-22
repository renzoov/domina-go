package main

import "fmt"

func main() {
	monto := 380
	billetes := []int{200, 100, 50, 20}

	for _, b := range billetes {
		cantidad := 0

		// Calcula cuántos billetes de b caben y réstalos de monto

		if cantidad == 0 {
			continue
		}
		fmt.Println(cantidad, "de", b)
	}
	fmt.Println("Sobran", monto)
}
