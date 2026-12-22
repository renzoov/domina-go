package main

import "fmt"

func main() {
	cuentas := []string{
		"2 + 3 * 4",
		"(2 + 3) * 4",
		"10 - 4 - 3",
		"7 / (5 - 5)",
		"2 + * 3",
	}
	for _, c := range cuentas {
		total, err := Calcular(c)
		if err != nil {
			fmt.Println(c, "→", err)
			continue
		}
		fmt.Println(c, "=", total)
	}
}
