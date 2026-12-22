package main

import "fmt"

func main() {
	monto := 380
	billetes := []int{200, 100, 50, 20}

	for _, b := range billetes {
		cantidad := monto / b
		monto = monto % b

		if cantidad == 0 {
			continue
		}
		fmt.Println(cantidad, "de", b)
	}
	fmt.Println("Sobran", monto)
}
