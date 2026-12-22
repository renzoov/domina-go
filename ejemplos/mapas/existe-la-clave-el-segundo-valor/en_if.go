package main

import "fmt"

func main() {
	edades := map[string]int{"ana": 31}

	if edad, ok := edades["ana"]; ok {
		fmt.Println("Ana tiene", edad)
	}
	if _, ok := edades["zoe"]; !ok {
		fmt.Println("No conozco a Zoe")
	}
}
