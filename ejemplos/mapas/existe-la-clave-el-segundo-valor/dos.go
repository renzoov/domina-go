package main

import "fmt"

func main() {
	stock := map[string]int{"pan": 12, "agua": 0}

	cantidad, ok := stock["agua"]
	fmt.Println(cantidad, ok)

	cantidad, ok = stock["leche"]
	fmt.Println(cantidad, ok)
}
